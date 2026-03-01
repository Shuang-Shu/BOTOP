package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"math/rand"
	"sort"
	"strings"
	"time"

	"botop/apps/api/internal/domain"
	"botop/apps/api/internal/infrastructure/llm"
	"botop/apps/api/internal/repository"
)

var (
	ErrInvalidAssessmentInput = errors.New("invalid assessment input")
	ErrAssessmentNotFound     = errors.New("assessment not found")
	ErrAssessmentCompleted    = errors.New("assessment completed")
	ErrLLMNotConfigured       = errors.New("llm not configured")
	ErrAssessmentGenerating   = errors.New("assessment generating")
	ErrAssessmentGenFailed    = errors.New("assessment generation failed")
	ErrBaselineReportNotFound = errors.New("baseline report not found")
)

type AssessmentService struct {
	sessionRepo  repository.AssessmentSessionRepository
	questionRepo repository.AssessmentQuestionRepository
	bankRepo     repository.AssessmentQuestionBankRepository
	baselineRepo repository.BaselineRepository
	reportRepo   repository.BaselineReportRepository
	progressRepo repository.AssessmentGenerationRepository
	settingsRepo repository.LLMSettingsRepository
	llmGenerator llm.AssessmentGenerator
}

const assessmentGenerationBatchSize = 10

func NewAssessmentService(
	sessionRepo repository.AssessmentSessionRepository,
	questionRepo repository.AssessmentQuestionRepository,
	baselineRepo repository.BaselineRepository,
	settingsRepo repository.LLMSettingsRepository,
	llmGenerator llm.AssessmentGenerator,
) AssessmentService {
	var progressRepo repository.AssessmentGenerationRepository
	if p, ok := sessionRepo.(repository.AssessmentGenerationRepository); ok {
		progressRepo = p
	}
	var bankRepo repository.AssessmentQuestionBankRepository
	if b, ok := questionRepo.(repository.AssessmentQuestionBankRepository); ok {
		bankRepo = b
	}
	var reportRepo repository.BaselineReportRepository
	if br, ok := baselineRepo.(repository.BaselineReportRepository); ok {
		reportRepo = br
	}
	return AssessmentService{
		sessionRepo:  sessionRepo,
		questionRepo: questionRepo,
		bankRepo:     bankRepo,
		baselineRepo: baselineRepo,
		reportRepo:   reportRepo,
		progressRepo: progressRepo,
		settingsRepo: settingsRepo,
		llmGenerator: llmGenerator,
	}
}

type StartAssessmentInput struct {
	UserID         string `json:"userId"`
	Domain         string `json:"domain"`
	TargetLevel    string `json:"targetLevel"`
	LearningIntent string `json:"learningIntent"`
	QuestionCount  int    `json:"questionCount"`
}

type SubmitAnswerInput struct {
	SessionID  string `json:"-"`
	QuestionID string `json:"questionId"`
	OptionID   string `json:"optionId"`
}

type SubmitAnswerResult struct {
	SessionID         string                            `json:"sessionId"`
	Completed         bool                              `json:"completed"`
	Progress          int                               `json:"progress"`
	Total             int                               `json:"total"`
	MinQuestionCount  int                               `json:"minQuestionCount"`
	GeneratedCount    int                               `json:"generatedCount"`
	Question          *domain.AssessmentQuestion        `json:"question,omitempty"`
	Baseline          *domain.Baseline                  `json:"baseline,omitempty"`
	Report            *domain.BaselineReport            `json:"report,omitempty"`
	Score             int                               `json:"score"`
	CorrectCnt        int                               `json:"correctCount"`
	CurrentDifficulty string                            `json:"currentDifficulty,omitempty"`
	StableGroupCount  int                               `json:"stableGroupCount"`
	Confidence        float64                           `json:"confidence"`
	CanStopEarly      bool                              `json:"canStopEarly"`
	GroupLoadStates   []domain.AssessmentGroupLoadState `json:"groupLoadStates,omitempty"`
}

type StartAssessmentResult struct {
	SessionID        string                            `json:"sessionId"`
	Total            int                               `json:"total"`
	MinQuestionCount int                               `json:"minQuestionCount"`
	Status           domain.AssessmentGenerationStatus `json:"status"`
}

type AssessmentProgressResult struct {
	SessionID         string                            `json:"sessionId"`
	Total             int                               `json:"total"`
	MinQuestionCount  int                               `json:"minQuestionCount"`
	Generated         int                               `json:"generated"`
	Status            domain.AssessmentGenerationStatus `json:"status"`
	Error             string                            `json:"error,omitempty"`
	Question          *domain.AssessmentQuestion        `json:"question,omitempty"`
	CurrentDifficulty string                            `json:"currentDifficulty,omitempty"`
	StableGroupCount  int                               `json:"stableGroupCount"`
	Confidence        float64                           `json:"confidence"`
	CanStopEarly      bool                              `json:"canStopEarly"`
	GroupLoadStates   []domain.AssessmentGroupLoadState `json:"groupLoadStates,omitempty"`
}

const (
	assessmentGroupSize         = 5
	assessmentInitialBufferSize = assessmentGroupSize
	assessmentFutureWindowSize  = 5
	assessmentStableGroupTarget = 2
	defaultAssessmentDifficulty = "intermediate"
	assessmentUncertainOptionID = "__uncertain__"
)

func (s AssessmentService) Start(ctx context.Context, in StartAssessmentInput) (domain.AssessmentSession, domain.AssessmentQuestion, int, error) {
	session, settings, err := s.prepareStart(ctx, in)
	if err != nil {
		return domain.AssessmentSession{}, domain.AssessmentQuestion{}, 0, err
	}

	questions, err := s.prepareAdaptiveBatch(
		ctx,
		session,
		initialBufferSize(session.QuestionCount, session.GeneratedCount),
		settings,
	)
	if err != nil {
		return domain.AssessmentSession{}, domain.AssessmentQuestion{}, 0, err
	}

	created, err := s.sessionRepo.Create(ctx, session)
	if err != nil {
		return domain.AssessmentSession{}, domain.AssessmentQuestion{}, 0, err
	}
	if err := s.questionRepo.SaveBatch(ctx, created.ID, questions); err != nil {
		return domain.AssessmentSession{}, domain.AssessmentQuestion{}, 0, err
	}
	created.GeneratedCount = len(questions)
	if err := s.sessionRepo.Update(ctx, created); err != nil {
		return domain.AssessmentSession{}, domain.AssessmentQuestion{}, 0, err
	}

	first := sanitizeQuestion(questions[0])
	return created, first, created.QuestionCount, nil
}

