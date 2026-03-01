package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"botop/apps/api/internal/domain"
	"botop/apps/api/internal/infrastructure/llm"
	repoif "botop/apps/api/internal/repository"
)

type fakeSessionRepo struct {
	items map[string]domain.AssessmentSession
}

func (r *fakeSessionRepo) Create(_ context.Context, session domain.AssessmentSession) (domain.AssessmentSession, error) {
	if r.items == nil {
		r.items = map[string]domain.AssessmentSession{}
	}
	r.items[session.ID] = session
	return session, nil
}

func (r *fakeSessionRepo) GetByID(_ context.Context, id string) (domain.AssessmentSession, error) {
	item, ok := r.items[id]
	if !ok {
		return domain.AssessmentSession{}, fmt.Errorf("not found")
	}
	return item, nil
}

func (r *fakeSessionRepo) Update(_ context.Context, session domain.AssessmentSession) error {
	r.items[session.ID] = session
	return nil
}

type fakeQuestionRepo struct {
	items                map[string][]domain.AssessmentQuestion
	bankItems            map[string][]domain.AssessmentQuestion
	userSeenFingerprints map[string]map[string]struct{}
}

func (r *fakeQuestionRepo) SaveBatch(_ context.Context, sessionID string, questions []domain.AssessmentQuestion) error {
	if r.items == nil {
		r.items = map[string][]domain.AssessmentQuestion{}
	}
	r.items[sessionID] = append(r.items[sessionID], questions...)
	return nil
}

func (r *fakeQuestionRepo) GetByIndex(_ context.Context, sessionID string, index int) (domain.AssessmentQuestion, error) {
	items := r.items[sessionID]
	if index < 0 || index >= len(items) {
		return domain.AssessmentQuestion{}, fmt.Errorf("not found")
	}
	return items[index], nil
}

func (r *fakeQuestionRepo) ListBySessionID(_ context.Context, sessionID string) ([]domain.AssessmentQuestion, error) {
	items := r.items[sessionID]
	out := make([]domain.AssessmentQuestion, len(items))
	copy(out, items)
	return out, nil
}

func (r *fakeQuestionRepo) SaveAnswer(_ context.Context, sessionID string, questionIndex int, selectedOptionID string) error {
	items := r.items[sessionID]
	if questionIndex < 0 || questionIndex >= len(items) {
		return fmt.Errorf("not found")
	}
	items[questionIndex].SelectedOptionID = selectedOptionID
	r.items[sessionID] = items
	return nil
}

func (r *fakeQuestionRepo) SaveToBank(_ context.Context, domainName string, targetLevel string, questions []domain.AssessmentQuestion) error {
	if r.bankItems == nil {
		r.bankItems = map[string][]domain.AssessmentQuestion{}
	}
	key := domainName + "|" + targetLevel
	r.bankItems[key] = append(r.bankItems[key], questions...)
	return nil
}

