package service

import (
	"context"
	"errors"
	"mime/multipart"
	"strings"
	"testing"

	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/model"
)

func TestDocumentAppServiceIngestMarksFailedAndCleansFileOnParserError(t *testing.T) {
	t.Parallel()

	fileStore := &stubFileStore{savePath: "data/docs/note.md"}
	repo := newStubDocumentRepo()
	vectorStore := &stubVectorStore{}
	svc := &DocumentAppService{
		FileStore: fileStore,
		Repo:      repo,
		Parser: &stubParser{
			parseErr:  errors.New("empty document"),
			supported: map[string]bool{".md": true},
		},
		Chunker:  &stubChunker{},
		Embedder: &stubEmbedder{},
		VectorDB: vectorStore,
	}

	_, err := svc.Ingest(context.Background(), &multipart.FileHeader{Filename: "note.md"})
	if err == nil {
		t.Fatal("Ingest() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindBadRequest {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindBadRequest)
	}
	if len(fileStore.deleted) != 1 || fileStore.deleted[0] != "data/docs/note.md" {
		t.Fatalf("fileStore.deleted = %#v", fileStore.deleted)
	}
	if len(vectorStore.deletedDocs) != 0 {
		t.Fatalf("vectorStore.deletedDocs = %#v, want empty", vectorStore.deletedDocs)
	}

	doc := repo.onlyDocument()
	if doc.Status != model.DocumentFailed {
		t.Fatalf("doc.Status = %s, want %s", doc.Status, model.DocumentFailed)
	}
	if doc.FilePath != "" {
		t.Fatalf("doc.FilePath = %q, want empty", doc.FilePath)
	}
	if !strings.Contains(doc.ErrorMsg, "failed to parse document") {
		t.Fatalf("doc.ErrorMsg = %q", doc.ErrorMsg)
	}
}

func TestDocumentAppServiceIngestRollsBackVectorsAndFileOnFinalizeError(t *testing.T) {
	t.Parallel()

	fileStore := &stubFileStore{savePath: "data/docs/note.md"}
	repo := newStubDocumentRepo()
	repo.updateErrByCall[2] = errors.New("metadata disk full")
	vectorStore := &stubVectorStore{}
	svc := &DocumentAppService{
		FileStore: fileStore,
		Repo:      repo,
		Parser: &stubParser{
			parseResult: model.ParseResult{
				Title:     "Note",
				PlainText: "hello",
				Sections: []model.Section{
					{Title: "Intro", Content: "hello"},
				},
			},
			supported: map[string]bool{".md": true},
		},
		Chunker: &stubChunker{
			chunks: []model.Chunk{
				{ID: "chunk-1", Content: "hello", Index: 0},
			},
		},
		Embedder: &stubEmbedder{
			vectors: [][]float64{{0.1, 0.2}},
		},
		VectorDB: vectorStore,
	}

	_, err := svc.Ingest(context.Background(), &multipart.FileHeader{Filename: "note.md"})
	if err == nil {
		t.Fatal("Ingest() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindStorage {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindStorage)
	}
	if len(fileStore.deleted) != 1 || fileStore.deleted[0] != "data/docs/note.md" {
		t.Fatalf("fileStore.deleted = %#v", fileStore.deleted)
	}
	if len(vectorStore.deletedDocs) != 1 {
		t.Fatalf("vectorStore.deletedDocs = %#v", vectorStore.deletedDocs)
	}

	doc := repo.onlyDocument()
	if doc.ID == "" {
		t.Fatal("expected stored document id, got empty")
	}
	if vectorStore.deletedDocs[0] != doc.ID {
		t.Fatalf("vectorStore.deletedDocs[0] = %q, want %q", vectorStore.deletedDocs[0], doc.ID)
	}
	if doc.Status != model.DocumentFailed {
		t.Fatalf("doc.Status = %s, want %s", doc.Status, model.DocumentFailed)
	}
	if doc.FilePath != "" {
		t.Fatalf("doc.FilePath = %q, want empty", doc.FilePath)
	}
	if !strings.Contains(doc.ErrorMsg, "failed to finalize document metadata") {
		t.Fatalf("doc.ErrorMsg = %q", doc.ErrorMsg)
	}
}

func TestDocumentAppServiceDeleteNotFound(t *testing.T) {
	t.Parallel()

	svc := &DocumentAppService{
		Repo:     &stubDocumentRepo{getErr: errors.New("document not found")},
		VectorDB: &stubVectorStore{},
	}

	err := svc.Delete(context.Background(), "missing")
	if err == nil {
		t.Fatal("Delete() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindNotFound {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindNotFound)
	}
}
