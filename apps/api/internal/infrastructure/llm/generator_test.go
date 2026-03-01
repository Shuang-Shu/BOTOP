package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"botop/apps/api/internal/domain"
)

func TestTestAnthropicUsesPostMessagesEndpoint(t *testing.T) {
	t.Parallel()

	var captured *http.Request
	var bodyBytes []byte

	g := NewGenerator()
	g.client = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			captured = req.Clone(req.Context())
			if req.Body != nil {
				bs, err := io.ReadAll(req.Body)
				if err != nil {
					return nil, err
				}
				bodyBytes = bs
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{"id":"ok"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := g.testAnthropic(context.Background(), domain.LLMSettings{
		Model:   "claude-3-5-sonnet-20241022",
		APIKey:  "test-key",
		BaseURL: "https://example.com/",
	})
	if err != nil {
		t.Fatalf("testAnthropic failed: %v", err)
	}

	if captured == nil {
		t.Fatalf("expected request captured")
	}
	if captured.Method != http.MethodPost {
		t.Fatalf("expected method POST, got %s", captured.Method)
	}
	if captured.URL.Path != "/v1/messages" {
		t.Fatalf("expected path /v1/messages, got %s", captured.URL.Path)
	}
	if captured.Header.Get("x-api-key") != "test-key" {
		t.Fatalf("expected x-api-key header")
	}
	if captured.Header.Get("anthropic-version") != "2023-06-01" {
		t.Fatalf("expected anthropic-version header")
	}
	if captured.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("expected content-type application/json, got %s", captured.Header.Get("Content-Type"))
	}

	var gotBody map[string]any
	if err := json.Unmarshal(bodyBytes, &gotBody); err != nil {
		t.Fatalf("decode request body failed: %v", err)
	}
	if gotBody["model"] != "claude-3-5-sonnet-20241022" {
		t.Fatalf("expected model in body")
	}
	if gotBody["max_tokens"] != float64(1) {
		t.Fatalf("expected max_tokens=1 in body")
	}
}

func TestNewGeneratorSetsDefaultRequestTimeout(t *testing.T) {
	t.Parallel()

	g := NewGenerator()
	if g.client == nil {
		t.Fatalf("expected client initialized")
	}
	if g.client.Timeout != 240*time.Second {
		t.Fatalf("expected timeout %s, got %s", 240*time.Second, g.client.Timeout)
	}
}

func TestTestOpenAIUsesPostChatCompletionsEndpoint(t *testing.T) {
	t.Parallel()

	var captured *http.Request
	var bodyBytes []byte

	g := NewGenerator()
	g.client = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			captured = req.Clone(req.Context())
			if req.Body != nil {
				bs, err := io.ReadAll(req.Body)
				if err != nil {
					return nil, err
				}
				bodyBytes = bs
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewBufferString(`{"id":"ok","choices":[{"message":{"content":"pong"}}]}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := g.testOpenAI(context.Background(), domain.LLMSettings{
		Model:   "gpt-4.1-mini",
		APIKey:  "test-key",
		BaseURL: "https://example.com/v1/",
	})
	if err != nil {
		t.Fatalf("testOpenAI failed: %v", err)
	}

	if captured == nil {
		t.Fatalf("expected request captured")
	}
	if captured.Method != http.MethodPost {
		t.Fatalf("expected method POST, got %s", captured.Method)
	}
	if captured.URL.Path != "/v1/chat/completions" {
		t.Fatalf("expected path /v1/chat/completions, got %s", captured.URL.Path)
	}
	if captured.Header.Get("Authorization") != "Bearer test-key" {
		t.Fatalf("expected authorization header")
	}
	if captured.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("expected content-type application/json, got %s", captured.Header.Get("Content-Type"))
	}

	var gotBody map[string]any
	if err := json.Unmarshal(bodyBytes, &gotBody); err != nil {
		t.Fatalf("decode request body failed: %v", err)
	}
	if gotBody["model"] != "gpt-4.1-mini" {
		t.Fatalf("expected model in body")
	}
	if gotBody["max_tokens"] != float64(1) {
		t.Fatalf("expected max_tokens=1 in body")
	}
}

func TestTestOpenAIIncludesStatusTextWhenBodyEmpty(t *testing.T) {
	t.Parallel()

	g := NewGenerator()
	g.client = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusUnauthorized,
				Body:       io.NopCloser(bytes.NewBufferString("")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := g.testOpenAI(context.Background(), domain.LLMSettings{
		Model:   "gpt-4.1-mini",
		APIKey:  "test-key",
		BaseURL: "https://example.com/v1",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if err.Error() != "openai connection failed (status 401): Unauthorized" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseQuestionsJSONNormalizesTrailingCommas(t *testing.T) {
	t.Parallel()

	raw := `{"schemaVersion":"assessment.v1","questions":[{"id":"q1","prompt":"题干","options":[{"id":"a","text":"通过为每个请求创建独立上下文来隔离并发状态"},{"id":"b","text":"把所有请求共享到一个全局变量中统一覆盖"},{"id":"c","text":"仅在日志层打印请求标识但不做状态隔离"},{"id":"d","text":"依赖调用顺序自然避免并发数据互串"},],"correctOptionId":"a"},]}`
	items, err := parseQuestionsJSON(raw, 1)
	if err != nil {
		t.Fatalf("parseQuestionsJSON failed: %v", err)
	}
	if len(items) != 1 || items[0].CorrectOptionID != "a" {
		t.Fatalf("unexpected items: %+v", items)
	}
}

func TestParseQuestionsJSONEscapesInnerQuotesInStringValues(t *testing.T) {
	t.Parallel()

	raw := `{"schemaVersion":"assessment.v1","questions":[{"id":"q1","prompt":"在《哈利·波特》系列里，哪句话包含 "I open at the close" 这段线索？","difficulty":"advanced","difficultyLevel":"顶尖·一阶","skillTag":"剧情细节","options":[{"id":"a","text":"邓布利多留下的线索指向金色飞贼"},{"id":"b","text":"罗恩在比赛后随口说出的口号"},{"id":"c","text":"赫敏在图书馆笔记里引用的句子"},{"id":"d","text":"斯内普在课堂上直接公布的答案"}],"correctOptionId":"a"}]}`
	items, err := parseQuestionsJSON(raw, 1)
	if err != nil {
		t.Fatalf("parseQuestionsJSON failed: %v", err)
	}
	if got := items[0].Prompt; !strings.Contains(got, `"I open at the close"`) {
		t.Fatalf("expected prompt to preserve inner quotes, got %q", got)
	}
}

func TestParseQuestionsJSONIncludesNearbySnippetOnSyntaxError(t *testing.T) {
	t.Parallel()

	raw := `{"schemaVersion":"assessment.v1","questions":[{"id":"q1","prompt":"题干","difficulty":"advanced","difficultyLevel":"高级·一阶","skillTag":"细节","options":[{"id":"a","text":"选项A"},{"id":"b","text":"选项B"} ä {"id":"c","text":"选项C"},{"id":"d","text":"选项D"}],"correctOptionId":"a"}]}`
	_, err := parseQuestionsJSON(raw, 1)
	if err == nil {
		t.Fatalf("expected parse error")
	}
	if !strings.Contains(err.Error(), `near "`) {
		t.Fatalf("expected error context snippet, got %v", err)
	}
}

func TestParseQuestionsJSONRejectsDisproportionatelyLongCorrectOption(t *testing.T) {
	t.Parallel()

	raw := `{"schemaVersion":"assessment.v1","questions":[{"id":"q1","prompt":"题干","options":[{"id":"a","text":"因为它完整覆盖了需求分析、边界条件、回滚策略、异常处理和验收闭环，所以这是唯一正确并且显然最严谨的答案"},{"id":"b","text":"做一下配置"},{"id":"c","text":"简单处理即可"},{"id":"d","text":"看看情况再说"}],"correctOptionId":"a"}]}`
	_, err := parseQuestionsJSON(raw, 1)
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if got := err.Error(); !strings.Contains(got, "imbalanced") && !strings.Contains(got, "disproportionately long") {
		t.Fatalf("unexpected error: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
