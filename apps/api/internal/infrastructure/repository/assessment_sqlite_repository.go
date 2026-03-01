package repository

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"botop/apps/api/internal/domain"
	repoif "botop/apps/api/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type assessmentSessionModel struct {
	ID                string  `gorm:"primaryKey;size:64"`
	UserID            string  `gorm:"index;size:64;not null"`
	Domain            string  `gorm:"size:128;not null"`
	TargetLevel       string  `gorm:"size:128"`
	LearningIntent    string  `gorm:"type:text"`
	QuestionCount     int     `gorm:"not null;default:0"`
	MinQuestionCount  int     `gorm:"not null;default:0"`
	GeneratedCount    int     `gorm:"not null;default:0"`
	CurrentIndex      int     `gorm:"not null;default:0"`
	CorrectCount      int     `gorm:"not null;default:0"`
	CurrentDifficulty string  `gorm:"size:32;default:'intermediate'"`
	StableGroupCount  int     `gorm:"not null;default:0"`
	Confidence        float64 `gorm:"not null;default:0"`
	CanStopEarly      bool    `gorm:"not null;default:false"`
	Completed         bool    `gorm:"not null;default:false"`
	CreatedAt         time.Time
}

func (assessmentSessionModel) TableName() string {
	return "assessment_sessions"
}

type assessmentQuestionModel struct {
	ID               uint64 `gorm:"primaryKey;autoIncrement"`
	SessionID        string `gorm:"index;size:64;not null"`
	QuestionID       string `gorm:"size:64;not null"`
	QuestionIndex    int    `gorm:"index;not null"`
	Prompt           string `gorm:"type:text;not null"`
	Difficulty       string `gorm:"size:32"`
	DifficultyLevel  string `gorm:"size:64"`
	SkillTag         string `gorm:"size:128"`
	OptionsJSON      string `gorm:"type:text;not null"`
	CorrectOptionID  string `gorm:"size:32;not null"`
	Fingerprint      string `gorm:"index;size:64"`
	SelectedOptionID string `gorm:"size:32"`
	AnsweredAt       *time.Time
	CreatedAt        time.Time
}

func (assessmentQuestionModel) TableName() string {
	return "assessment_questions"
}

type baselineModel struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement"`
	UserID    string `gorm:"index;size:64;not null"`
	Domain    string `gorm:"size:128;not null"`
	Score     int    `gorm:"not null"`
	Level     string `gorm:"size:64;not null"`
	UpdatedAt time.Time
	CreatedAt time.Time
}

func (baselineModel) TableName() string {
	return "baselines"
}

type baselineReportModel struct {
	ID              uint64 `gorm:"primaryKey;autoIncrement"`
	SessionID       string `gorm:"index;size:64;default:''"`
	UserID          string `gorm:"index:idx_baseline_reports_user_domain_generated;size:64;not null"`
	Domain          string `gorm:"index:idx_baseline_reports_user_domain_generated;size:128;not null"`
	Version         string `gorm:"size:64;not null"`
	GeneratedAt     time.Time
	UpdatedAt       time.Time
	OverallScore    float64 `gorm:"not null"`
	OverallLevel    string  `gorm:"size:64;not null"`
	TopicCount      int     `gorm:"not null"`
	Coverage        float64 `gorm:"not null"`
	Confidence      float64 `gorm:"not null"`
	SummaryMarkdown string  `gorm:"type:text"`
	CreatedAt       time.Time
}

func (baselineReportModel) TableName() string {
	return "baseline_reports"
}

type baselineTopicScoreModel struct {
	ID            uint64 `gorm:"primaryKey;autoIncrement"`
	ReportID      uint64 `gorm:"index;not null"`
	TopicID       string `gorm:"index:idx_baseline_topics_report_topic;size:128;not null"`
	TopicName     string `gorm:"size:255;not null"`
	Score         float64
	Confidence    float64
	EvidenceCount int
	SortOrder     int `gorm:"not null"`
	UpdatedAt     time.Time
	CreatedAt     time.Time
}

func (baselineTopicScoreModel) TableName() string {
	return "baseline_topic_scores"
}

