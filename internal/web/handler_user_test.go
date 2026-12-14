package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Anna767643/tic-tac-toe/internal/auth"
	"github.com/Anna767643/tic-tac-toe/internal/domain"

	"github.com/google/uuid"
)

type mockUserService struct {
	RegisterFunc      func(ctx context.Context, signUpRequest domain.SignUpRequest) (domain.User, error)
	LogInFunc         func(ctx context.Context, signUpRequest domain.SignUpRequest) (domain.User, error)
	GetUserInfoFunc   func(ctx context.Context, uuidUser uuid.UUID) (domain.User, error)
	UpdateVersionFunc func(ctx context.Context, uuidUser uuid.UUID) (int, error)
	GetLeadersFunc    func(ctx context.Context, n int) ([]domain.Leader, error)
}

func (m *mockUserService) Register(ctx context.Context, signUpRequest domain.SignUpRequest) (domain.User, error) {
	return m.RegisterFunc(ctx, signUpRequest)
}

func (m *mockUserService) LogIn(ctx context.Context, signUpRequest domain.SignUpRequest) (domain.User, error) {
	return m.LogInFunc(ctx, signUpRequest)
}

func (m *mockUserService) GetUserInfo(ctx context.Context, uuidUser uuid.UUID) (domain.User, error) {
	return m.GetUserInfoFunc(ctx, uuidUser)
}

func (m *mockUserService) UpdateVersion(ctx context.Context, uuidUser uuid.UUID) (int, error) {
	return m.UpdateVersionFunc(ctx, uuidUser)
}

func (m *mockUserService) GetLeaders(ctx context.Context, n int) ([]domain.Leader, error) {
	return m.GetLeadersFunc(ctx, n)
}

type mockAuthService struct {
	RegisterFunc            func(ctx context.Context, jwtRequest auth.JwtRequest) (domain.User, error)
	LogInFunc               func(ctx context.Context, jwtRequest auth.JwtRequest) (auth.JwtResponse, error)
	RefreshAccessTokenFunc  func(ctx context.Context, refreshJwtRequest auth.RefreshJwtRequest) (auth.JwtResponse, error)
	RefreshRefreshTokenFunc func(ctx context.Context, refreshJwtRequest auth.RefreshJwtRequest) (auth.JwtResponse, error)
}

func (m *mockAuthService) Register(ctx context.Context, jwtRequest auth.JwtRequest) (domain.User, error) {
	return m.RegisterFunc(ctx, jwtRequest)
}

func (m *mockAuthService) LogIn(ctx context.Context, jwtRequest auth.JwtRequest) (auth.JwtResponse, error) {
	return m.LogInFunc(ctx, jwtRequest)
}

func (m *mockAuthService) RefreshAccessToken(ctx context.Context, refreshJwtRequest auth.RefreshJwtRequest) (auth.JwtResponse, error) {
	return m.RefreshAccessTokenFunc(ctx, refreshJwtRequest)
}

func (m *mockAuthService) RefreshRefreshToken(ctx context.Context, refreshJwtRequest auth.RefreshJwtRequest) (auth.JwtResponse, error) {
	return m.RefreshRefreshTokenFunc(ctx, refreshJwtRequest)
}

