package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"missay_Go_rag/internal/model"
)

type MySQLDocumentRepository struct {
	db *sql.DB
}

func NewMySQLDocumentRepository(db *sql.DB) *MySQLDocumentRepository {
	return &MySQLDocumentRepository{db: db}
}

func (r *MySQLDocumentRepository) Create(ctx context.Context, doc model.Document) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO documents (
			id, user_id, file_name, file_type, file_path, title, status, chunk_count, error_msg, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		doc.ID,
		nullIfEmpty(doc.UserID),
		doc.FileName,
		doc.FileType,
		nullIfEmpty(doc.FilePath),
		doc.Title,
		string(doc.Status),
		doc.ChunkCount,
		nullIfEmpty(doc.ErrorMsg),
		doc.CreatedAt.UTC(),
		doc.UpdatedAt.UTC(),
	)
	return err
}

func (r *MySQLDocumentRepository) Update(ctx context.Context, doc model.Document) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE documents
		SET user_id = ?, file_name = ?, file_type = ?, file_path = ?, title = ?, status = ?, chunk_count = ?, error_msg = ?, updated_at = ?
		WHERE id = ?
	`,
		nullIfEmpty(doc.UserID),
		doc.FileName,
		doc.FileType,
		nullIfEmpty(doc.FilePath),
		doc.Title,
		string(doc.Status),
		doc.ChunkCount,
		nullIfEmpty(doc.ErrorMsg),
		doc.UpdatedAt.UTC(),
		doc.ID,
	)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("document not found: %s", doc.ID)
	}
	return nil
}

func (r *MySQLDocumentRepository) GetByID(ctx context.Context, id string) (model.Document, error) {
	if r.db == nil {
		return model.Document{}, fmt.Errorf("db is required")
	}

	row := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, file_name, file_type, file_path, title, status, chunk_count, error_msg, created_at, updated_at
		FROM documents
		WHERE id = ?
	`, id)

	doc, err := scanDocument(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Document{}, fmt.Errorf("document not found: %s", id)
		}
		return model.Document{}, err
	}
	return doc, nil
}

func (r *MySQLDocumentRepository) List(ctx context.Context) ([]model.Document, error) {
	if r.db == nil {
		return nil, fmt.Errorf("db is required")
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, file_name, file_type, file_path, title, status, chunk_count, error_msg, created_at, updated_at
		FROM documents
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	docs := make([]model.Document, 0)
	for rows.Next() {
		doc, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return docs, nil
}

func (r *MySQLDocumentRepository) Delete(ctx context.Context, id string) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	result, err := r.db.ExecContext(ctx, `DELETE FROM documents WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("document not found: %s", id)
	}
	return nil
}

type documentScanner interface {
	Scan(dest ...any) error
}

func scanDocument(scanner documentScanner) (model.Document, error) {
	var doc model.Document
	var userID sql.NullString
	var filePath sql.NullString
	var errorMsg sql.NullString
	var title sql.NullString
	var status string

	err := scanner.Scan(
		&doc.ID,
		&userID,
		&doc.FileName,
		&doc.FileType,
		&filePath,
		&title,
		&status,
		&doc.ChunkCount,
		&errorMsg,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)
	if err != nil {
		return model.Document{}, err
	}

	doc.UserID = strings.TrimSpace(userID.String)
	doc.FilePath = strings.TrimSpace(filePath.String)
	doc.Title = strings.TrimSpace(title.String)
	doc.Status = model.DocumentStatus(status)
	doc.ErrorMsg = strings.TrimSpace(errorMsg.String)
	return doc, nil
}

func nullIfEmpty(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}
