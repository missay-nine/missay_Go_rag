package service

import (
	"context"
	"errors"
	"mime/multipart"
	"testing"
	"time"

	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/model"
)

func TestDocumentAppServiceIngestQueuesJob(t *testing.T) {
	t.Parallel()

	fileStore := &stubFileStore{savePath: "data/docs/note.md"}
	repo := newStubDocumentRepo()
	jobRepo := newStubDocumentJobRepo()
	svc := &DocumentAppService{
		FileStore: fileStore,
		Repo:      repo,
		JobRepo:   jobRepo,
		Parser:    &stubParser{supported: map[string]bool{".md": true}},
		Chunker:   &stubChunker{},
		Embedder:  &stubEmbedder{},
		VectorDB:  &stubVectorStore{},
	}

	ctx := authctx.WithPrincipal(context.Background(), authctx.Principal{UserID: "user_1"})
	result, err := svc.Ingest(ctx, &multipart.FileHeader{Filename: "note.md"})
	if err != nil {
		t.Fatalf("Ingest() error = %v", err)
	}

	if result.Document.Status != model.DocumentPending {
		t.Fatalf("result.Document.Status = %s", result.Document.Status)
	}
	if result.Job.Status != model.DocumentJobQueued {
		t.Fatalf("result.Job.Status = %s", result.Job.Status)
	}
	if result.Document.UserID != "user_1" {
		t.Fatalf("result.Document.UserID = %q", result.Document.UserID)
	}
	if len(jobRepo.jobs) != 1 {
		t.Fatalf("len(jobRepo.jobs) = %d, want 1", len(jobRepo.jobs))
	}
	stored := repo.onlyDocument()
	if stored.FilePath != "data/docs/note.md" {
		t.Fatalf("stored.FilePath = %q", stored.FilePath)
	}
}

func TestDocumentAppServiceProcessPendingJobsCompletesDocument(t *testing.T) {
	t.Parallel()

	repo := newStubDocumentRepo()
	jobRepo := newStubDocumentJobRepo()
	doc := model.Document{
		ID:        "doc_1",
		FileName:  "note.md",
		FileType:  ".md",
		FilePath:  "data/docs/note.md",
		Status:    model.DocumentPending,
		CreatedAt: mustTime("2026-03-30T10:00:00Z"),
		UpdatedAt: mustTime("2026-03-30T10:00:00Z"),
	}
	repo.docs[doc.ID] = doc
	jobRepo.jobs["job_1"] = model.DocumentJob{
		ID:         "job_1",
		DocumentID: doc.ID,
		Status:     model.DocumentJobQueued,
		CreatedAt:  mustTime("2026-03-30T10:00:01Z"),
		UpdatedAt:  mustTime("2026-03-30T10:00:01Z"),
	}

	vectorStore := &stubVectorStore{}
	svc := &DocumentAppService{
		Repo:     repo,
		JobRepo:  jobRepo,
		Parser:   &stubParser{parseResult: model.ParseResult{Title: "Note", PlainText: "hello"}},
		Chunker:  &stubChunker{chunks: []model.Chunk{{ID: "chunk_1", Content: "hello", Index: 0}}},
		Embedder: &stubEmbedder{vectors: [][]float64{{0.1, 0.2}}},
		VectorDB: vectorStore,
	}

	if err := svc.ProcessPendingJobs(context.Background(), 10); err != nil {
		t.Fatalf("ProcessPendingJobs() error = %v", err)
	}

	stored := repo.docs[doc.ID]
	if stored.Status != model.DocumentReady {
		t.Fatalf("stored.Status = %s", stored.Status)
	}
	if stored.ChunkCount != 1 {
		t.Fatalf("stored.ChunkCount = %d", stored.ChunkCount)
	}
	job := jobRepo.jobs["job_1"]
	if job.Status != model.DocumentJobCompleted {
		t.Fatalf("job.Status = %s", job.Status)
	}
	if len(vectorStore.upserted) != 1 {
		t.Fatalf("len(vectorStore.upserted) = %d", len(vectorStore.upserted))
	}
}

