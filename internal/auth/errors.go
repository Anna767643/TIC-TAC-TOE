package auth

import (
	"errors"
)

var (
	ErrTokenExpired            = errors.New("token expired")             // у токена истек срок
	ErrInvalidToken            = errors.New("invalid token")             // невалидный токен
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method") // невалидная подпись у токена
)
