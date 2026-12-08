package di

import (
	"github.com/Anna767643/tic-tac-toe/internal/auth"
	"github.com/Anna767643/tic-tac-toe/internal/config"
	"github.com/Anna767643/tic-tac-toe/internal/datasource"
	"github.com/Anna767643/tic-tac-toe/internal/domain"
	"github.com/Anna767643/tic-tac-toe/internal/web"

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
