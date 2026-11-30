package di

import (
	"src/internal/auth"
	"src/internal/config"
	"src/internal/datasource"
	"src/internal/domain"
	"src/internal/web"

	"go.uber.org/fx"
)

// Module - полный граф зависимостей приложения
var Module = fx.Options(
	fx.Provide(
		config.NewConfig,
		func(cfg *config.Config) string {
			return cfg.DBDSN
		},
		datasource.NewDBPool,
		datasource.NewGameRepository,
		datasource.NewUserRepository,
		domain.NewGameService,
		domain.NewUserService,
		auth.NewJwtProvider,
		auth.NewAuthServiceImpl,
		web.NewGameHandler,
		web.NewUserHandler,
		web.NewUserAuthenticator,
		newMux,
		newServer,
	),
	fx.Invoke(runServer),
)
