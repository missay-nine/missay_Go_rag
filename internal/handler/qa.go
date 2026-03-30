package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/model"
	"missay_Go_rag/internal/ports"
)

type QAHandler struct {
	Service ports.QAService
}

func NewQAHandler(service ports.QAService) *QAHandler {
	return &QAHandler{Service: service}
}

func (h *QAHandler) Ask(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "qa service not configured"))
		return
	}

	var req model.AskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "invalid request body"))
		return
	}
	req.Question = strings.TrimSpace(req.Question)
	if req.Question == "" {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "question is required"))
		return
	}

	resp, err := h.Service.Ask(c.Request.Context(), req)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}
