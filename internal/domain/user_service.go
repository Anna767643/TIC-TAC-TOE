package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

/*
Register - регистрирует нового пользователя
возвращает факт успешной регистрации
Ошибки:
ErrContextCanceled
"domain: faled to generate password hash %w"
ErrLoginIncorrect
"repository: insert user with %s: %w"
"repository: select user with %s: %w"
"domain: faled to get user %w"
*/
func (u *userService) Register(ctx context.Context, signUpRequest SignUpRequest) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, ErrContextCanceled
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(signUpRequest.Password), 10)
	if err != nil {
		return User{}, fmt.Errorf("domain: faled to generate password hash %w", err)
	}

	user := User{
		UUID:         uuid.New(),
		Login:        signUpRequest.Login,
		PasswordHash: string(passwordHash),
		TokenVersion: 1,
		CreateAt:     time.Now(),
	}

	if err := u.repo.Save(ctx, user); err != nil {
		return User{}, err
	}

	user, err = u.repo.Get(ctx, signUpRequest.Login, uuid.UUID{})
	if err != nil {
		if err == ErrUserNotFound {
			return User{}, fmt.Errorf("domain: faled to get user %w", err)

		}
		return User{}, err
	}

	user.PasswordHash = ""

	return user, nil
}

/*
LogIn - авторизирует пользователя
возвращает UUIDпользователя
Ошибки:
ErrContextCanceled
ErrLoginOrPasswordIncorrect
"repository: select user with %s: %w"
*/
func (u *userService) LogIn(ctx context.Context, signUpRequest SignUpRequest) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, ErrContextCanceled
	}

	user, err := u.repo.Get(ctx, signUpRequest.Login, uuid.UUID{})
	if err != nil {
		if err == ErrUserNotFound {
			return User{}, ErrLoginOrPasswordIncorrect
		}
		return User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(signUpRequest.Password)); err != nil {
		return User{}, ErrLoginOrPasswordIncorrect
	}

	return user, nil
}

/*
GetUserInfo - получение информации о пользователе по UUID пользователя
Возвращает информацию о пользователе
Ошибки:
ErrContextCanceled
ErrUserNotFound
"repository: select user with %s: %w"
*/
func (u *userService) GetUserInfo(ctx context.Context, uuidUser uuid.UUID) (User, error) {
	if err := ctx.Err(); err != nil {
		return User{}, ErrContextCanceled
	}

	user, err := u.repo.Get(ctx, "", uuidUser)
	if err != nil {
		return User{}, err
	}

	user.PasswordHash = ""
	return user, nil
}

/*
UpdateVersion - обновляет версию токена и возвращает значение токена
Ошибки:
ErrContextCanceled
ErrUserNotFound
"repository: update version in user %s: %w"
*/
func (u *userService) UpdateVersion(ctx context.Context, uuidUser uuid.UUID) (int, error) {
	return u.repo.UpdateVersion(ctx, uuidUser)
}

/*
GetLeaders - получение соотношение количества выигранных игр к поражениям и ничьим для каждого пользователя
Ошибки:
ErrContextCanceled
"repository: select leaders %s: %w"
*/
func (u *userService) GetLeaders(ctx context.Context, n int) ([]Leader, error) {
	return u.repo.GetLeaders(ctx, n)
}