func (s AssessmentService) Submit(ctx context.Context, in SubmitAnswerInput) (SubmitAnswerResult, error) {
	if strings.TrimSpace(in.SessionID) == "" || strings.TrimSpace(in.QuestionID) == "" || strings.TrimSpace(in.OptionID) == "" {
		return SubmitAnswerResult{}, ErrInvalidAssessmentInput
	}

	session, err := s.sessionRepo.GetByID(ctx, in.SessionID)
	if err != nil {
		return SubmitAnswerResult{}, ErrAssessmentNotFound
	}
	if session.Completed {
		return SubmitAnswerResult{}, ErrAssessmentCompleted
	}
	if s.progressRepo != nil {
		progress, err := s.progressRepo.GetBySessionID(ctx, session.ID)
		if err == nil {
			if progress.Status == domain.AssessmentGenerationStatusGenerating && session.CurrentIndex >= session.GeneratedCount {
				return SubmitAnswerResult{}, ErrAssessmentGenerating
			}
			if progress.Status == domain.AssessmentGenerationStatusFailed && session.CurrentIndex >= session.GeneratedCount {
				return SubmitAnswerResult{}, ErrAssessmentGenFailed
			}
		}
	}

	current, err := s.questionRepo.GetByIndex(ctx, session.ID, session.CurrentIndex)
	if err != nil {
		return SubmitAnswerResult{}, ErrAssessmentNotFound
	}
	if current.ID != in.QuestionID {
		return SubmitAnswerResult{}, ErrInvalidAssessmentInput
	}
	optionID := strings.TrimSpace(in.OptionID)
	if !isValidAssessmentOptionID(optionID, current.Options) {
		return SubmitAnswerResult{}, ErrInvalidAssessmentInput
	}

	if current.CorrectOptionID == optionID {
		session.CorrectCount++
	}
	if err := s.questionRepo.SaveAnswer(ctx, session.ID, session.CurrentIndex, optionID); err != nil {
		return SubmitAnswerResult{}, err
	}
	session.CurrentIndex++

	settings, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return SubmitAnswerResult{}, err
	}

	if session.CurrentIndex%assessmentGroupSize == 0 {
		updatedSession, shouldStop, err := s.evaluateCompletionAtBoundary(ctx, session, settings)
		if err != nil {
			return SubmitAnswerResult{}, err
		}
		session = updatedSession
		if shouldStop {
			return s.completeAssessment(ctx, session)
		}
	}

	if session.CurrentIndex >= session.QuestionCount {
		return s.completeAssessment(ctx, session)
	}

	isPrefetching := false
	if session.CurrentIndex >= session.GeneratedCount {
		updatedSession, err := s.appendQuestionsSync(ctx, session, settings, assessmentGroupSize)
		if err != nil {
			return SubmitAnswerResult{}, err
		}
		session = updatedSession
	} else if shouldPrefetchNextGroup(session) {
		isPrefetching = s.prefetchNextGroup(session, settings)
	}

	if err := s.persistSessionState(ctx, session); err != nil {
		return SubmitAnswerResult{}, err
	}

	nextQuestion, err := s.questionRepo.GetByIndex(ctx, session.ID, session.CurrentIndex)
	if err != nil {
		return SubmitAnswerResult{}, ErrAssessmentNotFound
	}
	scoreBase := session.CurrentIndex
	if scoreBase <= 0 {
		scoreBase = 1
	}
	score := int(float64(session.CorrectCount) / float64(scoreBase) * 100)
	clean := sanitizeQuestion(nextQuestion)

	return SubmitAnswerResult{
		SessionID:         session.ID,
		Completed:         false,
		Progress:          session.CurrentIndex,
		Total:             session.QuestionCount,
		MinQuestionCount:  session.MinQuestionCount,
		GeneratedCount:    session.GeneratedCount,
		Question:          &clean,
		Score:             score,
		CorrectCnt:        session.CorrectCount,
		CurrentDifficulty: session.CurrentDifficulty,
		StableGroupCount:  session.StableGroupCount,
		Confidence:        roundFloat(session.Confidence, 4),
		CanStopEarly:      session.CanStopEarly,
		GroupLoadStates:   buildGroupLoadStates(session, isPrefetching),
	}, nil
}

func (s AssessmentService) StartAsync(ctx context.Context, in StartAssessmentInput) (StartAssessmentResult, error) {
	startedAt := time.Now()
	session, settings, err := s.prepareStart(ctx, in)
	if err != nil {
		return StartAssessmentResult{}, err
	}
	if s.progressRepo == nil {
		return StartAssessmentResult{}, errors.New("assessment progress repo not configured")
	}

	created, err := s.sessionRepo.Create(ctx, session)
	if err != nil {
		return StartAssessmentResult{}, err
	}
	if err := s.progressRepo.Init(ctx, domain.AssessmentGenerationProgress{
		SessionID: created.ID,
		Total:     created.QuestionCount,
		Generated: 0,
		Status:    domain.AssessmentGenerationStatusGenerating,
	}); err != nil {
		return StartAssessmentResult{}, err
	}

	go s.generateAssessmentQuestions(context.Background(), created, strings.TrimSpace(in.TargetLevel), strings.TrimSpace(in.LearningIntent), settings)

	slog.Info("assessment start async accepted",
		slog.String("session_id", created.ID),
		slog.String("user_id", created.UserID),
		slog.String("domain", created.Domain),
		slog.String("target_level", created.TargetLevel),
		slog.Int("total", created.QuestionCount),
		slog.String("current_difficulty", created.CurrentDifficulty),
		slog.Int64("elapsed_ms", time.Since(startedAt).Milliseconds()),
	)

	return StartAssessmentResult{
		SessionID:        created.ID,
		Total:            created.QuestionCount,
		MinQuestionCount: created.MinQuestionCount,
		Status:           domain.AssessmentGenerationStatusGenerating,
	}, nil
}