type assessmentGenerationModel struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement"`
	SessionID string `gorm:"uniqueIndex;size:64;not null"`
	Total     int    `gorm:"not null"`
	Generated int    `gorm:"not null"`
	Status    string `gorm:"size:32;not null"`
	Error     string `gorm:"type:text"`
	UpdatedAt time.Time
	CreatedAt time.Time
}

func (assessmentGenerationModel) TableName() string {
	return "assessment_generation_progress"
}

type assessmentQuestionBankModel struct {
	ID              uint64 `gorm:"primaryKey;autoIncrement"`
	Domain          string `gorm:"index;size:128;not null"`
	TargetLevel     string `gorm:"index;size:128;not null"`
	Prompt          string `gorm:"type:text;not null"`
	Difficulty      string `gorm:"size:32"`
	DifficultyLevel string `gorm:"index;size:64"`
	SkillTag        string `gorm:"size:128"`
	OptionsJSON     string `gorm:"type:text;not null"`
	CorrectOptionID string `gorm:"size:32;not null"`
	Fingerprint     string `gorm:"uniqueIndex;size:64;not null"`
	CreatedAt       time.Time
}

func (assessmentQuestionBankModel) TableName() string {
	return "assessment_question_bank"
}

type AssessmentSQLiteRepository struct {
	db *gorm.DB
}

func NewAssessmentSQLiteRepository(db *gorm.DB) *AssessmentSQLiteRepository {
	return &AssessmentSQLiteRepository{db: db}
}

func (r *AssessmentSQLiteRepository) AutoMigrate() error {
	return r.db.AutoMigrate(
		&assessmentSessionModel{},
		&assessmentQuestionModel{},
		&baselineModel{},
		&baselineReportModel{},
		&baselineTopicScoreModel{},
		&assessmentGenerationModel{},
		&assessmentQuestionBankModel{},
	)
}

var _ repoif.AssessmentSessionRepository = (*AssessmentSQLiteRepository)(nil)
var _ repoif.AssessmentQuestionRepository = (*AssessmentSQLiteRepository)(nil)
var _ repoif.AssessmentQuestionBankRepository = (*AssessmentSQLiteRepository)(nil)
var _ repoif.BaselineRepository = (*AssessmentSQLiteRepository)(nil)
var _ repoif.BaselineReportRepository = (*AssessmentSQLiteRepository)(nil)
var _ repoif.AssessmentGenerationRepository = (*AssessmentSQLiteRepository)(nil)

func (r *AssessmentSQLiteRepository) Create(ctx context.Context, session domain.AssessmentSession) (domain.AssessmentSession, error) {
	row := assessmentSessionModel{
		ID:                session.ID,
		UserID:            session.UserID,
		Domain:            session.Domain,
		TargetLevel:       session.TargetLevel,
		LearningIntent:    session.LearningIntent,
		QuestionCount:     session.QuestionCount,
		MinQuestionCount:  session.MinQuestionCount,
		GeneratedCount:    session.GeneratedCount,
		CurrentIndex:      session.CurrentIndex,
		CorrectCount:      session.CorrectCount,
		CurrentDifficulty: session.CurrentDifficulty,
		StableGroupCount:  session.StableGroupCount,
		Confidence:        session.Confidence,
		CanStopEarly:      session.CanStopEarly,
		Completed:         session.Completed,
	}
	if err := r.db.WithContext(ctx).Create(&row).Error; err != nil {
		return domain.AssessmentSession{}, err
	}
	return toSessionDomain(row), nil
}

func (r *AssessmentSQLiteRepository) GetByID(ctx context.Context, id string) (domain.AssessmentSession, error) {
	var row assessmentSessionModel
	if err := r.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.AssessmentSession{}, repoif.ErrNotFound
		}
		return domain.AssessmentSession{}, err
	}
	return toSessionDomain(row), nil
}

