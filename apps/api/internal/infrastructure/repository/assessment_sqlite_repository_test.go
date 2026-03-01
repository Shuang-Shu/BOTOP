package repository

import (
	"context"
	"testing"
	"time"

	"botop/apps/api/internal/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAssessmentSQLiteRepositoryUpsertReportAndGetByUserID(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}

	repo := NewAssessmentSQLiteRepository(db)
	if err := repo.AutoMigrate(); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	report := domain.BaselineReport{
		SessionID:    "s1",
		UserID:       "u1",
		Domain:       "golang",
		Version:      domain.BaselineReportVersionV1,
		GeneratedAt:  now,
		UpdatedAt:    now,
		OverallScore: 0.68,
		OverallLevel: "intermediate",
		TopicCount:   2,
		Coverage:     0.75,
		Confidence:   0.81,
		Topics: []domain.BaselineTopicScore{
			{
				TopicID:       "syntax",
				TopicName:     "Syntax",
				Score:         0.74,
				Confidence:    0.86,
				EvidenceCount: 12,
				UpdatedAt:     now,
			},
			{
				TopicID:       "concurrency",
				TopicName:     "Concurrency",
				Score:         0.55,
				Confidence:    0.7,
				EvidenceCount: 8,
				UpdatedAt:     now,
			},
		},
		SummaryMarkdown: "test summary",
	}

	if err := repo.UpsertReport(context.Background(), report); err != nil {
		t.Fatalf("upsert report failed: %v", err)
	}

	items, err := repo.GetReportsByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("get reports failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 report, got %d", len(items))
	}
	got := items[0]
	if got.Domain != "golang" || got.Version != domain.BaselineReportVersionV1 {
		t.Fatalf("unexpected report metadata: %+v", got)
	}
	if len(got.Topics) != 2 {
		t.Fatalf("expected 2 topics, got %d", len(got.Topics))
	}
	if got.Topics[0].TopicID != "syntax" || got.Topics[1].TopicID != "concurrency" {
		t.Fatalf("unexpected topic order: %+v", got.Topics)
	}

	byDomain, err := repo.GetReportByUserIDAndDomain(context.Background(), "u1", "golang")
	if err != nil {
		t.Fatalf("get report by domain failed: %v", err)
	}
	if byDomain.OverallLevel != "intermediate" || byDomain.TopicCount != 2 {
		t.Fatalf("unexpected report by domain: %+v", byDomain)
	}
}

func TestAssessmentSQLiteRepositoryKeepsHistoricalReportsBySession(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}

	repo := NewAssessmentSQLiteRepository(db)
	if err := repo.AutoMigrate(); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	first := domain.BaselineReport{
		SessionID:    "s1",
		UserID:       "u1",
		Domain:       "golang",
		Version:      domain.BaselineReportVersionV1,
		GeneratedAt:  now,
		UpdatedAt:    now,
		OverallScore: 0.42,
		OverallLevel: "foundation",
		TopicCount:   1,
		Coverage:     0.4,
		Confidence:   0.5,
		Topics: []domain.BaselineTopicScore{{
			TopicID:       "syntax",
			TopicName:     "Syntax",
			Score:         0.42,
			Confidence:    0.5,
			EvidenceCount: 5,
			UpdatedAt:     now,
		}},
	}
	second := domain.BaselineReport{
		SessionID:    "s2",
		UserID:       "u1",
		Domain:       "golang",
		Version:      domain.BaselineReportVersionV1,
		GeneratedAt:  now.Add(1 * time.Hour),
		UpdatedAt:    now.Add(1 * time.Hour),
		OverallScore: 0.76,
		OverallLevel: "advanced",
		TopicCount:   1,
		Coverage:     0.8,
		Confidence:   0.88,
		Topics: []domain.BaselineTopicScore{{
			TopicID:       "syntax",
			TopicName:     "Syntax",
			Score:         0.76,
			Confidence:    0.88,
			EvidenceCount: 11,
			UpdatedAt:     now.Add(1 * time.Hour),
		}},
	}

	if err := repo.UpsertReport(context.Background(), first); err != nil {
		t.Fatalf("save first report failed: %v", err)
	}
	if err := repo.UpsertReport(context.Background(), second); err != nil {
		t.Fatalf("save second report failed: %v", err)
	}

	items, err := repo.GetReportsByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("get reports failed: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 historical reports, got %d", len(items))
	}
	if items[0].SessionID != "s2" || items[1].SessionID != "s1" {
		t.Fatalf("expected reports ordered newest first, got %+v", items)
	}

	current, err := repo.GetReportByUserIDAndDomain(context.Background(), "u1", "golang")
	if err != nil {
		t.Fatalf("get latest report by domain failed: %v", err)
	}
	if current.SessionID != "s2" || current.OverallLevel != "advanced" {
		t.Fatalf("expected latest report by domain, got %+v", current)
	}
}

