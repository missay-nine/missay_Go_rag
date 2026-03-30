package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/model"
)

type stubDocumentService struct {
	ingestResult model.UploadResult
	ingestErr    error
	getDoc       model.Document
	getDocErr    error
	getJob       model.DocumentJob
	getJobErr    error
	listDocs     []model.Document
	listErr      error
	deleteErr    error
}

func (s *stubDocumentService) Ingest(ctx context.Context, fileHeader *multipart.FileHeader) (model.UploadResult, error) {
	return s.ingestResult, s.ingestErr
}

func (s *stubDocumentService) Get(ctx context.Context, documentID string) (model.Document, error) {
	return s.getDoc, s.getDocErr
}

func (s *stubDocumentService) GetJob(ctx context.Context, documentID string) (model.DocumentJob, error) {
	return s.getJob, s.getJobErr
}

func (s *stubDocumentService) List(ctx context.Context) ([]model.Document, error) {
	return s.listDocs, s.listErr
}

func (s *stubDocumentService) Delete(ctx context.Context, documentID string) error {
	return s.deleteErr
}

func TestDocumentHandlerUploadMapsUnsupportedTypeTo415(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "note.pdf")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	if _, err := part.Write([]byte("demo")); err != nil {
		t.Fatalf("part.Write() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close() error = %v", err)
	}

	router := gin.New()
	router.POST("/api/documents/upload", NewDocumentHandler(&stubDocumentService{
		ingestErr: apperr.New(apperr.KindUnsupported, "unsupported file type: .pdf"),
	}).Upload)

	req := httptest.NewRequest(http.MethodPost, "/api/documents/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusUnsupportedMediaType)
	}

	var payload errorResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload.Code != string(apperr.KindUnsupported) {
		t.Fatalf("payload.Code = %q", payload.Code)
	}
}

func TestDocumentHandlerDeleteMapsNotFoundTo404(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.DELETE("/api/documents/:id", NewDocumentHandler(&stubDocumentService{
		deleteErr: apperr.New(apperr.KindNotFound, "document not found"),
	}).Delete)

	req := httptest.NewRequest(http.MethodDelete, "/api/documents/doc-1", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusNotFound)
	}
}

func TestDocumentHandlerUploadReturnsJobMetadata(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "note.txt")
	if err != nil {
		t.Fatalf("CreateFormFile() error = %v", err)
	}
	if _, err := part.Write([]byte("demo")); err != nil {
		t.Fatalf("part.Write() error = %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("writer.Close() error = %v", err)
	}

	router := gin.New()
	router.POST("/api/documents/upload", NewDocumentHandler(&stubDocumentService{
		ingestResult: model.UploadResult{
			Document: model.Document{ID: "doc-1", FileName: "note.txt", Status: model.DocumentPending},
			Job:      model.DocumentJob{ID: "job-1", Status: model.DocumentJobQueued},
		},
	}).Upload)

	req := httptest.NewRequest(http.MethodPost, "/api/documents/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusOK)
	}

	var payload map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload["jobId"] != "job-1" {
		t.Fatalf("payload[jobId] = %v", payload["jobId"])
	}
	if payload["jobStatus"] != string(model.DocumentJobQueued) {
		t.Fatalf("payload[jobStatus] = %v", payload["jobStatus"])
	}
}

func TestDocumentHandlerGetReturnsDocument(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/api/documents/:id", NewDocumentHandler(&stubDocumentService{
		getDoc: model.Document{ID: "doc-1", FileName: "note.txt", Status: model.DocumentReady},
	}).Get)

	req := httptest.NewRequest(http.MethodGet, "/api/documents/doc-1", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusOK)
	}

	var payload map[string]model.Document
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if payload["document"].ID != "doc-1" {
		t.Fatalf("payload[document].ID = %q", payload["document"].ID)
	}
}

func TestDocumentHandlerGetJobMapsNotFoundTo404(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/api/documents/:id/job", NewDocumentHandler(&stubDocumentService{
		getJobErr: apperr.New(apperr.KindNotFound, "document job not found"),
	}).GetJob)

	req := httptest.NewRequest(http.MethodGet, "/api/documents/doc-1/job", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNotFound {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusNotFound)
	}
}
