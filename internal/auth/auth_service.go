package auth

import (
	"context"
	"github.com/Anna767643/tic-tac-toe/internal/domain"
)

// AuthService - сервис авторизации
type AuthService interface {
	/*
		Register - регистрирует нового пользователя
		возвращает информацию о новом пользователе
		Ошибки:
		ErrLoginIncorrect
		и другие ошибки сервера
	*/
	Register(ctx context.Context, jwtRequest JwtRequest) (domain.User, error)

	/*
		LogIn - авторизация пользователя
		возвращает access и refresh токены
		Ошибки:
		ErrLoginOrPasswordIncorrect
		и другие ошибки сервера
	*/
	LogIn(ctx context.Context, jwtRequest JwtRequest) (JwtResponse, error)

	/*
		RefreshAccessToken - генерация нового access токена
		возвращает access и refresh токены
		ErrUnexpectedSigningMethod
		ErrTokenExpired
		ErrInvalidToken
		и другие ошибки сервера
	*/
	RefreshAccessToken(ctx context.Context, refreshJwtRequest RefreshJwtRequest) (JwtResponse, error)

	/*
		RefreshAccessToken - генерация нового refresh токена
		возвращает access и refresh токены
		ErrUnexpectedSigningMethod
		ErrTokenExpired
		ErrInvalidToken
		и другие ошибки сервера
	*/
	RefreshRefreshToken(ctx context.Context, refreshJwtRequest RefreshJwtRequest) (JwtResponse, error)
}

// AuthService - управляет процессами аутентификации
type AuthServiceImpl struct {
	userService domain.UserService
	jwtProvider JwtProvider
}

// NewAuthService - конструктор для di
func NewAuthServiceImpl(userService domain.UserService, jwtProvider JwtProvider) AuthService {
	return &AuthServiceImpl{
		userService: userService,
		jwtProvider: jwtProvider,
	}
}

func (a *AuthServiceImpl) Register(ctx context.Context, jwtRequest JwtRequest) (domain.User, error) {
	signUpRequest := domain.SignUpRequest{
		Login:    jwtRequest.Login,
		Password: jwtRequest.Password,
	}
	return a.userService.Register(ctx, signUpRequest)
}

func (a *AuthServiceImpl) LogIn(ctx context.Context, jwtRequest JwtRequest) (JwtResponse, error) {
	signUpRequest := domain.SignUpRequest{
		Login:    jwtRequest.Login,
		Password: jwtRequest.Password,
	}

	user, err := a.userService.LogIn(ctx, signUpRequest)
	if err != nil {
		return JwtResponse{}, err
	}

	accessToken, err := a.jwtProvider.GenerateAccessToken(&user)
	if err != nil {
		return JwtResponse{}, err
	}

	refreshToken, err := a.jwtProvider.GenerateRefreshToken(&user)
	if err != nil {
		return JwtResponse{}, err
	}

	return JwtResponse{
		Type:         "Bearer",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *AuthServiceImpl) RefreshAccessToken(ctx context.Context, refreshJwtRequest RefreshJwtRequest) (JwtResponse, error) {
	return a.generateTokens(ctx, refreshJwtRequest)
}

func (a *AuthServiceImpl) RefreshRefreshToken(ctx context.Context, refreshJwtRequest RefreshJwtRequest) (JwtResponse, error) {
	return a.generateTokens(ctx, refreshJwtRequest)
}

func (a *AuthServiceImpl) generateTokens(ctx context.Context, refreshJwtRequest RefreshJwtRequest) (JwtResponse, error) {
	claims, err := a.jwtProvider.ValidateRefreshToken(refreshJwtRequest.RefreshToken)
	if err != nil {
		return JwtResponse{}, ErrInvalidToken
	}

	version, err := a.userService.UpdateVersion(ctx, claims.UserUUID)
	if err == domain.ErrUserNotFound {
		return JwtResponse{}, ErrInvalidToken
	} else if err != nil {
		return JwtResponse{}, err
	}

	if claims.TokenVersion != (version - 1) {
		return JwtResponse{}, ErrInvalidToken
	}

	user := domain.User{
		UUID:         claims.UserUUID,
		TokenVersion: version,
	}

	accessToken, err := a.jwtProvider.GenerateAccessToken(&user)
	if err != nil {
		return JwtResponse{}, err
	}

	refreshToken, err := a.jwtProvider.GenerateRefreshToken(&user)
	if err != nil {
		return JwtResponse{}, err
	}

	return JwtResponse{
		Type:         "Bearer",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
