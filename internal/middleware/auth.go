package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/apperr"
	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/ports"
)

func RequireAuth(tokens ports.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		if tokens == nil {
			c.JSON(500, gin.H{
				"code":    string(apperr.KindInternal),
				"message": "token manager not configured",
			})
			c.Abort()
			return
		}

		header := strings.TrimSpace(c.GetHeader("Authorization"))
		if header == "" {
			writeMiddlewareError(c, apperr.New(apperr.KindUnauthorized, "missing authorization header"))
			return
		}

		const prefix = "Bearer "
		if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
			writeMiddlewareError(c, apperr.New(apperr.KindUnauthorized, "invalid authorization scheme"))
			return
		}

		token := strings.TrimSpace(header[len(prefix):])
		claims, err := tokens.ParseToken(token)
		if err != nil {
			writeMiddlewareError(c, apperr.New(apperr.KindUnauthorized, "invalid or expired token"))
			return
		}
		if strings.TrimSpace(claims.UserID) == "" {
			writeMiddlewareError(c, apperr.New(apperr.KindUnauthorized, "invalid token subject"))
			return
		}

		principal := authctx.Principal{
			UserID:   claims.UserID,
			Username: claims.Username,
			Email:    claims.Email,
		}
		ctx := authctx.WithPrincipal(c.Request.Context(), principal)
		c.Request = c.Request.WithContext(ctx)
		c.Set("auth.user", principal)
		c.Next()
	}
}

func writeMiddlewareError(c *gin.Context, err error) {
	c.JSON(apperr.StatusCode(err), gin.H{
		"code":    apperr.Code(err),
		"message": apperr.Message(err),
	})
	c.Abort()
}
