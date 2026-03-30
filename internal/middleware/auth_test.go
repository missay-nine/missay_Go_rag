package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"missay_Go_rag/internal/authctx"
	"missay_Go_rag/internal/model"
)

type stubTokenManager struct {
	claims model.AuthClaims
	err    error
}

func (m *stubTokenManager) IssueToken(user model.User) (string, error) {
	return "unused", nil
}

func (m *stubTokenManager) ParseToken(token string) (model.AuthClaims, error) {
	if m.err != nil {
		return model.AuthClaims{}, m.err
	}
	return m.claims, nil
}

func TestRequireAuthRejectsMissingHeader(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/private", RequireAuth(&stubTokenManager{}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusUnauthorized)
	}
}

func TestRequireAuthInjectsPrincipalIntoContext(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/private", RequireAuth(&stubTokenManager{
		claims: model.AuthClaims{UserID: "user_1", Username: "alice", Email: "alice@example.com"},
	}), func(c *gin.Context) {
		userID, ok := authctx.UserIDFromContext(c.Request.Context())
		if !ok || userID != "user_1" {
			t.Fatalf("userID = %q, ok = %v", userID, ok)
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer token-1")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusOK)
	}
}

func TestRequireAuthRejectsInvalidToken(t *testing.T) {
	t.Parallel()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/private", RequireAuth(&stubTokenManager{
		err: errors.New("bad token"),
	}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/private", nil)
	req.Header.Set("Authorization", "Bearer broken")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("resp.Code = %d, want %d", resp.Code, http.StatusUnauthorized)
	}
}
