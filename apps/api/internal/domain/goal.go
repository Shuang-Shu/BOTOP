package domain

import "time"

type Goal struct {
	ID              uint64    `json:"id"`
	UserID          string    `json:"userId"`
	Domain          string    `json:"domain"`
	TargetLevel     string    `json:"targetLevel"`
	AssessmentCount int       `json:"assessmentCount"`
	CycleDays       int       `json:"cycleDays"`
	DailyMinutes    int       `json:"dailyMinutes"`
	LearningIntent  string    `json:"learningIntent"`
	CreatedAt       time.Time `json:"createdAt"`
}