func (s AssessmentService) GetAssessmentProgress(ctx context.Context, sessionID string) (AssessmentProgressResult, error) {
	if strings.TrimSpace(sessionID) == "" {
		return AssessmentProgressResult{}, ErrInvalidAssessmentInput
	}
	if s.progressRepo == nil {
		return AssessmentProgressResult{}, errors.New("assessment progress repo not configured")
	}
	progress, err := s.progressRepo.GetBySessionID(ctx, strings.TrimSpace(sessionID))
	if err != nil {
		return AssessmentProgressResult{}, ErrAssessmentNotFound
	}

	result := AssessmentProgressResult{
		SessionID:        progress.SessionID,
		Total:            progress.Total,
		MinQuestionCount: 0,
		Generated:        progress.Generated,
		Status:           progress.Status,
		Error:            progress.Error,
	}
	if progress.Status == domain.AssessmentGenerationStatusReady {
		session, err := s.sessionRepo.GetByID(ctx, progress.SessionID)
		if err == nil {
			result.MinQuestionCount = session.MinQuestionCount
			result.CurrentDifficulty = session.CurrentDifficulty
			result.StableGroupCount = session.StableGroupCount
			result.Confidence = session.Confidence
			result.CanStopEarly = session.CanStopEarly
			result.GroupLoadStates = buildGroupLoadStates(session, progress.Status == domain.AssessmentGenerationStatusGenerating)
		}
		first, err := s.questionRepo.GetByIndex(ctx, progress.SessionID, 0)
		if err != nil {
			return AssessmentProgressResult{}, ErrAssessmentNotFound
		}
		clean := sanitizeQuestion(first)
		result.Question = &clean
	}
	return result, nil
}

func (s AssessmentService) GetBaselinesByUserID(ctx context.Context, userID string) ([]domain.Baseline, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidAssessmentInput
	}
	return s.baselineRepo.GetByUserID(ctx, strings.TrimSpace(userID))
}

func (s AssessmentService) GetBaselineReportsByUserID(ctx context.Context, userID string) ([]domain.BaselineReport, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrInvalidAssessmentInput
	}
	if s.reportRepo == nil {
		return nil, errors.New("baseline report repo not configured")
	}
	return s.reportRepo.GetReportsByUserID(ctx, strings.TrimSpace(userID))
}

func (s AssessmentService) DeleteBaselineReportBySessionID(ctx context.Context, sessionID string) error {
	if strings.TrimSpace(sessionID) == "" {
		return ErrInvalidAssessmentInput
	}
	if s.reportRepo == nil {
		return errors.New("baseline report repo not configured")
	}
	if err := s.reportRepo.DeleteReportBySessionID(ctx, strings.TrimSpace(sessionID)); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrBaselineReportNotFound
		}
		return err
	}
	return nil
}

func (s AssessmentService) buildBaselineReport(ctx context.Context, session domain.AssessmentSession, baseline domain.Baseline) (domain.BaselineReport, error) {
	questions, err := s.questionRepo.ListBySessionID(ctx, session.ID)
	if err != nil {
		return domain.BaselineReport{}, err
	}
	now := time.Now()
	type topicAggregate struct {
		topicName     string
		weightedScore float64
		weightTotal   float64
		evidenceCount int
		correctCount  int
	}
	aggregates := map[string]*topicAggregate{}
	for _, question := range questions {
		topicID, topicName := normalizeTopic(session.Domain, question.SkillTag, question.Prompt)
		weight := difficultyWeight(question.Difficulty)
		agg := aggregates[topicID]
		if agg == nil {
			agg = &topicAggregate{topicName: topicName}
			aggregates[topicID] = agg
		}
		agg.weightTotal += weight
		agg.evidenceCount++
		if question.SelectedOptionID != "" && question.SelectedOptionID == question.CorrectOptionID {
			agg.weightedScore += weight
			agg.correctCount++
		}
	}

	topics := make([]domain.BaselineTopicScore, 0, len(aggregates))
	var totalScore float64
	var totalConfidence float64
	totalEvidence := 0
	for topicID, agg := range aggregates {
		score := 0.0
		if agg.weightTotal > 0 {
			score = agg.weightedScore / agg.weightTotal
		}
		confidence := 0.35 + minFloat(float64(agg.evidenceCount)/6, 0.5) + minFloat(score*0.15, 0.15)
		if confidence > 1 {
			confidence = 1
		}
		topics = append(topics, domain.BaselineTopicScore{
			TopicID:       topicID,
			TopicName:     agg.topicName,
			Score:         roundFloat(score, 4),
			Confidence:    roundFloat(confidence, 4),
			EvidenceCount: agg.evidenceCount,
			UpdatedAt:     now,
		})
		totalScore += score
		totalConfidence += confidence
		totalEvidence += agg.evidenceCount
	}

	sortTopicScores(topics)

	coverage := 0.0
	answeredCount := session.CurrentIndex
	if answeredCount <= 0 {
		answeredCount = session.QuestionCount
	}
	if answeredCount > 0 {
		coverage = float64(totalEvidence) / float64(answeredCount)
	}
	overallScore := float64(baseline.Score) / 100
	if len(topics) > 0 {
		overallScore = totalScore / float64(len(topics))
	}
	confidence := 0.45
	if len(topics) > 0 {
		confidence = totalConfidence / float64(len(topics))
	}

	return domain.BaselineReport{
		SessionID:       session.ID,
		UserID:          session.UserID,
		Domain:          session.Domain,
		Version:         domain.BaselineReportVersionV1,
		GeneratedAt:     now,
		UpdatedAt:       now,
		OverallScore:    roundFloat(overallScore, 4),
		OverallLevel:    baseline.Level,
		TopicCount:      len(topics),
		Coverage:        roundFloat(coverage, 4),
		Confidence:      roundFloat(confidence, 4),
		Topics:          topics,
		SummaryMarkdown: buildReportSummary(session.Domain, baseline.Level, topics),
	}, nil
}

func (s AssessmentService) sessionPlanner() llm.AssessmentSessionPlanner {
	planner, ok := s.llmGenerator.(llm.AssessmentSessionPlanner)
	if !ok {
		return nil
	}
	return planner
}

func (s AssessmentService) resolveQuestionCeiling(ctx context.Context, in StartAssessmentInput, settings domain.LLMSettings) int {
	minCount := clampQuestionCeiling(in.QuestionCount, in.QuestionCount)
	planner := s.sessionPlanner()
	if planner == nil {
		return minCount
	}

	plan, err := planner.RecommendQuestionBudget(ctx, llm.AssessmentBudgetPlanInput{
		Domain:           strings.TrimSpace(in.Domain),
		TargetLevel:      strings.TrimSpace(in.TargetLevel),
		LearningIntent:   strings.TrimSpace(in.LearningIntent),
		MinQuestionCount: minCount,
		Settings:         settings,
	})
	if err != nil {
		return minCount
	}
	return clampQuestionCeiling(plan.RecommendedMaxQuestionCount, minCount)
}

