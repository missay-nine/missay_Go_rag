package service

import (
	"context"
	"strings"

	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/model"
	"missay_Go_rag/internal/ports"
)

const defaultInsufficientAnswer = "\u5f53\u524d\u8d44\u6599\u4e0d\u8db3\u4ee5\u56de\u7b54\u8be5\u95ee\u9898"

type QAAppService struct {
	Embedder        ports.Embedder
	Repo            ports.DocumentRepository
	VectorDB        ports.VectorStore
	PromptBuilder   ports.PromptBuilder
	LLM             ports.LLMClient
	DefaultTopK     int
	DefaultMinScore float64
}

var _ ports.QAService = (*QAAppService)(nil)

func (s *QAAppService) Ask(ctx context.Context, req model.AskRequest) (model.AskResponse, error) {
	question := strings.TrimSpace(req.Question)
	if question == "" {
		return model.AskResponse{}, badRequest("question is required")
	}
	if s.Embedder == nil || s.VectorDB == nil || s.PromptBuilder == nil || s.LLM == nil {
		return model.AskResponse{}, internalError("qa dependencies are incomplete")
	}

	topK := req.TopK
	if topK <= 0 {
		if s.DefaultTopK > 0 {
			topK = s.DefaultTopK
		} else {
			topK = 5
		}
	}

	vectors, err := s.Embedder.EmbedTexts(ctx, []string{question})
	if err != nil {
		return model.AskResponse{}, dependencyError("failed to embed question", err)
	}
	if len(vectors) == 0 || len(vectors[0]) == 0 {
		return model.AskResponse{}, dependencyError("question embedding is empty", nil)
	}

	minScore := s.DefaultMinScore
	if minScore < 0 {
		minScore = 0
	}

	searchOpt := model.SearchOptions{
		TopK:     topK,
		MinScore: minScore,
	}
	if userID, ok := authctx.UserIDFromContext(ctx); ok {
		if s.Repo == nil {
			return model.AskResponse{}, internalError("document repository is required for authenticated search")
		}
		docs, err := s.Repo.List(ctx)
		if err != nil {
			return model.AskResponse{}, storageError("failed to load documents for authenticated search", err)
		}
		ownedDocs := filterDocumentsByUser(docs, userID)
		if len(ownedDocs) == 0 {
			return model.AskResponse{
				Answer:  defaultInsufficientAnswer,
				Sources: []model.SourceItem{},
			}, nil
		}

		searchOpt.DocumentIDs = make([]string, 0, len(ownedDocs))
		for _, doc := range ownedDocs {
			searchOpt.DocumentIDs = append(searchOpt.DocumentIDs, doc.ID)
		}
	}

	hits, err := s.VectorDB.Search(ctx, vectors[0], model.SearchOptions{
		TopK:        searchOpt.TopK,
		MinScore:    searchOpt.MinScore,
		DocumentIDs: searchOpt.DocumentIDs,
	})
	if err != nil {
		return model.AskResponse{}, storageError("failed to search related document chunks", err)
	}
	if len(hits) == 0 {
		return model.AskResponse{
			Answer:  defaultInsufficientAnswer,
			Sources: []model.SourceItem{},
		}, nil
	}

	prompt, err := s.PromptBuilder.BuildAnswerPrompt(question, hits)
	if err != nil {
		return model.AskResponse{}, classifyPromptError(err)
	}

	generated, err := s.LLM.Generate(ctx, prompt, model.GenerateOptions{})
	if err != nil {
		return model.AskResponse{}, dependencyError("failed to generate answer from model", err)
	}

	return model.AskResponse{
		Answer:  strings.TrimSpace(generated.Text),
		Sources: mapSources(hits),
	}, nil
}

func mapSources(chunks []model.ScoredChunk) []model.SourceItem {
	sources := make([]model.SourceItem, 0, len(chunks))
	for _, item := range chunks {
		sources = append(sources, model.SourceItem{
			DocumentID:   item.Chunk.DocumentID,
			DocumentName: item.Chunk.DocumentName,
			ChunkID:      item.Chunk.ID,
			ChunkIndex:   item.Chunk.Index,
			ChunkText:    item.Chunk.Content,
			Score:        item.Score,
		})
	}
	return sources
}
