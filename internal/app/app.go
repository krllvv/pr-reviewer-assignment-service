package app

import (
	"avitotech-task-autumn2025/config"
	"avitotech-task-autumn2025/internal/handler/http/handlers"
	"avitotech-task-autumn2025/internal/repository/postgres"
	"avitotech-task-autumn2025/internal/usecase"
	"context"
	"errors"
	"fmt"
	"github.com/gorilla/mux"
	"go.uber.org/zap"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"
)

type App struct {
	config     *config.Config
	logger     *zap.Logger
	httpServer *http.Server
}

func New() (*App, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}

	cfg := config.InitConfig()

	return &App{
		config: cfg,
		logger: logger,
	}, nil
}

func (a *App) Run() error {
	defer a.logger.Sync()

	a.logger.Info("starting app...")

	db, err := postgres.CreateConnection(a.config)
	if err != nil {
		a.logger.Fatal("Database init error", zap.Error(err))
	}
	defer db.Close()
	a.logger.Info("Database connected successfully")

	teamRepo := postgres.NewTeamRepository(db)
	userRepo := postgres.NewUserRepository(db)
	prRepo := postgres.NewPullRequestRepository(db)

	teamService := usecase.NewTeamService(teamRepo, userRepo, a.logger)
	userService := usecase.NewUserService(userRepo, a.logger)
	prService := usecase.NewPullRequestService(prRepo, userRepo, teamRepo, a.logger)

	teamHandler := handlers.NewTeamHandler(teamService)
	userHandler := handlers.NewUserHandler(userService)
	prHandler := handlers.NewPullRequestHandler(prService)

	router := setupRouter(teamHandler, userHandler, prHandler)

	a.httpServer = &http.Server{
		Addr:         ":" + a.config.ServerPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		a.logger.Info("starting http server on port " + a.config.ServerPort)
		if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("Server failed to start")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	a.logger.Info("shutting down server...")

	return a.shutdown()
}

func (a *App) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown server: %w", err)
	}

	a.logger.Info("server stopped gracefully")
	return nil
}

func setupRouter(teamHandler *handlers.TeamHandler, userHandler *handlers.UserHandler, prHandler *handlers.PullRequestHandler) *mux.Router {
	r := mux.NewRouter()

	api := r.PathPrefix("").Subrouter()

	api.HandleFunc("/team/add", teamHandler.AddTeam).Methods(http.MethodPost)
	api.HandleFunc("/team/get", teamHandler.GetTeam).Methods(http.MethodGet)

	api.HandleFunc("/users/setIsActive", userHandler.SetIsActive).Methods(http.MethodPost)
	api.HandleFunc("/users/getReview", userHandler.GetReview).Methods(http.MethodGet)

	api.HandleFunc("/pullRequest/create", prHandler.CreatePR).Methods(http.MethodPost)
	api.HandleFunc("/pullRequest/merge", prHandler.MergePR).Methods(http.MethodPost)
	api.HandleFunc("/pullRequest/reassign", prHandler.ReassignPR).Methods(http.MethodPost)

	return r
}
