package service

import (
	"bufio"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"botop/apps/api/internal/domain"
	"botop/apps/api/internal/infrastructure/llm"
	"botop/apps/api/internal/repository"
)

var ErrInvalidSettingsInput = errors.New("invalid settings input")

type SettingsService struct {
	repo   repository.LLMSettingsRepository
	tester llm.AssessmentGenerator
}

func NewSettingsService(repo repository.LLMSettingsRepository, tester llm.AssessmentGenerator) SettingsService {
	return SettingsService{repo: repo, tester: tester}
}

func (s SettingsService) GetLLMSettings(ctx context.Context) (domain.LLMSettings, error) {
	settings, err := s.repo.Get(ctx)
	if err != nil {
		return domain.LLMSettings{}, err
	}
	settings.APIKeyConfigured = strings.TrimSpace(settings.APIKey) != ""
	settings.APIKey = ""
	return settings, nil
}

func (s SettingsService) UpsertLLMSettings(ctx context.Context, in domain.LLMSettings) (domain.LLMSettings, error) {
	resolved, err := s.resolveSettingsInput(ctx, in)
	if err != nil {
		return domain.LLMSettings{}, ErrInvalidSettingsInput
	}
	saved, err := s.repo.Upsert(ctx, resolved)
	if err != nil {
		return domain.LLMSettings{}, err
	}
	saved.APIKeyConfigured = strings.TrimSpace(saved.APIKey) != ""
	saved.APIKey = ""
	return saved, nil
}

func (s SettingsService) TestLLMSettings(ctx context.Context, in domain.LLMSettings) error {
	resolved, err := s.resolveSettingsInput(ctx, in)
	if err != nil {
		return ErrInvalidSettingsInput
	}
	return s.tester.TestConnection(ctx, resolved)
}

func (s SettingsService) GetSystemPreset(_ context.Context, provider domain.LLMProvider) (domain.LLMSettings, error) {
	if !hasSystemPreset(provider) {
		return domain.LLMSettings{}, ErrInvalidSettingsInput
	}
	settings := systemPresetFromEnv(provider)
	return settings, nil
}

func isValidSettings(in domain.LLMSettings) bool {
	provider := strings.TrimSpace(string(in.Provider))
	if provider != string(domain.LLMProviderOpenAI) && provider != string(domain.LLMProviderAnthropic) {
		return false
	}
	if strings.TrimSpace(in.Model) == "" || strings.TrimSpace(in.APIKey) == "" || strings.TrimSpace(in.BaseURL) == "" {
		return false
	}
	if in.Temperature < 0 || in.Temperature > 2 {
		return false
	}
	if in.TopP <= 0 || in.TopP > 1 {
		return false
	}
	return in.MaxTokens >= 256
}

func (s SettingsService) resolveSettingsInput(ctx context.Context, in domain.LLMSettings) (domain.LLMSettings, error) {
	current, err := s.repo.Get(ctx)
	if err != nil {
		return domain.LLMSettings{}, err
	}

	in.Provider = domain.LLMProvider(strings.TrimSpace(string(in.Provider)))
	in.Model = strings.TrimSpace(in.Model)
	in.APIKey = strings.TrimSpace(in.APIKey)
	in.BaseURL = strings.TrimSpace(in.BaseURL)
	if in.APIKey == "" {
		in.APIKey = strings.TrimSpace(current.APIKey)
	}
	if in.MaxTokens == 0 {
		in.MaxTokens = 4096
	}
	if !isValidSettings(in) {
		return domain.LLMSettings{}, ErrInvalidSettingsInput
	}
	return in, nil
}

func systemPresetFromEnv(provider domain.LLMProvider) domain.LLMSettings {
	switch provider {
	case domain.LLMProviderOpenAI:
		baseURL := readEnvAlias(openAIBaseURLEnvKeys()...)
		if baseURL == "" {
			baseURL = "https://api.openai.com/v1"
		}
		apiKey := readEnvAlias(openAIAPIKeyEnvKeys()...)
		model := readEnvAlias(openAIModelEnvKeys()...)
		return domain.LLMSettings{
			Provider:         domain.LLMProviderOpenAI,
			Model:            model,
			APIKey:           apiKey,
			APIKeyConfigured: apiKey != "",
			BaseURL:          baseURL,
			Temperature:      0.3,
			TopP:             1,
			MaxTokens:        4096,
		}
	case domain.LLMProviderAnthropic:
		baseURL := firstNonEmpty(
			strings.TrimSpace(os.Getenv("ANTHROPIC_BASE_URL")),
			readShellExport("ANTHROPIC_BASE_URL"),
		)
		if baseURL == "" {
			baseURL = "https://api.anthropic.com"
		}
		apiKey := firstNonEmpty(
			strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")),
			readShellExport("ANTHROPIC_API_KEY"),
		)
		model := firstNonEmpty(
			strings.TrimSpace(os.Getenv("MODEL_ID")),
			readShellExport("MODEL_ID"),
		)
		return domain.LLMSettings{
			Provider:         domain.LLMProviderAnthropic,
			Model:            model,
			APIKey:           apiKey,
			APIKeyConfigured: apiKey != "",
			BaseURL:          baseURL,
			Temperature:      0.3,
			TopP:             1,
			MaxTokens:        4096,
		}
	default:
		return domain.LLMSettings{}
	}
}

func hasSystemPreset(provider domain.LLMProvider) bool {
	switch provider {
	case domain.LLMProviderOpenAI:
		return readEnvAlias(openAIBaseURLEnvKeys()...) != "" ||
			readEnvAlias(openAIAPIKeyEnvKeys()...) != "" ||
			readEnvAlias(openAIModelEnvKeys()...) != ""
	case domain.LLMProviderAnthropic:
		return strings.TrimSpace(os.Getenv("ANTHROPIC_BASE_URL")) != "" ||
			strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")) != "" ||
			strings.TrimSpace(os.Getenv("MODEL_ID")) != "" ||
			readShellExport("ANTHROPIC_BASE_URL") != "" ||
			readShellExport("ANTHROPIC_API_KEY") != "" ||
			readShellExport("MODEL_ID") != ""
	default:
		return false
	}
}

func readShellExport(key string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	path := filepath.Join(home, ".zshrc")
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()

	var value string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "#") {
			continue
		}
		prefix := "export " + key + "="
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(line, prefix))
		if len(raw) >= 2 {
			if (raw[0] == '\'' && raw[len(raw)-1] == '\'') || (raw[0] == '"' && raw[len(raw)-1] == '"') {
				raw = raw[1 : len(raw)-1]
			}
		}
		value = strings.TrimSpace(raw)
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func readEnvAlias(keys ...string) string {
	values := make([]string, 0, len(keys)*2)
	for _, key := range keys {
		values = append(values, strings.TrimSpace(os.Getenv(key)), readShellExport(key))
	}
	return firstNonEmpty(values...)
}

func openAIBaseURLEnvKeys() []string {
	return []string{"OPENAI_STYLE_BASE_URL", "OPENAI_BASE_URL"}
}

func openAIAPIKeyEnvKeys() []string {
	return []string{"OPENAI_STYLE_API_KEY", "OPENAI_API_KEY"}
}

func openAIModelEnvKeys() []string {
	return []string{"OPENAI_STYLE_MODEL", "OPENAI_MODEL"}
}
