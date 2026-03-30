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

type stubQAService struct {
	response model.AskResponse
	err      error
}

func (s *stubQAService) Ask(ctx context.Context, req model.AskRequest) (model.AskResponse, error) {
	return s.response, s.err
}

func TestQAHandlerAskRejectsInvalidJSON(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/api/ask", NewQAHandler(&stubQAService{}).Ask)

	req := httptest.NewRequest(http.MethodPost, "/api/ask", bytes.NewBufferString("{"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusBadRequest)
	}

	var payload errorResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload.Code != string(apperr.KindBadRequest) {
		t.Fatalf("payload.Code = %q", payload.Code)
	}
}

func TestQAHandlerAskMapsDependencyErrorTo502(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.POST("/api/ask", NewQAHandler(&stubQAService{
		err: apperr.New(apperr.KindDependency, "llm unavailable"),
	}).Ask)

	req := httptest.NewRequest(http.MethodPost, "/api/ask", bytes.NewBufferString(`{"question":"hello"}`))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadGateway {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusBadGateway)
	}
}
