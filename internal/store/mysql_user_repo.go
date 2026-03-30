package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"missay_Go_rag/internal/model"
)

type MySQLUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

func (r *MySQLUserRepository) Create(ctx context.Context, user model.User) error {
	if r.db == nil {
		return fmt.Errorf("db is required")
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (id, username, email, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`,
		user.ID,
		strings.TrimSpace(user.Username),
		strings.TrimSpace(user.Email),
		user.PasswordHash,
		user.CreatedAt.UTC(),
		user.UpdatedAt.UTC(),
	)
	return err
}

func (r *MySQLUserRepository) GetByID(ctx context.Context, id string) (model.User, error) {
	return r.getOne(ctx, `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE id = ?`, id)
}

func (r *MySQLUserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	return r.getOne(ctx, `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)))
}

func (r *MySQLUserRepository) GetByUsername(ctx context.Context, username string) (model.User, error) {
	return r.getOne(ctx, `SELECT id, username, email, password_hash, created_at, updated_at FROM users WHERE username = ?`, strings.ToLower(strings.TrimSpace(username)))
}

func (r *MySQLUserRepository) getOne(ctx context.Context, query string, args ...any) (model.User, error) {
	if r.db == nil {
		return model.User{}, fmt.Errorf("db is required")
	}

	var user model.User
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.User{}, fmt.Errorf("user not found")
		}
		return model.User{}, err
	}
	return user, nil
}
