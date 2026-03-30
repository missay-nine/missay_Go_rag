package rag

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"missay_Go_rag/internal/model"
)

type Chunker struct {
	ChunkSize int
	Overlap   int
}

type textWindow struct {
	Start int
	End   int
}

func NewChunker(chunkSize int, overlap int) *Chunker {
	return &Chunker{
		ChunkSize: chunkSize,
		Overlap:   overlap,
	}
}

func (c *Chunker) Split(ctx context.Context, doc model.Document, parsed model.ParseResult) ([]model.Chunk, error) {
	if c.ChunkSize <= 0 {
		return nil, fmt.Errorf("chunk size must be > 0")
	}
	if c.Overlap < 0 || c.Overlap >= c.ChunkSize {
		return nil, fmt.Errorf("invalid chunk overlap")
	}

	sections := parsed.Sections
	if len(sections) == 0 && strings.TrimSpace(parsed.PlainText) != "" {
		sections = []model.Section{
			{
				Title:   parsed.Title,
				Level:   1,
				Order:   0,
				Content: parsed.PlainText,
			},
		}
	}
	if len(sections) == 0 {
		return nil, nil
	}

	chunks := make([]model.Chunk, 0)
	chunkIdx := 0
	sectionOffset := 0
	now := time.Now().UTC()

	for _, section := range sections {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		sectionText := strings.TrimSpace(section.Content)
		if sectionText == "" {
			continue
		}

		runes := []rune(sectionText)
		windows := splitRuneWindows(sectionText, c.ChunkSize, c.Overlap)
		for _, window := range windows {
			start, end := trimWindowBounds(runes, window.Start, window.End)
			if start >= end {
				continue
			}

			part := string(runes[start:end])
			chunks = append(chunks, model.Chunk{
				ID:           fmt.Sprintf("%s_%03d", doc.ID, chunkIdx),
				DocumentID:   doc.ID,
				DocumentName: doc.FileName,
				Index:        chunkIdx,
				Title:        section.Title,
				Content:      part,
				TokenCount:   EstimateTokens(part),
				StartOffset:  sectionOffset + start,
				EndOffset:    sectionOffset + end,
				CreatedAt:    now,
			})

			chunkIdx++
		}

		sectionOffset += utf8.RuneCountInString(sectionText) + 1
	}

	return chunks, nil
}

func EstimateTokens(text string) int {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0
	}
	runes := utf8.RuneCountInString(text)
	words := len(strings.Fields(text))
	tokens := words + runes/4
	if tokens <= 0 {
		return 1
	}
	return tokens
}

func splitRuneWindows(text string, windowSize int, overlap int) []textWindow {
	r := []rune(text)
	if len(r) == 0 {
		return nil
	}

	if len(r) <= windowSize {
		return []textWindow{{Start: 0, End: len(r)}}
	}

	step := windowSize - overlap
	if step <= 0 {
		step = windowSize
	}

	out := make([]textWindow, 0, (len(r)/step)+1)
	for start := 0; start < len(r); start += step {
		end := start + windowSize
		if end > len(r) {
			end = len(r)
		}
		out = append(out, textWindow{Start: start, End: end})
		if end == len(r) {
			break
		}
	}
	return out
}

func trimWindowBounds(runes []rune, start int, end int) (int, int) {
	for start < end && isWhitespaceRune(runes[start]) {
		start++
	}
	for end > start && isWhitespaceRune(runes[end-1]) {
		end--
	}
	return start, end
}

func isWhitespaceRune(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r':
		return true
	default:
		return false
	}
}
