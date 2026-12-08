package web

import (
	"bytes"
	"errors"
	"github.com/Anna767643/tic-tac-toe/internal/auth"
	"github.com/Anna767643/tic-tac-toe/internal/domain"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type mockJwtProvider struct {
	GenerateAccessTokenFunc  func(user *domain.User) (string, error)
	GenerateRefreshTokenFunc func(user *domain.User) (string, error)
	ValidateAccessTokenFunc  func(tokenString string) (uuid.UUID, error)
	ValidateRefreshTokenFunc func(tokenString string) (*auth.Claims, error)
	GetUserIDFromTokenFunc   func(tokenString string) (uuid.UUID, error)
}

func (m *mockJwtProvider) GenerateAccessToken(user *domain.User) (string, error) {
	if m.GenerateAccessTokenFunc != nil {
		return m.GenerateAccessTokenFunc(user)
	}
	return "", nil
}

func (m *mockJwtProvider) GenerateRefreshToken(user *domain.User) (string, error) {
	if m.GenerateRefreshTokenFunc != nil {
		return m.GenerateRefreshTokenFunc(user)
	}
	return "", nil
}

func (m *mockJwtProvider) ValidateAccessToken(tokenString string) (uuid.UUID, error) {
	if m.ValidateAccessTokenFunc != nil {
		return m.ValidateAccessTokenFunc(tokenString)
	}
	return uuid.Nil, nil
}

func (m *mockJwtProvider) ValidateRefreshToken(tokenString string) (*auth.Claims, error) {
	if m.ValidateRefreshTokenFunc != nil {
		return m.ValidateRefreshTokenFunc(tokenString)
	}
	return nil, nil
}

func (m *mockJwtProvider) GetUserIDFromToken(tokenString string) (uuid.UUID, error) {
	if m.GetUserIDFromTokenFunc != nil {
		return m.GetUserIDFromTokenFunc(tokenString)
	}
	return uuid.Nil, nil
}

func TestUserAuthenticator_Validate(t *testing.T) {
	testUUID := uuid.New()

	testCases := []struct {
		name         string
		setupMock    func(*mockJwtProvider)
		authHeader   string
		expectedCode int
		expectedBody string
		checkContext bool
	}{
		{
			name: "OK",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					return testUUID, nil
				}
			},
			authHeader:   "Bearer valid_token",
			expectedCode: http.StatusOK,
			expectedBody: "success",
			checkContext: true,
		},
		{
			name: "Bad Request - no header",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					t.Error("ValidateAccessTokenFunc should not be called")
					return uuid.Nil, nil
				}
			},
			authHeader:   "",
			expectedCode: http.StatusUnauthorized,
			expectedBody: "Need bearer token",
			checkContext: false,
		},
		{
			name: "Bad Request - no space",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					t.Error("ValidateAccessTokenFunc should not be called")
					return uuid.Nil, nil
				}
			},
			authHeader:   "Bearer",
			expectedCode: http.StatusUnauthorized,
			expectedBody: "Need bearer token",
			checkContext: false,
		},
		{
			name: "Bad Request - basic auth",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					t.Error("ValidateAccessTokenFunc should not be called")
					return uuid.Nil, nil
				}
			},
			authHeader:   "Basic some_token",
			expectedCode: http.StatusUnauthorized,
			expectedBody: "Need bearer token",
			checkContext: false,
		},
		{
			name: "Unauthorized - invalid token",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					return uuid.Nil, auth.ErrInvalidToken
				}
			},
			authHeader:   "Bearer invalid_token",
			expectedCode: http.StatusUnauthorized,
			expectedBody: auth.ErrInvalidToken.Error(),
			checkContext: false,
		},
		{
			name: "Unauthorized - expired token",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					return uuid.Nil, auth.ErrTokenExpired
				}
			},
			authHeader:   "Bearer expired_token",
			expectedCode: http.StatusUnauthorized,
			expectedBody: auth.ErrTokenExpired.Error(),
			checkContext: false,
		},
		{
			name: "Unauthorized - unexpected signing method",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					return uuid.Nil, auth.ErrUnexpectedSigningMethod
				}
			},
			authHeader:   "Bearer wrong_sign_token",
			expectedCode: http.StatusUnauthorized,
			expectedBody: auth.ErrUnexpectedSigningMethod.Error(),
			checkContext: false,
		},
		{
			name: "Internal Server Error",
			setupMock: func(m *mockJwtProvider) {
				m.ValidateAccessTokenFunc = func(tokenString string) (uuid.UUID, error) {
					return uuid.Nil, errors.New("database connection failed")
				}
			},
			authHeader:   "Bearer error_token",
			expectedCode: http.StatusInternalServerError,
			expectedBody: ErrInternalServerError.Error(),
			checkContext: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockJP := &mockJwtProvider{}
			tc.setupMock(mockJP)

			authenticator := NewUserAuthenticator(mockJP)

			nextCalled := false

			nextHandler := func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true

				if tc.checkContext {
					val := r.Context().Value(userUUIDKey)
					if val == nil {
						t.Error("userUUIDKey not found in context")
						return
					}

					uuidFromCtx, ok := val.(uuid.UUID)
					if !ok {
						t.Errorf("expected uuid.UUID in context, got %T", val)
						return
					}

					if uuidFromCtx != testUUID {
						t.Errorf("expected UUID %s, got %s", testUUID.String(), uuidFromCtx.String())
					}
				}

				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte("success")); err != nil {
					t.Fatalf("failed to write response: %v", err)
				}
			}

			handler := authenticator.Validate(nextHandler)

			req := httptest.NewRequest(http.MethodGet, "/protected-resource", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}

			rec := httptest.NewRecorder()

			handler(rec, req)

			if rec.Code != tc.expectedCode {
				t.Errorf("Expected HTTP status %d, got %d. Body: %s", tc.expectedCode, rec.Code, rec.Body.String())
			}

			if tc.expectedBody != "" && !bytes.Contains(rec.Body.Bytes(), []byte(tc.expectedBody)) {
				t.Errorf("Expected body to contain %q, got %q", tc.expectedBody, rec.Body.String())
			}

			if tc.checkContext && !nextCalled {
				t.Error("Expected next handler to be called, but it wasn't")
			}
			if !tc.checkContext && nextCalled {
				t.Error("Expected next handler NOT to be called, but it was")
			}
		})
	}
}
