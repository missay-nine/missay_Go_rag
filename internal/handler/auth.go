package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/model"
	"missay_Go_rag/internal/ports"
)

type AuthHandler struct {
	Service ports.AuthService
}

func NewAuthHandler(service ports.AuthService) *AuthHandler {
	return &AuthHandler{Service: service}
}

func (h *AuthHandler) Register(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "auth service not configured"))
		return
	}

	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "invalid request body"))
		return
	}

	resp, err := h.Service.Register(c.Request.Context(), req)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "auth service not configured"))
		return
	}

	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeAppError(c, apperr.New(apperr.KindBadRequest, "invalid request body"))
		return
	}

	resp, err := h.Service.Login(c.Request.Context(), req)
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *AuthHandler) Me(c *gin.Context) {
	if h.Service == nil {
		writeAppError(c, apperr.New(apperr.KindInternal, "auth service not configured"))
		return
	}

	user, err := h.Service.Me(c.Request.Context())
	if err != nil {
		writeAppError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}