func TestHandleUsersCreate(t *testing.T) {
	uuidUser := uuid.New()
	createAt := time.Now().UTC()

	type usersCreateRequest struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	testCases := []struct {
		name           string
		requestBody    interface{}
		setupMocks     func(*mockUserService, *mockAuthService)
		expectedCode   int
		expectedInBody string
	}{
		{
			name: "OK",
			requestBody: usersCreateRequest{
				Login:    "anna",
				Password: "12345",
			},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RegisterFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (domain.User, error) {
					return domain.User{
						UUID:     uuidUser,
						Login:    "anna",
						CreateAt: createAt,
					}, nil
				}
			},
			expectedCode:   http.StatusCreated,
			expectedInBody: fmt.Sprintf(`"uuid":"%s"`, uuidUser.String()),
		},
		{
			name:        "Empty json",
			requestBody: map[string]interface{}{},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RegisterFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (domain.User, error) {
					return domain.User{}, nil
				}
			},
			expectedCode:   http.StatusBadRequest,
			expectedInBody: `"wrong body, login or password not be empty"`,
		},
		{
			name:           "Invalid json",
			requestBody:    "not a json object",
			setupMocks:     func(us *mockUserService, as *mockAuthService) {},
			expectedCode:   http.StatusBadRequest,
			expectedInBody: `"wrong body, need login and password in json, error:`,
		},
		{
			name: "Already exists",
			requestBody: usersCreateRequest{
				Login:    "anna",
				Password: "12345",
			},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RegisterFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (domain.User, error) {
					return domain.User{}, domain.ErrLoginIncorrect
				}
			},
			expectedCode:   http.StatusConflict,
			expectedInBody: domain.ErrLoginIncorrect.Error(),
		},
		{
			name: "Internal Server Error",
			requestBody: usersCreateRequest{
				Login:    "anna",
				Password: "12345",
			},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RegisterFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (domain.User, error) {
					return domain.User{}, domain.ErrContextCanceled
				}
			},
			expectedCode:   http.StatusInternalServerError,
			expectedInBody: `"internal server error"`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockUS := &mockUserService{}
			mockAS := &mockAuthService{}
			tc.setupMocks(mockUS, mockAS)

			handler := &UserHandler{
				userService: mockUS,
				authService: mockAS,
			}

			var bodyBytes []byte
			if tc.requestBody != nil {
				bodyBytes, _ = json.Marshal(tc.requestBody)
			}

			req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			handler.handleUsersCreate(rec, req)

			if rec.Code != tc.expectedCode {
				t.Errorf("Wait HTTP status %d, get %d. Body: %s", tc.expectedCode, rec.Code, rec.Body.String())
			}

			if tc.expectedInBody != "" && !bytes.Contains(rec.Body.Bytes(), []byte(tc.expectedInBody)) {
				t.Errorf("Wait body response to contain %q, get: %s", tc.expectedInBody, rec.Body.String())
			}
		})
	}
}

func TestHandleSessionCreate(t *testing.T) {
	type usersCreateRequest struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	testCases := []struct {
		name           string
		requestBody    interface{}
		setupMocks     func(*mockUserService, *mockAuthService)
		expectedCode   int
		expectedInBody string
	}{
		{
			name: "OK",
			requestBody: usersCreateRequest{
				Login:    "anna",
				Password: "12345",
			},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.LogInFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{
						Type:         "Bearer",
						AccessToken:  "access_token",
						RefreshToken: "refresh_token",
					}, nil
				}
			},
			expectedCode:   http.StatusOK,
			expectedInBody: `"access_token"`,
		},
		{
			name: "Wrong password",
			requestBody: usersCreateRequest{
				Login:    "anna",
				Password: "1234",
			},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.LogInFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, domain.ErrLoginOrPasswordIncorrect
				}
			},
			expectedCode:   http.StatusUnauthorized,
			expectedInBody: `"the login or password is incorrect"`,
		},
		{
			name: "Empty auth",
			requestBody: usersCreateRequest{
				Login:    "",
				Password: "",
			},
			setupMocks:     func(us *mockUserService, as *mockAuthService) {},
			expectedCode:   http.StatusBadRequest,
			expectedInBody: `"wrong body, login or password not be empty"`,
		},
		{
			name: "Internal Server Error",
			requestBody: usersCreateRequest{
				Login:    "anna",
				Password: "1234",
			},
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.LogInFunc = func(ctx context.Context, jwtRequest auth.JwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, domain.ErrContextCanceled
				}
			},
			expectedCode:   http.StatusInternalServerError,
			expectedInBody: `"internal server error"`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockUS := &mockUserService{}
			mockAS := &mockAuthService{}
			tc.setupMocks(mockUS, mockAS)

			handler := &UserHandler{
				userService: mockUS,
				authService: mockAS,
			}

			var bodyBytes []byte
			if tc.requestBody != nil {
				bodyBytes, _ = json.Marshal(tc.requestBody)
			}

			req := httptest.NewRequest(http.MethodPost, "/auth", bytes.NewReader(bodyBytes))
			req.Header.Set("Content-Type", "application/json")

			rec := httptest.NewRecorder()

			handler.handleSessionCreate(rec, req)

			if rec.Code != tc.expectedCode {
				t.Errorf("Wait HTTP status %d, get %d. Body: %s", tc.expectedCode, rec.Code, rec.Body.String())
			}

			if tc.expectedInBody != "" && !bytes.Contains(rec.Body.Bytes(), []byte(tc.expectedInBody)) {
				t.Errorf("Wait body response to contain %q, get: %s", tc.expectedInBody, rec.Body.String())
			}
		})
	}
}

