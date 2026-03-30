package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/model"
	"missay_Go_rag/internal/ports"
)

type DocumentAppService struct {
	FileStore ports.FileStore
	Repo      ports.DocumentRepository
	JobRepo   ports.DocumentJobRepository
	Parser    ports.Parser
	Chunker   ports.Chunker
	Embedder  ports.Embedder
	VectorDB  ports.VectorStore
}

var _ ports.DocumentService = (*DocumentAppService)(nil)

var docSeq atomic.Uint64

func (s *DocumentAppService) Ingest(ctx context.Context, fileHeader *multipart.FileHeader) (model.UploadResult, error) {
	if fileHeader == nil {
		return model.UploadResult{}, badRequest("file is required")
	}
	if strings.TrimSpace(fileHeader.Filename) == "" {
		return model.UploadResult{}, badRequest("filename is required")
	}
	if s.FileStore == nil || s.Repo == nil || s.JobRepo == nil || s.Parser == nil || s.Chunker == nil || s.Embedder == nil || s.VectorDB == nil {
		return model.UploadResult{}, internalError("ingest dependencies are incomplete")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !s.Parser.Supports(ext) {
		return model.UploadResult{}, unsupportedMedia(fmt.Sprintf("unsupported file type: %s", ext))
	}

	now := time.Now().UTC()
	userID, _ := authctx.UserIDFromContext(ctx)
	doc := model.Document{
		ID:        fmt.Sprintf("doc_%d_%d", now.UnixMilli(), docSeq.Add(1)),
		UserID:    userID,
		FileName:  fileHeader.Filename,
		FileType:  ext,
		Status:    model.DocumentPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	job := model.DocumentJob{
		ID:         fmt.Sprintf("job_%d_%d", now.UnixMilli(), docSeq.Add(1)),
		DocumentID: doc.ID,
		Status:     model.DocumentJobQueued,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.Repo.Create(ctx, doc); err != nil {
		return model.UploadResult{}, storageError("failed to create document metadata", err)
	}

	savedPath, err := s.FileStore.Save(ctx, fileHeader)
	if err != nil {
		_ = s.Repo.Delete(context.Background(), doc.ID)
		return model.UploadResult{}, storageError("failed to save uploaded file", err)
	}

	doc.FilePath = savedPath
	doc.UpdatedAt = time.Now().UTC()
	if err := s.Repo.Update(ctx, doc); err != nil {
		_ = s.FileStore.Delete(context.Background(), savedPath)
		_ = s.Repo.Delete(context.Background(), doc.ID)
		return model.UploadResult{}, storageError("failed to update document metadata", err)
	}

	if err := s.JobRepo.Create(ctx, job); err != nil {
		_ = s.FileStore.Delete(context.Background(), savedPath)
		_ = s.Repo.Delete(context.Background(), doc.ID)
		return model.UploadResult{}, storageError("failed to create document job", err)
	}

	return model.UploadResult{
		Document: doc,
		Job:      job,
		Chunks:   nil,
	}, nil
}

func (s *DocumentAppService) ProcessPendingJobs(ctx context.Context, limit int) error {
	if s.JobRepo == nil {
		return internalError("document job repository is required")
	}

	jobs, err := s.JobRepo.ListPending(ctx, limit)
	if err != nil {
		return storageError("failed to list pending document jobs", err)
	}

	for _, job := range jobs {
		if err := s.processJob(ctx, job); err != nil {
			return err
		}
	}
	return nil
}

func (s *DocumentAppService) processJob(ctx context.Context, job model.DocumentJob) error {
	if s.Repo == nil || s.JobRepo == nil || s.Parser == nil || s.Chunker == nil || s.Embedder == nil || s.VectorDB == nil {
		return internalError("document processing dependencies are incomplete")
	}

	doc, err := s.Repo.GetByID(ctx, job.DocumentID)
	if err != nil {
		return classifyRepositoryError("document not found", err)
	}

	now := time.Now().UTC()
	job.Status = model.DocumentJobProcessing
	job.StartedAt = &now
	job.UpdatedAt = now
	if err := s.JobRepo.Update(ctx, job); err != nil {
		return storageError("failed to mark document job processing", err)
	}

	markFailed := func(classified error, message string, cause error) error {
		cleanupCtx := context.Background()
		cleanupErrs := make([]error, 0, 2)

		if err := s.VectorDB.DeleteByDocumentID(cleanupCtx, doc.ID); err != nil {
			cleanupErrs = append(cleanupErrs, fmt.Errorf("rollback vectors failed: %w", err))
		}

		doc.Status = model.DocumentFailed
		doc.ChunkCount = 0
		doc.ErrorMsg = buildFailureMessage(message, cause)
		doc.UpdatedAt = time.Now().UTC()
		if err := s.Repo.Update(cleanupCtx, doc); err != nil {
			cleanupErrs = append(cleanupErrs, fmt.Errorf("failed to persist failed document status: %w", err))
		}

		finished := time.Now().UTC()
		job.Status = model.DocumentJobFailed
		job.ErrorMsg = doc.ErrorMsg
		job.FinishedAt = &finished
		job.UpdatedAt = finished
		if err := s.JobRepo.Update(cleanupCtx, job); err != nil {
			cleanupErrs = append(cleanupErrs, fmt.Errorf("failed to persist failed document job status: %w", err))
		}

		if len(cleanupErrs) == 0 {
			return classified
		}
		return joinCleanupError(apperr.KindOf(classified), message, cause, cleanupErrs...)
	}

	parsed, err := s.Parser.Parse(ctx, doc.FilePath)
	if err != nil {
		classified := classifyParserError(err)
		return markFailed(classified, "failed to parse document", err)
	}
	if strings.TrimSpace(parsed.Title) != "" {
		doc.Title = strings.TrimSpace(parsed.Title)
	} else {
		doc.Title = strings.TrimSuffix(doc.FileName, doc.FileType)
	}

	chunks, err := s.Chunker.Split(ctx, doc, parsed)
	if err != nil {
		classified := classifyChunkError(err)
		return markFailed(classified, "failed to split document into chunks", err)
	}
	if len(chunks) == 0 {
		err := badRequest("no chunks generated")
		return markFailed(err, "no chunks generated", err)
	}

	texts := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		texts = append(texts, chunk.Content)
	}

	vectors, err := s.Embedder.EmbedTexts(ctx, texts)
	if err != nil {
		return markFailed(dependencyError("failed to embed document chunks", err), "failed to embed document chunks", err)
	}
	if len(vectors) != len(chunks) {
		err := fmt.Errorf("embedding count mismatch: got=%d want=%d", len(vectors), len(chunks))
		return markFailed(dependencyError("embedding response count mismatch", err), "embedding response count mismatch", err)
	}

	embeddedChunks := make([]model.EmbeddedChunk, 0, len(chunks))
	for i := range chunks {
		embeddedChunks = append(embeddedChunks, model.EmbeddedChunk{
			Chunk:  chunks[i],
			Vector: vectors[i],
		})
	}

	if err := s.VectorDB.Upsert(ctx, embeddedChunks); err != nil {
		return markFailed(storageError("failed to persist document vectors", err), "failed to persist document vectors", err)
	}

	doc.Status = model.DocumentReady
	doc.ChunkCount = len(chunks)
	doc.ErrorMsg = ""
	doc.UpdatedAt = time.Now().UTC()
	if err := s.Repo.Update(ctx, doc); err != nil {
		return markFailed(storageError("failed to finalize document metadata", err), "failed to finalize document metadata", err)
	}

	finished := time.Now().UTC()
	job.Status = model.DocumentJobCompleted
	job.ErrorMsg = ""
	job.FinishedAt = &finished
	job.UpdatedAt = finished
	if err := s.JobRepo.Update(ctx, job); err != nil {
		return storageError("failed to finalize document job metadata", err)
	}

	return nil
}

func (s *DocumentAppService) List(ctx context.Context) ([]model.Document, error) {
	if s.Repo == nil {
		return nil, internalError("document repository is required")
	}
	docs, err := s.Repo.List(ctx)
	if err != nil {
		return nil, storageError("failed to list documents", err)
	}
	if userID, ok := authctx.UserIDFromContext(ctx); ok {
		docs = filterDocumentsByUser(docs, userID)
	}
	return docs, nil
}

func (s *DocumentAppService) Get(ctx context.Context, documentID string) (model.Document, error) {
	if strings.TrimSpace(documentID) == "" {
		return model.Document{}, badRequest("document id is required")
	}
	if s.Repo == nil {
		return model.Document{}, internalError("document repository is required")
	}

	doc, err := s.Repo.GetByID(ctx, documentID)
	if err != nil {
		return model.Document{}, classifyRepositoryError("document not found", err)
	}
	if userID, ok := authctx.UserIDFromContext(ctx); ok && strings.TrimSpace(doc.UserID) != userID {
		return model.Document{}, notFoundError("document not found", fmt.Errorf("document not found"))
	}
	return doc, nil
}

func (s *DocumentAppService) GetJob(ctx context.Context, documentID string) (model.DocumentJob, error) {
	if strings.TrimSpace(documentID) == "" {
		return model.DocumentJob{}, badRequest("document id is required")
	}
	if s.JobRepo == nil {
		return model.DocumentJob{}, internalError("document job repository is required")
	}

	if _, err := s.Get(ctx, documentID); err != nil {
		return model.DocumentJob{}, err
	}

	job, err := s.JobRepo.GetByDocumentID(ctx, documentID)
	if err != nil {
		return model.DocumentJob{}, classifyRepositoryError("document job not found", err)
	}
	return job, nil
}

func (s *DocumentAppService) Delete(ctx context.Context, documentID string) error {
	if strings.TrimSpace(documentID) == "" {
		return badRequest("document id is required")
	}
	if s.Repo == nil {
		return internalError("document repository is required")
	}
	if s.VectorDB == nil {
		return internalError("vector store is required")
	}

	doc, err := s.Repo.GetByID(ctx, documentID)
	if err != nil {
		return classifyRepositoryError("document not found", err)
	}
	if userID, ok := authctx.UserIDFromContext(ctx); ok && strings.TrimSpace(doc.UserID) != userID {
		return notFoundError("document not found", fmt.Errorf("document not found"))
	}

	if s.FileStore != nil && strings.TrimSpace(doc.FilePath) != "" {
		if err := s.FileStore.Delete(ctx, doc.FilePath); err != nil {
			return storageError("failed to delete document file", err)
		}
	}
	if err := s.VectorDB.DeleteByDocumentID(ctx, documentID); err != nil {
		return storageError("failed to delete document vectors", err)
	}

	if s.JobRepo != nil {
		if err := s.JobRepo.DeleteByDocumentID(ctx, documentID); err != nil {
			return storageError("failed to delete document jobs", err)
		}
	}

	if err := s.Repo.Delete(ctx, documentID); err != nil {
		return storageError("failed to delete document metadata", err)
	}
	return nil
}

func filterDocumentsByUser(docs []model.Document, userID string) []model.Document {
	if strings.TrimSpace(userID) == "" {
		return docs
	}

	filtered := make([]model.Document, 0, len(docs))
	for _, doc := range docs {
		if strings.TrimSpace(doc.UserID) == userID {
			filtered = append(filtered, doc)
		}
	}
	return filtered
}
