package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/model"
)

type stubAuthService struct {
	registerResp model.AuthResponse
	registerErr  error
	loginResp    model.AuthResponse
	loginErr     error
	meUser       model.User
	meErr        error
}

func (s *stubAuthService) Register(ctx context.Context, req model.RegisterRequest) (model.AuthResponse, error) {
	return s.registerResp, s.registerErr
}

func (s *stubAuthService) Login(ctx context.Context, req model.LoginRequest) (model.AuthResponse, error) {
	return s.loginResp, s.loginErr
}

func (s *stubAuthService) Me(ctx context.Context) (model.User, error) {
	return s.meUser, s.meErr
}

func TestAuthHandlerRegisterReturns201(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/api/auth/register", NewAuthHandler(&stubAuthService{
		registerResp: model.AuthResponse{
			Token: "token-1",
			User:  model.User{ID: "user_1", Username: "alice"},
		},
	}).Register)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"username":"alice","email":"alice@example.com","password":"secret123"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusCreated)
	}
}

func TestAuthHandlerLoginMapsUnauthorized(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/api/auth/login", NewAuthHandler(&stubAuthService{
		loginErr: apperr.New(apperr.KindUnauthorized, "invalid credentials"),
	}).Login)

	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"alice","password":"bad"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusUnauthorized)
	}

	var payload errorResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload.Code != string(apperr.KindUnauthorized) {
		t.Fatalf("payload.Code = %q", payload.Code)
	}
}