func (r *AssessmentSQLiteRepository) Update(ctx context.Context, session domain.AssessmentSession) error {
	row := assessmentSessionModel{
		ID:                session.ID,
		UserID:            session.UserID,
		Domain:            session.Domain,
		TargetLevel:       session.TargetLevel,
		LearningIntent:    session.LearningIntent,
		QuestionCount:     session.QuestionCount,
		MinQuestionCount:  session.MinQuestionCount,
		GeneratedCount:    session.GeneratedCount,
		CurrentIndex:      session.CurrentIndex,
		CorrectCount:      session.CorrectCount,
		CurrentDifficulty: session.CurrentDifficulty,
		StableGroupCount:  session.StableGroupCount,
		Confidence:        session.Confidence,
		CanStopEarly:      session.CanStopEarly,
		Completed:         session.Completed,
		CreatedAt:         session.CreatedAt,
	}
	if err := r.db.WithContext(ctx).Model(&assessmentSessionModel{}).Where("id = ?", session.ID).Updates(row).Error; err != nil {
		return err
	}
	return nil
}

func (r *AssessmentSQLiteRepository) SaveBatch(ctx context.Context, sessionID string, questions []domain.AssessmentQuestion) error {
	var existingCount int64
	if err := r.db.WithContext(ctx).Model(&assessmentQuestionModel{}).Where("session_id = ?", sessionID).Count(&existingCount).Error; err != nil {
		return err
	}
	rows := make([]assessmentQuestionModel, 0, len(questions))
	for idx, q := range questions {
		payload, err := json.Marshal(q.Options)
		if err != nil {
			return err
		}
		rows = append(rows, assessmentQuestionModel{
			SessionID:       sessionID,
			QuestionID:      q.ID,
			QuestionIndex:   int(existingCount) + idx,
			Prompt:          q.Prompt,
			Difficulty:      q.Difficulty,
			DifficultyLevel: q.DifficultyLevel,
			SkillTag:        q.SkillTag,
			OptionsJSON:     string(payload),
			CorrectOptionID: q.CorrectOptionID,
			Fingerprint:     assessmentQuestionFingerprint(q),
		})
	}
	return r.db.WithContext(ctx).Create(&rows).Error
}

func (r *AssessmentSQLiteRepository) GetByIndex(ctx context.Context, sessionID string, index int) (domain.AssessmentQuestion, error) {
	var row assessmentQuestionModel
	if err := r.db.WithContext(ctx).Where("session_id = ? AND question_index = ?", sessionID, index).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.AssessmentQuestion{}, repoif.ErrNotFound
		}
		return domain.AssessmentQuestion{}, err
	}

	var options []domain.AssessmentOption
	if err := json.Unmarshal([]byte(row.OptionsJSON), &options); err != nil {
		return domain.AssessmentQuestion{}, err
	}

	return domain.AssessmentQuestion{
		ID:               row.QuestionID,
		Prompt:           row.Prompt,
		Difficulty:       row.Difficulty,
		DifficultyLevel:  normalizeDifficultyLevel(row.DifficultyLevel, row.Difficulty),
		SkillTag:         row.SkillTag,
		Options:          options,
		CorrectOptionID:  row.CorrectOptionID,
		SelectedOptionID: row.SelectedOptionID,
	}, nil
}

func (r *AssessmentSQLiteRepository) ListBySessionID(ctx context.Context, sessionID string) ([]domain.AssessmentQuestion, error) {
	var rows []assessmentQuestionModel
	if err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).Order("question_index ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]domain.AssessmentQuestion, 0, len(rows))
	for _, row := range rows {
		var options []domain.AssessmentOption
		if err := json.Unmarshal([]byte(row.OptionsJSON), &options); err != nil {
			return nil, err
		}
		items = append(items, domain.AssessmentQuestion{
			ID:               row.QuestionID,
			Prompt:           row.Prompt,
			Difficulty:       row.Difficulty,
			DifficultyLevel:  normalizeDifficultyLevel(row.DifficultyLevel, row.Difficulty),
			SkillTag:         row.SkillTag,
			Options:          options,
			CorrectOptionID:  row.CorrectOptionID,
			SelectedOptionID: row.SelectedOptionID,
		})
	}
	return items, nil
}

func (r *AssessmentSQLiteRepository) SaveAnswer(ctx context.Context, sessionID string, questionIndex int, selectedOptionID string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&assessmentQuestionModel{}).
		Where("session_id = ? AND question_index = ?", sessionID, questionIndex).
		Updates(map[string]any{
			"selected_option_id": selectedOptionID,
			"answered_at":        &now,
		}).Error
}

