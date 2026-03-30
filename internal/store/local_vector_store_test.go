package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"missay_Go_rag/internal/model"
)

func TestLocalVectorStoreLoadSupportsUTF8BOM(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "vectors.json")
	payload := append(
		[]byte{0xEF, 0xBB, 0xBF},
		[]byte(`[
  {
    "Chunk": {
      "ID": "chunk_001",
      "DocumentID": "doc_001",
      "DocumentName": "sample.md",
      "Index": 0,
      "Title": "Sample",
      "Content": "hello world",
      "TokenCount": 2,
      "StartOffset": 0,
      "EndOffset": 11,
      "CreatedAt": "2026-03-30T10:00:00Z"
    },
    "Vector": [0.1, 0.2]
  }
]`)...,
	)

	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	store, err := NewLocalVectorStore(path)
	if err != nil {
		t.Fatalf("NewLocalVectorStore() error = %v", err)
	}

	hits, err := store.Search(context.Background(), []float64{0.1, 0.2}, model.SearchOptions{TopK: 1})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if len(hits) != 1 {
		t.Fatalf("len(hits) = %d, want 1", len(hits))
	}
	if hits[0].Chunk.ID != "chunk_001" {
		t.Fatalf("hits[0].Chunk.ID = %q", hits[0].Chunk.ID)
	}
}
