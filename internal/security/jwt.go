package security

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"missay_Go_rag/internal/model"
)

type JWTTokenManager struct {
	Secret []byte
	Issuer string
	TTL    time.Duration
}

type userClaims struct {
	UserID   string `json:"uid"`
	Username string `json:"username"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

func NewJWTTokenManager(secret string, issuer string, ttl time.Duration) *JWTTokenManager {
	if ttl <= 0 {
		ttl = 72 * time.Hour
	}
	return &JWTTokenManager{
		Secret: []byte(strings.TrimSpace(secret)),
		Issuer: strings.TrimSpace(issuer),
		TTL:    ttl,
	}
}

func (m *JWTTokenManager) IssueToken(user model.User) (string, error) {
	if len(m.Secret) == 0 {
		return "", fmt.Errorf("jwt secret is required")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(m.TTL)
	claims := userClaims{
		UserID:   strings.TrimSpace(user.ID),
		Username: strings.TrimSpace(user.Username),
		Email:    strings.TrimSpace(user.Email),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.Issuer,
			Subject:   strings.TrimSpace(user.ID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.Secret)
}

func (m *JWTTokenManager) ParseToken(token string) (model.AuthClaims, error) {
	if len(m.Secret) == 0 {
		return model.AuthClaims{}, fmt.Errorf("jwt secret is required")
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return model.AuthClaims{}, fmt.Errorf("token is required")
	}

	parsed, err := jwt.ParseWithClaims(token, &userClaims{}, func(token *jwt.Token) (any, error) {
		if token.Method == nil {
			return nil, fmt.Errorf("unexpected signing method")
		}
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %s", token.Method.Alg())
		}
		return m.Secret, nil
	})
	if err != nil {
		return model.AuthClaims{}, err
	}

	claims, ok := parsed.Claims.(*userClaims)
	if !ok || !parsed.Valid {
		return model.AuthClaims{}, fmt.Errorf("token is invalid")
	}

	authClaims := model.AuthClaims{
		UserID:   strings.TrimSpace(claims.UserID),
		Username: strings.TrimSpace(claims.Username),
		Email:    strings.TrimSpace(claims.Email),
	}
	if claims.ExpiresAt != nil {
		authClaims.ExpiresAt = claims.ExpiresAt.Time.UTC()
	}
	return authClaims, nil
}