func (s AssessmentService) buildEvaluationTopics(questions []domain.AssessmentQuestion) []llm.AssessmentEvidenceTopic {
	type topicAggregate struct {
		correctCount  int
		evidenceCount int
		weightedScore float64
		weightTotal   float64
	}
	aggregates := map[string]*topicAggregate{}
	order := make([]string, 0)
	for _, question := range questions {
		topicID, topicName := normalizeTopic("", question.SkillTag, question.Prompt)
		key := topicID + "|" + topicName
		agg := aggregates[key]
		if agg == nil {
			agg = &topicAggregate{}
			aggregates[key] = agg
			order = append(order, key)
		}
		agg.evidenceCount++
		weight := difficultyWeight(question.Difficulty)
		agg.weightTotal += weight
		if question.SelectedOptionID != "" && question.SelectedOptionID == question.CorrectOptionID {
			agg.correctCount++
			agg.weightedScore += weight
		}
	}

	topics := make([]llm.AssessmentEvidenceTopic, 0, len(order))
	for _, key := range order {
		parts := strings.SplitN(key, "|", 2)
		topicName := parts[0]
		if len(parts) == 2 {
			topicName = parts[1]
		}
		agg := aggregates[key]
		score := 0.0
		if agg.weightTotal > 0 {
			score = agg.weightedScore / agg.weightTotal
		}
		strength := "uncertain"
		switch {
		case score >= 0.8:
			strength = "strong"
		case score <= 0.4:
			strength = "weak"
		default:
			strength = "mixed"
		}
		topics = append(topics, llm.AssessmentEvidenceTopic{
			TopicName:       topicName,
			EvidenceCount:   agg.evidenceCount,
			CorrectCount:    agg.correctCount,
			WeightedScore:   roundFloat(score, 4),
			CurrentStrength: strength,
		})
	}
	return topics
}

func (s AssessmentService) evaluateCompletionAtBoundary(ctx context.Context, session domain.AssessmentSession, settings domain.LLMSettings) (domain.AssessmentSession, bool, error) {
	questions, err := s.questionRepo.ListBySessionID(ctx, session.ID)
	if err != nil {
		return session, false, err
	}
	if session.CurrentIndex > len(questions) {
		return session, false, ErrAssessmentNotFound
	}
	answered := questions[:session.CurrentIndex]
	groupStart := session.CurrentIndex - assessmentGroupSize
	if groupStart < 0 {
		groupStart = 0
	}
	recentAccuracy := batchAccuracy(answered[groupStart:session.CurrentIndex])

	nextDifficulty, stableGroupCount := nextAdaptiveDifficulty(session.CurrentDifficulty, recentAccuracy, session.StableGroupCount)
	session.CurrentDifficulty = nextDifficulty
	session.StableGroupCount = stableGroupCount
	if session.CurrentIndex < session.MinQuestionCount {
		session.CanStopEarly = false
		session.Confidence = 0
		return session, false, nil
	}

	planner := s.sessionPlanner()
	if planner == nil {
		session.CanStopEarly = session.CurrentIndex >= session.MinQuestionCount && recentAccuracy >= 0.85
		session.Confidence = roundFloat(minFloat(0.55+recentAccuracy*0.4, 0.92), 4)
		return session, session.CanStopEarly, nil
	}

	decision, err := planner.EvaluateCompletion(ctx, llm.AssessmentCompletionInput{
		Domain:                      session.Domain,
		TargetLevel:                 session.TargetLevel,
		LearningIntent:              session.LearningIntent,
		MinQuestionCount:            session.MinQuestionCount,
		RecommendedMaxQuestionCount: session.QuestionCount,
		AnsweredQuestionCount:       session.CurrentIndex,
		CorrectCount:                session.CorrectCount,
		CurrentDifficulty:           session.CurrentDifficulty,
		StableGroupCount:            session.StableGroupCount,
		RecentAccuracy:              roundFloat(recentAccuracy, 4),
		Topics:                      s.buildEvaluationTopics(answered),
		Settings:                    settings,
	})
	if err != nil {
		session.CanStopEarly = false
		session.Confidence = roundFloat(minFloat(0.45+recentAccuracy*0.25, 0.7), 4)
		return session, false, nil
	}
	session.Confidence = roundFloat(decision.Confidence, 4)
	session.CanStopEarly = decision.ShouldStop
	return session, decision.ShouldStop, nil
}

func (s AssessmentService) completeAssessment(ctx context.Context, session domain.AssessmentSession) (SubmitAnswerResult, error) {
	session.Completed = true
	scoreBase := session.CurrentIndex
	if scoreBase <= 0 {
		scoreBase = 1
	}
	score := int(float64(session.CorrectCount) / float64(scoreBase) * 100)
	baseline := domain.Baseline{
		UserID: session.UserID,
		Domain: session.Domain,
		Score:  score,
		Level:  levelByScore(score),
	}
	if err := s.baselineRepo.Upsert(ctx, baseline); err != nil {
		return SubmitAnswerResult{}, err
	}
	report, err := s.buildBaselineReport(ctx, session, baseline)
	if err != nil {
		return SubmitAnswerResult{}, err
	}
	if s.reportRepo != nil {
		if err := s.reportRepo.UpsertReport(ctx, report); err != nil {
			return SubmitAnswerResult{}, err
		}
	}
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return SubmitAnswerResult{}, err
	}
	return SubmitAnswerResult{
		SessionID:         session.ID,
		Completed:         true,
		Progress:          session.CurrentIndex,
		Total:             session.QuestionCount,
		MinQuestionCount:  session.MinQuestionCount,
		GeneratedCount:    session.GeneratedCount,
		Baseline:          &baseline,
		Report:            &report,
		Score:             score,
		CorrectCnt:        session.CorrectCount,
		CurrentDifficulty: session.CurrentDifficulty,
		StableGroupCount:  session.StableGroupCount,
		Confidence:        roundFloat(session.Confidence, 4),
		CanStopEarly:      session.CanStopEarly,
		GroupLoadStates:   buildGroupLoadStates(session, false),
	}, nil
}

func (s AssessmentService) appendQuestionsSync(ctx context.Context, session domain.AssessmentSession, settings domain.LLMSettings, batchSize int) (domain.AssessmentSession, error) {
	actualBatchSize := adaptiveBatchSize(session.QuestionCount, session.GeneratedCount)
	if batchSize > 0 && batchSize < actualBatchSize {
		actualBatchSize = batchSize
	}
	if actualBatchSize <= 0 {
		return session, nil
	}
	questionsToAdd, err := s.prepareAdaptiveBatch(ctx, session, actualBatchSize, settings)
	if err != nil {
		return session, err
	}
	if err := s.questionRepo.SaveBatch(ctx, session.ID, questionsToAdd); err != nil {
		return session, err
	}
	session.GeneratedCount += len(questionsToAdd)
	if s.progressRepo != nil {
		_ = s.progressRepo.UpdateProgress(ctx, domain.AssessmentGenerationProgress{
			SessionID: session.ID,
			Total:     session.QuestionCount,
			Generated: session.GeneratedCount,
			Status:    domain.AssessmentGenerationStatusReady,
		})
	}
	return session, nil
}