func (r *fakeQuestionRepo) ListByDomainAndDifficultyForUser(_ context.Context, userID string, domainName string, difficulty string, limit int) ([]domain.AssessmentQuestion, error) {
	if r.bankItems == nil {
		return []domain.AssessmentQuestion{}, nil
	}

	out := make([]domain.AssessmentQuestion, 0, limit)
	if difficulty != "" {
		key := domainName + "|" + difficulty
		out = append(out, r.bankItems[key]...)
	} else {
		prefix := domainName + "|"
		for key, items := range r.bankItems {
			if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
				out = append(out, items...)
			}
		}
	}
	if seen := r.userSeenFingerprints[userID]; len(seen) > 0 {
		filtered := make([]domain.AssessmentQuestion, 0, len(out))
		for _, item := range out {
			if _, exists := seen[domain.AssessmentQuestionFingerprint(item)]; exists {
				continue
			}
			filtered = append(filtered, item)
		}
		out = filtered
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func fakeDifficultyLevel(targetLevel string, difficulty string) string {
	normalized := domain.NormalizeAssessmentTargetLevel(targetLevel)
	if normalized != "" && domain.AssessmentDifficultyBand(normalized) == difficulty {
		return normalized
	}
	return domain.DefaultAssessmentLevelForBand(difficulty)
}

type fakeBaselineRepo struct {
	items             []domain.Baseline
	reports           []domain.BaselineReport
	deleteErr         error
	deletedSessionIDs []string
}

func (r *fakeBaselineRepo) Upsert(_ context.Context, baseline domain.Baseline) error {
	r.items = append(r.items, baseline)
	return nil
}

func (r *fakeBaselineRepo) GetByUserID(_ context.Context, userID string) ([]domain.Baseline, error) {
	out := make([]domain.Baseline, 0)
	for _, item := range r.items {
		if item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (r *fakeBaselineRepo) UpsertReport(_ context.Context, report domain.BaselineReport) error {
	r.reports = append(r.reports, report)
	return nil
}

func (r *fakeBaselineRepo) GetReportsByUserID(_ context.Context, userID string) ([]domain.BaselineReport, error) {
	out := make([]domain.BaselineReport, 0)
	for _, item := range r.reports {
		if item.UserID == userID {
			out = append(out, item)
		}
	}
	return out, nil
}

func (r *fakeBaselineRepo) GetReportByUserIDAndDomain(_ context.Context, userID string, domainName string) (domain.BaselineReport, error) {
	for _, item := range r.reports {
		if item.UserID == userID && item.Domain == domainName {
			return item, nil
		}
	}
	return domain.BaselineReport{}, fmt.Errorf("not found")
}

func (r *fakeBaselineRepo) DeleteReportBySessionID(_ context.Context, sessionID string) error {
	if r.deleteErr != nil {
		return r.deleteErr
	}
	index := -1
	for i, item := range r.reports {
		if item.SessionID == sessionID {
			index = i
			break
		}
	}
	if index < 0 {
		return repoif.ErrNotFound
	}
	r.deletedSessionIDs = append(r.deletedSessionIDs, sessionID)
	r.reports = append(r.reports[:index], r.reports[index+1:]...)
	return nil
}

type fakeSettingsRepo struct{}

func (fakeSettingsRepo) Get(_ context.Context) (domain.LLMSettings, error) {
	return domain.LLMSettings{Provider: domain.LLMProviderOpenAI, Model: "gpt-test", APIKey: "k", BaseURL: "http://x", Temperature: 0.2, TopP: 1, MaxTokens: 1024}, nil
}

func (fakeSettingsRepo) Upsert(_ context.Context, s domain.LLMSettings) (domain.LLMSettings, error) {
	return s, nil
}

type fakeProgressSessionRepo struct {
	fakeSessionRepo
	progress map[string]domain.AssessmentGenerationProgress
}

func (r *fakeProgressSessionRepo) Init(_ context.Context, progress domain.AssessmentGenerationProgress) error {
	if r.progress == nil {
		r.progress = map[string]domain.AssessmentGenerationProgress{}
	}
	r.progress[progress.SessionID] = progress
	return nil
}

func (r *fakeProgressSessionRepo) UpdateProgress(_ context.Context, progress domain.AssessmentGenerationProgress) error {
	if r.progress == nil {
		r.progress = map[string]domain.AssessmentGenerationProgress{}
	}
	r.progress[progress.SessionID] = progress
	return nil
}

func (r *fakeProgressSessionRepo) GetBySessionID(_ context.Context, sessionID string) (domain.AssessmentGenerationProgress, error) {
	if r.progress == nil {
		return domain.AssessmentGenerationProgress{}, fmt.Errorf("not found")
	}
	item, ok := r.progress[sessionID]
	if !ok {
		return domain.AssessmentGenerationProgress{}, fmt.Errorf("not found")
	}
	return item, nil
}

type fakeGenerator struct {
	calls int
}

func (f *fakeGenerator) Generate(_ context.Context, in llm.AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	f.calls++
	items := make([]domain.AssessmentQuestion, 0, in.QuestionCount)
	difficulty := normalizeDifficulty(in.DifficultyBand)
	for i := 0; i < in.QuestionCount; i++ {
		id := fmt.Sprintf("q-%d", i+1)
		items = append(items, domain.AssessmentQuestion{
			ID:              id,
			Prompt:          fmt.Sprintf("%s-call-%d-q-%d", difficulty, f.calls, i+1),
			Difficulty:      difficulty,
			DifficultyLevel: fakeDifficultyLevel(in.TargetLevel, difficulty),
			SkillTag:        fmt.Sprintf("topic-%d", (i%3)+1),
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}
	return items, nil
}

func (*fakeGenerator) TestConnection(_ context.Context, _ domain.LLMSettings) error {
	return nil
}

type fakeBatchGenerator struct {
	calls []int
}

func (f *fakeBatchGenerator) Generate(_ context.Context, in llm.AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	f.calls = append(f.calls, in.QuestionCount)
	items := make([]domain.AssessmentQuestion, 0, in.QuestionCount)
	difficulty := normalizeDifficulty(in.DifficultyBand)
	for i := 0; i < in.QuestionCount; i++ {
		items = append(items, domain.AssessmentQuestion{
			ID:              "dup-id",
			Prompt:          fmt.Sprintf("%s-batch-q-%d", difficulty, i+1),
			Difficulty:      difficulty,
			DifficultyLevel: fakeDifficultyLevel(in.TargetLevel, difficulty),
			SkillTag:        "dedupe",
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}
	return items, nil
}

func (f *fakeBatchGenerator) TestConnection(_ context.Context, _ domain.LLMSettings) error {
	return nil
}

type fakeCountingGenerator struct {
	calls int
}

func (f *fakeCountingGenerator) Generate(_ context.Context, in llm.AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	f.calls++
	items := make([]domain.AssessmentQuestion, 0, in.QuestionCount)
	difficulty := normalizeDifficulty(in.DifficultyBand)
	for i := 0; i < in.QuestionCount; i++ {
		items = append(items, domain.AssessmentQuestion{
			ID:              fmt.Sprintf("g-%d", i+1),
			Prompt:          fmt.Sprintf("%s-generated-%d", difficulty, i+1),
			Difficulty:      difficulty,
			DifficultyLevel: fakeDifficultyLevel(in.TargetLevel, difficulty),
			SkillTag:        fmt.Sprintf("%s-generated-%d", difficulty, i+1),
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}
	return items, nil
}

func (f *fakeCountingGenerator) TestConnection(_ context.Context, _ domain.LLMSettings) error {
	return nil
}

type fakePlannerGenerator struct {
	fakeAdaptiveGenerator
	recommendedMax int
	decisions      []llm.AssessmentCompletionDecision
	evaluateCalls  int
}

func (f *fakePlannerGenerator) RecommendQuestionBudget(_ context.Context, in llm.AssessmentBudgetPlanInput) (llm.AssessmentBudgetPlan, error) {
	recommended := f.recommendedMax
	if recommended < in.MinQuestionCount {
		recommended = in.MinQuestionCount
	}
	return llm.AssessmentBudgetPlan{
		RecommendedMaxQuestionCount: recommended,
		Reason:                      "planner-test",
	}, nil
}

func (f *fakePlannerGenerator) EvaluateCompletion(_ context.Context, _ llm.AssessmentCompletionInput) (llm.AssessmentCompletionDecision, error) {
	f.evaluateCalls++
	if len(f.decisions) == 0 {
		return llm.AssessmentCompletionDecision{}, nil
	}
	if f.evaluateCalls > len(f.decisions) {
		return f.decisions[len(f.decisions)-1], nil
	}
	return f.decisions[f.evaluateCalls-1], nil
}

type fakeBlockingGenerator struct {
	calls           int
	releasePrefetch chan struct{}
	prefetchDone    chan struct{}
}

func (f *fakeBlockingGenerator) Generate(_ context.Context, in llm.AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	f.calls++
	if f.calls == 2 && f.releasePrefetch != nil {
		<-f.releasePrefetch
	}
	items := make([]domain.AssessmentQuestion, 0, in.QuestionCount)
	difficulty := normalizeDifficulty(in.DifficultyBand)
	for i := 0; i < in.QuestionCount; i++ {
		items = append(items, domain.AssessmentQuestion{
			ID:              fmt.Sprintf("%s-block-%d-%d", difficulty, f.calls, i+1),
			Prompt:          fmt.Sprintf("%s-block-call-%d-q-%d", difficulty, f.calls, i+1),
			Difficulty:      difficulty,
			DifficultyLevel: fakeDifficultyLevel(in.TargetLevel, difficulty),
			SkillTag:        fmt.Sprintf("%s-topic-%d", difficulty, (i%3)+1),
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}
	if f.calls == 2 && f.prefetchDone != nil {
		close(f.prefetchDone)
	}
	return items, nil
}

func (f *fakeBlockingGenerator) TestConnection(_ context.Context, _ domain.LLMSettings) error {
	return nil
}

func TestAssessmentFlow(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, &fakeGenerator{})

	session, q, total, err := svc.Start(context.Background(), StartAssessmentInput{UserID: "u1", Domain: "programming", TargetLevel: "进阶·一阶", QuestionCount: 30})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 30 {
		t.Fatalf("expected total=30, got %d", total)
	}
	if q.ID == "" {
		t.Fatalf("expected first question")
	}

	for i := 0; i < 29; i++ {
		current, _ := questionRepo.GetByIndex(context.Background(), session.ID, i)
		_, err := svc.Submit(context.Background(), SubmitAnswerInput{SessionID: session.ID, QuestionID: current.ID, OptionID: "a"})
		if err != nil {
			t.Fatalf("submit failed at %d: %v", i, err)
		}
	}
	last, _ := questionRepo.GetByIndex(context.Background(), session.ID, 29)
	result, err := svc.Submit(context.Background(), SubmitAnswerInput{SessionID: session.ID, QuestionID: last.ID, OptionID: "a"})
	if err != nil {
		t.Fatalf("submit last failed: %v", err)
	}
	if !result.Completed || result.Baseline == nil {
		t.Fatalf("expected completed with baseline")
	}
	if result.Report == nil {
		t.Fatalf("expected completed with report")
	}
	if result.Report.TopicCount == 0 || len(result.Report.Topics) == 0 {
		t.Fatalf("expected structured topic report, got %+v", result.Report)
	}

	baselines, err := svc.GetBaselinesByUserID(context.Background(), "u1")
	if err != nil || len(baselines) == 0 {
		t.Fatalf("expected baselines")
	}
	reports, err := svc.GetBaselineReportsByUserID(context.Background(), "u1")
	if err != nil || len(reports) == 0 {
		t.Fatalf("expected baseline reports")
	}
}

func TestAssessmentSubmitAcceptsUncertainOptionWithoutIncreasingCorrectCount(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, &fakeGenerator{})
	session, first, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "进阶·一阶",
		LearningIntent: "backend",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}

	result, err := svc.Submit(context.Background(), SubmitAnswerInput{
		SessionID:  session.ID,
		QuestionID: first.ID,
		OptionID:   assessmentUncertainOptionID,
	})
	if err != nil {
		t.Fatalf("submit uncertain answer failed: %v", err)
	}
	if result.CorrectCnt != 0 {
		t.Fatalf("expected uncertain answer to keep correct count at 0, got %d", result.CorrectCnt)
	}
	if result.Progress != 1 {
		t.Fatalf("expected progress=1 after uncertain answer, got %d", result.Progress)
	}
	if questionRepo.items[session.ID][0].SelectedOptionID != assessmentUncertainOptionID {
		t.Fatalf("expected uncertain answer to be persisted, got %q", questionRepo.items[session.ID][0].SelectedOptionID)
	}
}

func TestAssessmentSubmitRejectsUnknownOptionID(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, &fakeGenerator{})
	session, first, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "进阶·一阶",
		LearningIntent: "backend",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}

	if _, err := svc.Submit(context.Background(), SubmitAnswerInput{
		SessionID:  session.ID,
		QuestionID: first.ID,
		OptionID:   "not-an-option",
	}); !errors.Is(err, ErrInvalidAssessmentInput) {
		t.Fatalf("expected invalid assessment input, got %v", err)
	}
	if stored := sessionRepo.items[session.ID]; stored.CurrentIndex != 0 {
		t.Fatalf("expected invalid submission to keep current index at 0, got %d", stored.CurrentIndex)
	}
}

func TestAssessmentServiceGetBaselineReportsByUserID(t *testing.T) {
	baselineRepo := &fakeBaselineRepo{
		reports: []domain.BaselineReport{
			{
				UserID:       "u1",
				Domain:       "golang",
				Version:      domain.BaselineReportVersionV1,
				OverallScore: 0.72,
				OverallLevel: "intermediate",
				TopicCount:   1,
				Topics: []domain.BaselineTopicScore{
					{TopicID: "syntax", TopicName: "Syntax", Score: 0.72, Confidence: 0.8, EvidenceCount: 5},
				},
			},
		},
	}

	svc := NewAssessmentService(&fakeSessionRepo{}, &fakeQuestionRepo{}, baselineRepo, fakeSettingsRepo{}, &fakeGenerator{})
	items, err := svc.GetBaselineReportsByUserID(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetBaselineReportsByUserID failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 report, got %d", len(items))
	}
	if items[0].Domain != "golang" || len(items[0].Topics) != 1 {
		t.Fatalf("unexpected report payload: %+v", items[0])
	}
}

func TestAssessmentServiceDeleteBaselineReportBySessionID(t *testing.T) {
	baselineRepo := &fakeBaselineRepo{
		reports: []domain.BaselineReport{
			{SessionID: "s1", UserID: "u1", Domain: "golang"},
			{SessionID: "s2", UserID: "u1", Domain: "rust"},
		},
	}

	svc := NewAssessmentService(&fakeSessionRepo{}, &fakeQuestionRepo{}, baselineRepo, fakeSettingsRepo{}, &fakeGenerator{})
	if err := svc.DeleteBaselineReportBySessionID(context.Background(), "s1"); err != nil {
		t.Fatalf("DeleteBaselineReportBySessionID failed: %v", err)
	}
	if len(baselineRepo.deletedSessionIDs) != 1 || baselineRepo.deletedSessionIDs[0] != "s1" {
		t.Fatalf("expected delete call for s1, got %+v", baselineRepo.deletedSessionIDs)
	}
	if len(baselineRepo.reports) != 1 || baselineRepo.reports[0].SessionID != "s2" {
		t.Fatalf("unexpected remaining reports: %+v", baselineRepo.reports)
	}
}

func TestAssessmentServiceDeleteBaselineReportBySessionIDReturnsNotFound(t *testing.T) {
	svc := NewAssessmentService(&fakeSessionRepo{}, &fakeQuestionRepo{}, &fakeBaselineRepo{}, fakeSettingsRepo{}, &fakeGenerator{})
	err := svc.DeleteBaselineReportBySessionID(context.Background(), "missing")
	if !errors.Is(err, ErrBaselineReportNotFound) {
		t.Fatalf("expected ErrBaselineReportNotFound, got %v", err)
	}
}

func TestAssessmentStartGeneratesQuestionsInBatches(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	batchGenerator := &fakeBatchGenerator{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, batchGenerator)

	session, _, total, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "advanced",
		LearningIntent: "improve",
		QuestionCount:  35,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 35 {
		t.Fatalf("expected total=35, got %d", total)
	}
	if len(batchGenerator.calls) != 1 || batchGenerator.calls[0] != 5 {
		t.Fatalf("unexpected batch calls: %+v", batchGenerator.calls)
	}

	items := questionRepo.items[session.ID]
	if len(items) != 5 {
		t.Fatalf("expected first adaptive batch to contain 5 questions, got %d", len(items))
	}
	if items[0].ID != "q-1" || items[4].ID != "q-5" {
		t.Fatalf("expected normalized ids q-1..q-5, got first=%s last=%s", items[0].ID, items[4].ID)
	}
}

func TestAssessmentStartUsesQuestionBankWithoutLLMCall(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{
		bankItems: map[string][]domain.AssessmentQuestion{},
	}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeCountingGenerator{}

	bankKey := "programming|foundation"
	for i := 0; i < 40; i++ {
		questionRepo.bankItems[bankKey] = append(questionRepo.bankItems[bankKey], domain.AssessmentQuestion{
			ID:         fmt.Sprintf("b-%d", i+1),
			Prompt:     fmt.Sprintf("bank-q-%d", i+1),
			Difficulty: "foundation",
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, first, total, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "foundation",
		LearningIntent: "improve",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 30 {
		t.Fatalf("expected total=30, got %d", total)
	}
	if generator.calls != 0 {
		t.Fatalf("expected llm generator not called, got %d", generator.calls)
	}
	if first.ID == "" {
		t.Fatalf("expected first question")
	}
	if len(questionRepo.items[session.ID]) != 5 {
		t.Fatalf("expected first adaptive batch to contain 5 session questions")
	}
}

type fakeAdaptiveGenerator struct {
	calls        int
	difficulties []string
}

func (f *fakeAdaptiveGenerator) Generate(_ context.Context, in llm.AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	f.calls++
	difficulty := normalizeDifficulty(in.DifficultyBand)
	f.difficulties = append(f.difficulties, difficulty)
	items := make([]domain.AssessmentQuestion, 0, in.QuestionCount)
	for i := 0; i < in.QuestionCount; i++ {
		items = append(items, domain.AssessmentQuestion{
			ID:              fmt.Sprintf("%s-%d", difficulty, i+1),
			Prompt:          fmt.Sprintf("%s-call-%d-q-%d", difficulty, f.calls, i+1),
			Difficulty:      difficulty,
			DifficultyLevel: fakeDifficultyLevel(in.TargetLevel, difficulty),
			SkillTag:        difficulty,
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}
	return items, nil
}

func (f *fakeAdaptiveGenerator) TestConnection(_ context.Context, _ domain.LLMSettings) error {
	return nil
}

func resolveTestDifficulty(in llm.AssessmentGenerationInput) string {
	if strings.TrimSpace(in.DifficultyBand) != "" {
		return normalizeDifficulty(in.DifficultyBand)
	}
	return normalizeDifficulty(in.TargetLevel)
}

func TestAssessmentAdaptiveFlowRaisesDifficultyAfterStrongGroup(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeAdaptiveGenerator{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, first, total, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "foundation",
		LearningIntent: "improve",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 30 {
		t.Fatalf("expected total=30, got %d", total)
	}
	if first.Difficulty != "foundation" {
		t.Fatalf("expected first batch difficulty foundation, got %s", first.Difficulty)
	}

	for i := 0; i < 5; i++ {
		current, _ := questionRepo.GetByIndex(context.Background(), session.ID, i)
		result, err := svc.Submit(context.Background(), SubmitAnswerInput{SessionID: session.ID, QuestionID: current.ID, OptionID: "a"})
		if err != nil {
			t.Fatalf("submit failed at %d: %v", i, err)
		}
		if i == 4 {
			if result.Completed {
				t.Fatalf("did not expect completion after first group")
			}
			if result.CurrentDifficulty != "intermediate" {
				t.Fatalf("expected difficulty to raise to intermediate, got %s", result.CurrentDifficulty)
			}
			if result.Question == nil || result.Question.Difficulty != "intermediate" {
				t.Fatalf("expected next question to be intermediate, got %+v", result.Question)
			}
		}
	}

	if len(questionRepo.items[session.ID]) != 10 {
		t.Fatalf("expected second adaptive batch appended, got %d questions", len(questionRepo.items[session.ID]))
	}
	if len(generator.difficulties) != 2 || generator.difficulties[0] != "foundation" || generator.difficulties[1] != "intermediate" {
		t.Fatalf("unexpected difficulty generation trace: %+v", generator.difficulties)
	}
}

func TestAssessmentAdaptiveFlowPersistsGeneratedCountAcrossBatches(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeAdaptiveGenerator{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, _, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "foundation",
		LearningIntent: "improve",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}

	for i := 0; i < 10; i++ {
		current, getErr := questionRepo.GetByIndex(context.Background(), session.ID, i)
		if getErr != nil {
			t.Fatalf("get question %d failed: %v", i, getErr)
		}
		if _, err := svc.Submit(context.Background(), SubmitAnswerInput{
			SessionID:  session.ID,
			QuestionID: current.ID,
			OptionID:   "a",
		}); err != nil {
			t.Fatalf("submit %d failed: %v", i, err)
		}
	}

	stored := sessionRepo.items[session.ID]
	if stored.GeneratedCount != 15 {
		t.Fatalf("expected generated count=15 after two groups, got %d", stored.GeneratedCount)
	}
	if len(questionRepo.items[session.ID]) != 15 {
		t.Fatalf("expected 15 questions appended after two groups, got %d", len(questionRepo.items[session.ID]))
	}
	if len(generator.difficulties) != 3 {
		t.Fatalf("expected three batch generations, got %+v", generator.difficulties)
	}
}

func TestAssessmentAdaptiveFlowDoesNotReuseQuestionsWithinSameSession(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{
		bankItems: map[string][]domain.AssessmentQuestion{},
	}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeAdaptiveGenerator{}

	bankKey := "programming|foundation"
	for i := 0; i < 5; i++ {
		questionRepo.bankItems[bankKey] = append(questionRepo.bankItems[bankKey], domain.AssessmentQuestion{
			ID:         fmt.Sprintf("b-%d", i+1),
			Prompt:     fmt.Sprintf("bank-foundation-%d", i+1),
			Difficulty: "foundation",
			SkillTag:   "foundation",
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		})
	}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, _, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "foundation",
		LearningIntent: "improve",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}

	answerPlan := []string{"a", "a", "a", "b", "b"}
	for i, optionID := range answerPlan {
		current, getErr := questionRepo.GetByIndex(context.Background(), session.ID, i)
		if getErr != nil {
			t.Fatalf("get question %d failed: %v", i, getErr)
		}
		if _, err := svc.Submit(context.Background(), SubmitAnswerInput{
			SessionID:  session.ID,
			QuestionID: current.ID,
			OptionID:   optionID,
		}); err != nil {
			t.Fatalf("submit %d failed: %v", i, err)
		}
	}

	items := questionRepo.items[session.ID]
	if len(items) != 10 {
		t.Fatalf("expected 10 questions after second batch, got %d", len(items))
	}
	seenPrompts := map[string]struct{}{}
	for _, item := range items {
		if _, exists := seenPrompts[item.Prompt]; exists {
			t.Fatalf("unexpected repeated prompt in same session: %s", item.Prompt)
		}
		seenPrompts[item.Prompt] = struct{}{}
	}
	if len(generator.difficulties) != 1 || generator.difficulties[0] != "foundation" {
		t.Fatalf("expected one fallback generation at foundation difficulty, got %+v", generator.difficulties)
	}
}

func TestAssessmentStartPrefersBankQuestionsUserHasNotAnswered(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{
		bankItems:            map[string][]domain.AssessmentQuestion{},
		userSeenFingerprints: map[string]map[string]struct{}{"u1": {}},
	}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeCountingGenerator{}

	bankKey := "programming|foundation"
	for i := 0; i < 10; i++ {
		item := domain.AssessmentQuestion{
			ID:              fmt.Sprintf("bank-%d", i+1),
			Prompt:          fmt.Sprintf("bank-foundation-%d", i+1),
			Difficulty:      "foundation",
			DifficultyLevel: "新人·二阶",
			SkillTag:        "foundation",
			Options: []domain.AssessmentOption{
				{ID: "a", Text: "A"},
				{ID: "b", Text: "B"},
				{ID: "c", Text: "C"},
				{ID: "d", Text: "D"},
			},
			CorrectOptionID: "a",
		}
		questionRepo.bankItems[bankKey] = append(questionRepo.bankItems[bankKey], item)
		if i < 5 {
			questionRepo.userSeenFingerprints["u1"][domain.AssessmentQuestionFingerprint(item)] = struct{}{}
		}
	}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, first, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "新人·二阶",
		LearningIntent: "improve",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if generator.calls != 0 {
		t.Fatalf("expected bank questions to satisfy first batch, got llm calls=%d", generator.calls)
	}
	if _, seen := questionRepo.userSeenFingerprints["u1"][domain.AssessmentQuestionFingerprint(first)]; seen {
		t.Fatalf("expected first question to be unseen for user, got %s", first.Prompt)
	}
	if len(questionRepo.items[session.ID]) != 5 {
		t.Fatalf("expected first batch size=5, got %d", len(questionRepo.items[session.ID]))
	}
}

func TestAssessmentStartMapsSystemTargetLevelToAdaptiveDifficulty(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeAdaptiveGenerator{}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, first, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "顶尖·二阶",
		LearningIntent: "system design",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if session.TargetLevel != "顶尖·二阶" {
		t.Fatalf("expected canonical target level, got %s", session.TargetLevel)
	}
	if session.CurrentDifficulty != "advanced" {
		t.Fatalf("expected advanced band, got %s", session.CurrentDifficulty)
	}
	if first.DifficultyLevel != "顶尖·二阶" {
		t.Fatalf("expected precise difficulty level aligned to target, got %s", first.DifficultyLevel)
	}
}

func TestLevelByScore(t *testing.T) {
	cases := []struct {
		score int
		want  string
	}{
		{score: -5, want: "新人·一阶"},
		{score: 0, want: "新人·一阶"},
		{score: 6, want: "新人·一阶"},
		{score: 7, want: "新人·二阶"},
		{score: 19, want: "新人·四阶"},
		{score: 25, want: "新人·四阶"},
		{score: 26, want: "进阶·一阶"},
		{score: 38, want: "进阶·三阶"},
		{score: 50, want: "进阶·四阶"},
		{score: 51, want: "高级·一阶"},
		{score: 57, want: "高级·二阶"},
		{score: 75, want: "高级·四阶"},
		{score: 76, want: "顶尖·一阶"},
		{score: 94, want: "顶尖·三阶"},
		{score: 95, want: "顶尖·四阶"},
		{score: 100, want: "顶尖·四阶"},
		{score: 135, want: "顶尖·四阶"},
	}

	for _, tc := range cases {
		if got := levelByScore(tc.score); got != tc.want {
			t.Fatalf("score=%d want=%s got=%s", tc.score, tc.want, got)
		}
	}
}

func TestAssessmentStartUsesPlannerRecommendedBudgetWithoutFixedCap(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakePlannerGenerator{recommendedMax: 80}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, _, total, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "distributed systems",
		TargetLevel:    "advanced",
		LearningIntent: "system design interviews",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 80 {
		t.Fatalf("expected planner recommended total=80, got %d", total)
	}
	if session.MinQuestionCount != 30 {
		t.Fatalf("expected min question count=30, got %d", session.MinQuestionCount)
	}
	if len(questionRepo.items[session.ID]) != 5 {
		t.Fatalf("expected initial buffered batch=5, got %d", len(questionRepo.items[session.ID]))
	}
}

func TestAssessmentContinuesPastMinimumWhenPlannerRequiresMoreEvidence(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakePlannerGenerator{
		recommendedMax: 40,
		decisions: []llm.AssessmentCompletionDecision{
			{ShouldStop: false, Confidence: 0.61, Reason: "evidence still sparse"},
		},
	}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, _, total, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "advanced",
		LearningIntent: "backend architecture",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 40 {
		t.Fatalf("expected planner total=40, got %d", total)
	}

	var result SubmitAnswerResult
	for i := 0; i < 30; i++ {
		current, getErr := questionRepo.GetByIndex(context.Background(), session.ID, i)
		if getErr != nil {
			t.Fatalf("get question %d failed: %v", i, getErr)
		}
		result, err = svc.Submit(context.Background(), SubmitAnswerInput{
			SessionID:  session.ID,
			QuestionID: current.ID,
			OptionID:   "a",
		})
		if err != nil {
			t.Fatalf("submit %d failed: %v", i, err)
		}
	}

	if result.Completed {
		t.Fatalf("expected assessment to continue past minimum count")
	}
	if result.Question == nil {
		t.Fatalf("expected next buffered question after minimum count")
	}
	if result.Total != 40 || result.MinQuestionCount != 30 {
		t.Fatalf("unexpected totals: total=%d min=%d", result.Total, result.MinQuestionCount)
	}
	if result.GeneratedCount != 35 {
		t.Fatalf("expected background horizon to advance to 35 generated questions, got %d", result.GeneratedCount)
	}
	if result.Confidence != 0.61 {
		t.Fatalf("expected planner confidence=0.61, got %v", result.Confidence)
	}
	if result.CanStopEarly {
		t.Fatalf("expected planner to require more evidence")
	}
	if generator.evaluateCalls != 1 {
		t.Fatalf("expected one completion evaluation, got %d", generator.evaluateCalls)
	}
}

func TestAssessmentStopsEarlyAtMinimumWhenPlannerConfidenceIsSufficient(t *testing.T) {
	sessionRepo := &fakeSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakePlannerGenerator{
		recommendedMax: 50,
		decisions: []llm.AssessmentCompletionDecision{
			{ShouldStop: true, Confidence: 0.84, Reason: "evidence is stable"},
		},
	}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, _, total, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "advanced",
		LearningIntent: "backend architecture",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}
	if total != 50 {
		t.Fatalf("expected planner total=50, got %d", total)
	}

	var result SubmitAnswerResult
	for i := 0; i < 30; i++ {
		current, getErr := questionRepo.GetByIndex(context.Background(), session.ID, i)
		if getErr != nil {
			t.Fatalf("get question %d failed: %v", i, getErr)
		}
		result, err = svc.Submit(context.Background(), SubmitAnswerInput{
			SessionID:  session.ID,
			QuestionID: current.ID,
			OptionID:   "a",
		})
		if err != nil {
			t.Fatalf("submit %d failed: %v", i, err)
		}
	}

	if !result.Completed {
		t.Fatalf("expected assessment to stop early once planner confidence is sufficient")
	}
	if result.Baseline == nil || result.Report == nil {
		t.Fatalf("expected baseline and report on early completion")
	}
	if result.Progress != 30 || result.MinQuestionCount != 30 || result.Total != 50 {
		t.Fatalf("unexpected completion payload: progress=%d min=%d total=%d", result.Progress, result.MinQuestionCount, result.Total)
	}
	if result.Confidence != 0.84 {
		t.Fatalf("expected planner confidence=0.84, got %v", result.Confidence)
	}
	if !result.CanStopEarly {
		t.Fatalf("expected early-stop flag to be true")
	}
	if generator.evaluateCalls != 1 {
		t.Fatalf("expected one completion evaluation, got %d", generator.evaluateCalls)
	}
}

func TestAssessmentPrefetchDoesNotOverwriteCurrentQuestionProgress(t *testing.T) {
	sessionRepo := &fakeProgressSessionRepo{}
	questionRepo := &fakeQuestionRepo{}
	baselineRepo := &fakeBaselineRepo{}
	generator := &fakeBlockingGenerator{
		releasePrefetch: make(chan struct{}),
		prefetchDone:    make(chan struct{}),
	}

	svc := NewAssessmentService(sessionRepo, questionRepo, baselineRepo, fakeSettingsRepo{}, generator)
	session, _, _, err := svc.Start(context.Background(), StartAssessmentInput{
		UserID:         "u1",
		Domain:         "programming",
		TargetLevel:    "advanced",
		LearningIntent: "backend architecture",
		QuestionCount:  30,
	})
	if err != nil {
		t.Fatalf("start failed: %v", err)
	}

	first, err := questionRepo.GetByIndex(context.Background(), session.ID, 0)
	if err != nil {
		t.Fatalf("get first question failed: %v", err)
	}
	if _, err := svc.Submit(context.Background(), SubmitAnswerInput{
		SessionID:  session.ID,
		QuestionID: first.ID,
		OptionID:   "a",
	}); err != nil {
		t.Fatalf("submit first question failed: %v", err)
	}

	second, err := questionRepo.GetByIndex(context.Background(), session.ID, 1)
	if err != nil {
		t.Fatalf("get second question failed: %v", err)
	}
	secondResult, err := svc.Submit(context.Background(), SubmitAnswerInput{
		SessionID:  session.ID,
		QuestionID: second.ID,
		OptionID:   "a",
	})
	if err != nil {
		t.Fatalf("submit second question failed: %v", err)
	}
	if secondResult.Question == nil {
		t.Fatalf("expected third question after second submit")
	}

	close(generator.releasePrefetch)
	select {
	case <-generator.prefetchDone:
	case <-time.After(2 * time.Second):
		t.Fatalf("prefetch generation did not finish")
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		stored := sessionRepo.items[session.ID]
		if stored.GeneratedCount >= 10 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("prefetch did not persist generated count in time")
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := svc.Submit(context.Background(), SubmitAnswerInput{
		SessionID:  session.ID,
		QuestionID: secondResult.Question.ID,
		OptionID:   "a",
	}); err != nil {
		t.Fatalf("submit third question after prefetch failed: %v", err)
	}

	stored := sessionRepo.items[session.ID]
	if stored.CurrentIndex != 3 {
		t.Fatalf("expected current index=3 after third submit, got %d", stored.CurrentIndex)
	}
	if stored.GeneratedCount < 10 {
		t.Fatalf("expected prefetched generated count to be preserved, got %d", stored.GeneratedCount)
	}
}
