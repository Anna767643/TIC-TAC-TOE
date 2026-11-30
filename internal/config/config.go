package config

import "time"

// Config - параметры сервера из переменных окружения (HTTP_ADDR, по умолчанию ":8080").
type Config struct {
	Addr  string
	DBDSN string

	JWTAccessSecret  string
	JWTRefreshSecret string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
}

// newConfig - задает порт
func NewConfig() *Config {
	return &Config{
		Addr:  "localhost:8081",
		DBDSN: "postgres://postgres:12345@localhost:5432/tic_tac_toe",

		JWTAccessSecret:  "dev-access-secret-key-change-me",
		JWTRefreshSecret: "dev-refresh-secret-key-change-me",
		JWTAccessTTL:     15 * time.Minute,
		JWTRefreshTTL:    7 * 24 * time.Hour,
	}
}
