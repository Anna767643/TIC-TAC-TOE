package auth

import (
	"errors"
	"testing"
	"time"

	"github.com/Anna767643/tic-tac-toe/internal/config"
	"github.com/Anna767643/tic-tac-toe/internal/domain"

	"github.com/google/uuid"
)

func newTestProvider(accessTTL, refreshTTL time.Duration) JwtProvider {
	return NewJwtProvider(&config.Config{
		JWTAccessSecret:  "test-access-secret",
		JWTRefreshSecret: "test-refresh-secret",
		JWTAccessTTL:     accessTTL,
		JWTRefreshTTL:    refreshTTL,
	})
}

func TestJwtProvider_GenerateAndValidate(t *testing.T) {
	t.Parallel()

	provider := newTestProvider(15*time.Minute, 7*24*time.Hour)

	userAccess := &domain.User{
		UUID:         uuid.New(),
		Login:        "testuser_access",
		TokenVersion: 5,
	}

	userRefresh := &domain.User{
		UUID:         uuid.New(),
		Login:        "testuser_refresh",
		TokenVersion: 3,
	}

	tests := []struct {
		testName     string
		user         *domain.User
		generateFunc func(*domain.User) (string, error)
		validateFunc func(string) (*Claims, error)
		expectedUUID uuid.UUID
		expectedVer  int
		expectedErr  error
	}{
		{
			testName: "OK: Generate and Validate Access Token",
			user:     userAccess,
			generateFunc: func(u *domain.User) (string, error) {
				return provider.GenerateAccessToken(u)
			},
			validateFunc: func(token string) (*Claims, error) {
				id, err := provider.ValidateAccessToken(token)
				if err != nil {
					return nil, err
				}
				return &Claims{UserUUID: id}, nil
			},
			expectedUUID: userAccess.UUID,
			expectedVer:  0,
			expectedErr:  nil,
		},
		{
			testName: "OK: Generate and Validate Refresh Token (with Version Check)",
			user:     userRefresh,
			generateFunc: func(u *domain.User) (string, error) {
				return provider.GenerateRefreshToken(u)
			},
			validateFunc: func(token string) (*Claims, error) {
				return provider.ValidateRefreshToken(token)
			},
			expectedUUID: userRefresh.UUID,
			expectedVer:  3,
			expectedErr:  nil,
		},
		{
			testName: "OK: GetUserIDFromToken delegates to ValidateAccessToken",
			user:     userAccess,
			generateFunc: func(u *domain.User) (string, error) {
				return provider.GenerateAccessToken(u)
			},
			validateFunc: func(token string) (*Claims, error) {
				id, err := provider.GetUserIDFromToken(token)
				if err != nil {
					return nil, err
				}
				return &Claims{UserUUID: id}, nil
			},
			expectedUUID: userAccess.UUID,
			expectedVer:  0,
			expectedErr:  nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()

			tokenString, err := tc.generateFunc(tc.user)
			if err != nil {
				t.Fatalf("Failed to generate token: %v", err)
			}
			if tokenString == "" {
				t.Fatal("Generated token string is empty")
			}

			resultClaims, err := tc.validateFunc(tokenString)

			if tc.expectedErr != nil {
				if err == nil {
					t.Fatalf("Expected error %v, but got nil", tc.expectedErr)
				}
				if err != tc.expectedErr {
					t.Errorf("Expected error %v, but got %v", tc.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
				if resultClaims == nil {
					t.Fatal("Expected claims to be non-nil, but got nil")
				}
				if resultClaims.UserUUID != tc.expectedUUID {
					t.Errorf("Expected UUID %s, but got %s", tc.expectedUUID, resultClaims.UserUUID)
				}
				// Проверяем версию только если она ожидается ненулевой (для Refresh токена)
				if tc.expectedVer != 0 && resultClaims.TokenVersion != tc.expectedVer {
					t.Errorf("Expected TokenVersion %d, but got %d", tc.expectedVer, resultClaims.TokenVersion)
				}
			}
		})
	}
}

func TestJwtProvider_ValidateErrors(t *testing.T) {
	t.Parallel()

	testUser := &domain.User{UUID: uuid.New(), TokenVersion: 1}
	provider := newTestProvider(15*time.Minute, 7*24*time.Hour)

	expiredProvider := newTestProvider(-1*time.Minute, -1*time.Minute)
	expiredToken, _ := expiredProvider.GenerateAccessToken(testUser)

	validToken, _ := provider.GenerateAccessToken(testUser)
	tamperedToken := validToken + "x"

	noneAlgToken := "eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VySWQiOiI2YWM4ZjE3Yi0xY2E0LTQxYTMtYjE3Yi0xY2E0NDFhM2IxN2IifQ."

	tests := []struct {
		testName     string
		tokenString  string
		validateFunc func(string) (*Claims, error)
		expectedErr  error
	}{
		{
			testName:    "Err: Token Expired",
			tokenString: expiredToken,
			validateFunc: func(s string) (*Claims, error) {
				id, err := provider.ValidateAccessToken(s)
				if err != nil {
					return nil, err
				}
				return &Claims{UserUUID: id}, nil
			},
			expectedErr: ErrTokenExpired,
		},
		{
			testName:    "Err: Invalid Token (Tampered Signature)",
			tokenString: tamperedToken,
			validateFunc: func(s string) (*Claims, error) {
				id, err := provider.ValidateAccessToken(s)
				if err != nil {
					return nil, err
				}
				return &Claims{UserUUID: id}, nil
			},
			expectedErr: ErrInvalidToken, // <-- ИЗМЕНЕНО: теперь ожидаем нашу доменную ошибку
		},
		{
			testName:    "Err: Unexpected Signing Method (alg: none)",
			tokenString: noneAlgToken,
			validateFunc: func(s string) (*Claims, error) {
				id, err := provider.ValidateAccessToken(s)
				if err != nil {
					return nil, err
				}
				return &Claims{UserUUID: id}, nil
			},
			expectedErr: ErrUnexpectedSigningMethod, // <-- ТЕПЕРЬ БУДЕТ РАБОТАТЬ благодаря шагу 1
		},
		{
			testName:    "Err: Invalid Token Format (Garbage)",
			tokenString: "this-is-not-a-jwt-token",
			validateFunc: func(s string) (*Claims, error) {
				id, err := provider.ValidateAccessToken(s)
				if err != nil {
					return nil, err
				}
				return &Claims{UserUUID: id}, nil
			},
			expectedErr: ErrInvalidToken, // <-- ИЗМЕНЕНО
		},
		{
			testName:     "Err: Cross-validation (Access token validated as Refresh)",
			tokenString:  validToken,
			validateFunc: provider.ValidateRefreshToken,
			expectedErr:  ErrInvalidToken, // <-- ИЗМЕНЕНО: невалидный токен для этого метода
		},
	}

	for _, tc := range tests {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()

			resultClaims, err := tc.validateFunc(tc.tokenString)

			if tc.expectedErr != nil {
				if err == nil {
					t.Fatalf("Expected error %v, but got nil", tc.expectedErr)
				}
				// Используем errors.Is для надежной проверки доменных ошибок
				if !errors.Is(err, tc.expectedErr) {
					t.Errorf("Expected error %v, but got %v", tc.expectedErr, err)
				}
			} else {
				if err != nil {
					t.Fatalf("Expected no error, but got: %v", err)
				}
			}

			if err != nil && resultClaims != nil {
				t.Errorf("Expected nil claims on error, but got %+v", resultClaims)
			}
		})
	}
}
