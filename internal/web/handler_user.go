package web

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Anna767643/tic-tac-toe/internal/auth"
	"github.com/Anna767643/tic-tac-toe/internal/domain"
	"log"
	"net/http"
	"strings"
)

var (
	ErrInternalServerError = errors.New("internal server error")
)

// NewUserHandler - конструктор для di
func NewUserHandler(userService domain.UserService, authService auth.AuthService) *UserHandler {
	return &UserHandler{
		userService: userService,
		authService: authService,
	}
}

// UserHandler - HTTP-обработчик
type UserHandler struct {
	userService domain.UserService
	authService auth.AuthService
}

/*
HandleCreateUser - Хэндел для регистрация нового пользователя

Method POST /users
JSON в теле запроса: login и passwort

Ответ:
Успешно
Status code:
- 201 Created
JSON, представляющий созданного пользователя, в теле ответа

Ошибка
Status code:
- 400 Bad Request
- 409 Conflict
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleUsersCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var jwtRequest auth.JwtRequest

	if err := json.NewDecoder(r.Body).Decode(&jwtRequest); err != nil {
		writeError(w, http.StatusBadRequest, "wrong body, need login and password in json, error: "+err.Error())
		return
	}

	if jwtRequest.Login == "" || jwtRequest.Password == "" {
		writeError(w, http.StatusBadRequest, "wrong body, login or password not be empty")
		return
	}

	// В зависимости от ошибки - разные ответы, либо Conflict, либо Internal Server Error
	user, err := u.authService.Register(ctx, jwtRequest)
	if err == domain.ErrLoginIncorrect {
		writeError(w, http.StatusConflict, err.Error())
		return
	} else if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
		return
	}

	userDTO := toUserDTO(user)
	writeJSON(w, http.StatusCreated, userDTO)
}

/*
handleSessionCreate - создание сессии (отправка токенов)

Method POST /auth
в Header логин и пароль в виде base64(login:password)

Ответ:
Успешно
Status code:
- 200
JSON, JwtResponse (тип авторизации, access и refresh токены)

Ошибка
Status code:
- 400 Bad Request - не передан логин и пароль
- 401 Unauthorized - не верный логин или пароль
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var jwtRequest auth.JwtRequest

	if err := json.NewDecoder(r.Body).Decode(&jwtRequest); err != nil {
		writeError(w, http.StatusBadRequest, "wrong body, need login and password in json, error: "+err.Error())
		return
	}

	if jwtRequest.Login == "" || jwtRequest.Password == "" {
		writeError(w, http.StatusBadRequest, "wrong body, login or password not be empty")
		return
	}

	jwtResponse, err := u.authService.LogIn(ctx, jwtRequest)
	if err == domain.ErrLoginOrPasswordIncorrect {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	} else if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
		return
	}

	writeJSON(w, http.StatusOK, jwtResponse)
}

/*
handleRefreshAccessToken - обновление access токена
Method POST /auth/access

Ответ:
Успешно
Status code:
- 200 OK
JSON, представляющий информацию о типе токена и токины, в теле ответа

Ошибка
Status code:
- 401 Unauthorized - нет токена, он невалиден или истек срок
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleRefreshAccessToken(w http.ResponseWriter, r *http.Request) {
	u.handleRefresh(w, r, u.authService.RefreshAccessToken)
}

/*
handleRefreshRefreshToken - обновление refresh токена
Method POST /auth/refresh

Ответ:
Успешно
Status code:
- 200 OK
JSON, представляющий информацию о типе токена и токины, в теле ответа

Ошибка
Status code:
- 401 Unauthorized - нет токена, он невалиден или истек срок
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleRefreshRefreshToken(w http.ResponseWriter, r *http.Request) {
	u.handleRefresh(w, r, u.authService.RefreshRefreshToken)
}

// handleRefresh - общая логика для обоих хендлеров обновления токенов
func (u *UserHandler) handleRefresh(
	w http.ResponseWriter,
	r *http.Request,
	refreshFunc func(ctx context.Context, refreshJwtRequest auth.RefreshJwtRequest) (auth.JwtResponse, error),
) {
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

	refreshJwtRequest := auth.RefreshJwtRequest{
		RefreshToken: parts[1],
	}

	jwtResponse, err := refreshFunc(ctx, refreshJwtRequest)
	if err != nil {
		if errors.Is(err, auth.ErrUnexpectedSigningMethod) ||
			errors.Is(err, auth.ErrTokenExpired) ||
			errors.Is(err, auth.ErrInvalidToken) {
			writeError(w, http.StatusUnauthorized, err.Error())
			return
		}
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
		return
	}

	writeJSON(w, http.StatusOK, jwtResponse)
}

/*
handleGetUserInfo - получение информации о пользователе по UUID
Method GET /users/{uuid}

Ответ:
Успешно
Status code:
- 200 OK
JSON, представляющий информацию о пользователе, в теле ответа

Ошибка
Status code:
- 400 Bad Request
- 404 Not Found
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleGetUserInfo(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	userId := r.PathValue("uuid")

	uuidUser, err := toUUID(userId)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := u.userService.GetUserInfo(ctx, uuidUser)

	if errors.Is(err, domain.ErrUserNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	} else if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
		return
	}

	userDTO := toUserDTO(user)
	writeJSON(w, http.StatusOK, userDTO)
}

/*
handleGetUserInfoWithAccess - получение информации о пользователе по access
Method GET /users

Ответ:
Успешно
Status code:
- 200 OK
JSON, представляющий информацию о пользователе, в теле ответа

Ошибка
Status code:
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleGetUserInfoWithAccess(w http.ResponseWriter, r *http.Request) {
	ctx, uuidUser, err := getUUIDUser(w, r)
	if err != nil {
		return
	}

	user, err := u.userService.GetUserInfo(ctx, uuidUser)
	if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
		return
	}

	userDTO := toUserDTO(user)
	writeJSON(w, http.StatusOK, userDTO)
}

/*
handleGetLeaders - получение информации о лидерах игры
Method GET /users/leaders

Ответ:
Успешно
Status code:
- 200 OK
JSON, представляющий информацию о лидерах, в теле ответа

Ошибка
Status code:
- 400 Bad Request
- 500 Internal Server Error
JSON, описание ошибки
*/
func (u *UserHandler) handleGetLeaders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var req reqLeaders
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "wrong body, need param count, error: "+err.Error())
		return
	}

	if req.Count == nil {
		writeError(w, http.StatusBadRequest, "missing required field: count")
		return
	}

	leaders, err := u.userService.GetLeaders(ctx, *req.Count)

	if err != nil {
		log.Printf("ERROR: %v", err)
		writeError(w, http.StatusInternalServerError, ErrInternalServerError.Error())
		return
	}

	writeJSON(w, http.StatusOK, leaders)
}