func TestHandleGetUserInfo(t *testing.T) {
	uuidUser := uuid.New()
	createAt := time.Now().UTC()

	testCases := []struct {
		name           string
		setupMocks     func(*mockUserService, *mockAuthService)
		userUUID       string
		expectedCode   int
		expectedInBody string
	}{
		{
			name: "OK",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				us.GetUserInfoFunc = func(ctx context.Context, uuidUser uuid.UUID) (domain.User, error) {
					return domain.User{
						UUID:     uuidUser,
						Login:    "anna",
						CreateAt: createAt,
					}, nil
				}
			},
			userUUID:       uuidUser.String(),
			expectedCode:   http.StatusOK,
			expectedInBody: fmt.Sprintf(`"uuid":"%s"`, uuidUser.String()),
		},
		{
			name:           "Wrong uuid format",
			setupMocks:     func(us *mockUserService, as *mockAuthService) {},
			userUUID:       "dshfauwe834",
			expectedCode:   http.StatusBadRequest,
			expectedInBody: "invalid",
		},
		{
			name: "User not found",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				us.GetUserInfoFunc = func(ctx context.Context, uuidUser uuid.UUID) (domain.User, error) {
					return domain.User{}, domain.ErrUserNotFound
				}
			},
			userUUID:       uuidUser.String(),
			expectedCode:   http.StatusNotFound,
			expectedInBody: `"user not found"`,
		},
		{
			name: "Internal Server Error",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				us.GetUserInfoFunc = func(ctx context.Context, uuidUser uuid.UUID) (domain.User, error) {
					return domain.User{}, domain.ErrContextCanceled
				}
			},
			userUUID:       uuidUser.String(),
			expectedCode:   http.StatusInternalServerError,
			expectedInBody: ErrInternalServerError.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockUS := &mockUserService{}
			mockAS := &mockAuthService{}
			tc.setupMocks(mockUS, mockAS)

			handler := &UserHandler{
				userService: mockUS,
				authService: mockAS,
			}

			mux := http.NewServeMux()
			mux.HandleFunc("/users/{uuid}", handler.handleGetUserInfo)

			reqStr := fmt.Sprintf("/users/%s", tc.userUUID)
			req := httptest.NewRequest(http.MethodGet, reqStr, nil)

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedCode {
				t.Errorf("Wait HTTP status %d, get %d. Body: %s", tc.expectedCode, rec.Code, rec.Body.String())
			}

			if tc.expectedInBody != "" && !bytes.Contains(rec.Body.Bytes(), []byte(tc.expectedInBody)) {
				t.Errorf("Wait body response to contain %q, get: %s", tc.expectedInBody, rec.Body.String())
			}
		})
	}
}

func TestHandleGetUserInfoWithAccess(t *testing.T) {
	uuidUser := uuid.New()
	createAt := time.Now().UTC()

	testCases := []struct {
		name           string
		setupMocks     func(*mockUserService)
		setupContext   func(context.Context) context.Context // Новый параметр для имитации middleware
		expectedCode   int
		expectedInBody string
	}{
		{
			name: "OK",
			setupMocks: func(us *mockUserService) {
				us.GetUserInfoFunc = func(ctx context.Context, reqUUID uuid.UUID) (domain.User, error) {
					return domain.User{
						UUID:     reqUUID,
						Login:    "anna",
						CreateAt: createAt,
					}, nil
				}
			},
			setupContext: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, userUUIDKey, uuidUser)
			},
			expectedCode:   http.StatusOK,
			expectedInBody: fmt.Sprintf(`"uuid":"%s"`, uuidUser.String()),
		},
		{
			name:       "Unauthorized - Missing UUID in context",
			setupMocks: func(us *mockUserService) {},
			setupContext: func(ctx context.Context) context.Context {
				return ctx
			},
			expectedCode:   http.StatusUnauthorized,
			expectedInBody: "need authorization",
		},
		{
			name: "Internal Server Error",
			setupMocks: func(us *mockUserService) {
				us.GetUserInfoFunc = func(ctx context.Context, reqUUID uuid.UUID) (domain.User, error) {
					return domain.User{}, domain.ErrContextCanceled
				}
			},
			setupContext: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, userUUIDKey, uuidUser)
			},
			expectedCode:   http.StatusInternalServerError,
			expectedInBody: ErrInternalServerError.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockUS := &mockUserService{}
			tc.setupMocks(mockUS)

			handler := &UserHandler{
				userService: mockUS,
			}

			mux := http.NewServeMux()
			mux.HandleFunc("/users", handler.handleGetUserInfoWithAccess)

			req := httptest.NewRequest(http.MethodGet, "/users", nil)

			ctx := tc.setupContext(req.Context())
			req = req.WithContext(ctx)

			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tc.expectedCode {
				t.Errorf("Wait HTTP status %d, get %d. Body: %s", tc.expectedCode, rec.Code, rec.Body.String())
			}

			if tc.expectedInBody != "" && !bytes.Contains(rec.Body.Bytes(), []byte(tc.expectedInBody)) {
				t.Errorf("Wait body response to contain %q, get: %s", tc.expectedInBody, rec.Body.String())
			}
		})
	}
}