func (s AssessmentService) prefetchNextGroup(session domain.AssessmentSession, settings domain.LLMSettings) bool {
	if s.progressRepo == nil || session.GeneratedCount >= session.QuestionCount {
		return false
	}
	progress, err := s.progressRepo.GetBySessionID(context.Background(), session.ID)
	if err == nil && progress.Status == domain.AssessmentGenerationStatusGenerating {
		return true
	}
	_ = s.progressRepo.UpdateProgress(context.Background(), domain.AssessmentGenerationProgress{
		SessionID: session.ID,
		Total:     session.QuestionCount,
		Generated: session.GeneratedCount,
		Status:    domain.AssessmentGenerationStatusGenerating,
	})
	go func(snapshot domain.AssessmentSession) {
		updated, err := s.appendQuestionsSync(context.Background(), snapshot, settings, assessmentGroupSize)
		if err != nil {
			_ = s.progressRepo.UpdateProgress(context.Background(), domain.AssessmentGenerationProgress{
				SessionID: snapshot.ID,
				Total:     snapshot.QuestionCount,
				Generated: snapshot.GeneratedCount,
				Status:    domain.AssessmentGenerationStatusFailed,
				Error:     err.Error(),
			})
			return
		}
		_ = s.persistGeneratedCount(context.Background(), snapshot.ID, updated.GeneratedCount)
	}(session)
	return true
}

func (s AssessmentService) persistSessionState(ctx context.Context, session domain.AssessmentSession) error {
	latest, err := s.sessionRepo.GetByID(ctx, session.ID)
	if err == nil && latest.GeneratedCount > session.GeneratedCount {
		session.GeneratedCount = latest.GeneratedCount
	}
	return s.sessionRepo.Update(ctx, session)
}

func (s AssessmentService) persistGeneratedCount(ctx context.Context, sessionID string, generatedCount int) error {
	latest, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}
	if generatedCount <= latest.GeneratedCount {
		return nil
	}
	latest.GeneratedCount = generatedCount
	return s.sessionRepo.Update(ctx, latest)
}

func (s AssessmentService) prepareStart(ctx context.Context, in StartAssessmentInput) (domain.AssessmentSession, domain.LLMSettings, error) {
	targetLevel := domain.NormalizeAssessmentTargetLevel(in.TargetLevel)
	if strings.TrimSpace(in.UserID) == "" || strings.TrimSpace(in.Domain) == "" || targetLevel == "" || in.QuestionCount < 30 {
		return domain.AssessmentSession{}, domain.LLMSettings{}, ErrInvalidAssessmentInput
	}

	settings, err := s.settingsRepo.Get(ctx)
	if err != nil {
		return domain.AssessmentSession{}, domain.LLMSettings{}, err
	}
	if strings.TrimSpace(settings.Model) == "" || strings.TrimSpace(settings.APIKey) == "" {
		return domain.AssessmentSession{}, domain.LLMSettings{}, ErrLLMNotConfigured
	}
	in.TargetLevel = targetLevel
	recommendedMax := s.resolveQuestionCeiling(ctx, in, settings)

	session := domain.AssessmentSession{
		ID:                fmt.Sprintf("asmt-%d", time.Now().UnixNano()),
		UserID:            strings.TrimSpace(in.UserID),
		Domain:            strings.TrimSpace(in.Domain),
		TargetLevel:       targetLevel,
		LearningIntent:    strings.TrimSpace(in.LearningIntent),
		QuestionCount:     recommendedMax,
		MinQuestionCount:  in.QuestionCount,
		GeneratedCount:    0,
		CurrentIndex:      0,
		CorrectCount:      0,
		CurrentDifficulty: initialDifficulty(targetLevel),
		StableGroupCount:  0,
		Confidence:        0,
		CanStopEarly:      false,
		Completed:         false,
	}
	return session, settings, nil
}