func TestDocumentAppServiceProcessPendingJobsMarksFailedOnParserError(t *testing.T) {
	t.Parallel()

	repo := newStubDocumentRepo()
	jobRepo := newStubDocumentJobRepo()
	doc := model.Document{
		ID:        "doc_1",
		FileName:  "note.md",
		FileType:  ".md",
		FilePath:  "data/docs/note.md",
		Status:    model.DocumentPending,
		CreatedAt: mustTime("2026-03-30T10:00:00Z"),
		UpdatedAt: mustTime("2026-03-30T10:00:00Z"),
	}
	repo.docs[doc.ID] = doc
	jobRepo.jobs["job_1"] = model.DocumentJob{
		ID:         "job_1",
		DocumentID: doc.ID,
		Status:     model.DocumentJobQueued,
		CreatedAt:  mustTime("2026-03-30T10:00:01Z"),
		UpdatedAt:  mustTime("2026-03-30T10:00:01Z"),
	}

	vectorStore := &stubVectorStore{}
	svc := &DocumentAppService{
		Repo:     repo,
		JobRepo:  jobRepo,
		Parser:   &stubParser{parseErr: errors.New("empty document")},
		Chunker:  &stubChunker{},
		Embedder: &stubEmbedder{},
		VectorDB: vectorStore,
	}

	err := svc.ProcessPendingJobs(context.Background(), 10)
	if err == nil {
		t.Fatal("ProcessPendingJobs() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindBadRequest {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindBadRequest)
	}

	stored := repo.docs[doc.ID]
	if stored.Status != model.DocumentFailed {
		t.Fatalf("stored.Status = %s", stored.Status)
	}
	job := jobRepo.jobs["job_1"]
	if job.Status != model.DocumentJobFailed {
		t.Fatalf("job.Status = %s", job.Status)
	}
}

func TestDocumentAppServiceGetRespectsUserScope(t *testing.T) {
	t.Parallel()

	repo := newStubDocumentRepo()
	repo.docs["doc_1"] = model.Document{
		ID:        "doc_1",
		UserID:    "user_1",
		FileName:  "note.md",
		FileType:  ".md",
		Status:    model.DocumentReady,
		CreatedAt: mustTime("2026-03-30T10:00:00Z"),
		UpdatedAt: mustTime("2026-03-30T10:00:00Z"),
	}
	svc := &DocumentAppService{Repo: repo}

	ctx := authctx.WithPrincipal(context.Background(), authctx.Principal{UserID: "user_2"})
	_, err := svc.Get(ctx, "doc_1")
	if err == nil {
		t.Fatal("Get() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindNotFound {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindNotFound)
	}
}

func TestDocumentAppServiceGetJobReturnsLatestJob(t *testing.T) {
	t.Parallel()

	repo := newStubDocumentRepo()
	repo.docs["doc_1"] = model.Document{
		ID:        "doc_1",
		UserID:    "user_1",
		FileName:  "note.md",
		FileType:  ".md",
		Status:    model.DocumentPending,
		CreatedAt: mustTime("2026-03-30T10:00:00Z"),
		UpdatedAt: mustTime("2026-03-30T10:00:00Z"),
	}
	jobRepo := newStubDocumentJobRepo()
	jobRepo.jobs["job_1"] = model.DocumentJob{
		ID:         "job_1",
		DocumentID: "doc_1",
		Status:     model.DocumentJobProcessing,
		CreatedAt:  mustTime("2026-03-30T10:00:01Z"),
		UpdatedAt:  mustTime("2026-03-30T10:00:01Z"),
	}
	svc := &DocumentAppService{
		Repo:    repo,
		JobRepo: jobRepo,
	}

	ctx := authctx.WithPrincipal(context.Background(), authctx.Principal{UserID: "user_1"})
	job, err := svc.GetJob(ctx, "doc_1")
	if err != nil {
		t.Fatalf("GetJob() error = %v", err)
	}
	if job.ID != "job_1" {
		t.Fatalf("job.ID = %q", job.ID)
	}
	if job.Status != model.DocumentJobProcessing {
		t.Fatalf("job.Status = %s", job.Status)
	}
}

func mustTime(value string) time.Time {
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		panic(err)
	}
	return t
}
