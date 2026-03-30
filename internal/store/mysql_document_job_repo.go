package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"missay_Go_rag/internal/model"
)

type MySQLDocumentJobRepository struct {
	db *sql.DB
}

func NewMySQLDocumentJobRepository(db *sql.DB) *MySQLDocumentJobRepository {
	return &MySQLDocumentJobRepository{db: db}
}

func (r *MySQLDocumentJobRepository) Create(ctx context.Context, job model.DocumentJob) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO document_jobs (
			id, document_id, status, retry_count, error_msg, started_at, finished_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		job.ID,
		job.DocumentID,
		string(job.Status),
		job.RetryCount,
		nullIfEmpty(job.ErrorMsg),
		nullTime(job.StartedAt),
		nullTime(job.FinishedAt),
		job.CreatedAt.UTC(),
		job.UpdatedAt.UTC(),
	)
	return err
}

func (r *MySQLDocumentJobRepository) Update(ctx context.Context, job model.DocumentJob) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE document_jobs
		SET status = ?, retry_count = ?, error_msg = ?, started_at = ?, finished_at = ?, updated_at = ?
		WHERE id = ?
	`,
		string(job.Status),
		job.RetryCount,
		nullIfEmpty(job.ErrorMsg),
		nullTime(job.StartedAt),
		nullTime(job.FinishedAt),
		job.UpdatedAt.UTC(),
		job.ID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("document job not found: %s", job.ID)
	}
	return nil
}

func (r *MySQLDocumentJobRepository) GetByID(ctx context.Context, id string) (model.DocumentJob, error) {
	if r.db == nil {
		return model.DocumentJob{}, fmt.Errorf("db is required")
	}

	row := r.db.QueryRowContext(ctx, `
		SELECT id, document_id, status, retry_count, error_msg, started_at, finished_at, created_at, updated_at
		FROM document_jobs
		WHERE id = ?
	`, id)

	job, err := scanDocumentJob(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.DocumentJob{}, fmt.Errorf("document job not found: %s", id)
		}
		return model.DocumentJob{}, err
	}
	return job, nil
}

func (r *MySQLDocumentJobRepository) GetByDocumentID(ctx context.Context, documentID string) (model.DocumentJob, error) {
	if r.db == nil {
		return model.DocumentJob{}, fmt.Errorf("db is required")
	}

	row := r.db.QueryRowContext(ctx, `
		SELECT id, document_id, status, retry_count, error_msg, started_at, finished_at, created_at, updated_at
		FROM document_jobs
		WHERE document_id = ?
		ORDER BY created_at DESC
		LIMIT 1
	`, documentID)

	job, err := scanDocumentJob(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.DocumentJob{}, fmt.Errorf("document job not found for document: %s", documentID)
		}
		return model.DocumentJob{}, err
	}
	return job, nil
}

func (r *MySQLDocumentJobRepository) DeleteByDocumentID(ctx context.Context, documentID string) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	_, err := r.db.ExecContext(ctx, `DELETE FROM document_jobs WHERE document_id = ?`, documentID)
	return err
}

func (r *MySQLDocumentJobRepository) ListPending(ctx context.Context, limit int) ([]model.DocumentJob, error) {
	if r.db == nil {
		return nil, fmt.Errorf("db is required")
	}
	if limit <= 0 {
		limit = 10
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, document_id, status, retry_count, error_msg, started_at, finished_at, created_at, updated_at
		FROM document_jobs
		WHERE status = ?
		ORDER BY created_at ASC
		LIMIT ?
	`, string(model.DocumentJobQueued), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jobs := make([]model.DocumentJob, 0)
	for rows.Next() {
		job, err := scanDocumentJob(rows)
		if err != nil {
			return nil, err
		}
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return jobs, nil
}

func scanDocumentJob(scanner documentScanner) (model.DocumentJob, error) {
	var job model.DocumentJob
	var status string
	var errorMsg sql.NullString
	var startedAt sql.NullTime
	var finishedAt sql.NullTime

	err := scanner.Scan(
		&job.ID,
		&job.DocumentID,
		&status,
		&job.RetryCount,
		&errorMsg,
		&startedAt,
		&finishedAt,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		return model.DocumentJob{}, err
	}

	job.Status = model.DocumentJobStatus(status)
	job.ErrorMsg = errorMsg.String
	if startedAt.Valid {
		job.StartedAt = &startedAt.Time
	}
	if finishedAt.Valid {
		job.FinishedAt = &finishedAt.Time
	}
	return job, nil
}

func nullTime(value *time.Time) any {
	if value == nil {
		return nil
	}
	return value.UTC()
}
