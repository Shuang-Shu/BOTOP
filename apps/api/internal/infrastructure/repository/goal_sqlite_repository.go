package repository

import (
	"context"
	"time"

	"botop/apps/api/internal/domain"
	repoif "botop/apps/api/internal/repository"
	"gorm.io/gorm"
)

type goalModel struct {
	ID              uint64 `gorm:"primaryKey;autoIncrement"`
	UserID          string `gorm:"index;size:64;not null"`
	Domain          string `gorm:"size:128;not null"`
	TargetLevel     string `gorm:"size:64;not null"`
	AssessmentCount int    `gorm:"not null;default:30"`
	CycleDays       int    `gorm:"not null"`
	DailyMinutes    int    `gorm:"not null"`
	LearningIntent  string `gorm:"type:text"`
	CreatedAt       time.Time
}

func (goalModel) TableName() string {
	return "goals"
}

type GoalSQLiteRepository struct {
	db *gorm.DB
}

func NewGoalSQLiteRepository(db *gorm.DB) *GoalSQLiteRepository {
	return &GoalSQLiteRepository{db: db}
}

var _ repoif.GoalRepository = (*GoalSQLiteRepository)(nil)

func (r *GoalSQLiteRepository) AutoMigrate() error {
	return r.db.AutoMigrate(&goalModel{})
}

func (r *GoalSQLiteRepository) Create(ctx context.Context, goal domain.Goal) (domain.Goal, error) {
	row := goalModel{
		UserID:          goal.UserID,
		Domain:          goal.Domain,
		TargetLevel:     goal.TargetLevel,
		AssessmentCount: goal.AssessmentCount,
		CycleDays:       goal.CycleDays,
		DailyMinutes:    goal.DailyMinutes,
		LearningIntent:  goal.LearningIntent,
	}

	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return domain.Goal{}, err
	}

	return toDomain(row), nil
}

func (r *GoalSQLiteRepository) ListByUserID(ctx context.Context, userID string) ([]domain.Goal, error) {
	var rows []goalModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}

	goals := make([]domain.Goal, 0, len(rows))
	for _, row := range rows {
		goals = append(goals, toDomain(row))
	}

	return goals, nil
}

func (r *GoalSQLiteRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&goalModel{}, id).Error
}

func toDomain(row goalModel) domain.Goal {
	return domain.Goal{
		ID:              row.ID,
		UserID:          row.UserID,
		Domain:          row.Domain,
		TargetLevel:     row.TargetLevel,
		AssessmentCount: row.AssessmentCount,
		CycleDays:       row.CycleDays,
		DailyMinutes:    row.DailyMinutes,
		LearningIntent:  row.LearningIntent,
		CreatedAt:       row.CreatedAt,
	}
}
