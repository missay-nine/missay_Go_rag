package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestJSONDocumentRepositoryListSupportsUTF8BOM(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "documents.json")
	payload := append(
		[]byte{0xEF, 0xBB, 0xBF},
		[]byte(`[
  {
    "id": "doc_001",
    "fileName": "sample.md",
    "fileType": ".md",
    "filePath": "data/docs/sample.md",
    "title": "Sample",
    "status": "ready",
    "chunkCount": 2,
    "createdAt": "2026-03-30T10:00:00Z",
    "updatedAt": "2026-03-30T10:05:00Z"
  }
]`)...,
	)

	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	repo := NewJSONDocumentRepository(path)
	docs, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(docs) != 1 {
		t.Fatalf("len(docs) = %d, want 1", len(docs))
	}
	if docs[0].ID != "doc_001" {
		t.Fatalf("docs[0].ID = %q", docs[0].ID)
	}
	if docs[0].FileName != "sample.md" {
		t.Fatalf("docs[0].FileName = %q", docs[0].FileName)
	}
}
