package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDocumentJSONTags(t *testing.T) {
	doc := Document{
		ID:         "doc_001",
		FileName:   "sample.md",
		FileType:   ".md",
		FilePath:   "data/docs/sample.md",
		Title:      "Sample",
		Status:     DocumentReady,
		ChunkCount: 3,
		CreatedAt:  time.Date(2026, 3, 30, 10, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2026, 3, 30, 10, 5, 0, 0, time.UTC),
	}

	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	payload := string(raw)
	expectedFragments := []string{
		`"id":"doc_001"`,
		`"fileName":"sample.md"`,
		`"fileType":".md"`,
		`"filePath":"data/docs/sample.md"`,
		`"chunkCount":3`,
	}

	for _, fragment := range expectedFragments {
		if !strings.Contains(payload, fragment) {
			t.Fatalf("payload = %s, missing fragment %s", payload, fragment)
		}
	}

	unexpectedFragments := []string{
		`"ID"`,
		`"FileName"`,
		`"ChunkCount"`,
	}

	for _, fragment := range unexpectedFragments {
		if strings.Contains(payload, fragment) {
			t.Fatalf("payload = %s, unexpected fragment %s", payload, fragment)
		}
	}
}
