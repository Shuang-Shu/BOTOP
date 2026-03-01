package repository

import (
	"context"

	"botop/apps/api/internal/domain"
)

type GoalRepository interface {
	Create(ctx context.Context, goal domain.Goal) (domain.Goal, error)
	ListByUserID(ctx context.Context, userID string) ([]domain.Goal, error)
	Delete(ctx context.Context, id int64) error
}