func (r *AssessmentSQLiteRepository) Upsert(ctx context.Context, baseline domain.Baseline) error {
	var existing baselineModel
	err := r.db.WithContext(ctx).Where("user_id = ? AND domain = ?", baseline.UserID, baseline.Domain).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row := baselineModel{
			UserID:    baseline.UserID,
			Domain:    baseline.Domain,
			Score:     baseline.Score,
			Level:     baseline.Level,
			UpdatedAt: time.Now(),
		}
		return r.db.WithContext(ctx).Create(&row).Error
	}
	if err != nil {
		return err
	}

	existing.Score = baseline.Score
	existing.Level = baseline.Level
	existing.UpdatedAt = time.Now()
	return r.db.WithContext(ctx).Save(&existing).Error
}

func (r *AssessmentSQLiteRepository) GetByUserID(ctx context.Context, userID string) ([]domain.Baseline, error) {
	var rows []baselineModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("updated_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]domain.Baseline, 0, len(rows))
	for _, row := range rows {
		items = append(items, domain.Baseline{
			UserID:    row.UserID,
			Domain:    row.Domain,
			Score:     row.Score,
			Level:     row.Level,
			UpdatedAt: row.UpdatedAt,
		})
	}
	return items, nil
}

func (r *AssessmentSQLiteRepository) UpsertReport(ctx context.Context, report domain.BaselineReport) error {
	now := time.Now()
	if report.SessionID == "" {
		return errors.New("baseline report session id required")
	}
	if report.Version == "" {
		report.Version = domain.BaselineReportVersionV1
	}
	if report.GeneratedAt.IsZero() {
		report.GeneratedAt = now
	}
	if report.UpdatedAt.IsZero() {
		report.UpdatedAt = now
	}
	report.TopicCount = len(report.Topics)

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row := baselineReportModel{
			SessionID:       report.SessionID,
			UserID:          report.UserID,
			Domain:          report.Domain,
			Version:         report.Version,
			GeneratedAt:     report.GeneratedAt,
			UpdatedAt:       report.UpdatedAt,
			OverallScore:    report.OverallScore,
			OverallLevel:    report.OverallLevel,
			TopicCount:      report.TopicCount,
			Coverage:        report.Coverage,
			Confidence:      report.Confidence,
			SummaryMarkdown: report.SummaryMarkdown,
		}

		var existing baselineReportModel
		err := tx.Where("session_id = ?", report.SessionID).First(&existing).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			existing = row
		case err != nil:
			return err
		default:
			row.ID = existing.ID
			row.CreatedAt = existing.CreatedAt
			if err := tx.Model(&baselineReportModel{}).Where("id = ?", existing.ID).Updates(row).Error; err != nil {
				return err
			}
			existing = row
		}

		if err := tx.Where("report_id = ?", existing.ID).Delete(&baselineTopicScoreModel{}).Error; err != nil {
			return err
		}
		if len(report.Topics) == 0 {
			return nil
		}

		topicRows := make([]baselineTopicScoreModel, 0, len(report.Topics))
		for idx, topic := range report.Topics {
			updatedAt := topic.UpdatedAt
			if updatedAt.IsZero() {
				updatedAt = report.UpdatedAt
			}
			topicRows = append(topicRows, baselineTopicScoreModel{
				ReportID:      existing.ID,
				TopicID:       topic.TopicID,
				TopicName:     topic.TopicName,
				Score:         topic.Score,
				Confidence:    topic.Confidence,
				EvidenceCount: topic.EvidenceCount,
				SortOrder:     idx,
				UpdatedAt:     updatedAt,
			})
		}
		return tx.Create(&topicRows).Error
	})
}

func (r *AssessmentSQLiteRepository) GetReportsByUserID(ctx context.Context, userID string) ([]domain.BaselineReport, error) {
	var rows []baselineReportModel
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("generated_at DESC, id DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return r.loadReportDomains(ctx, rows)
}

func (r *AssessmentSQLiteRepository) GetReportByUserIDAndDomain(ctx context.Context, userID string, domainName string) (domain.BaselineReport, error) {
	var row baselineReportModel
	if err := r.db.WithContext(ctx).Where("user_id = ? AND domain = ?", userID, domainName).Order("generated_at DESC, id DESC").First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.BaselineReport{}, repoif.ErrNotFound
		}
		return domain.BaselineReport{}, err
	}

	items, err := r.loadReportDomains(ctx, []baselineReportModel{row})
	if err != nil {
		return domain.BaselineReport{}, err
	}
	if len(items) == 0 {
		return domain.BaselineReport{}, repoif.ErrNotFound
	}
	return items[0], nil
}