func (s AssessmentService) generateAssessmentQuestions(ctx context.Context, session domain.AssessmentSession, targetLevel string, learningIntent string, settings domain.LLMSettings) {
	startedAt := time.Now()
	session.TargetLevel = targetLevel
	session.LearningIntent = learningIntent
	questions, err := s.prepareAdaptiveBatch(
		ctx,
		session,
		initialBufferSize(session.QuestionCount, session.GeneratedCount),
		settings,
	)
	if err != nil {
		log.Printf(
			"[assessment] initial batch failed session=%s domain=%s difficulty=%s elapsed_ms=%d err=%v",
			session.ID,
			session.Domain,
			session.CurrentDifficulty,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		_ = s.progressRepo.UpdateProgress(ctx, domain.AssessmentGenerationProgress{
			SessionID: session.ID,
			Total:     session.QuestionCount,
			Generated: 0,
			Status:    domain.AssessmentGenerationStatusFailed,
			Error:     err.Error(),
		})
		return
	}
	if err := s.questionRepo.SaveBatch(ctx, session.ID, questions); err != nil {
		log.Printf(
			"[assessment] initial batch save failed session=%s generated=%d elapsed_ms=%d err=%v",
			session.ID,
			len(questions),
			time.Since(startedAt).Milliseconds(),
			err,
		)
		_ = s.progressRepo.UpdateProgress(ctx, domain.AssessmentGenerationProgress{
			SessionID: session.ID,
			Total:     session.QuestionCount,
			Generated: 0,
			Status:    domain.AssessmentGenerationStatusFailed,
			Error:     err.Error(),
		})
		return
	}
	session.GeneratedCount += len(questions)
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		log.Printf(
			"[assessment] initial batch session update failed session=%s generated=%d elapsed_ms=%d err=%v",
			session.ID,
			session.GeneratedCount,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		_ = s.progressRepo.UpdateProgress(ctx, domain.AssessmentGenerationProgress{
			SessionID: session.ID,
			Total:     session.QuestionCount,
			Generated: session.GeneratedCount,
			Status:    domain.AssessmentGenerationStatusFailed,
			Error:     err.Error(),
		})
		return
	}
	log.Printf(
		"[assessment] initial batch ready session=%s domain=%s difficulty=%s generated=%d total=%d elapsed_ms=%d",
		session.ID,
		session.Domain,
		session.CurrentDifficulty,
		session.GeneratedCount,
		session.QuestionCount,
		time.Since(startedAt).Milliseconds(),
	)
	_ = s.progressRepo.UpdateProgress(ctx, domain.AssessmentGenerationProgress{
		SessionID: session.ID,
		Total:     session.QuestionCount,
		Generated: session.GeneratedCount,
		Status:    domain.AssessmentGenerationStatusReady,
	})
}

func sanitizeQuestion(question domain.AssessmentQuestion) domain.AssessmentQuestion {
	question.CorrectOptionID = ""
	return question
}

func levelByScore(score int) string {
	clamped := score
	if clamped < 0 {
		clamped = 0
	}
	if clamped > 100 {
		clamped = 100
	}

	tiers := []string{"新人", "进阶", "高级", "顶尖"}
	subLevels := []string{"一阶", "二阶", "三阶", "四阶"}
	bucket := clamped * 16 / 101
	return fmt.Sprintf("%s·%s", tiers[bucket/4], subLevels[bucket%4])
}

func (s AssessmentService) generateQuestionsInBatches(ctx context.Context, in llm.AssessmentGenerationInput, onBatchGenerated func(generated int, total int)) ([]domain.AssessmentQuestion, error) {
	startedAt := time.Now()
	remaining := in.QuestionCount
	questions := make([]domain.AssessmentQuestion, 0, in.QuestionCount)

	for remaining > 0 {
		batchCount := assessmentGenerationBatchSize
		if remaining < batchCount {
			batchCount = remaining
		}

		batchStartedAt := time.Now()
		items, err := s.llmGenerator.Generate(ctx, llm.AssessmentGenerationInput{
			Domain:         in.Domain,
			TargetLevel:    in.TargetLevel,
			DifficultyBand: in.DifficultyBand,
			LearningIntent: in.LearningIntent,
			QuestionCount:  batchCount,
			Settings:       in.Settings,
		})
		if err != nil {
			log.Printf(
				"[assessment] llm batch failed domain=%s target_level=%s batch_size=%d generated_so_far=%d total=%d elapsed_ms=%d err=%v",
				in.Domain,
				in.TargetLevel,
				batchCount,
				len(questions),
				in.QuestionCount,
				time.Since(batchStartedAt).Milliseconds(),
				err,
			)
			return nil, err
		}
		log.Printf(
			"[assessment] llm batch generated domain=%s target_level=%s batch_size=%d generated_so_far=%d total=%d elapsed_ms=%d",
			in.Domain,
			in.TargetLevel,
			batchCount,
			len(questions)+len(items),
			in.QuestionCount,
			time.Since(batchStartedAt).Milliseconds(),
		)

		questions = append(questions, items...)
		remaining -= batchCount
		if onBatchGenerated != nil {
			onBatchGenerated(len(questions), in.QuestionCount)
		}
	}

	for i := range questions {
		questions[i].ID = fmt.Sprintf("q-%d", i+1)
	}
	log.Printf(
		"[assessment] llm batches completed domain=%s target_level=%s total=%d elapsed_ms=%d",
		in.Domain,
		in.TargetLevel,
		len(questions),
		time.Since(startedAt).Milliseconds(),
	)
	return questions, nil
}

func (s AssessmentService) prepareAdaptiveBatch(ctx context.Context, session domain.AssessmentSession, batchSize int, settings domain.LLMSettings) ([]domain.AssessmentQuestion, error) {
	startedAt := time.Now()
	if batchSize <= 0 {
		return []domain.AssessmentQuestion{}, nil
	}
	usedQuestions, err := s.questionRepo.ListBySessionID(ctx, session.ID)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(usedQuestions)+batchSize)
	for _, q := range usedQuestions {
		seen[fingerprintQuestion(q)] = struct{}{}
	}

	bankStartedAt := time.Now()
	existing, err := s.pickFromQuestionBank(ctx, session.UserID, session.Domain, session.TargetLevel, session.CurrentDifficulty, batchSize, false)
	if err != nil {
		return nil, err
	}
	existing = filterUniqueQuestions(existing, seen)
	log.Printf(
		"[assessment] bank lookup session=%s domain=%s difficulty=%s requested=%d hit=%d allow_fallback=%t elapsed_ms=%d",
		session.ID,
		session.Domain,
		session.CurrentDifficulty,
		batchSize,
		len(existing),
		false,
		time.Since(bankStartedAt).Milliseconds(),
	)

	missing := batchSize - len(existing)
	generated := make([]domain.AssessmentQuestion, 0)
	generationAttempts := 0
	for missing > 0 {
		generationAttempts++
		if generationAttempts > 3 {
			break
		}
		log.Printf(
			"[assessment] batch requires llm session=%s domain=%s difficulty=%s requested=%d bank_hit=%d llm_missing=%d attempt=%d",
			session.ID,
			session.Domain,
			session.CurrentDifficulty,
			batchSize,
			len(existing),
			missing,
			generationAttempts,
		)
		candidates, err := s.generateQuestionsInBatches(ctx, llm.AssessmentGenerationInput{
			Domain:         session.Domain,
			TargetLevel:    session.TargetLevel,
			DifficultyBand: session.CurrentDifficulty,
			LearningIntent: session.LearningIntent,
			QuestionCount:  missing,
			Settings:       settings,
		}, nil)
		if err != nil {
			return nil, err
		}
		uniqueCandidates := filterUniqueQuestions(candidates, seen)
		generated = append(generated, uniqueCandidates...)
		if s.bankRepo != nil {
			saveStartedAt := time.Now()
			if err := s.bankRepo.SaveToBank(ctx, session.Domain, session.CurrentDifficulty, candidates); err != nil {
				return nil, err
			}
			log.Printf(
				"[assessment] bank save session=%s domain=%s difficulty=%s saved=%d unique_for_session=%d elapsed_ms=%d",
				session.ID,
				session.Domain,
				session.CurrentDifficulty,
				len(candidates),
				len(uniqueCandidates),
				time.Since(saveStartedAt).Milliseconds(),
			)
		}
		missing = batchSize - len(existing) - len(generated)
	}

	combined := append(existing, generated...)
	if len(combined) < batchSize {
		return nil, fmt.Errorf("insufficient questions: got %d expected %d", len(combined), batchSize)
	}
	shuffleQuestions(combined)
	combined = combined[:batchSize]
	for i := range combined {
		combined[i].ID = fmt.Sprintf("q-%d", session.GeneratedCount+i+1)
	}
	log.Printf(
		"[assessment] batch prepared session=%s domain=%s difficulty=%s requested=%d bank_hit=%d llm_generated=%d elapsed_ms=%d",
		session.ID,
		session.Domain,
		session.CurrentDifficulty,
		batchSize,
		len(existing),
		len(generated),
		time.Since(startedAt).Milliseconds(),
	)
	return combined, nil
}

