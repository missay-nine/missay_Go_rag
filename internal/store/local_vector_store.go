package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"missay_Go_rag/internal/model"
)

type LocalVectorStore struct {
	path string
	mu   sync.RWMutex
	data map[string]model.EmbeddedChunk
}

func NewLocalVectorStore(path string) (*LocalVectorStore, error) {
	vs := &LocalVectorStore{
		path: path,
		data: make(map[string]model.EmbeddedChunk),
	}
	if err := vs.load(); err != nil {
		return nil, err
	}
	return vs, nil
}

func (s *LocalVectorStore) Upsert(ctx context.Context, chunks []model.EmbeddedChunk) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	next := cloneEmbeddedChunkMap(s.data)
	for _, item := range chunks {
		if item.Chunk.ID == "" {
			return fmt.Errorf("chunk id is required")
		}
		next[item.Chunk.ID] = item
	}
	if err := s.persist(ctx, next); err != nil {
		return err
	}
	s.data = next
	return nil
}

func (s *LocalVectorStore) Search(ctx context.Context, query []float64, opt model.SearchOptions) ([]model.ScoredChunk, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	filter := make(map[string]struct{})
	for _, id := range opt.DocumentIDs {
		filter[id] = struct{}{}
	}

	hits := make([]model.ScoredChunk, 0, len(s.data))
	for _, item := range s.data {
		if len(filter) > 0 {
			if _, ok := filter[item.Chunk.DocumentID]; !ok {
				continue
			}
		}

		score, err := cosineSimilarity(query, item.Vector)
		if err != nil {
			continue
		}
		if opt.MinScore > 0 && score < opt.MinScore {
			continue
		}

		hits = append(hits, model.ScoredChunk{
			Chunk:  item.Chunk,
			Score:  score,
			Vector: item.Vector,
		})
	}

	sort.Slice(hits, func(i, j int) bool {
		return hits[i].Score > hits[j].Score
	})

	if opt.TopK > 0 && len(hits) > opt.TopK {
		hits = hits[:opt.TopK]
	}
	return hits, nil
}

func (s *LocalVectorStore) DeleteByDocumentID(ctx context.Context, documentID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	next := cloneEmbeddedChunkMap(s.data)
	for chunkID, item := range s.data {
		if item.Chunk.DocumentID == documentID {
			delete(next, chunkID)
		}
	}
	if err := s.persist(ctx, next); err != nil {
		return err
	}
	s.data = next
	return nil
}

func (s *LocalVectorStore) load() error {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(raw) == 0 {
		return nil
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	var items []model.EmbeddedChunk
	if err := json.Unmarshal(raw, &items); err != nil {
		return fmt.Errorf("vector json is invalid: %w", err)
	}
	for _, item := range items {
		s.data[item.Chunk.ID] = item
	}
	return nil
}

func (s *LocalVectorStore) persist(ctx context.Context, data map[string]model.EmbeddedChunk) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	items := make([]model.EmbeddedChunk, 0, len(data))
	for _, item := range data {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Chunk.DocumentID == items[j].Chunk.DocumentID {
			return items[i].Chunk.Index < items[j].Chunk.Index
		}
		return items[i].Chunk.DocumentID < items[j].Chunk.DocumentID
	})

	buf, err := json.Marshal(items)
	if err != nil {
		return err
	}

	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, buf, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func cloneEmbeddedChunkMap(src map[string]model.EmbeddedChunk) map[string]model.EmbeddedChunk {
	dst := make(map[string]model.EmbeddedChunk, len(src))
	for key, value := range src {
		dst[key] = value
	}
	return dst
}

func cosineSimilarity(a, b []float64) (float64, error) {
	if len(a) == 0 || len(b) == 0 {
		return 0, fmt.Errorf("vectors must not be empty")
	}
	if len(a) != len(b) {
		return 0, fmt.Errorf("vector length mismatch")
	}

	var dot float64
	var normA float64
	var normB float64
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0, fmt.Errorf("zero vector")
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}
