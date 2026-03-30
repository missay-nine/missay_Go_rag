package service

import (
	"context"
	"errors"
	"testing"

	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/model"
)

func TestQAAppServiceAskReturnsInsufficientWhenNoHits(t *testing.T) {
	t.Parallel()

	svc := &QAAppService{
		Embedder: &stubEmbedder{vectors: [][]float64{{0.1, 0.2}}},
		VectorDB: &stubVectorStore{},
		PromptBuilder: &stubPromptBuilder{
			prompt: "ignored",
		},
		LLM:         &stubLLM{response: model.LLMResponse{Text: "ignored"}},
		DefaultTopK: 5,
	}

	resp, err := svc.Ask(context.Background(), model.AskRequest{Question: "What is Go?"})
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}
	if resp.Answer != defaultInsufficientAnswer {
		t.Fatalf("resp.Answer = %q, want %q", resp.Answer, defaultInsufficientAnswer)
	}
	if len(resp.Sources) != 0 {
		t.Fatalf("len(resp.Sources) = %d, want 0", len(resp.Sources))
	}
}

func TestQAAppServiceAskMapsEmbedderError(t *testing.T) {
	t.Parallel()

	svc := &QAAppService{
		Embedder:      &stubEmbedder{err: errors.New("embedder unavailable")},
		VectorDB:      &stubVectorStore{},
		PromptBuilder: &stubPromptBuilder{},
		LLM:           &stubLLM{},
	}

	_, err := svc.Ask(context.Background(), model.AskRequest{Question: "hello"})
	if err == nil {
		t.Fatal("Ask() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindDependency {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindDependency)
	}
}

func TestQAAppServiceAskMapsSearchError(t *testing.T) {
	t.Parallel()

	svc := &QAAppService{
		Embedder:      &stubEmbedder{vectors: [][]float64{{0.1, 0.2}}},
		VectorDB:      &stubVectorStore{searchErr: errors.New("vector file broken")},
		PromptBuilder: &stubPromptBuilder{},
		LLM:           &stubLLM{},
	}

	_, err := svc.Ask(context.Background(), model.AskRequest{Question: "hello"})
	if err == nil {
		t.Fatal("Ask() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindStorage {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindStorage)
	}
}

func TestQAAppServiceAskUsesConfiguredMinScore(t *testing.T) {
	t.Parallel()

	vectorStore := &stubVectorStore{}
	svc := &QAAppService{
		Embedder:        &stubEmbedder{vectors: [][]float64{{0.1, 0.2}}},
		VectorDB:        vectorStore,
		PromptBuilder:   &stubPromptBuilder{},
		LLM:             &stubLLM{},
		DefaultMinScore: 0.42,
	}

	_, err := svc.Ask(context.Background(), model.AskRequest{Question: "hello"})
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}
	if vectorStore.lastSearch.MinScore != 0.42 {
		t.Fatalf("vectorStore.lastSearch.MinScore = %v, want %v", vectorStore.lastSearch.MinScore, 0.42)
	}
}
