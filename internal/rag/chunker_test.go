package rag

import (
	"context"
	"testing"

	"missay_Go_rag/internal/model"
)

func TestChunkerSplitUsesConfiguredWindowAndOverlap(t *testing.T) {
	t.Parallel()

	chunker := NewChunker(4, 1)
	doc := model.Document{ID: "doc1", FileName: "sample.md"}
	parsed := model.ParseResult{
		Title: "Sample",
		Sections: []model.Section{
			{Title: "Intro", Content: "abcdefghij"},
		},
	}

	chunks, err := chunker.Split(context.Background(), doc, parsed)
	if err != nil {
		t.Fatalf("Split() error = %v", err)
	}
	if len(chunks) != 3 {
		t.Fatalf("len(chunks) = %d, want 3", len(chunks))
	}

	wantContents := []string{"abcd", "defg", "ghij"}
	wantStarts := []int{0, 3, 6}
	wantEnds := []int{4, 7, 10}
	for i := range wantContents {
		if chunks[i].Content != wantContents[i] {
			t.Fatalf("chunks[%d].Content = %q, want %q", i, chunks[i].Content, wantContents[i])
		}
		if chunks[i].StartOffset != wantStarts[i] || chunks[i].EndOffset != wantEnds[i] {
			t.Fatalf("chunks[%d] offsets = (%d,%d), want (%d,%d)", i, chunks[i].StartOffset, chunks[i].EndOffset, wantStarts[i], wantEnds[i])
		}
	}
}

func TestChunkerSplitKeepsSectionOffsetProgression(t *testing.T) {
	t.Parallel()

	chunker := NewChunker(10, 0)
	doc := model.Document{ID: "doc1", FileName: "sample.md"}
	parsed := model.ParseResult{
		Title: "Sample",
		Sections: []model.Section{
			{Title: "A", Content: "abc"},
			{Title: "B", Content: "de"},
		},
	}

	chunks, err := chunker.Split(context.Background(), doc, parsed)
	if err != nil {
		t.Fatalf("Split() error = %v", err)
	}
	if len(chunks) != 2 {
		t.Fatalf("len(chunks) = %d, want 2", len(chunks))
	}
	if chunks[0].StartOffset != 0 || chunks[0].EndOffset != 3 {
		t.Fatalf("chunks[0] offsets = (%d,%d)", chunks[0].StartOffset, chunks[0].EndOffset)
	}
	if chunks[1].StartOffset != 4 || chunks[1].EndOffset != 6 {
		t.Fatalf("chunks[1] offsets = (%d,%d), want (4,6)", chunks[1].StartOffset, chunks[1].EndOffset)
	}
}
