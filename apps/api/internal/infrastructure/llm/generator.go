package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"botop/apps/api/internal/domain"
)

type AssessmentGenerationInput struct {
	Domain         string
	TargetLevel    string
	DifficultyBand string
	LearningIntent string
	QuestionCount  int
	Settings       domain.LLMSettings
}

type AssessmentBudgetPlanInput struct {
	Domain           string
	TargetLevel      string
	LearningIntent   string
	MinQuestionCount int
	Settings         domain.LLMSettings
}

type AssessmentBudgetPlan struct {
	RecommendedMaxQuestionCount int
	Reason                      string
}

type AssessmentEvidenceTopic struct {
	TopicName       string
	EvidenceCount   int
	CorrectCount    int
	WeightedScore   float64
	CurrentStrength string
}

type AssessmentCompletionInput struct {
	Domain                      string
	TargetLevel                 string
	LearningIntent              string
	MinQuestionCount            int
	RecommendedMaxQuestionCount int
	AnsweredQuestionCount       int
	CorrectCount                int
	CurrentDifficulty           string
	StableGroupCount            int
	RecentAccuracy              float64
	Topics                      []AssessmentEvidenceTopic
	Settings                    domain.LLMSettings
}

type AssessmentCompletionDecision struct {
	ShouldStop bool
	Confidence float64
	Reason     string
}

type AssessmentGenerator interface {
	Generate(ctx context.Context, in AssessmentGenerationInput) ([]domain.AssessmentQuestion, error)
	TestConnection(ctx context.Context, settings domain.LLMSettings) error
}

type AssessmentSessionPlanner interface {
	RecommendQuestionBudget(ctx context.Context, in AssessmentBudgetPlanInput) (AssessmentBudgetPlan, error)
	EvaluateCompletion(ctx context.Context, in AssessmentCompletionInput) (AssessmentCompletionDecision, error)
}

type Generator struct {
	client *http.Client
}

const defaultLLMRequestTimeout = 240 * time.Second

func NewGenerator() *Generator {
	return &Generator{client: &http.Client{Timeout: defaultLLMRequestTimeout}}
}

func (g *Generator) Generate(ctx context.Context, in AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	if in.Settings.Provider == domain.LLMProviderAnthropic {
		return g.generateAnthropic(ctx, in)
	}
	return g.generateOpenAI(ctx, in)
}

func (g *Generator) TestConnection(ctx context.Context, settings domain.LLMSettings) error {
	if settings.Provider == domain.LLMProviderAnthropic {
		return g.testAnthropic(ctx, settings)
	}
	return g.testOpenAI(ctx, settings)
}

func (g *Generator) RecommendQuestionBudget(ctx context.Context, in AssessmentBudgetPlanInput) (AssessmentBudgetPlan, error) {
	content, err := g.runStructuredJSON(ctx, in.Settings, budgetPlannerSystemPrompt(), buildBudgetPlannerPrompt(in))
	if err != nil {
		return AssessmentBudgetPlan{}, err
	}

	var data struct {
		RecommendedMaxQuestionCount int    `json:"recommendedMaxQuestionCount"`
		Reason                      string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(normalizeJSONCandidate(content)), &data); err != nil {
		return AssessmentBudgetPlan{}, err
	}
	if data.RecommendedMaxQuestionCount < in.MinQuestionCount {
		data.RecommendedMaxQuestionCount = in.MinQuestionCount
	}
	return AssessmentBudgetPlan{
		RecommendedMaxQuestionCount: data.RecommendedMaxQuestionCount,
		Reason:                      strings.TrimSpace(data.Reason),
	}, nil
}

