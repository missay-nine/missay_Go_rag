package service

import (
	"context"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/model"
	"missay_Go_rag/internal/ports"
)

type AuthAppService struct {
	Users        ports.UserRepository
	PasswordHash ports.PasswordHasher
	Tokens       ports.TokenManager
}

var _ ports.AuthService = (*AuthAppService)(nil)

var userSeq atomic.Uint64

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,32}$`)

func (s *AuthAppService) Register(ctx context.Context, req model.RegisterRequest) (model.AuthResponse, error) {
	if s.Users == nil || s.PasswordHash == nil || s.Tokens == nil {
		return model.AuthResponse{}, internalError("auth dependencies are incomplete")
	}

	username, email, password, err := normalizeRegisterInput(req)
	if err != nil {
		return model.AuthResponse{}, err
	}

	if _, err := s.Users.GetByUsername(ctx, username); err == nil {
		return model.AuthResponse{}, conflictError("username already exists")
	} else if !isNotFoundError(err) {
		return model.AuthResponse{}, storageError("failed to validate username uniqueness", err)
	}

	if _, err := s.Users.GetByEmail(ctx, email); err == nil {
		return model.AuthResponse{}, conflictError("email already exists")
	} else if !isNotFoundError(err) {
		return model.AuthResponse{}, storageError("failed to validate email uniqueness", err)
	}

	passwordHash, err := s.PasswordHash.Hash(password)
	if err != nil {
		return model.AuthResponse{}, internalError("failed to hash password")
	}

	now := time.Now().UTC()
	user := model.User{
		ID:           fmt.Sprintf("user_%d_%d", now.UnixMilli(), userSeq.Add(1)),
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.Users.Create(ctx, user); err != nil {
		if isDuplicateError(err) {
			return model.AuthResponse{}, conflictError("username or email already exists")
		}
		return model.AuthResponse{}, storageError("failed to create user", err)
	}

	token, err := s.Tokens.IssueToken(user)
	if err != nil {
		return model.AuthResponse{}, internalError("failed to issue auth token")
	}

	return model.AuthResponse{
		Token: token,
		User:  sanitizeUser(user),
	}, nil
}

func (s *AuthAppService) Login(ctx context.Context, req model.LoginRequest) (model.AuthResponse, error) {
	if s.Users == nil || s.PasswordHash == nil || s.Tokens == nil {
		return model.AuthResponse{}, internalError("auth dependencies are incomplete")
	}

	identifier := strings.ToLower(strings.TrimSpace(req.Identifier))
	password := strings.TrimSpace(req.Password)
	if identifier == "" {
		return model.AuthResponse{}, badRequest("identifier is required")
	}
	if password == "" {
		return model.AuthResponse{}, badRequest("password is required")
	}

	user, err := s.findUserForLogin(ctx, identifier)
	if err != nil {
		if isNotFoundError(err) {
			return model.AuthResponse{}, unauthorizedError("invalid credentials")
		}
		return model.AuthResponse{}, storageError("failed to load user", err)
	}

	if err := s.PasswordHash.Compare(user.PasswordHash, password); err != nil {
		return model.AuthResponse{}, unauthorizedError("invalid credentials")
	}

	token, err := s.Tokens.IssueToken(user)
	if err != nil {
		return model.AuthResponse{}, internalError("failed to issue auth token")
	}

	return model.AuthResponse{
		Token: token,
		User:  sanitizeUser(user),
	}, nil
}

func (s *AuthAppService) Me(ctx context.Context) (model.User, error) {
	if s.Users == nil {
		return model.User{}, internalError("user repository is required")
	}

	userID, ok := authctx.UserIDFromContext(ctx)
	if !ok {
		return model.User{}, unauthorizedError("authentication is required")
	}

	user, err := s.Users.GetByID(ctx, userID)
	if err != nil {
		if isNotFoundError(err) {
			return model.User{}, unauthorizedError("user does not exist")
		}
		return model.User{}, storageError("failed to load current user", err)
	}
	return sanitizeUser(user), nil
}

func (s *AuthAppService) findUserForLogin(ctx context.Context, identifier string) (model.User, error) {
	if strings.Contains(identifier, "@") {
		if user, err := s.Users.GetByEmail(ctx, identifier); err == nil {
			return user, nil
		} else if !isNotFoundError(err) {
			return model.User{}, err
		}
	}

	return s.Users.GetByUsername(ctx, identifier)
}

func normalizeRegisterInput(req model.RegisterRequest) (username string, email string, password string, err error) {
	username = strings.ToLower(strings.TrimSpace(req.Username))
	email = strings.ToLower(strings.TrimSpace(req.Email))
	password = strings.TrimSpace(req.Password)

	switch {
	case username == "":
		return "", "", "", badRequest("username is required")
	case !usernamePattern.MatchString(username):
		return "", "", "", badRequest("username must be 3-32 chars and contain only lowercase letters, numbers or underscore")
	case email == "":
		return "", "", "", badRequest("email is required")
	case password == "":
		return "", "", "", badRequest("password is required")
	case len(password) < 6:
		return "", "", "", badRequest("password must be at least 6 characters")
	}

	if _, parseErr := mail.ParseAddress(email); parseErr != nil {
		return "", "", "", badRequest("email is invalid")
	}

	return username, email, password, nil
}

func sanitizeUser(user model.User) model.User {
	user.PasswordHash = ""
	return user
}
