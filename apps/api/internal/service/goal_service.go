package service

import (
	"context"
	"errors"
	"strings"

	"botop/apps/api/internal/domain"
	"botop/apps/api/internal/repository"
)

var ErrInvalidGoalInput = errors.New("invalid goal input")

type GoalService struct {
	repo repository.GoalRepository
}

func NewGoalService(repo repository.GoalRepository) GoalService {
	return GoalService{repo: repo}
}

type CreateGoalInput struct {
	UserID          string `json:"userId"`
	Domain          string `json:"domain"`
	TargetLevel     string `json:"targetLevel"`
	AssessmentCount int    `json:"assessmentCount"`
	CycleDays       int    `json:"cycleDays"`
	DailyMinutes    int    `json:"dailyMinutes"`
	LearningIntent  string `json:"learningIntent"`
}

func (s GoalService) Create(ctx context.Context, in CreateGoalInput) (domain.Goal, error) {
	if !isValidInput(in) {
		return domain.Goal{}, ErrInvalidGoalInput
	}
	targetLevel := domain.NormalizeAssessmentTargetLevel(in.TargetLevel)
	if targetLevel == "" {
		return domain.Goal{}, ErrInvalidGoalInput
	}

	goal := domain.Goal{
		UserID:          strings.TrimSpace(in.UserID),
		Domain:          strings.TrimSpace(in.Domain),
		TargetLevel:     targetLevel,
		AssessmentCount: in.AssessmentCount,
		CycleDays:       in.CycleDays,
		DailyMinutes:    in.DailyMinutes,
		LearningIntent:  strings.TrimSpace(in.LearningIntent),
	}
	if goal.AssessmentCount < 30 {
		goal.AssessmentCount = 30
	}

	return s.repo.Create(ctx, goal)
}

func (s GoalService) ListByUserID(ctx context.Context, userID string) ([]domain.Goal, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidGoalInput
	}

	return s.repo.ListByUserID(ctx, strings.TrimSpace(userID))
}

func (s GoalService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidGoalInput
	}
	return s.repo.Delete(ctx, id)
}

func isValidInput(in CreateGoalInput) bool {
	return strings.TrimSpace(in.UserID) != "" &&
		strings.TrimSpace(in.Domain) != "" &&
		strings.TrimSpace(in.TargetLevel) != "" &&
		in.AssessmentCount > 0 &&
		in.CycleDays > 0 &&
		in.DailyMinutes > 0 &&
		in.DailyMinutes <= 1440
}
