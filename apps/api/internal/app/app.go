package app

import (
	"fmt"
	"net/http"

	"botop/apps/api/internal/config"
	"botop/apps/api/internal/handler"
	apphttp "botop/apps/api/internal/infra/http"
	"botop/apps/api/internal/infrastructure/db"
	"botop/apps/api/internal/infrastructure/llm"
	sqliterepo "botop/apps/api/internal/infrastructure/repository"
	"botop/apps/api/internal/service"
)

type App struct {
	server *http.Server
}

func New() (*App, error) {
	cfg := config.Load()

	database, err := db.OpenSQLite(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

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

	return &App{server: server}, nil
}

func (a *App) Run() error {
	return a.server.ListenAndServe()
}