func (s AssessmentService) evaluateAndGenerateNextBatch(ctx context.Context, session domain.AssessmentSession, settings domain.LLMSettings) (domain.AssessmentSession, error) {
	questions, err := s.questionRepo.ListBySessionID(ctx, session.ID)
	if err != nil {
		return session, err
	}
	groupStart := session.CurrentIndex - assessmentGroupSize
	if groupStart < 0 {
		groupStart = 0
	}
	if session.CurrentIndex > len(questions) {
		return session, ErrAssessmentNotFound
	}
	recentGroup := questions[groupStart:session.CurrentIndex]
	nextDifficulty, stableGroupCount := nextAdaptiveDifficulty(session.CurrentDifficulty, batchAccuracy(recentGroup), session.StableGroupCount)
	session.CurrentDifficulty = nextDifficulty
	session.StableGroupCount = stableGroupCount

	batchSize := adaptiveBatchSize(session.QuestionCount, session.GeneratedCount)
	questionsToAdd, err := s.prepareAdaptiveBatch(ctx, session, batchSize, settings)
	if err != nil {
		return session, err
	}
	if err := s.questionRepo.SaveBatch(ctx, session.ID, questionsToAdd); err != nil {
		return session, err
	}
	session.GeneratedCount += len(questionsToAdd)
	if s.progressRepo != nil {
		_ = s.progressRepo.UpdateProgress(ctx, domain.AssessmentGenerationProgress{
			SessionID: session.ID,
			Total:     session.QuestionCount,
			Generated: session.GeneratedCount,
			Status:    domain.AssessmentGenerationStatusReady,
		})
	}
	return session, nil
}

func (s AssessmentService) pickFromQuestionBank(ctx context.Context, userID string, domainName string, targetLevel string, difficultyBand string, limit int, allowFallback bool) ([]domain.AssessmentQuestion, error) {
	if s.bankRepo == nil || limit <= 0 {
		return []domain.AssessmentQuestion{}, nil
	}

	items := make([]domain.AssessmentQuestion, 0, limit)
	seen := map[string]struct{}{}

	appendUnique := func(candidates []domain.AssessmentQuestion) {
		for _, q := range candidates {
			if len(items) >= limit {
				return
			}
			key := fingerprintQuestion(q)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			items = append(items, q)
		}
	}

	fetchLimit := limit * 6
	if fetchLimit < limit {
		fetchLimit = limit
	}

	targeted, err := s.bankRepo.ListByDomainAndDifficultyForUser(ctx, userID, domainName, difficultyBand, fetchLimit)
	if err != nil {
		return nil, err
	}
	sortQuestionsByDifficultyLevel(targeted, targetLevel, difficultyBand)
	appendUnique(targeted)

	if allowFallback && len(items) < limit && strings.TrimSpace(difficultyBand) != "" {
		fallbackBand := fallbackDifficultyBand(difficultyBand)
		if fallbackBand != "" {
			fallback, err := s.bankRepo.ListByDomainAndDifficultyForUser(ctx, userID, domainName, fallbackBand, fetchLimit)
			if err != nil {
				return nil, err
			}
			sortQuestionsByDifficultyLevel(fallback, targetLevel, fallbackBand)
			appendUnique(fallback)
		}
	}
	return items, nil
}

func shuffleQuestions(items []domain.AssessmentQuestion) {
	if len(items) <= 1 {
		return
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(items), func(i, j int) {
		items[i], items[j] = items[j], items[i]
	})
}

func sortQuestionsByDifficultyLevel(items []domain.AssessmentQuestion, targetLevel string, difficultyBand string) {
	if len(items) <= 1 {
		return
	}

	targetRank := preferredQuestionLevelRank(targetLevel, difficultyBand)
	sort.SliceStable(items, func(i, j int) bool {
		leftRank := domain.AssessmentLevelRank(items[i].DifficultyLevel)
		rightRank := domain.AssessmentLevelRank(items[j].DifficultyLevel)
		if leftRank == -1 && rightRank == -1 {
			return false
		}
		if leftRank == -1 {
			return false
		}
		if rightRank == -1 {
			return true
		}

		leftDistance := leftRank - targetRank
		if leftDistance < 0 {
			leftDistance = -leftDistance
		}
		rightDistance := rightRank - targetRank
		if rightDistance < 0 {
			rightDistance = -rightDistance
		}
		if leftDistance == rightDistance {
			return leftRank < rightRank
		}
		return leftDistance < rightDistance
	})
}

func preferredQuestionLevelRank(targetLevel string, difficultyBand string) int {
	targetRank := domain.AssessmentLevelRank(targetLevel)
	if targetRank >= 0 && domain.AssessmentDifficultyBand(targetLevel) == normalizeDifficulty(difficultyBand) {
		return targetRank
	}

	levels := domain.AssessmentLevelsForBand(difficultyBand)
	if len(levels) == 0 {
		return domain.AssessmentLevelRank(domain.DefaultAssessmentLevelForBand(difficultyBand))
	}

	targetBandOrder := difficultyBandOrder(domain.AssessmentDifficultyBand(targetLevel))
	currentBandOrder := difficultyBandOrder(difficultyBand)
	if targetBandOrder > currentBandOrder {
		return domain.AssessmentLevelRank(levels[len(levels)-1])
	}
	return domain.AssessmentLevelRank(levels[0])
}

func difficultyBandOrder(band string) int {
	switch normalizeDifficulty(band) {
	case "foundation":
		return 0
	case "advanced":
		return 2
	default:
		return 1
	}
}

func fallbackDifficultyBand(band string) string {
	switch normalizeDifficulty(band) {
	case "foundation":
		return "intermediate"
	case "advanced":
		return "intermediate"
	case "intermediate":
		return "foundation"
	default:
		return ""
	}
}

func fingerprintQuestion(q domain.AssessmentQuestion) string {
	return domain.AssessmentQuestionFingerprint(q)
}

func filterUniqueQuestions(candidates []domain.AssessmentQuestion, seen map[string]struct{}) []domain.AssessmentQuestion {
	if len(candidates) == 0 {
		return []domain.AssessmentQuestion{}
	}

	items := make([]domain.AssessmentQuestion, 0, len(candidates))
	for _, q := range candidates {
		key := fingerprintQuestion(q)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		items = append(items, q)
	}
	return items
}

