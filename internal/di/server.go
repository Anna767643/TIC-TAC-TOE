package di

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/Anna767643/tic-tac-toe/internal/config"
	"github.com/Anna767643/tic-tac-toe/internal/datasource"
	"github.com/Anna767643/tic-tac-toe/internal/web"
	"github.com/rs/cors"

	"go.uber.org/fx"
)

// newMux - создает новый мультиплексор и регистрирует маршруты
func newMux(handlerGame *web.GameHandler, handlerUser *web.UserHandler, auth *web.UserAuthenticator) *http.ServeMux {
	mux := http.NewServeMux()
	handlerGame.Register(mux, auth, handlerUser)
	return mux
}

// newServer - задает данные сервера
func newServer(cfg *config.Config, mux *http.ServeMux) *http.Server {
	// Настройка CORS
	corsMiddleware := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8080"}, // Порт Swagger UI
		AllowedMethods:   []string{"GET", "POST", "PATCH", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	handler := corsMiddleware.Handler(mux)

	return &http.Server{
		Addr:         cfg.Addr,
		Handler:      handler,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
}

// runServer подключает сервер к жизненному циклу fx:
// OnStart - net.Listen + Serve в горутине, OnStop - Shutdown(ctx)
func runServer(lc fx.Lifecycle, srv *http.Server, db *datasource.DBPool) {
	lc.Append(fx.Hook{
		// OnStart выполняется при запуске приложения
		OnStart: func(ctx context.Context) error {
			if err := datasource.CreateTableUsers(ctx, db.GetPool()); err != nil {
				log.Fatalf("Failed to create users table: %v", err)
			}
			if err := datasource.CreateTableGames(ctx, db.GetPool()); err != nil {
				log.Fatalf("Failed to create games table: %v", err)
			}
			log.Printf("Starting HTTP server on %s", srv.Addr)
			// Запускаем сервер в отдельной горутине, чтобы не блокировать старт fx
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Printf("HTTP server ListenAndServe error: %v", err)
				}
			}()
			return nil
		},

		// OnStop выполняется при завершении приложения (например, по SIGTERM)
		OnStop: func(ctx context.Context) error {
			log.Println("Shutting down HTTP server...")
			// Graceful shutdown: дает 5 секунд на завершение текущих запросов
			shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			err := srv.Shutdown(shutdownCtx)

			db.Close()
			return err
		},
	})
}