func (r *AssessmentSQLiteRepository) DeleteReportBySessionID(ctx context.Context, sessionID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var report baselineReportModel
		if err := tx.Where("session_id = ?", sessionID).First(&report).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return repoif.ErrNotFound
			}
			return err
		}

		if err := tx.Where("report_id = ?", report.ID).Delete(&baselineTopicScoreModel{}).Error; err != nil {
			return err
		}

		return tx.Delete(&baselineReportModel{}, "id = ?", report.ID).Error
	})
}

func (r *AssessmentSQLiteRepository) Init(ctx context.Context, progress domain.AssessmentGenerationProgress) error {
	row := assessmentGenerationModel{
		SessionID: progress.SessionID,
		Total:     progress.Total,
		Generated: progress.Generated,
		Status:    string(progress.Status),
		Error:     progress.Error,
	}
	return r.db.WithContext(ctx).Create(&row).Error
}

func (r *AssessmentSQLiteRepository) UpdateProgress(ctx context.Context, progress domain.AssessmentGenerationProgress) error {
	row := assessmentGenerationModel{
		Total:     progress.Total,
		Generated: progress.Generated,
		Status:    string(progress.Status),
		Error:     progress.Error,
	}
	return r.db.WithContext(ctx).
		Model(&assessmentGenerationModel{}).
		Where("session_id = ?", progress.SessionID).
		Updates(row).Error
}

func (r *AssessmentSQLiteRepository) GetBySessionID(ctx context.Context, sessionID string) (domain.AssessmentGenerationProgress, error) {
	var row assessmentGenerationModel
	if err := r.db.WithContext(ctx).First(&row, "session_id = ?", sessionID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.AssessmentGenerationProgress{}, repoif.ErrNotFound
		}
		return domain.AssessmentGenerationProgress{}, err
	}
	return domain.AssessmentGenerationProgress{
		SessionID: row.SessionID,
		Total:     row.Total,
		Generated: row.Generated,
		Status:    domain.AssessmentGenerationStatus(row.Status),
		Error:     row.Error,
		UpdatedAt: row.UpdatedAt,
	}, nil
}

func (r *AssessmentSQLiteRepository) SaveToBank(ctx context.Context, domainName string, targetLevel string, questions []domain.AssessmentQuestion) error {
	rows := make([]assessmentQuestionBankModel, 0, len(questions))
	for _, q := range questions {
		optionsJSON, err := json.Marshal(q.Options)
		if err != nil {
			return err
		}
		fp := sha1.Sum([]byte(fmt.Sprintf("%s|%s|%s|%s|%s", domainName, targetLevel, q.Prompt, string(optionsJSON), q.CorrectOptionID)))
		rows = append(rows, assessmentQuestionBankModel{
			Domain:          domainName,
			TargetLevel:     targetLevel,
			Prompt:          q.Prompt,
			Difficulty:      q.Difficulty,
			DifficultyLevel: normalizeDifficultyLevel(q.DifficultyLevel, q.Difficulty),
			SkillTag:        q.SkillTag,
			OptionsJSON:     string(optionsJSON),
			CorrectOptionID: q.CorrectOptionID,
			Fingerprint:     fmt.Sprintf("%x", fp[:]),
		})
	}
	if len(rows) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "fingerprint"}},
		DoNothing: true,
	}).Create(&rows).Error
}

