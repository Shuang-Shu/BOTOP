package service

import (
	"context"
	"errors"
	"os"
	"testing"

	"botop/apps/api/internal/domain"
	"botop/apps/api/internal/infrastructure/llm"
)

type fakeSettingsServiceRepo struct {
	current domain.LLMSettings
	saved   domain.LLMSettings
}

func (f *fakeSettingsServiceRepo) Get(_ context.Context) (domain.LLMSettings, error) {
	return f.current, nil
}

func (f *fakeSettingsServiceRepo) Upsert(_ context.Context, settings domain.LLMSettings) (domain.LLMSettings, error) {
	f.saved = settings
	f.current = settings
	return settings, nil
}

type fakeSettingsTester struct {
	last domain.LLMSettings
	err  error
}

func (f *fakeSettingsTester) Generate(_ context.Context, _ llm.AssessmentGenerationInput) ([]domain.AssessmentQuestion, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeSettingsTester) TestConnection(_ context.Context, settings domain.LLMSettings) error {
	f.last = settings
	return f.err
}

func TestSettingsServiceGetLLMSettingsMasksAPIKey(t *testing.T) {
	repo := &fakeSettingsServiceRepo{
		current: domain.LLMSettings{
			Provider:    domain.LLMProviderOpenAI,
			Model:       "gpt-test",
			APIKey:      "secret-key",
			BaseURL:     "https://example.com/v1",
			Temperature: 0.3,
			TopP:        1,
			MaxTokens:   1024,
		},
	}
	svc := NewSettingsService(repo, &fakeSettingsTester{})

	got, err := svc.GetLLMSettings(context.Background())
	if err != nil {
		t.Fatalf("GetLLMSettings failed: %v", err)
	}
	if got.APIKey != "" {
		t.Fatalf("expected masked api key, got %q", got.APIKey)
	}
	if !got.APIKeyConfigured {
		t.Fatalf("expected apiKeyConfigured=true")
	}
}

func TestSettingsServiceUpsertPreservesExistingAPIKeyWhenBlank(t *testing.T) {
	repo := &fakeSettingsServiceRepo{
		current: domain.LLMSettings{
			Provider:    domain.LLMProviderAnthropic,
			Model:       "claude-test",
			APIKey:      "persisted-key",
			BaseURL:     "https://example.com",
			Temperature: 0.3,
			TopP:        1,
			MaxTokens:   1024,
		},
	}
	svc := NewSettingsService(repo, &fakeSettingsTester{})

	got, err := svc.UpsertLLMSettings(context.Background(), domain.LLMSettings{
		Provider:    domain.LLMProviderAnthropic,
		Model:       "claude-new",
		APIKey:      "",
		BaseURL:     "https://example.com",
		Temperature: 0.5,
		TopP:        0.9,
		MaxTokens:   2048,
	})
	if err != nil {
		t.Fatalf("UpsertLLMSettings failed: %v", err)
	}
	if repo.saved.APIKey != "persisted-key" {
		t.Fatalf("expected existing api key preserved, got %q", repo.saved.APIKey)
	}
	if got.APIKey != "" {
		t.Fatalf("expected response api key masked, got %q", got.APIKey)
	}
	if !got.APIKeyConfigured {
		t.Fatalf("expected apiKeyConfigured=true in response")
	}
}

func TestSettingsServiceTestConnectionUsesExistingAPIKeyWhenBlank(t *testing.T) {
	repo := &fakeSettingsServiceRepo{
		current: domain.LLMSettings{
			Provider:    domain.LLMProviderOpenAI,
			Model:       "gpt-test",
			APIKey:      "persisted-key",
			BaseURL:     "https://example.com/v1",
			Temperature: 0.3,
			TopP:        1,
			MaxTokens:   1024,
		},
	}
	tester := &fakeSettingsTester{}
	svc := NewSettingsService(repo, tester)

	err := svc.TestLLMSettings(context.Background(), domain.LLMSettings{
		Provider:    domain.LLMProviderOpenAI,
		Model:       "gpt-test",
		APIKey:      "",
		BaseURL:     "https://example.com/v1",
		Temperature: 0.3,
		TopP:        1,
		MaxTokens:   1024,
	})
	if err != nil {
		t.Fatalf("TestLLMSettings failed: %v", err)
	}
	if tester.last.APIKey != "persisted-key" {
		t.Fatalf("expected tester to receive existing api key, got %q", tester.last.APIKey)
	}
}

