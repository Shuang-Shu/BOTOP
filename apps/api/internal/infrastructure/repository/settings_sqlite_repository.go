package repository

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"botop/apps/api/internal/domain"
	repoif "botop/apps/api/internal/repository"
	"gorm.io/gorm"
)

type llmSettingsModel struct {
	ID           uint64 `gorm:"primaryKey"`
	Provider     string `gorm:"size:32;not null"`
	Model        string `gorm:"size:128;not null"`
	APIKey       string `gorm:"size:512;not null"`
	BaseURL      string `gorm:"size:512;not null"`
	Temperature  float64
	TopP         float64
	MaxTokens    int
	SystemPrompt string `gorm:"type:text"`
	UpdatedAt    time.Time
	CreatedAt    time.Time
}

func (llmSettingsModel) TableName() string {
	return "llm_settings"
}

type LLMSettingsSQLiteRepository struct {
	db *gorm.DB
}

func NewLLMSettingsSQLiteRepository(db *gorm.DB) *LLMSettingsSQLiteRepository {
	return &LLMSettingsSQLiteRepository{db: db}
}

func (r *LLMSettingsSQLiteRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&llmSettingsModel{})
}

var _ repoif.LLMSettingsRepository = (*LLMSettingsSQLiteRepository)(nil)

func (r *LLMSettingsSQLiteRepository) Get(ctx context.Context) (domain.LLMSettings, error) {
	var row llmSettingsModel
	if err := r.db.WithContext(ctx).First(&row, "id = 1").Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return defaultSettingsFromEnv(), nil
		}
		return domain.LLMSettings{}, err
	}
	settings := toLLMSettingsDomain(row)
	envDefaults := defaultSettingsFromEnv()
	if strings.TrimSpace(settings.Model) == "" && strings.TrimSpace(envDefaults.Model) != "" {
		settings.Model = envDefaults.Model
	}
	if strings.TrimSpace(settings.APIKey) == "" && strings.TrimSpace(envDefaults.APIKey) != "" {
		settings.APIKey = envDefaults.APIKey
	}
	if strings.TrimSpace(settings.BaseURL) == "" {
		settings.BaseURL = envDefaults.BaseURL
	}
	if settings.Provider == "" {
		settings.Provider = envDefaults.Provider
	}
	return settings, nil
}

func (r *LLMSettingsSQLiteRepository) Upsert(ctx context.Context, settings domain.LLMSettings) (domain.LLMSettings, error) {
	row := llmSettingsModel{
		ID:           1,
		Provider:     string(settings.Provider),
		Model:        settings.Model,
		APIKey:       settings.APIKey,
		BaseURL:      settings.BaseURL,
		Temperature:  settings.Temperature,
		TopP:         settings.TopP,
		MaxTokens:    settings.MaxTokens,
		SystemPrompt: settings.SystemPrompt,
		UpdatedAt:    time.Now(),
	}
	if err := r.db.WithContext(ctx).Save(&row).Error; err != nil {
		return domain.LLMSettings{}, err
	}
	return toLLMSettingsDomain(row), nil
}

func toLLMSettingsDomain(row llmSettingsModel) domain.LLMSettings {
	return domain.LLMSettings{
		Provider:         domain.LLMProvider(row.Provider),
		Model:            row.Model,
		APIKey:           row.APIKey,
		APIKeyConfigured: strings.TrimSpace(row.APIKey) != "",
		BaseURL:          row.BaseURL,
		Temperature:      row.Temperature,
		TopP:             row.TopP,
		MaxTokens:        row.MaxTokens,
		SystemPrompt:     row.SystemPrompt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func defaultSettingsFromEnv() domain.LLMSettings {
	baseURL := strings.TrimSpace(os.Getenv("ANTHROPIC_BASE_URL"))
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}

	model := strings.TrimSpace(os.Getenv("MODEL_ID"))
	apiKey := strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY"))

	// If anthropic env exists, default to anthropic profile; otherwise keep openai-compatible default.
	provider := domain.LLMProviderOpenAI
	if model != "" || apiKey != "" {
		provider = domain.LLMProviderAnthropic
	}
	if provider == domain.LLMProviderOpenAI {
		baseURL = "https://api.openai.com/v1"
	}

	return domain.LLMSettings{
		Provider:         provider,
		Model:            model,
		APIKey:           apiKey,
		APIKeyConfigured: apiKey != "",
		BaseURL:          baseURL,
		Temperature:      0.3,
		TopP:             1,
		MaxTokens:        4096,
	}
}
