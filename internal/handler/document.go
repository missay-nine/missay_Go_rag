package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/ports"
)

type DocumentHandler struct {
	Service ports.DocumentService
}

func NewDocumentHandler(service ports.DocumentService) *DocumentHandler {
	return &DocumentHandler{Service: service}
}

func (h *DocumentHandler) Upload(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "document service not configured"))
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "missing form field: file"))
		return
	}

	result, err := h.Service.Ingest(c.Request.Context(), fileHeader)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        result.Document.ID,
		"jobId":     result.Job.ID,
		"filename":  result.Document.FileName,
		"chunks":    len(result.Chunks),
		"status":    result.Document.Status,
		"jobStatus": result.Job.Status,
	})
}

func (h *DocumentHandler) List(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "document service not configured"))
		return
	}

	docs, err := h.Service.List(c.Request.Context())
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"documents": docs,
	})
}

func (h *DocumentHandler) Get(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "document service not configured"))
		return
	}

	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "document id is required"))
		return
	}

	doc, err := h.Service.Get(c.Request.Context(), id)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"document": doc,
	})
}

func (h *DocumentHandler) GetJob(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "document service not configured"))
		return
	}

	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "document id is required"))
		return
	}

	job, err := h.Service.GetJob(c.Request.Context(), id)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"job": job,
	})
}

func (h *DocumentHandler) Delete(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "document service not configured"))
		return
	}

	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "document id is required"))
		return
	}

	err := h.Service.Delete(c.Request.Context(), id)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