func TestSettingsServiceGetSystemPresetOpenAI(t *testing.T) {
	t.Setenv("OPENAI_STYLE_BASE_URL", "https://openai-style.example/v1")
	t.Setenv("OPENAI_STYLE_API_KEY", "openai-style-secret")
	t.Setenv("OPENAI_STYLE_MODEL", "gpt-5-mini")
	t.Setenv("OPENAI_BASE_URL", "https://openai.example/v1")
	t.Setenv("OPENAI_API_KEY", "openai-secret")
	t.Setenv("OPENAI_MODEL", "gpt-4.1-mini")

	svc := NewSettingsService(&fakeSettingsServiceRepo{}, &fakeSettingsTester{})
	got, err := svc.GetSystemPreset(context.Background(), domain.LLMProviderOpenAI)
	if err != nil {
		t.Fatalf("GetSystemPreset failed: %v", err)
	}
	if got.Provider != domain.LLMProviderOpenAI {
		t.Fatalf("expected openai provider, got %s", got.Provider)
	}
	if got.BaseURL != "https://openai-style.example/v1" || got.APIKey != "openai-style-secret" || got.Model != "gpt-5-mini" {
		t.Fatalf("unexpected preset: %+v", got)
	}
}

func TestSettingsServiceGetSystemPresetRejectsEmptyPreset(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	_ = os.Unsetenv("OPENAI_STYLE_BASE_URL")
	_ = os.Unsetenv("OPENAI_STYLE_API_KEY")
	_ = os.Unsetenv("OPENAI_STYLE_MODEL")
	_ = os.Unsetenv("OPENAI_BASE_URL")
	_ = os.Unsetenv("OPENAI_API_KEY")
	_ = os.Unsetenv("OPENAI_MODEL")

	svc := NewSettingsService(&fakeSettingsServiceRepo{}, &fakeSettingsTester{})
	_, err := svc.GetSystemPreset(context.Background(), domain.LLMProviderOpenAI)
	if err == nil {
		t.Fatalf("expected error for empty preset")
	}
}

func TestSettingsServiceGetSystemPresetOpenAIFromZshrc(t *testing.T) {
	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("OPENAI_STYLE_BASE_URL", "")
	t.Setenv("OPENAI_STYLE_API_KEY", "")
	t.Setenv("OPENAI_STYLE_MODEL", "")
	t.Setenv("OPENAI_BASE_URL", "")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("OPENAI_MODEL", "")

	content := "export OPENAI_STYLE_BASE_URL='https://coding.dashscope.aliyuncs.com/v1'\n" +
		"export OPENAI_STYLE_API_KEY='test-key'\n" +
		"export OPENAI_STYLE_MODEL='qwen3.5-plus'\n"
	if err := os.WriteFile(homeDir+"/.zshrc", []byte(content), 0o644); err != nil {
		t.Fatalf("write zshrc failed: %v", err)
	}

	svc := NewSettingsService(&fakeSettingsServiceRepo{}, &fakeSettingsTester{})
	got, err := svc.GetSystemPreset(context.Background(), domain.LLMProviderOpenAI)
	if err != nil {
		t.Fatalf("GetSystemPreset failed: %v", err)
	}
	if got.BaseURL != "https://coding.dashscope.aliyuncs.com/v1" || got.APIKey != "test-key" || got.Model != "qwen3.5-plus" {
		t.Fatalf("unexpected preset from zshrc: %+v", got)
	}
}

func TestSettingsServiceGetSystemPresetOpenAIFallsBackToLegacyEnv(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("OPENAI_STYLE_BASE_URL", "")
	t.Setenv("OPENAI_STYLE_API_KEY", "")
	t.Setenv("OPENAI_STYLE_MODEL", "")
	t.Setenv("OPENAI_BASE_URL", "https://openai.example/v1")
	t.Setenv("OPENAI_API_KEY", "openai-secret")
	t.Setenv("OPENAI_MODEL", "gpt-4.1-mini")

	svc := NewSettingsService(&fakeSettingsServiceRepo{}, &fakeSettingsTester{})
	got, err := svc.GetSystemPreset(context.Background(), domain.LLMProviderOpenAI)
	if err != nil {
		t.Fatalf("GetSystemPreset failed: %v", err)
	}
	if got.BaseURL != "https://openai.example/v1" || got.APIKey != "openai-secret" || got.Model != "gpt-4.1-mini" {
		t.Fatalf("unexpected legacy fallback preset: %+v", got)
	}
}
