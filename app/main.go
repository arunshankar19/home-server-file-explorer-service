package main

import (
	"context"
	"log"
	"net/http"

	"github.com/arunshankar19/home-server-common-utils/logger"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/config"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/database"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func main() {
	ctx := context.Background()

	l, err := logger.NewLogger()
	if err != nil {
		log.Println("failed to initialize logger with error", err)
		panic(err)
	}

	appConfig, err := config.NewAppConfig()
	if err != nil {
		l.Error("failed to get all required envs", map[string]any{
			"error": err,
		})
		panic(err)
	}

	l.Info("application configs read successfully", map[string]any{
		"appConfig": appConfig,
	})

	dbHost := database.WithHost(appConfig.PostgresHost)
	dbUser := database.WithUser(appConfig.PostgresUser)
	dbPassword := database.WithPassword(appConfig.PostgresPassword)
	dbName := database.WithDBName(appConfig.PostgresDBName)
	dbSearchPath := database.WithSearchPath(appConfig.PostgresSearchPath)
	dbPort := database.WithPort(appConfig.PostgresPort)
	dbSSLMode := database.WithSslMode(appConfig.PostgresSSLMode)

	db, err := database.NewPostgresDB(
		ctx,
		dbHost,
		dbUser,
		dbPassword,
		dbName,
		dbSearchPath,
		dbPort,
		dbSSLMode,
	)
	if err != nil {
		l.Error("failed to connect to db", map[string]any{"error": err})
		panic(err)
	}
	err = db.Ping(ctx)
	if err != nil {
		l.Error("failed to ping db", map[string]any{"error": err})
		panic(err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	initV1Router(r)

	srv := http.Server{
		Addr:    ":8002",
		Handler: r,
	}

	srv.ListenAndServe()
}

func initV1Router(r *chi.Mux) {
	apiV1Router := chi.NewRouter()

	apiV1Router.Get("/status", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		w.Write([]byte{})
	})

	r.Mount("/v1", apiV1Router)
}
