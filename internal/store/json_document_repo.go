package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"missay_Go_rag/internal/model"
)

type JSONDocumentRepository struct {
	path string
	mu   sync.RWMutex
}

func NewJSONDocumentRepository(path string) *JSONDocumentRepository {
	return &JSONDocumentRepository{path: path}
}

func (r *JSONDocumentRepository) Create(ctx context.Context, doc model.Document) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	docs, err := r.load()
	if err != nil {
		return err
	}
	if _, ok := docs[doc.ID]; ok {
		return fmt.Errorf("document already exists: %s", doc.ID)
	}
	docs[doc.ID] = doc
	return r.save(ctx, docs)
}

func (r *JSONDocumentRepository) Update(ctx context.Context, doc model.Document) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	docs, err := r.load()
	if err != nil {
		return err
	}
	if _, ok := docs[doc.ID]; !ok {
		return fmt.Errorf("document not found: %s", doc.ID)
	}
	docs[doc.ID] = doc
	return r.save(ctx, docs)
}

func (r *JSONDocumentRepository) GetByID(ctx context.Context, id string) (model.Document, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	select {
	case <-ctx.Done():
		return model.Document{}, ctx.Err()
	default:
	}

	docs, err := r.load()
	if err != nil {
		return model.Document{}, err
	}
	doc, ok := docs[id]
	if !ok {
		return model.Document{}, fmt.Errorf("document not found: %s", id)
	}
	return doc, nil
}

func (r *JSONDocumentRepository) List(ctx context.Context) ([]model.Document, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	docs, err := r.load()
	if err != nil {
		return nil, err
	}

	out := make([]model.Document, 0, len(docs))
	for _, doc := range docs {
		out = append(out, doc)
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})

	return out, nil
}

func (r *JSONDocumentRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	docs, err := r.load()
	if err != nil {
		return err
	}
	if _, ok := docs[id]; !ok {
		return fmt.Errorf("document not found: %s", id)
	}
	delete(docs, id)
	return r.save(ctx, docs)
}

func (r *JSONDocumentRepository) load() (map[string]model.Document, error) {
	out := make(map[string]model.Document)

	raw, err := os.ReadFile(r.path)
	if err != nil {
		if os.IsNotExist(err) {
			return out, nil
		}
		return nil, err
	}
	if len(raw) == 0 {
		return out, nil
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})

	var records []model.Document
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, fmt.Errorf("metadata json is invalid: %w", err)
	}

	for _, item := range records {
		item.UserID = strings.TrimSpace(item.UserID)
		out[item.ID] = item
	}
	return out, nil
}

func (r *JSONDocumentRepository) save(ctx context.Context, docs map[string]model.Document) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	items := make([]model.Document, 0, len(docs))
	for _, doc := range docs {
		if doc.UpdatedAt.IsZero() {
			doc.UpdatedAt = time.Now().UTC()
		}
		items = append(items, doc)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.Before(items[j].CreatedAt)
	})

	buf, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}

	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, buf, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, r.path)
}