func TestHandleRefreshAccessToken(t *testing.T) {
	runRefreshTokenHandlerTests(t, func(handler *UserHandler) http.HandlerFunc {
		return handler.handleRefreshAccessToken
	})
}

func TestHandleRefreshRefreshToken(t *testing.T) {
	runRefreshTokenHandlerTests(t, func(handler *UserHandler) http.HandlerFunc {
		return handler.handleRefreshRefreshToken
	})
}

func runRefreshTokenHandlerTests(t *testing.T, getHandler func(*UserHandler) http.HandlerFunc) {
	testCases := []struct {
		name           string
		authHeader     string
		setupMocks     func(*mockUserService, *mockAuthService)
		expectedCode   int
		expectedInBody string
	}{
		{
			name:       "OK",
			authHeader: "Bearer valid_token",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RefreshAccessTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{Type: "Bearer", AccessToken: "new_access", RefreshToken: "new_refresh"}, nil
				}
				as.RefreshRefreshTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{Type: "Bearer", AccessToken: "new_access", RefreshToken: "new_refresh"}, nil
				}
			},
			expectedCode:   http.StatusOK,
			expectedInBody: `"new_access"`,
		},
		{
			name:           "Unauthorized - empty header",
			authHeader:     "",
			setupMocks:     func(us *mockUserService, as *mockAuthService) {},
			expectedCode:   http.StatusUnauthorized,
			expectedInBody: "Need bearer token",
		},
		{
			name:           "Unauthorized - bad format",
			authHeader:     "Basic token",
			setupMocks:     func(us *mockUserService, as *mockAuthService) {},
			expectedCode:   http.StatusUnauthorized,
			expectedInBody: "Need bearer token",
		},
		{
			name:       "Unauthorized - invalid token",
			authHeader: "Bearer invalid_token",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RefreshAccessTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, auth.ErrInvalidToken
				}
				as.RefreshRefreshTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, auth.ErrInvalidToken
				}
			},
			expectedCode:   http.StatusUnauthorized,
			expectedInBody: auth.ErrInvalidToken.Error(),
		},
		{
			name:       "Unauthorized - expired token",
			authHeader: "Bearer expired_token",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RefreshAccessTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, auth.ErrTokenExpired
				}
				as.RefreshRefreshTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, auth.ErrTokenExpired
				}
			},
			expectedCode:   http.StatusUnauthorized,
			expectedInBody: auth.ErrTokenExpired.Error(),
		},
		{
			name:       "Internal Server Error",
			authHeader: "Bearer error_token",
			setupMocks: func(us *mockUserService, as *mockAuthService) {
				as.RefreshAccessTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, domain.ErrContextCanceled
				}
				as.RefreshRefreshTokenFunc = func(ctx context.Context, req auth.RefreshJwtRequest) (auth.JwtResponse, error) {
					return auth.JwtResponse{}, domain.ErrContextCanceled
				}
			},
			expectedCode:   http.StatusInternalServerError,
			expectedInBody: ErrInternalServerError.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mockUS := &mockUserService{}
			mockAS := &mockAuthService{}
			tc.setupMocks(mockUS, mockAS)

			handler := &UserHandler{
				userService: mockUS,
				authService: mockAS,
			}

			req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}

			rec := httptest.NewRecorder()

			targetHandler := getHandler(handler)
			targetHandler(rec, req)

			if rec.Code != tc.expectedCode {
				t.Errorf("Wait HTTP status %d, get %d. Body: %s", tc.expectedCode, rec.Code, rec.Body.String())
			}

			if tc.expectedInBody != "" && !bytes.Contains(rec.Body.Bytes(), []byte(tc.expectedInBody)) {
				t.Errorf("Wait body response to contain %q, get: %s", tc.expectedInBody, rec.Body.String())
			}
		})
	}
}
