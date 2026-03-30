package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestJSONDocumentJobRepositoryListPendingSupportsUTF8BOM(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "document_jobs.json")
	payload := append(
		[]byte{0xEF, 0xBB, 0xBF},
		[]byte(`[
  {
    "id": "job_001",
    "documentId": "doc_001",
    "status": "queued",
    "retryCount": 0,
    "createdAt": "2026-03-30T10:00:00Z",
    "updatedAt": "2026-03-30T10:00:00Z"
  },
  {
    "id": "job_002",
    "documentId": "doc_002",
    "status": "completed",
    "retryCount": 0,
    "createdAt": "2026-03-30T10:01:00Z",
    "updatedAt": "2026-03-30T10:02:00Z"
  }
]`)...,
	)

	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	repo := NewJSONDocumentJobRepository(path)
	jobs, err := repo.ListPending(context.Background(), 10)
	if err != nil {
		t.Fatalf("ListPending() error = %v", err)
	}

	if len(jobs) != 1 {
		t.Fatalf("len(jobs) = %d, want 1", len(jobs))
	}
	if jobs[0].ID != "job_001" {
		t.Fatalf("jobs[0].ID = %q", jobs[0].ID)
	}
}