func normalizeTopic(domainName string, skillTag string, prompt string) (string, string) {
	base := strings.TrimSpace(skillTag)
	if base == "" {
		base = strings.TrimSpace(prompt)
	}
	if base == "" {
		base = strings.TrimSpace(domainName)
	}
	base = strings.ToLower(base)
	replacer := strings.NewReplacer(
		"（", " ", "）", " ", "(", " ", ")", " ",
		"，", " ", "。", " ", ",", " ", ".", " ",
		"/", " ", "-", " ", "_", " ", ":", " ",
	)
	base = replacer.Replace(base)
	parts := strings.Fields(base)
	if len(parts) > 4 {
		parts = parts[:4]
	}
	if len(parts) == 0 {
		parts = []string{"general"}
	}
	topicID := strings.Join(parts, "-")
	topicName := strings.TrimSpace(skillTag)
	if topicName == "" {
		topicName = strings.Join(parts, " ")
	}
	return topicID, topicName
}

func difficultyWeight(difficulty string) float64 {
	switch strings.TrimSpace(strings.ToLower(difficulty)) {
	case "advanced":
		return 1.25
	case "intermediate":
		return 1
	default:
		return 0.8
	}
}

func sortTopicScores(items []domain.BaselineTopicScore) {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Score > items[i].Score || (items[j].Score == items[i].Score && items[j].EvidenceCount > items[i].EvidenceCount) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
}

func buildReportSummary(domainName string, level string, topics []domain.BaselineTopicScore) string {
	if len(topics) == 0 {
		return fmt.Sprintf("当前在 %s 领域完成了初次结构化基线建模，整体等级为 %s，后续需要更多题目证据来细化 topic 画像。", domainName, level)
	}
	strongest := topics[0]
	weakest := topics[len(topics)-1]
	return fmt.Sprintf("当前在 %s 领域的整体等级为 %s。相对优势 topic 为 %s（%.0f%%），优先补强 %s（%.0f%%）。",
		domainName,
		level,
		strongest.TopicName,
		strongest.Score*100,
		weakest.TopicName,
		weakest.Score*100,
	)
}

func roundFloat(value float64, digits int) float64 {
	pow := 1.0
	for i := 0; i < digits; i++ {
		pow *= 10
	}
	if value >= 0 {
		return float64(int(value*pow+0.5)) / pow
	}
	return float64(int(value*pow-0.5)) / pow
}

func minFloat(a float64, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func adaptiveBatchSize(totalCount int, generatedCount int) int {
	remaining := totalCount - generatedCount
	if remaining <= 0 {
		return 0
	}
	if remaining < assessmentGroupSize {
		return remaining
	}
	return assessmentGroupSize
}

func initialBufferSize(totalCount int, generatedCount int) int {
	remaining := totalCount - generatedCount
	if remaining <= 0 {
		return 0
	}
	if remaining < assessmentInitialBufferSize {
		return remaining
	}
	return assessmentInitialBufferSize
}

func shouldPrefetchNextGroup(session domain.AssessmentSession) bool {
	if session.Completed || session.GeneratedCount >= session.QuestionCount {
		return false
	}
	return session.GeneratedCount-session.CurrentIndex <= assessmentGroupSize
}

func clampQuestionCeiling(value int, minCount int) int {
	if value < minCount {
		value = minCount
	}
	if remainder := value % assessmentGroupSize; remainder != 0 {
		value += assessmentGroupSize - remainder
	}
	return value
}

func buildGroupLoadStates(session domain.AssessmentSession, isGenerating bool) []domain.AssessmentGroupLoadState {
	if session.QuestionCount <= 0 {
		return []domain.AssessmentGroupLoadState{}
	}
	totalGroups := (session.QuestionCount + assessmentGroupSize - 1) / assessmentGroupSize
	currentGroup := session.CurrentIndex/assessmentGroupSize + 1
	if currentGroup > totalGroups {
		currentGroup = totalGroups
	}
	loadedGroups := (session.GeneratedCount + assessmentGroupSize - 1) / assessmentGroupSize
	states := make([]domain.AssessmentGroupLoadState, 0, assessmentFutureWindowSize)
	for offset := 0; offset < assessmentFutureWindowSize; offset++ {
		groupIndex := currentGroup + offset
		if groupIndex > totalGroups {
			break
		}
		status := "unloaded"
		if groupIndex == currentGroup {
			status = "current"
		} else if groupIndex <= loadedGroups {
			status = "loaded"
		} else if isGenerating && groupIndex == loadedGroups+1 {
			status = "loading"
		}
		states = append(states, domain.AssessmentGroupLoadState{
			GroupIndex: groupIndex,
			Status:     status,
		})
	}
	return states
}

func initialDifficulty(targetLevel string) string {
	normalized := normalizeDifficulty(targetLevel)
	if normalized == "" {
		return defaultAssessmentDifficulty
	}
	return normalized
}

func normalizeDifficulty(value string) string {
	switch domain.AssessmentDifficultyBand(value) {
	case "foundation", "advanced", "intermediate":
		return domain.AssessmentDifficultyBand(value)
	default:
		return defaultAssessmentDifficulty
	}
}

func nextAdaptiveDifficulty(currentDifficulty string, accuracy float64, stableGroupCount int) (string, int) {
	current := normalizeDifficulty(currentDifficulty)
	switch {
	case accuracy >= 0.8:
		return shiftDifficulty(current, 1), 0
	case accuracy <= 0.4:
		return shiftDifficulty(current, -1), 0
	default:
		stableGroupCount++
		if stableGroupCount > assessmentStableGroupTarget {
			stableGroupCount = assessmentStableGroupTarget
		}
		return current, stableGroupCount
	}
}

func shiftDifficulty(currentDifficulty string, step int) string {
	levels := []string{"foundation", "intermediate", "advanced"}
	currentIndex := 1
	for idx, level := range levels {
		if level == normalizeDifficulty(currentDifficulty) {
			currentIndex = idx
			break
		}
	}
	nextIndex := currentIndex + step
	if nextIndex < 0 {
		nextIndex = 0
	}
	if nextIndex >= len(levels) {
		nextIndex = len(levels) - 1
	}
	return levels[nextIndex]
}

func batchAccuracy(items []domain.AssessmentQuestion) float64 {
	if len(items) == 0 {
		return 0
	}
	correct := 0
	for _, item := range items {
		if item.SelectedOptionID != "" && item.SelectedOptionID == item.CorrectOptionID {
			correct++
		}
	}
	return float64(correct) / float64(len(items))
}

func isValidAssessmentOptionID(optionID string, options []domain.AssessmentOption) bool {
	if optionID == assessmentUncertainOptionID {
		return true
	}
	for _, option := range options {
		if option.ID == optionID {
			return true
		}
	}
	return false
}
