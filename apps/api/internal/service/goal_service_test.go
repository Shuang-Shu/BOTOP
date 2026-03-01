package service

import (
	"context"
	"testing"

	"botop/apps/api/internal/domain"
)

type fakeGoalRepo struct {
	created []domain.Goal
}

func (f *fakeGoalRepo) Create(_ context.Context, goal domain.Goal) (domain.Goal, error) {
	goal.ID = 1
	f.created = append(f.created, goal)
	return goal, nil
}

func (f *fakeGoalRepo) ListByUserID(_ context.Context, userID string) ([]domain.Goal, error) {
	var out []domain.Goal
	for _, g := range f.created {
		if g.UserID == userID {
			out = append(out, g)
		}
	}
	return out, nil
}

func TestGoalServiceCreate(t *testing.T) {
	repo := &fakeGoalRepo{}
	svc := NewGoalService(repo)

	_, err := svc.Create(context.Background(), CreateGoalInput{})
	if err == nil {
		t.Fatalf("expected invalid input error")
	}

	goal, err := svc.Create(context.Background(), CreateGoalInput{
		UserID:          "u-1",
		Domain:          "programming",
		TargetLevel:     "entry",
		AssessmentCount: 30,
		CycleDays:       30,
		DailyMinutes:    45,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if goal.ID != 1 {
		t.Fatalf("expected id 1, got %d", goal.ID)
	}
}
