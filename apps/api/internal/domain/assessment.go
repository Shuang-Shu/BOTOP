package domain

import "time"

type AssessmentOption struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type AssessmentQuestion struct {
	ID               string             `json:"id"`
	Prompt           string             `json:"prompt"`
	Difficulty       string             `json:"difficulty,omitempty"`
	DifficultyLevel  string             `json:"difficultyLevel,omitempty"`
	SkillTag         string             `json:"skillTag,omitempty"`
	Options          []AssessmentOption `json:"options"`
	CorrectOptionID  string             `json:"-"`
	SelectedOptionID string             `json:"selectedOptionId,omitempty"`
}

type AssessmentSession struct {
	ID                string    `json:"id"`
	UserID            string    `json:"userId"`
	Domain            string    `json:"domain"`
	TargetLevel       string    `json:"targetLevel"`
	LearningIntent    string    `json:"learningIntent"`
	QuestionCount     int       `json:"questionCount"`
	MinQuestionCount  int       `json:"minQuestionCount"`
	GeneratedCount    int       `json:"generatedCount"`
	CurrentIndex      int       `json:"currentIndex"`
	CorrectCount      int       `json:"correctCount"`
	CurrentDifficulty string    `json:"currentDifficulty"`
	StableGroupCount  int       `json:"stableGroupCount"`
	Confidence        float64   `json:"confidence"`
	CanStopEarly      bool      `json:"canStopEarly"`
	Completed         bool      `json:"completed"`
	CreatedAt         time.Time `json:"createdAt"`
}

type AssessmentGenerationStatus string

const (
	AssessmentGenerationStatusGenerating AssessmentGenerationStatus = "generating"
	AssessmentGenerationStatusReady      AssessmentGenerationStatus = "ready"
	AssessmentGenerationStatusFailed     AssessmentGenerationStatus = "failed"
)

type AssessmentGenerationProgress struct {
	SessionID string                     `json:"sessionId"`
	Total     int                        `json:"total"`
	Generated int                        `json:"generated"`
	Status    AssessmentGenerationStatus `json:"status"`
	Error     string                     `json:"error,omitempty"`
	UpdatedAt time.Time                  `json:"updatedAt"`
}

type AssessmentGroupLoadState struct {
	GroupIndex int    `json:"groupIndex"`
	Status     string `json:"status"`
}

type Baseline struct {
	UserID    string    `json:"userId"`
	Domain    string    `json:"domain"`
	Score     int       `json:"score"`
	Level     string    `json:"level"`
	UpdatedAt time.Time `json:"updatedAt"`
}

const BaselineReportVersionV1 = "baseline-report.v1"

type BaselineTopicScore struct {
	TopicID       string    `json:"topicId"`
	TopicName     string    `json:"topicName"`
	Score         float64   `json:"score"`
	Confidence    float64   `json:"confidence"`
	EvidenceCount int       `json:"evidenceCount"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type BaselineReport struct {
	SessionID       string               `json:"sessionId"`
	UserID          string               `json:"userId"`
	Domain          string               `json:"domain"`
	Version         string               `json:"version"`
	GeneratedAt     time.Time            `json:"generatedAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
	OverallScore    float64              `json:"overallScore"`
	OverallLevel    string               `json:"overallLevel"`
	TopicCount      int                  `json:"topicCount"`
	Coverage        float64              `json:"coverage"`
	Confidence      float64              `json:"confidence"`
	Topics          []BaselineTopicScore `json:"topics"`
	SummaryMarkdown string               `json:"summaryMarkdown,omitempty"`
}
