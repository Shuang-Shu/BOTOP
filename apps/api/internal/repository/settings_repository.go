package repository

import (
	"context"

	"botop/apps/api/internal/domain"
)

type LLMSettingsRepository interface {
	Get(ctx context.Context) (domain.LLMSettings, error)
	Upsert(ctx context.Context, settings domain.LLMSettings) (domain.LLMSettings, error)
}
