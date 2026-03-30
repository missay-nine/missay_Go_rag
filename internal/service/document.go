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
	"missay_Go_rag/internal/model"
	"missay_Go_rag/internal/ports"
)

type DocumentAppService struct {
	FileStore ports.FileStore
	Repo      ports.DocumentRepository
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
	if s.FileStore == nil || s.Repo == nil || s.Parser == nil || s.Chunker == nil || s.Embedder == nil || s.VectorDB == nil {
		return model.UploadResult{}, internalError("ingest dependencies are incomplete")
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !s.Parser.Supports(ext) {
		return model.UploadResult{}, unsupportedMedia(fmt.Sprintf("unsupported file type: %s", ext))
	}

	now := time.Now().UTC()
	doc := model.Document{
		ID:        fmt.Sprintf("doc_%d_%d", now.UnixMilli(), docSeq.Add(1)),
		FileName:  fileHeader.Filename,
		FileType:  ext,
		Status:    model.DocumentPending,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.Repo.Create(ctx, doc); err != nil {
		return model.UploadResult{}, storageError("failed to create document metadata", err)
	}

	var savedPath string
	var vectorsUpserted bool

	markFailed := func(classified error, message string, cause error) error {
		cleanupCtx := context.Background()
		cleanupErrs := make([]error, 0, 3)

		if vectorsUpserted {
			if err := s.VectorDB.DeleteByDocumentID(cleanupCtx, doc.ID); err != nil {
				cleanupErrs = append(cleanupErrs, fmt.Errorf("rollback vectors failed: %w", err))
			} else {
				vectorsUpserted = false
			}
		}

		if savedPath != "" && s.FileStore != nil {
			if err := s.FileStore.Delete(cleanupCtx, savedPath); err != nil {
				cleanupErrs = append(cleanupErrs, fmt.Errorf("rollback file failed: %w", err))
			} else {
				savedPath = ""
				doc.FilePath = ""
			}
		}

		doc.Status = model.DocumentFailed
		doc.ChunkCount = 0
		doc.ErrorMsg = buildFailureMessage(message, cause)
		doc.UpdatedAt = time.Now().UTC()

		if err := s.Repo.Update(cleanupCtx, doc); err != nil {
			cleanupErrs = append(cleanupErrs, fmt.Errorf("failed to persist failed document status: %w", err))
		}

		if len(cleanupErrs) == 0 {
			return classified
		}
		return joinCleanupError(apperr.KindOf(classified), message, cause, cleanupErrs...)
	}

	var err error
	savedPath, err = s.FileStore.Save(ctx, fileHeader)
	if err != nil {
		return model.UploadResult{}, markFailed(storageError("failed to save uploaded file", err), "failed to save uploaded file", err)
	}

	doc.FilePath = savedPath
	if err := s.Repo.Update(ctx, doc); err != nil {
		return model.UploadResult{}, markFailed(storageError("failed to update document metadata", err), "failed to update document metadata", err)
	}

	parsed, err := s.Parser.Parse(ctx, savedPath)
	if err != nil {
		classified := classifyParserError(err)
		return model.UploadResult{}, markFailed(classified, "failed to parse document", err)
	}
	if strings.TrimSpace(parsed.Title) != "" {
		doc.Title = strings.TrimSpace(parsed.Title)
	} else {
		doc.Title = strings.TrimSuffix(doc.FileName, ext)
	}

	chunks, err := s.Chunker.Split(ctx, doc, parsed)
	if err != nil {
		classified := classifyChunkError(err)
		return model.UploadResult{}, markFailed(classified, "failed to split document into chunks", err)
	}
	if len(chunks) == 0 {
		err := badRequest("no chunks generated")
		return model.UploadResult{}, markFailed(err, "no chunks generated", err)
	}

	texts := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		texts = append(texts, chunk.Content)
	}

	vectors, err := s.Embedder.EmbedTexts(ctx, texts)
	if err != nil {
		return model.UploadResult{}, markFailed(dependencyError("failed to embed document chunks", err), "failed to embed document chunks", err)
	}
	if len(vectors) != len(chunks) {
		err := fmt.Errorf("embedding count mismatch: got=%d want=%d", len(vectors), len(chunks))
		return model.UploadResult{}, markFailed(dependencyError("embedding response count mismatch", err), "embedding response count mismatch", err)
	}

	embeddedChunks := make([]model.EmbeddedChunk, 0, len(chunks))
	for i := range chunks {
		embeddedChunks = append(embeddedChunks, model.EmbeddedChunk{
			Chunk:  chunks[i],
			Vector: vectors[i],
		})
	}

	if err := s.VectorDB.Upsert(ctx, embeddedChunks); err != nil {
		return model.UploadResult{}, markFailed(storageError("failed to persist document vectors", err), "failed to persist document vectors", err)
	}
	vectorsUpserted = true

	doc.Status = model.DocumentReady
	doc.ChunkCount = len(chunks)
	doc.ErrorMsg = ""
	doc.UpdatedAt = time.Now().UTC()

	if err := s.Repo.Update(ctx, doc); err != nil {
		return model.UploadResult{}, markFailed(storageError("failed to finalize document metadata", err), "failed to finalize document metadata", err)
	}

	return model.UploadResult{
		Document: doc,
		Chunks:   chunks,
	}, nil
}

func (s *DocumentAppService) List(ctx context.Context) ([]model.Document, error) {
	if s.Repo == nil {
		return nil, internalError("document repository is required")
	}
	docs, err := s.Repo.List(ctx)
	if err != nil {
		return nil, storageError("failed to list documents", err)
	}
	return docs, nil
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

	if s.FileStore != nil && strings.TrimSpace(doc.FilePath) != "" {
		if err := s.FileStore.Delete(ctx, doc.FilePath); err != nil {
			return storageError("failed to delete document file", err)
		}
	}
	if err := s.VectorDB.DeleteByDocumentID(ctx, documentID); err != nil {
		return storageError("failed to delete document vectors", err)
	}

	if err := s.Repo.Delete(ctx, documentID); err != nil {
		return storageError("failed to delete document metadata", err)
	}
	return nil
}
