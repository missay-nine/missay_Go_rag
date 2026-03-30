package handler

import (
	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
)

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeError(c *gin.Context, status int, code string, message string) {
	c.JSON(status, errorResponse{
		Code:    code,
		Message: message,
	})
}

func writeAppError(c *gin.Context, err error) {
	writeError(c, apperr.StatusCode(err), apperr.Code(err), apperr.Message(err))
}
