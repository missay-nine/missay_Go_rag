package rag

import (
	"strings"
	"testing"

	"missay_Go_rag/internal/model"
)

func TestPromptBuilderBuildAnswerPromptIncludesQuestionAndRefs(t *testing.T) {
	t.Parallel()

	builder := NewPromptBuilder()
	prompt, err := builder.BuildAnswerPrompt("什么是 GMP？", []model.ScoredChunk{
		{
			Chunk: model.Chunk{
				DocumentName: "go.md",
				Index:        2,
				Content:      "GMP 是 Go 的调度模型。",
			},
			Score: 0.88,
		},
	})
	if err != nil {
		t.Fatalf("BuildAnswerPrompt() error = %v", err)
	}
	if !strings.Contains(prompt, "什么是 GMP？") {
		t.Fatalf("prompt = %q", prompt)
	}
	if !strings.Contains(prompt, "go.md") {
		t.Fatalf("prompt = %q", prompt)
	}
	if !strings.Contains(prompt, "GMP 是 Go 的调度模型。") {
		t.Fatalf("prompt = %q", prompt)
	}
}
