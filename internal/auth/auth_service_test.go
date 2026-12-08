package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Anna767643/tic-tac-toe/internal/domain"

	"github.com/google/uuid"
)

type mockUserService struct {
	RegisterFunc      func(ctx context.Context, req domain.SignUpRequest) (domain.User, error)
	LogInFunc         func(ctx context.Context, req domain.SignUpRequest) (domain.User, error)
	UpdateVersionFunc func(ctx context.Context, uuidUser uuid.UUID) (int, error)
	GetLeadersFunc    func(ctx context.Context, n int) ([]domain.Leader, error)
}

func (m *mockUserService) Register(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
	return m.RegisterFunc(ctx, req)
}

func (m *mockUserService) LogIn(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
	return m.LogInFunc(ctx, req)
}

func (m *mockUserService) GetUserInfo(ctx context.Context, uuidUser uuid.UUID) (domain.User, error) {
	return domain.User{}, nil
}

func (m *mockUserService) UpdateVersion(ctx context.Context, uuidUser uuid.UUID) (int, error) {
	return m.UpdateVersionFunc(ctx, uuidUser)
}

type mockJwtProvider struct {
	GenerateAccessTokenFunc  func(user *domain.User) (string, error)
	GenerateRefreshTokenFunc func(user *domain.User) (string, error)
	ValidateRefreshTokenFunc func(tokenString string) (*Claims, error)
}

func (m *mockJwtProvider) GenerateAccessToken(user *domain.User) (string, error) {
	return m.GenerateAccessTokenFunc(user)
}

func (m *mockJwtProvider) GenerateRefreshToken(user *domain.User) (string, error) {
	return m.GenerateRefreshTokenFunc(user)
}

func (m *mockJwtProvider) ValidateAccessToken(tokenString string) (uuid.UUID, error) {
	return uuid.UUID{}, nil
}

func (m *mockJwtProvider) ValidateRefreshToken(tokenString string) (*Claims, error) {
	return m.ValidateRefreshTokenFunc(tokenString)
}

func (m *mockJwtProvider) GetUserIDFromToken(tokenString string) (uuid.UUID, error) {
	return uuid.Nil, nil
}

func (m *mockUserService) GetLeaders(ctx context.Context, n int) ([]domain.Leader, error) {
	return m.GetLeadersFunc(ctx, n)
}
func TestRegister(t *testing.T) {
	uuidUser := uuid.New()
	testCases := []struct {
		testName    string
		setupMock   func(*mockUserService)
		req         JwtRequest
		expectedErr error
	}{
		{
			testName: "OK",
			setupMock: func(m *mockUserService) {
				m.RegisterFunc = func(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
					return domain.User{UUID: uuidUser, Login: req.Login}, nil
				}
			},
			req:         JwtRequest{Login: "test", Password: "123"},
			expectedErr: nil,
		},
		{
			testName: "Error Register",
			setupMock: func(m *mockUserService) {
				m.RegisterFunc = func(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
					return domain.User{}, domain.ErrLoginIncorrect
				}
			},
			req:         JwtRequest{Login: "test", Password: "123"},
			expectedErr: domain.ErrLoginIncorrect,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			mockUserSvc := &mockUserService{}
			tc.setupMock(mockUserSvc)

			authService := NewAuthServiceImpl(mockUserSvc, &mockJwtProvider{})
			_, err := authService.Register(ctx, tc.req)

			if tc.expectedErr != nil {
				if !errors.Is(err, tc.expectedErr) && err.Error() != tc.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tc.expectedErr, err)
				}
			} else if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestLogIn(t *testing.T) {
	uuidUser := uuid.New()
	testCases := []struct {
		testName    string
		setupMock   func(*mockUserService, *mockJwtProvider)
		req         JwtRequest
		expectedErr error
	}{
		{
			testName: "OK",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				u.LogInFunc = func(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
					return domain.User{UUID: uuidUser, Login: req.Login}, nil
				}
				j.GenerateAccessTokenFunc = func(user *domain.User) (string, error) {
					return "access_token", nil
				}
				j.GenerateRefreshTokenFunc = func(user *domain.User) (string, error) {
					return "refresh_token", nil
				}
			},
			req:         JwtRequest{Login: "test", Password: "123"},
			expectedErr: nil,
		},
		{
			testName: "Error LogIn",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				u.LogInFunc = func(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
					return domain.User{}, domain.ErrLoginOrPasswordIncorrect
				}
			},
			req:         JwtRequest{Login: "test", Password: "wrong"},
			expectedErr: domain.ErrLoginOrPasswordIncorrect,
		},
		{
			testName: "Error GenerateAccessToken",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				u.LogInFunc = func(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
					return domain.User{UUID: uuidUser}, nil
				}
				j.GenerateAccessTokenFunc = func(user *domain.User) (string, error) {
					return "", errors.New("generate access error")
				}
			},
			req:         JwtRequest{Login: "test", Password: "123"},
			expectedErr: errors.New("generate access error"),
		},
		{
			testName: "Error GenerateRefreshToken",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				u.LogInFunc = func(ctx context.Context, req domain.SignUpRequest) (domain.User, error) {
					return domain.User{UUID: uuidUser}, nil
				}
				j.GenerateAccessTokenFunc = func(user *domain.User) (string, error) {
					return "access_token", nil
				}
				j.GenerateRefreshTokenFunc = func(user *domain.User) (string, error) {
					return "", errors.New("generate refresh error")
				}
			},
			req:         JwtRequest{Login: "test", Password: "123"},
			expectedErr: errors.New("generate refresh error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			mockUserSvc := &mockUserService{}
			mockJwt := &mockJwtProvider{}
			tc.setupMock(mockUserSvc, mockJwt)

			authService := NewAuthServiceImpl(mockUserSvc, mockJwt)
			_, err := authService.LogIn(ctx, tc.req)

			if tc.expectedErr != nil {
				if !errors.Is(err, tc.expectedErr) && err.Error() != tc.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tc.expectedErr, err)
				}
			} else if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestRefreshAccessToken(t *testing.T) {
	runRefreshTokenTests(t, func(ctx context.Context, authService *AuthServiceImpl, req RefreshJwtRequest) (JwtResponse, error) {
		return authService.RefreshAccessToken(ctx, req)
	})
}