func (g *Generator) EvaluateCompletion(ctx context.Context, in AssessmentCompletionInput) (AssessmentCompletionDecision, error) {
	content, err := g.runStructuredJSON(ctx, in.Settings, completionEvaluatorSystemPrompt(), buildCompletionEvaluatorPrompt(in))
	if err != nil {
		return AssessmentCompletionDecision{}, err
	}

	var data struct {
		ShouldStop bool    `json:"shouldStop"`
		Confidence float64 `json:"confidence"`
		Reason     string  `json:"reason"`
	}
	if err := json.Unmarshal([]byte(normalizeJSONCandidate(content)), &data); err != nil {
		return AssessmentCompletionDecision{}, err
	}
	if data.Confidence < 0 {
		data.Confidence = 0
	}
	if data.Confidence > 1 {
		data.Confidence = 1
	}
	return AssessmentCompletionDecision{
		ShouldStop: data.ShouldStop,
		Confidence: data.Confidence,
		Reason:     strings.TrimSpace(data.Reason),
	}, nil
}

func (g *Generator) generateOpenAI(ctx context.Context, in AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	startedAt := time.Now()
	prompt := buildPrompt(in)
	baseURL := strings.TrimRight(in.Settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	payload := map[string]any{
		"model": in.Settings.Model,
		"messages": []map[string]string{
			{"role": "system", "content": defaultSystemPrompt(in.Settings.SystemPrompt)},
			{"role": "user", "content": prompt},
		},
		"temperature": in.Settings.Temperature,
		"top_p":       in.Settings.TopP,
		"max_tokens":  in.Settings.MaxTokens,
		"response_format": map[string]string{
			"type": "json_object",
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+in.Settings.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		slog.Error("openai request failed",
			slog.String("provider", string(in.Settings.Provider)),
			slog.String("model", in.Settings.Model),
			slog.String("domain", in.Domain),
			slog.String("target_level", in.TargetLevel),
			slog.Int("question_count", in.QuestionCount),
			slog.Int64("elapsed_ms", time.Since(startedAt).Milliseconds()),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		slog.Error("openai api error",
			slog.String("provider", string(in.Settings.Provider)),
			slog.String("model", in.Settings.Model),
			slog.String("domain", in.Domain),
			slog.String("target_level", in.TargetLevel),
			slog.Int("question_count", in.QuestionCount),
			slog.Int("status", resp.StatusCode),
			slog.Int64("elapsed_ms", time.Since(startedAt).Milliseconds()),
			slog.String("response_body", strings.TrimSpace(string(msg))),
		)
		return nil, fmt.Errorf("openai api error: %s", strings.TrimSpace(string(msg)))
	}

	var data struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if len(data.Choices) == 0 {
		return nil, fmt.Errorf("openai returned empty choices")
	}
	content := data.Choices[0].Message.Content
	items, err := parseQuestionsJSON(content, in.QuestionCount)
	if err == nil {
		alignGeneratedQuestionLevels(items, in.TargetLevel, in.DifficultyBand)
		log.Printf(
			"[assessment-llm] openai generated provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
		)
		return items, nil
	}
	if !isLikelyJSONFormatError(err) {
		log.Printf(
			"[assessment-llm] openai parse failed provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return nil, err
	}
	log.Printf(
		"[assessment-llm] openai parse needs repair provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d err=%v",
		in.Settings.Provider,
		in.Settings.Model,
		in.Domain,
		in.TargetLevel,
		in.QuestionCount,
		time.Since(startedAt).Milliseconds(),
		err,
	)
	repaired, repairErr := g.repairOpenAIJSON(ctx, in.Settings, content)
	if repairErr != nil {
		log.Printf(
			"[assessment-llm] openai repair failed provider=%s model=%s domain=%s target_level=%s question_count=%d total_elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			repairErr,
		)
		return nil, err
	}
	items, err = parseQuestionsJSON(repaired, in.QuestionCount)
	if err != nil {
		log.Printf(
			"[assessment-llm] openai repair parse failed provider=%s model=%s domain=%s target_level=%s question_count=%d total_elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return nil, err
	}
	log.Printf(
		"[assessment-llm] openai repair succeeded provider=%s model=%s domain=%s target_level=%s question_count=%d total_elapsed_ms=%d",
		in.Settings.Provider,
		in.Settings.Model,
		in.Domain,
		in.TargetLevel,
		in.QuestionCount,
		time.Since(startedAt).Milliseconds(),
	)
	alignGeneratedQuestionLevels(items, in.TargetLevel, in.DifficultyBand)
	return items, nil
}

func (g *Generator) generateAnthropic(ctx context.Context, in AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	startedAt := time.Now()
	prompt := buildPrompt(in)
	baseURL := strings.TrimRight(in.Settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}

	payload := map[string]any{
		"model":       in.Settings.Model,
		"max_tokens":  in.Settings.MaxTokens,
		"temperature": in.Settings.Temperature,
		"system":      defaultSystemPrompt(in.Settings.SystemPrompt),
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-key", in.Settings.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		log.Printf(
			"[assessment-llm] anthropic request failed provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		log.Printf(
			"[assessment-llm] anthropic api error provider=%s model=%s domain=%s target_level=%s question_count=%d status=%d elapsed_ms=%d",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			resp.StatusCode,
			time.Since(startedAt).Milliseconds(),
		)
		return nil, fmt.Errorf("anthropic api error: %s", strings.TrimSpace(string(msg)))
	}

	var data struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	if len(data.Content) == 0 {
		return nil, fmt.Errorf("anthropic returned empty content")
	}
	content := data.Content[0].Text
	items, err := parseQuestionsJSON(content, in.QuestionCount)
	if err == nil {
		alignGeneratedQuestionLevels(items, in.TargetLevel, in.DifficultyBand)
		log.Printf(
			"[assessment-llm] anthropic generated provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
		)
		return items, nil
	}
	if !isLikelyJSONFormatError(err) {
		log.Printf(
			"[assessment-llm] anthropic parse failed provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return nil, err
	}
	log.Printf(
		"[assessment-llm] anthropic parse needs repair provider=%s model=%s domain=%s target_level=%s question_count=%d elapsed_ms=%d err=%v",
		in.Settings.Provider,
		in.Settings.Model,
		in.Domain,
		in.TargetLevel,
		in.QuestionCount,
		time.Since(startedAt).Milliseconds(),
		err,
	)
	repaired, repairErr := g.repairAnthropicJSON(ctx, in.Settings, content)
	if repairErr != nil {
		log.Printf(
			"[assessment-llm] anthropic repair failed provider=%s model=%s domain=%s target_level=%s question_count=%d total_elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			repairErr,
		)
		return nil, err
	}
	items, err = parseQuestionsJSON(repaired, in.QuestionCount)
	if err != nil {
		log.Printf(
			"[assessment-llm] anthropic repair parse failed provider=%s model=%s domain=%s target_level=%s question_count=%d total_elapsed_ms=%d err=%v",
			in.Settings.Provider,
			in.Settings.Model,
			in.Domain,
			in.TargetLevel,
			in.QuestionCount,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return nil, err
	}
	log.Printf(
		"[assessment-llm] anthropic repair succeeded provider=%s model=%s domain=%s target_level=%s question_count=%d total_elapsed_ms=%d",
		in.Settings.Provider,
		in.Settings.Model,
		in.Domain,
		in.TargetLevel,
		in.QuestionCount,
		time.Since(startedAt).Milliseconds(),
	)
	alignGeneratedQuestionLevels(items, in.TargetLevel, in.DifficultyBand)
	return items, nil
}

func buildPrompt(in AssessmentGenerationInput) string {
	if strings.TrimSpace(in.DifficultyBand) == "" {
		in.DifficultyBand = domain.AssessmentDifficultyBand(in.TargetLevel)
	}
	return fmt.Sprintf("你将生成结构化测评题数据。学习领域：\"%s\"，目标等级：\"%s\"，当前批次难度带：\"%s\"，学习意图：\"%s\"。请一次生成 %d 道题，并且只输出 JSON，不要 markdown 或解释文本。JSON 必须符合如下结构：{\"schemaVersion\":\"assessment.v1\",\"questions\":[{\"id\":\"q1\",\"prompt\":\"题干\",\"difficulty\":\"foundation|intermediate|advanced\",\"difficultyLevel\":\"新人·一阶|...|顶尖·四阶\",\"skillTag\":\"具体知识点\",\"options\":[{\"id\":\"a\",\"text\":\"选项A\"},{\"id\":\"b\",\"text\":\"选项B\"},{\"id\":\"c\",\"text\":\"选项C\"},{\"id\":\"d\",\"text\":\"选项D\"}],\"correctOptionId\":\"a\"}]}。约束：1) 每题必须 4 个选项且仅 1 个正确答案；2) 每题必须同时给出粗粒度 difficulty 和精细 difficultyLevel，且二者必须对齐；3) 当前批次题目的 difficulty 必须全部落在 %s；4) difficultyLevel 必须从系统等级中选择，并与 difficulty 对齐：foundation 对应“新人”，intermediate 对应“进阶”，advanced 对应“高级/顶尖”；5) skillTag 需可用于后续知识点统计；6) 四个选项都必须紧扣题干与主题，错误项也要具备迷惑性，不能出现明显离题、空泛或敷衍表述；7) 四个选项的信息密度、句式完整度和长度必须接近，禁止把正确答案写成明显最长、最完整、最严密的一项；8) 不要使用“以上都对/以上都错”等取巧选项。", in.Domain, in.TargetLevel, in.DifficultyBand, in.LearningIntent, in.QuestionCount, in.DifficultyBand)
}

func budgetPlannerSystemPrompt() string {
	return "你是测评题量规划器。你只能依据输入信息给出保守、客观、克制的建议，禁止为了显得全面而无根据地拉长题量。只输出 JSON。"
}

func buildBudgetPlannerPrompt(in AssessmentBudgetPlanInput) string {
	return fmt.Sprintf("请根据学习领域、目标等级、学习意图和最低题量，为当前测评规划一个建议上限。输出 JSON：{\"recommendedMaxQuestionCount\":35,\"reason\":\"一句中文解释\"}。规则：1) recommendedMaxQuestionCount 必须是 5 的倍数；2) 不得小于最低题量 %d；3) 若证据通常较容易在较少题量内收敛，应尽量接近最低题量；4) 只有当领域广、目标高、学习意图复杂时才提高上限；5) 上限必须克制，避免明显冗长。输入：领域=%q，目标等级=%q，学习意图=%q。", in.MinQuestionCount, in.Domain, in.TargetLevel, in.LearningIntent)
}

func completionEvaluatorSystemPrompt() string {
	return "你是测评停止评估器。你的职责是判断现有答题证据是否足以形成相对稳定、客观的基线结论。禁止为了节省题量而过早结束；若证据不足，必须明确继续。只输出 JSON。"
}

func buildCompletionEvaluatorPrompt(in AssessmentCompletionInput) string {
	topicsJSON, _ := json.Marshal(in.Topics)
	return fmt.Sprintf("请判断当前测评在达到最低题量后，是否已经有足够证据提前结束。输出 JSON：{\"shouldStop\":true,\"confidence\":0.78,\"reason\":\"一句中文解释\"}。规则：1) confidence 取值 0 到 1；2) 只有当 topic 覆盖足够、正确率与难度表现相对稳定、继续做题边际收益明显下降时，shouldStop 才能为 true；3) 若证据集中在少数 topic、最近一组波动大、或者最低题量刚达到但稳定性不足，shouldStop 必须为 false；4) 解释必须克制客观，不夸张。输入：最低题量=%d，建议上限=%d，当前已答=%d，答对=%d，当前难度=%q，稳定组=%d，最近一组正确率=%.2f，topic 证据=%s。", in.MinQuestionCount, in.RecommendedMaxQuestionCount, in.AnsweredQuestionCount, in.CorrectCount, in.CurrentDifficulty, in.StableGroupCount, in.RecentAccuracy, string(topicsJSON))
}

func (g *Generator) runStructuredJSON(ctx context.Context, settings domain.LLMSettings, systemPrompt string, userPrompt string) (string, error) {
	if settings.Provider == domain.LLMProviderAnthropic {
		return g.runAnthropicStructuredJSON(ctx, settings, systemPrompt, userPrompt)
	}
	return g.runOpenAIStructuredJSON(ctx, settings, systemPrompt, userPrompt)
}

func (g *Generator) runOpenAIStructuredJSON(ctx context.Context, settings domain.LLMSettings, systemPrompt string, userPrompt string) (string, error) {
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	payload := map[string]any{
		"model": settings.Model,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
		"temperature": 0,
		"top_p":       1,
		"max_tokens":  settings.MaxTokens,
		"response_format": map[string]string{
			"type": "json_object",
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("openai structured json failed: %s", strings.TrimSpace(string(msg)))
	}

	var data struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if len(data.Choices) == 0 {
		return "", fmt.Errorf("openai structured json returned empty choices")
	}
	return strings.TrimSpace(data.Choices[0].Message.Content), nil
}

func (g *Generator) runAnthropicStructuredJSON(ctx context.Context, settings domain.LLMSettings, systemPrompt string, userPrompt string) (string, error) {
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}

	payload := map[string]any{
		"model":       settings.Model,
		"max_tokens":  settings.MaxTokens,
		"temperature": 0,
		"system":      systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", settings.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return "", fmt.Errorf("anthropic structured json failed: %s", strings.TrimSpace(string(msg)))
	}

	var data struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if len(data.Content) == 0 {
		return "", fmt.Errorf("anthropic structured json returned empty content")
	}
	return strings.TrimSpace(data.Content[0].Text), nil
}

func defaultSystemPrompt(custom string) string {
	if strings.TrimSpace(custom) != "" {
		return custom
	}
	return "你是严谨的测评题生成器，只输出可解析 JSON。"
}

func parseQuestionsJSON(raw string, expectedCount int) ([]domain.AssessmentQuestion, error) {
	clean := strings.TrimSpace(raw)
	start := strings.Index(clean, "{")
	end := strings.LastIndex(clean, "}")
	if start >= 0 && end > start {
		clean = clean[start : end+1]
	}
	clean = normalizeJSONCandidate(clean)

	var data struct {
		SchemaVersion string `json:"schemaVersion"`
		Questions     []struct {
			ID              string `json:"id"`
			Prompt          string `json:"prompt"`
			Difficulty      string `json:"difficulty"`
			DifficultyLevel string `json:"difficultyLevel"`
			SkillTag        string `json:"skillTag"`
			CorrectOptionID string `json:"correctOptionId"`
			Answer          string `json:"answer"`
			Options         []struct {
				ID   string `json:"id"`
				Text string `json:"text"`
			} `json:"options"`
		} `json:"questions"`
	}
	if err := json.Unmarshal([]byte(clean), &data); err != nil {
		return nil, annotateJSONParseError(clean, err)
	}

	if len(data.Questions) < expectedCount {
		return nil, fmt.Errorf("llm generated insufficient questions: got %d, expected %d", len(data.Questions), expectedCount)
	}

	items := make([]domain.AssessmentQuestion, 0, expectedCount)
	for i := 0; i < expectedCount; i++ {
		q := data.Questions[i]
		opts := make([]domain.AssessmentOption, 0, len(q.Options))
		for _, op := range q.Options {
			opts = append(opts, domain.AssessmentOption{ID: op.ID, Text: op.Text})
		}
		correctOptionID := q.CorrectOptionID
		if strings.TrimSpace(correctOptionID) == "" {
			correctOptionID = q.Answer
		}
		item := domain.AssessmentQuestion{
			ID:              q.ID,
			Prompt:          q.Prompt,
			Difficulty:      strings.TrimSpace(q.Difficulty),
			DifficultyLevel: strings.TrimSpace(q.DifficultyLevel),
			SkillTag:        strings.TrimSpace(q.SkillTag),
			Options:         opts,
			CorrectOptionID: correctOptionID,
		}
		if err := validateQuestionQuality(item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func validateQuestionQuality(question domain.AssessmentQuestion) error {
	normalizedDifficulty := domain.AssessmentDifficultyBand(question.Difficulty)
	if normalizedDifficulty == "" {
		normalizedDifficulty = "intermediate"
	}
	question.Difficulty = normalizedDifficulty

	normalizedLevel := domain.NormalizeAssessmentLevelLabel(question.DifficultyLevel)
	if normalizedLevel == "" {
		normalizedLevel = domain.DefaultAssessmentLevelForBand(normalizedDifficulty)
	}
	if domain.AssessmentDifficultyBand(normalizedLevel) != normalizedDifficulty {
		normalizedLevel = domain.DefaultAssessmentLevelForBand(normalizedDifficulty)
	}
	question.DifficultyLevel = normalizedLevel

	if len(question.Options) != 4 {
		return fmt.Errorf("question %s has %d options", question.ID, len(question.Options))
	}

	correctLen := 0
	minLen := 0
	maxLen := 0
	sumWrongLen := 0
	wrongCount := 0
	correctFound := false
	seenOptionID := map[string]struct{}{}
	seenOptionText := map[string]struct{}{}

	for idx, option := range question.Options {
		optionID := strings.TrimSpace(option.ID)
		optionText := strings.TrimSpace(option.Text)
		if optionID == "" || optionText == "" {
			return fmt.Errorf("question %s has empty option", question.ID)
		}
		if _, exists := seenOptionID[optionID]; exists {
			return fmt.Errorf("question %s has duplicate option id %s", question.ID, optionID)
		}
		seenOptionID[optionID] = struct{}{}

		normalizedText := strings.ToLower(optionText)
		if _, exists := seenOptionText[normalizedText]; exists {
			return fmt.Errorf("question %s has duplicate option text", question.ID)
		}
		seenOptionText[normalizedText] = struct{}{}

		if strings.Contains(optionText, "以上都对") || strings.Contains(optionText, "以上都错") {
			return fmt.Errorf("question %s uses shortcut option text", question.ID)
		}

		textLen := utf8.RuneCountInString(optionText)
		if idx == 0 || textLen < minLen {
			minLen = textLen
		}
		if idx == 0 || textLen > maxLen {
			maxLen = textLen
		}

		if optionID == strings.TrimSpace(question.CorrectOptionID) {
			correctFound = true
			correctLen = textLen
			continue
		}
		sumWrongLen += textLen
		wrongCount++
	}

	if !correctFound {
		return fmt.Errorf("question %s missing correct option %s", question.ID, question.CorrectOptionID)
	}
	if minLen > 0 && maxLen >= minLen*2 && maxLen-minLen >= 12 {
		return fmt.Errorf("question %s option lengths are imbalanced", question.ID)
	}
	if wrongCount > 0 {
		avgWrongLen := float64(sumWrongLen) / float64(wrongCount)
		if float64(correctLen) > avgWrongLen*1.6 && float64(correctLen)-avgWrongLen >= 10 {
			return fmt.Errorf("question %s correct option is disproportionately long", question.ID)
		}
	}

	return nil
}

func alignGeneratedQuestionLevels(items []domain.AssessmentQuestion, targetLevel string, difficultyBand string) {
	fallbackLevel := defaultGeneratedLevel(targetLevel, difficultyBand)
	for idx := range items {
		items[idx].Difficulty = domain.AssessmentDifficultyBand(items[idx].Difficulty)
		if items[idx].Difficulty == "" {
			items[idx].Difficulty = difficultyBand
		}
		if items[idx].Difficulty == "" {
			items[idx].Difficulty = domain.AssessmentDifficultyBand(targetLevel)
		}
		if items[idx].Difficulty == "" {
			items[idx].Difficulty = "intermediate"
		}

		if normalizedLevel := domain.NormalizeAssessmentLevelLabel(items[idx].DifficultyLevel); normalizedLevel != "" {
			items[idx].DifficultyLevel = normalizedLevel
		} else {
			items[idx].DifficultyLevel = fallbackLevel
		}

		if domain.AssessmentDifficultyBand(items[idx].DifficultyLevel) != items[idx].Difficulty {
			items[idx].DifficultyLevel = defaultGeneratedLevel(targetLevel, items[idx].Difficulty)
		}
	}
}

func defaultGeneratedLevel(targetLevel string, difficultyBand string) string {
	normalizedTarget := domain.NormalizeAssessmentTargetLevel(targetLevel)
	if normalizedTarget != "" && domain.AssessmentDifficultyBand(normalizedTarget) == strings.TrimSpace(strings.ToLower(difficultyBand)) {
		return normalizedTarget
	}
	return domain.DefaultAssessmentLevelForBand(difficultyBand)
}

func normalizeJSONCandidate(raw string) string {
	replacer := strings.NewReplacer(
		"“", "\"",
		"”", "\"",
		"‘", "'",
		"’", "'",
		"\u00a0", " ",
	)
	clean := replacer.Replace(strings.TrimSpace(raw))
	clean = strings.TrimPrefix(strings.ToValidUTF8(clean, ""), "\ufeff")
	clean = escapeLikelyUnescapedInnerQuotes(clean)
	clean = strings.ReplaceAll(clean, ",}", "}")
	clean = strings.ReplaceAll(clean, ",]", "]")
	return clean
}

func buildJSONRepairPrompt(raw string) string {
	return fmt.Sprintf("下面是一段无法被标准 JSON 解析器接受的测评题草稿。请你重新输出为严格合法的 JSON 对象，并保持 questions 结构。要求：1) 所有字符串都必须使用双引号并正确转义；2) 若字符串内部出现书名、术语或引用的双引号，必须写成 \\\"；3) 删除任何解释文本或 markdown；4) 只输出最终 JSON 对象本体。\n待修复内容如下：\n%s", raw)
}

func annotateJSONParseError(clean string, err error) error {
	if err == nil {
		return nil
	}
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return fmt.Errorf("%w (near %q)", err, jsonSyntaxSnippet(clean, int(syntaxErr.Offset)))
	}
	return err
}

func jsonSyntaxSnippet(raw string, offset int) string {
	if offset < 0 {
		offset = 0
	}
	if offset > len(raw) {
		offset = len(raw)
	}

	start := offset - 40
	if start < 0 {
		start = 0
	}
	for start > 0 && !utf8.RuneStart(raw[start]) {
		start--
	}

	end := offset + 40
	if end > len(raw) {
		end = len(raw)
	}
	for end < len(raw) && !utf8.RuneStart(raw[end]) {
		end++
	}

	snippet := strings.NewReplacer("\n", " ", "\r", " ", "\t", " ").Replace(raw[start:end])
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(raw) {
		snippet += "..."
	}
	return snippet
}

func escapeLikelyUnescapedInnerQuotes(raw string) string {
	if strings.Count(raw, "\"") < 2 {
		return raw
	}

	var builder strings.Builder
	builder.Grow(len(raw) + 16)
	inString := false

	for i := 0; i < len(raw); i++ {
		if raw[i] != '"' {
			builder.WriteByte(raw[i])
			continue
		}
		if isEscapedJSONStringQuote(raw, i) {
			builder.WriteByte(raw[i])
			continue
		}
		if !inString {
			inString = true
			builder.WriteByte(raw[i])
			continue
		}

		next := nextSignificantJSONByte(raw, i+1)
		if next == 0 || next == ',' || next == '}' || next == ']' || next == ':' {
			inString = false
			builder.WriteByte(raw[i])
			continue
		}

		builder.WriteString("\\\"")
	}

	return builder.String()
}

func isEscapedJSONStringQuote(raw string, index int) bool {
	backslashes := 0
	for i := index - 1; i >= 0 && raw[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func nextSignificantJSONByte(raw string, start int) byte {
	for i := start; i < len(raw); i++ {
		switch raw[i] {
		case ' ', '\n', '\r', '\t':
			continue
		default:
			return raw[i]
		}
	}
	return 0
}

func isLikelyJSONFormatError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "invalid character") ||
		strings.Contains(msg, "unexpected end of JSON input") ||
		strings.Contains(msg, "cannot unmarshal")
}

func (g *Generator) repairOpenAIJSON(ctx context.Context, settings domain.LLMSettings, raw string) (string, error) {
	startedAt := time.Now()
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	payload := map[string]any{
		"model": settings.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "你是严谨的 JSON 修复器。你会把用户提供的测评题草稿重写为严格合法的 JSON。只输出 JSON 对象本体，不要解释、不要 markdown、不要代码块。必须保留 schemaVersion 和 questions 结构，并修复所有未转义双引号、缺失逗号、错误包裹符号等格式问题。"},
			{"role": "user", "content": buildJSONRepairPrompt(raw)},
		},
		"temperature": 0,
		"top_p":       1,
		"max_tokens":  settings.MaxTokens,
		"response_format": map[string]string{
			"type": "json_object",
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		log.Printf(
			"[assessment-llm] openai repair request failed provider=%s model=%s elapsed_ms=%d err=%v",
			settings.Provider,
			settings.Model,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		log.Printf(
			"[assessment-llm] openai repair api error provider=%s model=%s status=%d elapsed_ms=%d",
			settings.Provider,
			settings.Model,
			resp.StatusCode,
			time.Since(startedAt).Milliseconds(),
		)
		return "", fmt.Errorf("openai repair failed: %s", strings.TrimSpace(string(msg)))
	}

	var data struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if len(data.Choices) == 0 {
		return "", fmt.Errorf("openai repair returned empty choices")
	}
	log.Printf(
		"[assessment-llm] openai repair completed provider=%s model=%s elapsed_ms=%d",
		settings.Provider,
		settings.Model,
		time.Since(startedAt).Milliseconds(),
	)
	return data.Choices[0].Message.Content, nil
}

func (g *Generator) repairAnthropicJSON(ctx context.Context, settings domain.LLMSettings, raw string) (string, error) {
	startedAt := time.Now()
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	payload := map[string]any{
		"model":       settings.Model,
		"max_tokens":  settings.MaxTokens,
		"temperature": 0,
		"system":      "你是严谨的 JSON 修复器。你会把用户提供的测评题草稿重写为严格合法的 JSON。只输出 JSON 对象本体，不要解释、不要 markdown、不要代码块。必须保留 schemaVersion 和 questions 结构，并修复所有未转义双引号、缺失逗号、错误包裹符号等格式问题。",
		"messages": []map[string]string{
			{"role": "user", "content": buildJSONRepairPrompt(raw)},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", settings.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		log.Printf(
			"[assessment-llm] anthropic repair request failed provider=%s model=%s elapsed_ms=%d err=%v",
			settings.Provider,
			settings.Model,
			time.Since(startedAt).Milliseconds(),
			err,
		)
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		log.Printf(
			"[assessment-llm] anthropic repair api error provider=%s model=%s status=%d elapsed_ms=%d",
			settings.Provider,
			settings.Model,
			resp.StatusCode,
			time.Since(startedAt).Milliseconds(),
		)
		return "", fmt.Errorf("anthropic repair failed: %s", strings.TrimSpace(string(msg)))
	}

	var data struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", err
	}
	if len(data.Content) == 0 {
		return "", fmt.Errorf("anthropic repair returned empty content")
	}
	log.Printf(
		"[assessment-llm] anthropic repair completed provider=%s model=%s elapsed_ms=%d",
		settings.Provider,
		settings.Model,
		time.Since(startedAt).Milliseconds(),
	)
	return data.Content[0].Text, nil
}

func (g *Generator) testOpenAI(ctx context.Context, settings domain.LLMSettings) error {
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	url := baseURL + "/chat/completions"

	payload := map[string]any{
		"model": settings.Model,
		"messages": []map[string]string{
			{"role": "user", "content": "ping"},
		},
		"max_tokens": 1,
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+settings.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		detail := strings.TrimSpace(string(msg))
		if detail == "" {
			detail = http.StatusText(resp.StatusCode)
		}
		return fmt.Errorf("openai connection failed (status %d): %s", resp.StatusCode, detail)
	}
	return nil
}

func (g *Generator) testAnthropic(ctx context.Context, settings domain.LLMSettings) error {
	baseURL := strings.TrimRight(settings.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.anthropic.com"
	}
	url := baseURL + "/v1/messages" // Anthropic has no models endpoint; validate by sending a minimal messages request.
	payload := map[string]any{
		"model":      settings.Model,
		"max_tokens": 1,
		"messages": []map[string]string{
			{"role": "user", "content": "ping"},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", settings.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("anthropic connection failed: %s", strings.TrimSpace(string(msg)))
	}
	return nil
}
