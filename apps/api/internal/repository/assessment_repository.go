package repository

import (
	"context"

	"botop/apps/api/internal/domain"
)

type AssessmentSessionRepository interface {
	Create(ctx context.Context, session domain.AssessmentSession) (domain.AssessmentSession, error)
	GetByID(ctx context.Context, id string) (domain.AssessmentSession, error)
	Update(ctx context.Context, session domain.AssessmentSession) error
}

type AssessmentQuestionRepository interface {
	SaveBatch(ctx context.Context, sessionID string, questions []domain.AssessmentQuestion) error
	GetByIndex(ctx context.Context, sessionID string, index int) (domain.AssessmentQuestion, error)
	ListBySessionID(ctx context.Context, sessionID string) ([]domain.AssessmentQuestion, error)
	SaveAnswer(ctx context.Context, sessionID string, questionIndex int, selectedOptionID string) error
}

type AssessmentQuestionBankRepository interface {
	SaveToBank(ctx context.Context, domain string, targetLevel string, questions []domain.AssessmentQuestion) error
	ListByDomainAndDifficultyForUser(ctx context.Context, userID string, domain string, difficulty string, limit int) ([]domain.AssessmentQuestion, error)
}

type BaselineRepository interface {
	Upsert(ctx context.Context, baseline domain.Baseline) error
	GetByUserID(ctx context.Context, userID string) ([]domain.Baseline, error)
}

type BaselineReportRepository interface {
	UpsertReport(ctx context.Context, report domain.BaselineReport) error
	GetReportsByUserID(ctx context.Context, userID string) ([]domain.BaselineReport, error)
	GetReportByUserIDAndDomain(ctx context.Context, userID string, domainName string) (domain.BaselineReport, error)
	DeleteReportBySessionID(ctx context.Context, sessionID string) error
}

type AssessmentGenerationRepository interface {
	Init(ctx context.Context, progress domain.AssessmentGenerationProgress) error
	UpdateProgress(ctx context.Context, progress domain.AssessmentGenerationProgress) error
	GetBySessionID(ctx context.Context, sessionID string) (domain.AssessmentGenerationProgress, error)
}