func TestAssessmentSQLiteRepositoryDeleteReportBySessionID(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}

	repo := NewAssessmentSQLiteRepository(db)
	if err := repo.AutoMigrate(); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	first := domain.BaselineReport{
		SessionID:    "s1",
		UserID:       "u1",
		Domain:       "golang",
		Version:      domain.BaselineReportVersionV1,
		GeneratedAt:  now,
		UpdatedAt:    now,
		OverallScore: 0.42,
		OverallLevel: "foundation",
		TopicCount:   1,
		Coverage:     0.4,
		Confidence:   0.5,
		Topics: []domain.BaselineTopicScore{{
			TopicID:       "syntax",
			TopicName:     "Syntax",
			Score:         0.42,
			Confidence:    0.5,
			EvidenceCount: 5,
			UpdatedAt:     now,
		}},
	}
	second := domain.BaselineReport{
		SessionID:    "s2",
		UserID:       "u1",
		Domain:       "golang",
		Version:      domain.BaselineReportVersionV1,
		GeneratedAt:  now.Add(1 * time.Hour),
		UpdatedAt:    now.Add(1 * time.Hour),
		OverallScore: 0.76,
		OverallLevel: "advanced",
		TopicCount:   1,
		Coverage:     0.8,
		Confidence:   0.88,
		Topics: []domain.BaselineTopicScore{{
			TopicID:       "concurrency",
			TopicName:     "Concurrency",
			Score:         0.76,
			Confidence:    0.88,
			EvidenceCount: 11,
			UpdatedAt:     now.Add(1 * time.Hour),
		}},
	}

	if err := repo.UpsertReport(context.Background(), first); err != nil {
		t.Fatalf("save first report failed: %v", err)
	}
	if err := repo.UpsertReport(context.Background(), second); err != nil {
		t.Fatalf("save second report failed: %v", err)
	}

	if err := repo.DeleteReportBySessionID(context.Background(), "s1"); err != nil {
		t.Fatalf("delete report failed: %v", err)
	}

	items, err := repo.GetReportsByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("get reports failed: %v", err)
	}
	if len(items) != 1 || items[0].SessionID != "s2" {
		t.Fatalf("expected only s2 to remain, got %+v", items)
	}

	var reportCount int64
	if err := db.Model(&baselineReportModel{}).Where("session_id = ?", "s1").Count(&reportCount).Error; err != nil {
		t.Fatalf("count reports failed: %v", err)
	}
	if reportCount != 0 {
		t.Fatalf("expected deleted report row removed, got %d", reportCount)
	}

	var topicCount int64
	if err := db.Model(&baselineTopicScoreModel{}).Where("topic_id = ?", "syntax").Count(&topicCount).Error; err != nil {
		t.Fatalf("count topics failed: %v", err)
	}
	if topicCount != 0 {
		t.Fatalf("expected deleted report topics removed, got %d", topicCount)
	}
}
