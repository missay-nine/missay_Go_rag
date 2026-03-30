package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"missay_Go_rag/internal/model"
)

type JSONDocumentJobRepository struct {
	path string
	mu   sync.RWMutex
}

func NewJSONDocumentJobRepository(path string) *JSONDocumentJobRepository {
	return &JSONDocumentJobRepository{path: path}
}

func (r *JSONDocumentJobRepository) Create(ctx context.Context, job model.DocumentJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	jobs, err := r.load()
	if err != nil {
		return err
	}
	if _, ok := jobs[job.ID]; ok {
		return fmt.Errorf("document job already exists: %s", job.ID)
	}
	jobs[job.ID] = job
	return r.save(ctx, jobs)
}

func (r *JSONDocumentJobRepository) Update(ctx context.Context, job model.DocumentJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	jobs, err := r.load()
	if err != nil {
		return err
	}
	if _, ok := jobs[job.ID]; !ok {
		return fmt.Errorf("document job not found: %s", job.ID)
	}
	jobs[job.ID] = job
	return r.save(ctx, jobs)
}

func (r *JSONDocumentJobRepository) GetByID(ctx context.Context, id string) (model.DocumentJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	select {
	case <-ctx.Done():
		return model.DocumentJob{}, ctx.Err()
	default:
	}

	jobs, err := r.load()
	if err != nil {
		return model.DocumentJob{}, err
	}
	job, ok := jobs[id]
	if !ok {
		return model.DocumentJob{}, fmt.Errorf("document job not found: %s", id)
	}
	return job, nil
}

func (r *JSONDocumentJobRepository) GetByDocumentID(ctx context.Context, documentID string) (model.DocumentJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	select {
	case <-ctx.Done():
		return model.DocumentJob{}, ctx.Err()
	default:
	}

	jobs, err := r.load()
	if err != nil {
		return model.DocumentJob{}, err
	}

	var latest model.DocumentJob
	found := false
	for _, job := range jobs {
		if job.DocumentID != documentID {
			continue
		}
		if !found || job.CreatedAt.After(latest.CreatedAt) {
			latest = job
			found = true
		}
	}
	if !found {
		return model.DocumentJob{}, fmt.Errorf("document job not found for document: %s", documentID)
	}
	return latest, nil
}

func (r *JSONDocumentJobRepository) DeleteByDocumentID(ctx context.Context, documentID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	jobs, err := r.load()
	if err != nil {
		return err
	}

	for id, job := range jobs {
		if job.DocumentID == documentID {
			delete(jobs, id)
		}
	}
	return r.save(ctx, jobs)
}

func (r *JSONDocumentJobRepository) ListPending(ctx context.Context, limit int) ([]model.DocumentJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if limit <= 0 {
		limit = 10
	}

	jobs, err := r.load()
	if err != nil {
		return nil, err
	}

	pending := make([]model.DocumentJob, 0)
	for _, job := range jobs {
		if job.Status == model.DocumentJobQueued {
			pending = append(pending, job)
		}
	}
	sort.Slice(pending, func(i, j int) bool {
		return pending[i].CreatedAt.Before(pending[j].CreatedAt)
	})
	if len(pending) > limit {
		pending = pending[:limit]
	}
	return pending, nil
}

func (r *JSONDocumentJobRepository) load() (map[string]model.DocumentJob, error) {
	out := make(map[string]model.DocumentJob)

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

	var records []model.DocumentJob
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, fmt.Errorf("document job json is invalid: %w", err)
	}

	for _, item := range records {
		out[item.ID] = item
	}
	return out, nil
}

func (r *JSONDocumentJobRepository) save(ctx context.Context, jobs map[string]model.DocumentJob) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	dir := filepath.Dir(r.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	items := make([]model.DocumentJob, 0, len(jobs))
	for _, job := range jobs {
		if job.UpdatedAt.IsZero() {
			job.UpdatedAt = time.Now().UTC()
		}
		items = append(items, job)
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
