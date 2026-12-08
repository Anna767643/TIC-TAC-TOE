package web

import (
	"context"
	"github.com/Anna767643/tic-tac-toe/internal/auth"
	"log"
	"net/http"
	"strings"
)

// contextKey - тип для ключей контекста
type contextKey string

// Константа-ключ
const (
	userUUIDKey contextKey = "userUUID"
)

// UserAuthenticator - защита от неавторизованных запросов
type UserAuthenticator struct {
	jwtProvider auth.JwtProvider
}

// NewUserAuthenticator - конструктор для di
func NewUserAuthenticator(jwtProvider auth.JwtProvider) *UserAuthenticator {
	return &UserAuthenticator{jwtProvider: jwtProvider}
}

// Validate - это Middleware. Он принимает следующий хендлер и возвращает новый
func (ua *UserAuthenticator) Validate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "Need bearer token")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			writeError(w, http.StatusUnauthorized, "Need bearer token")
			return
		}

		uuidUser, err := ua.jwtProvider.ValidateAccessToken(parts[1])

		if err == auth.ErrUnexpectedSigningMethod || err == auth.ErrInvalidToken || err == auth.ErrTokenExpired {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		} else if err != nil {
			log.Printf("ERROR: %v", err)
			writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
			return
		}

		newCtx := context.WithValue(ctx, userUUIDKey, uuidUser)

		next(w, r.WithContext(newCtx))
	}
}
