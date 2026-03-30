package service

import (
	"context"
	"errors"
	"testing"

	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/model"
)

func TestAuthAppServiceRegisterCreatesUserAndReturnsToken(t *testing.T) {
	t.Parallel()

	users := newStubUserRepo()
	svc := &AuthAppService{
		Users:        users,
		PasswordHash: &stubPasswordHasher{hashValue: "hashed-pass"},
		Tokens:       &stubTokenManager{token: "jwt-token"},
	}

	resp, err := svc.Register(context.Background(), model.RegisterRequest{
		Username: "Alice_01",
		Email:    "Alice@example.com",
		Password: "secret123",
	})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	if resp.Token != "jwt-token" {
		t.Fatalf("resp.Token = %q", resp.Token)
	}
	if resp.User.PasswordHash != "" {
		t.Fatalf("resp.User.PasswordHash = %q, want empty", resp.User.PasswordHash)
	}
	if resp.User.Username != "alice_01" {
		t.Fatalf("resp.User.Username = %q", resp.User.Username)
	}
	if len(users.users) != 1 {
		t.Fatalf("len(users.users) = %d, want 1", len(users.users))
	}
}

func TestAuthAppServiceRegisterRejectsDuplicateEmail(t *testing.T) {
	t.Parallel()

	users := newStubUserRepo()
	users.users["user_1"] = model.User{ID: "user_1", Username: "alice", Email: "alice@example.com"}
	svc := &AuthAppService{
		Users:        users,
		PasswordHash: &stubPasswordHasher{},
		Tokens:       &stubTokenManager{},
	}

	_, err := svc.Register(context.Background(), model.RegisterRequest{
		Username: "alice2",
		Email:    "alice@example.com",
		Password: "secret123",
	})
	if err == nil {
		t.Fatal("Register() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindConflict {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindConflict)
	}
}

func TestAuthAppServiceLoginRejectsWrongPassword(t *testing.T) {
	t.Parallel()

	users := newStubUserRepo()
	users.users["user_1"] = model.User{
		ID:           "user_1",
		Username:     "alice",
		Email:        "alice@example.com",
		PasswordHash: "hashed:secret123",
	}
	svc := &AuthAppService{
		Users:        users,
		PasswordHash: &stubPasswordHasher{matchErr: errors.New("password mismatch")},
		Tokens:       &stubTokenManager{},
	}

	_, err := svc.Login(context.Background(), model.LoginRequest{
		Identifier: "alice@example.com",
		Password:   "wrong",
	})
	if err == nil {
		t.Fatal("Login() expected error, got nil")
	}
	if got := apperr.KindOf(err); got != apperr.KindUnauthorized {
		t.Fatalf("apperr.KindOf(err) = %s, want %s", got, apperr.KindUnauthorized)
	}
}

func TestAuthAppServiceMeReadsUserFromContext(t *testing.T) {
	t.Parallel()

	users := newStubUserRepo()
	users.users["user_1"] = model.User{
		ID:           "user_1",
		Username:     "alice",
		Email:        "alice@example.com",
		PasswordHash: "hashed",
	}
	svc := &AuthAppService{Users: users}

	ctx := authctx.WithPrincipal(context.Background(), authctx.Principal{UserID: "user_1"})
	user, err := svc.Me(ctx)
	if err != nil {
		t.Fatalf("Me() error = %v", err)
	}
	if user.ID != "user_1" {
		t.Fatalf("user.ID = %q", user.ID)
	}
	if user.PasswordHash != "" {
		t.Fatalf("user.PasswordHash = %q, want empty", user.PasswordHash)
	}
}
