package service

import (
	"context"
	"errors"
	"testing"

	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/authctx"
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

func TestQAAppServiceAskFiltersSearchToAuthenticatedUsersDocuments(t *testing.T) {
	t.Parallel()

	repo := newStubDocumentRepo()
	repo.docs["doc_1"] = model.Document{ID: "doc_1", UserID: "user_1"}
	repo.docs["doc_2"] = model.Document{ID: "doc_2", UserID: "user_2"}
	vectorStore := &stubVectorStore{
		searchHits: []model.ScoredChunk{
			{
				Chunk: model.Chunk{DocumentID: "doc_1", DocumentName: "doc1", ID: "chunk_1", Content: "hello"},
				Score: 0.9,
			},
		},
	}
	svc := &QAAppService{
		Repo:            repo,
		Embedder:        &stubEmbedder{vectors: [][]float64{{0.1, 0.2}}},
		VectorDB:        vectorStore,
		PromptBuilder:   &stubPromptBuilder{prompt: "prompt"},
		LLM:             &stubLLM{response: model.LLMResponse{Text: "answer"}},
		DefaultMinScore: 0.2,
	}

	ctx := authctx.WithPrincipal(context.Background(), authctx.Principal{UserID: "user_1"})
	resp, err := svc.Ask(ctx, model.AskRequest{Question: "hello"})
	if err != nil {
		t.Fatalf("Ask() error = %v", err)
	}
	if len(resp.Sources) != 1 {
		t.Fatalf("len(resp.Sources) = %d, want 1", len(resp.Sources))
	}
	if len(vectorStore.lastSearch.DocumentIDs) != 1 || vectorStore.lastSearch.DocumentIDs[0] != "doc_1" {
		t.Fatalf("vectorStore.lastSearch.DocumentIDs = %#v", vectorStore.lastSearch.DocumentIDs)
	}
}
