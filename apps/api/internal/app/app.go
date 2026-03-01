package app

import (
	"fmt"
	"log/slog"
	"net/http"

	"botop/apps/api/internal/config"
	"botop/apps/api/internal/handler"
	apphttp "botop/apps/api/internal/infra/http"
	"botop/apps/api/internal/infrastructure/db"
	"botop/apps/api/internal/infrastructure/llm"
	"botop/apps/api/internal/infrastructure/logger"
	sqliterepo "botop/apps/api/internal/infrastructure/repository"
	"botop/apps/api/internal/service"
)

type App struct {
	server *http.Server
	logger *slog.Logger
}

func New() (*App, error) {
	cfg := config.Load()

	log := logger.NewLogger(cfg.LogLevel)
	slog.SetDefault(log) // Set as global default logger
	log.Info("initializing application", slog.String("log_level", cfg.LogLevel))

	database, err := db.OpenSQLite(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	log.Info("database opened", slog.String("path", cfg.DBPath))

	goalRepo := sqliterepo.NewGoalSQLiteRepository(database)
	if err := goalRepo.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}
	assessmentRepo := sqliterepo.NewAssessmentSQLiteRepository(database)
	if err := assessmentRepo.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("auto migrate assessment: %w", err)
	}
	settingsRepo := sqliterepo.NewLLMSettingsSQLiteRepository(database)
	if err := settingsRepo.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("auto migrate settings: %w", err)
	}
	log.Info("database migrations completed")

	llmGenerator := llm.NewGenerator()

	goalSvc := service.NewGoalService(goalRepo)
	settingsSvc := service.NewSettingsService(settingsRepo, llmGenerator)
	assessmentSvc := service.NewAssessmentService(assessmentRepo, assessmentRepo, assessmentRepo, settingsRepo, llmGenerator)

	goalHandler := handler.NewGoalHandler(goalSvc)
	settingsHandler := handler.NewSettingsHandler(settingsSvc)
	assessmentHandler := handler.NewAssessmentHandler(assessmentSvc)
	router := apphttp.NewRouter(goalHandler, assessmentHandler, settingsHandler)

	server := &http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	log.Info("server configured", slog.String("addr", cfg.Addr))
	return &App{server: server, logger: log}, nil
}

func (a *App) Run() error {
	a.logger.Info("starting server", slog.String("addr", a.server.Addr))
	return a.server.ListenAndServe()
}