func TestRefreshRefreshToken(t *testing.T) {
	runRefreshTokenTests(t, func(ctx context.Context, authService *AuthServiceImpl, req RefreshJwtRequest) (JwtResponse, error) {
		return authService.RefreshRefreshToken(ctx, req)
	})
}

func runRefreshTokenTests(t *testing.T, executeFunc func(context.Context, *AuthServiceImpl, RefreshJwtRequest) (JwtResponse, error)) {
	uuidUser := uuid.New()
	testCases := []struct {
		testName    string
		setupMock   func(*mockUserService, *mockJwtProvider)
		req         RefreshJwtRequest
		expectedErr error
	}{
		{
			testName: "OK",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return &Claims{UserUUID: uuidUser, TokenVersion: 1}, nil
				}
				u.UpdateVersionFunc = func(ctx context.Context, uuidUser uuid.UUID) (int, error) {
					return 2, nil
				}
				j.GenerateAccessTokenFunc = func(user *domain.User) (string, error) {
					return "new_access", nil
				}
				j.GenerateRefreshTokenFunc = func(user *domain.User) (string, error) {
					return "new_refresh", nil
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "valid_token"},
			expectedErr: nil,
		},
		{
			testName: "Error ValidateRefreshToken",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return nil, errors.New("invalid token signature")
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "invalid_token"},
			expectedErr: ErrInvalidToken,
		},
		{
			testName: "Error UpdateVersion UserNotFound",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return &Claims{UserUUID: uuidUser, TokenVersion: 1}, nil
				}
				u.UpdateVersionFunc = func(ctx context.Context, uuidUser uuid.UUID) (int, error) {
					return 0, domain.ErrUserNotFound
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "valid_token"},
			expectedErr: ErrInvalidToken,
		},
		{
			testName: "Error UpdateVersion Other",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return &Claims{UserUUID: uuidUser, TokenVersion: 1}, nil
				}
				u.UpdateVersionFunc = func(ctx context.Context, uuidUser uuid.UUID) (int, error) {
					return 0, errors.New("db error")
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "valid_token"},
			expectedErr: errors.New("db error"),
		},
		{
			testName: "Error TokenVersionMismatch",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return &Claims{UserUUID: uuidUser, TokenVersion: 1}, nil
				}
				u.UpdateVersionFunc = func(ctx context.Context, uuidUser uuid.UUID) (int, error) {
					return 3, nil
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "valid_token"},
			expectedErr: ErrInvalidToken,
		},
		{
			testName: "Error GenerateAccessToken",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return &Claims{UserUUID: uuidUser, TokenVersion: 1}, nil
				}
				u.UpdateVersionFunc = func(ctx context.Context, uuidUser uuid.UUID) (int, error) {
					return 2, nil
				}
				j.GenerateAccessTokenFunc = func(user *domain.User) (string, error) {
					return "", errors.New("generate access error")
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "valid_token"},
			expectedErr: errors.New("generate access error"),
		},
		{
			testName: "Error GenerateRefreshToken",
			setupMock: func(u *mockUserService, j *mockJwtProvider) {
				j.ValidateRefreshTokenFunc = func(tokenString string) (*Claims, error) {
					return &Claims{UserUUID: uuidUser, TokenVersion: 1}, nil
				}
				u.UpdateVersionFunc = func(ctx context.Context, uuidUser uuid.UUID) (int, error) {
					return 2, nil
				}
				j.GenerateAccessTokenFunc = func(user *domain.User) (string, error) {
					return "new_access", nil
				}
				j.GenerateRefreshTokenFunc = func(user *domain.User) (string, error) {
					return "", errors.New("generate refresh error")
				}
			},
			req:         RefreshJwtRequest{RefreshToken: "valid_token"},
			expectedErr: errors.New("generate refresh error"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			mockUserSvc := &mockUserService{}
			mockJwt := &mockJwtProvider{}
			tc.setupMock(mockUserSvc, mockJwt)

			authService := AuthServiceImpl{
				userService: mockUserSvc,
				jwtProvider: mockJwt,
			}
			_, err := executeFunc(ctx, &authService, tc.req)

			if tc.expectedErr != nil {
				if !errors.Is(err, tc.expectedErr) && err.Error() != tc.expectedErr.Error() {
					t.Errorf("expected error %v, got %v", tc.expectedErr, err)
				}
			} else if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}
