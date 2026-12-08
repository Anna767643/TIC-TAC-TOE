package auth

import (
	"errors"
	"github.com/Anna767643/tic-tac-toe/internal/config"
	"github.com/Anna767643/tic-tac-toe/internal/domain"

	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JwtProvider - интерфейс для работы с JWT токенами
type JwtProvider interface {
	// GenerateAccessToken - генерация access токена по пользователю
	GenerateAccessToken(user *domain.User) (string, error)

	// GenerateRefreshToken - генерация refresh токена по пользователю
	GenerateRefreshToken(user *domain.User) (string, error)

	// ValidateAccessToken - валидация access токена
	// возвращает UUID пользователя
	// Ошибки:
	// ErrUnexpectedSigningMethod
	// ErrTokenExpired
	// ErrInvalidToken
	ValidateAccessToken(tokenString string) (uuid.UUID, error)

	// ValidateRefreshToken - валидация refresh токена
	// возвращает UUID пользователя
	// Ошибки:
	// ErrUnexpectedSigningMethod
	// ErrTokenExpired
	// ErrInvalidToken
	ValidateRefreshToken(tokenString string) (*Claims, error)

	// GetUserIDFromToken - извлечение UUID пользователя из токена
	GetUserIDFromToken(tokenString string) (uuid.UUID, error)
}

// Claims - структура claims для JWT токена
type Claims struct {
	UserUUID     uuid.UUID `json:"userId"`
	TokenVersion int       `json:"tokenVersion"`
	jwt.RegisteredClaims
}

// jwtProviderImpl - конкретная реализация JwtProvider
type jwtProviderImpl struct {
	accessTokenSecret  []byte
	refreshTokenSecret []byte
	accessTokenTTL     time.Duration
	refreshTokenTTL    time.Duration
}

// NewJwtProvider - конструктор для di
func NewJwtProvider(cfg *config.Config) JwtProvider {
	return &jwtProviderImpl{
		accessTokenSecret:  []byte(cfg.JWTAccessSecret),
		refreshTokenSecret: []byte(cfg.JWTRefreshSecret),
		accessTokenTTL:     cfg.JWTAccessTTL,
		refreshTokenTTL:    cfg.JWTRefreshTTL,
	}
}

func (p *jwtProviderImpl) GenerateAccessToken(user *domain.User) (string, error) {
	claims := &Claims{
		UserUUID:     user.UUID,
		TokenVersion: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(p.accessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.accessTokenSecret)
}

func (p *jwtProviderImpl) GenerateRefreshToken(user *domain.User) (string, error) {
	claims := &Claims{
		UserUUID:     user.UUID,
		TokenVersion: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(p.refreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(p.refreshTokenSecret)
}

func (p *jwtProviderImpl) ValidateAccessToken(tokenString string) (uuid.UUID, error) {
	claims, err := p.validateToken(tokenString, p.accessTokenSecret)
	if err != nil {
		return uuid.Nil, err
	}
	return claims.UserUUID, nil
}

func (p *jwtProviderImpl) ValidateRefreshToken(tokenString string) (*Claims, error) {
	return p.validateToken(tokenString, p.refreshTokenSecret)
}

func (p *jwtProviderImpl) GetUserIDFromToken(tokenString string) (uuid.UUID, error) {
	return p.ValidateAccessToken(tokenString)
}

func (p *jwtProviderImpl) validateToken(tokenString string, secret []byte) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrUnexpectedSigningMethod
		}
		return secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}

		if errors.Is(err, ErrUnexpectedSigningMethod) {
			return nil, ErrUnexpectedSigningMethod
		}

		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
