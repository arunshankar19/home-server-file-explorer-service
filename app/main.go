package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/arunshankar19/home-server-common-utils/logger"
	"github.com/arunshankar19/home-server-common-utils/observability"
	fileexplorer "github.com/arunshankar19/home-server-common-utils/proto/file_explorer/gen"
	"github.com/arunshankar19/home-server-common-utils/serviceterminator"
	"github.com/arunshankar19/home-server-file-explorer-service/domain"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/config"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/database"
	"github.com/arunshankar19/home-server-file-explorer-service/internal/middlewares"
	filesGrpcHandler "github.com/arunshankar19/home-server-file-explorer-service/modules/files/delivery/grpc"
	filesHandler "github.com/arunshankar19/home-server-file-explorer-service/modules/files/delivery/http"
	filesRepo "github.com/arunshankar19/home-server-file-explorer-service/modules/files/repository/postgres"
	filesUsecase "github.com/arunshankar19/home-server-file-explorer-service/modules/files/usecase"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	serviceName = "file-explorer-service"
)

type handlers struct {
	filesHandler domain.FileHandler
}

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

	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", appConfig.GrpcApiPort))
	if err != nil {
		l.Error("failed to created listner", map[string]any{"error": err})
		panic(err)
	}

	st := serviceterminator.NewServiceTerminator(appConfig.ApiShutdownTimeoutInSeconds)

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

	grpcServer := grpc.NewServer(grpc.Creds(insecure.NewCredentials())) // update this later to be tls
	st.AddShutDownFunc("grpc api server", func(_ context.Context) error {
		grpcServer.Stop()
		return nil
	})

	// initialise tracer
	tracer := observability.NewNoopTracer()
	if appConfig.ObservabilityEnabled {
		traceShutdown, err := observability.InitTraceProvider(ctx, appConfig.TraceExpoterURL, serviceName)
		if err != nil {
			l.Error("failed to establish connection to observability trace provider",
				map[string]any{"error": err},
			)
			panic(err)
		}
		tracer = observability.NewTracer(serviceName)
		st.AddShutDownFunc("trace provider", traceShutdown)
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	filesRepository := filesRepo.NewFileRepository(db, tracer)
	filesUsecase := filesUsecase.NewFileUsecase(l, tracer, filesRepository)
	filesHandler := filesHandler.NewFileHandler(l, tracer, filesUsecase)
	filesGrpcHandler := filesGrpcHandler.NewFileGrpcHandler(l, filesUsecase)

	handlers := handlers{
		filesHandler: filesHandler,
	}

	initV1Router(r, handlers)

	srv := http.Server{
		Addr:    fmt.Sprintf(":%d", appConfig.ApiPort),
		Handler: r,
	}
	st.AddShutDownFunc("api server", srv.Shutdown)

	fileexplorer.RegisterFileExplorerServer(grpcServer, filesGrpcHandler)
	go func() {
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.Error("failed to start http api server", map[string]any{"error": err})
			panic(err)
		}
	}()

	go func() {
		err := grpcServer.Serve(lis)
		if err != nil {
			l.Error("failed to start grpc api server", map[string]any{"error": err})
			panic(err)
		}
	}()

	st.Wait()
	st.GraceFullShutDown(ctx)
}

func initV1Router(r *chi.Mux, handlers handlers) {
	apiV1Router := chi.NewRouter()

	apiV1Router.Use(middlewares.SetUserIdInCtx)

	apiV1Router.Get("/status", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		w.Write([]byte{})
	})

	apiV1Router.Get("/get-items", handlers.filesHandler.ListItems)

	r.Mount("/v1", apiV1Router)
}
