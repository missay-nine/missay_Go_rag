package authctx

import (
	"context"
	"strings"
)

type Principal struct {
	UserID   string
	Username string
	Email    string
}

type contextKey string

const principalKey contextKey = "auth_principal"

func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	principal.UserID = strings.TrimSpace(principal.UserID)
	principal.Username = strings.TrimSpace(principal.Username)
	principal.Email = strings.TrimSpace(principal.Email)
	return context.WithValue(ctx, principalKey, principal)
}

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	if ctx == nil {
		return Principal{}, false
	}
	principal, ok := ctx.Value(principalKey).(Principal)
	if !ok || strings.TrimSpace(principal.UserID) == "" {
		return Principal{}, false
	}
	return principal, true
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	principal, ok := PrincipalFromContext(ctx)
	if !ok {
		return "", false
	}
	return principal.UserID, true
}