func (r *AssessmentSQLiteRepository) ListByDomainAndDifficultyForUser(ctx context.Context, userID string, domainName string, difficulty string, limit int) ([]domain.AssessmentQuestion, error) {
	if limit <= 0 {
		return []domain.AssessmentQuestion{}, nil
	}

	query := r.db.WithContext(ctx).Model(&assessmentQuestionBankModel{}).Where("domain = ?", domainName)
	if difficulty != "" {
		query = query.Where("target_level = ?", difficulty)
	}
	if strings.TrimSpace(userID) != "" {
		subQuery := r.db.WithContext(ctx).
			Model(&assessmentQuestionModel{}).
			Select("assessment_questions.fingerprint").
			Joins("JOIN assessment_sessions ON assessment_sessions.id = assessment_questions.session_id").
			Where("assessment_sessions.user_id = ?", strings.TrimSpace(userID)).
			Where("assessment_questions.answered_at IS NOT NULL").
			Where("assessment_questions.fingerprint <> ''")
		query = query.Where("fingerprint NOT IN (?)", subQuery)
	}

	var rows []assessmentQuestionBankModel
	if err := query.Order("id DESC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}

	items := make([]domain.AssessmentQuestion, 0, len(rows))
	for _, row := range rows {
		var options []domain.AssessmentOption
		if err := json.Unmarshal([]byte(row.OptionsJSON), &options); err != nil {
			return nil, err
		}
		items = append(items, domain.AssessmentQuestion{
			ID:              fmt.Sprintf("bank-%d", row.ID),
			Prompt:          row.Prompt,
			Difficulty:      row.Difficulty,
			DifficultyLevel: normalizeDifficultyLevel(row.DifficultyLevel, row.Difficulty),
			SkillTag:        row.SkillTag,
			Options:         options,
			CorrectOptionID: row.CorrectOptionID,
		})
	}
	return items, nil
}

func assessmentQuestionFingerprint(q domain.AssessmentQuestion) string {
	return domain.AssessmentQuestionFingerprint(q)
}

func normalizeDifficultyLevel(level string, difficulty string) string {
	if normalized := domain.NormalizeAssessmentLevelLabel(level); normalized != "" {
		return normalized
	}
	return domain.DefaultAssessmentLevelForBand(difficulty)
}

func toSessionDomain(row assessmentSessionModel) domain.AssessmentSession {
	return domain.AssessmentSession{
		ID:                row.ID,
		UserID:            row.UserID,
		Domain:            row.Domain,
		TargetLevel:       row.TargetLevel,
		LearningIntent:    row.LearningIntent,
		QuestionCount:     row.QuestionCount,
		MinQuestionCount:  row.MinQuestionCount,
		GeneratedCount:    row.GeneratedCount,
		CurrentIndex:      row.CurrentIndex,
		CorrectCount:      row.CorrectCount,
		CurrentDifficulty: row.CurrentDifficulty,
		StableGroupCount:  row.StableGroupCount,
		Confidence:        row.Confidence,
		CanStopEarly:      row.CanStopEarly,
		Completed:         row.Completed,
		CreatedAt:         row.CreatedAt,
	}
}

func (r *AssessmentSQLiteRepository) loadReportDomains(ctx context.Context, rows []baselineReportModel) ([]domain.BaselineReport, error) {
	items := make([]domain.BaselineReport, 0, len(rows))
	for _, row := range rows {
		var topicRows []baselineTopicScoreModel
		if err := r.db.WithContext(ctx).Where("report_id = ?", row.ID).Order("sort_order ASC").Find(&topicRows).Error; err != nil {
			return nil, err
		}
		topics := make([]domain.BaselineTopicScore, 0, len(topicRows))
		for _, topicRow := range topicRows {
			topics = append(topics, domain.BaselineTopicScore{
				TopicID:       topicRow.TopicID,
				TopicName:     topicRow.TopicName,
				Score:         topicRow.Score,
				Confidence:    topicRow.Confidence,
				EvidenceCount: topicRow.EvidenceCount,
				UpdatedAt:     topicRow.UpdatedAt,
			})
		}
		items = append(items, domain.BaselineReport{
			SessionID:       row.SessionID,
			UserID:          row.UserID,
			Domain:          row.Domain,
			Version:         row.Version,
			GeneratedAt:     row.GeneratedAt,
			UpdatedAt:       row.UpdatedAt,
			OverallScore:    row.OverallScore,
			OverallLevel:    row.OverallLevel,
			TopicCount:      row.TopicCount,
			Coverage:        row.Coverage,
			Confidence:      row.Confidence,
			Topics:          topics,
			SummaryMarkdown: row.SummaryMarkdown,
		})
	}
	return items, nil
}
