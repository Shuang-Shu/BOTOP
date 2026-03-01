package domain

import "time"

type LLMProvider string

const (
	LLMProviderOpenAI    LLMProvider = "openai"
	LLMProviderAnthropic LLMProvider = "anthropic"
)

type LLMSettings struct {
	Provider         LLMProvider `json:"provider"`
	Model            string      `json:"model"`
	APIKey           string      `json:"apiKey"`
	APIKeyConfigured bool        `json:"apiKeyConfigured,omitempty" gorm:"-"`
	BaseURL          string      `json:"baseUrl"`
	Temperature      float64     `json:"temperature"`
	TopP             float64     `json:"topP"`
	MaxTokens        int         `json:"maxTokens"`
	SystemPrompt     string      `json:"systemPrompt"`
	UpdatedAt        time.Time   `json:"updatedAt"`
}
