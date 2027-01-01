package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	agentpkg "github.com/moawedmohamed/go-ai-agent/internal/agent"
	"github.com/tmc/langchaingo/llms"
)

type fakeLLM struct {
	content  string
	err      error
	messages []llms.MessageContent
}

func (f *fakeLLM) GenerateContent(ctx context.Context, messages []llms.MessageContent, options ...llms.CallOption) (*llms.ContentResponse, error) {
	f.messages = messages
	if f.err != nil {
		return nil, f.err
	}
	return &llms.ContentResponse{
		Choices: []*llms.ContentChoice{{Content: f.content}},
	}, nil
}

func (f *fakeLLM) Call(ctx context.Context, prompt string, options ...llms.CallOption) (string, error) {
	return f.content, f.err
}

func testRunner(f *fakeLLM) *agentpkg.Runner {
	return &agentpkg.Runner{
		LLM:           f,
		MaxIterations: 1,
		MaxTokens:     16,
	}
}

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	newHandler(nil).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Body.String(); got != "ok" {
		t.Errorf("body = %q, want %q", got, "ok")
	}
}

func TestReadyz(t *testing.T) {
	tests := []struct {
		name       string
		runner     *agentpkg.Runner
		wantStatus int
		wantBody   string
	}{
		{name: "not initialized", runner: nil, wantStatus: http.StatusServiceUnavailable},
		{name: "ready", runner: testRunner(&fakeLLM{}), wantStatus: http.StatusOK, wantBody: "ready"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			rec := httptest.NewRecorder()

			newHandler(tt.runner).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", rec.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestInvestigateInvalidRequests(t *testing.T) {
	runner := testRunner(&fakeLLM{content: "answer"})
	tests := []struct {
		name       string
		runner     *agentpkg.Runner
		body       string
		wantStatus int
	}{
		{name: "not initialized", runner: nil, body: `{"question":"hi"}`, wantStatus: http.StatusServiceUnavailable},
		{name: "invalid json", runner: runner, body: `{`, wantStatus: http.StatusBadRequest},
		{name: "empty question", runner: runner, body: `{"question":""}`, wantStatus: http.StatusBadRequest},
		{name: "whitespace question", runner: runner, body: `{"question":"   "}`, wantStatus: http.StatusBadRequest},
		{name: "missing question", runner: runner, body: `{}`, wantStatus: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			newHandler(tt.runner).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestInvestigateSuccess(t *testing.T) {
	model := &fakeLLM{content: "all pods are healthy"}
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewBufferString(`{"question":"  check pods  "}`))
	rec := httptest.NewRecorder()

	newHandler(testRunner(model)).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}
	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["answer"] != "all pods are healthy" {
		t.Errorf("answer = %q, want %q", resp["answer"], "all pods are healthy")
	}
	if len(model.messages) != 2 || model.messages[1].Parts[0].(llms.TextContent).Text != "check pods" {
		t.Errorf("unexpected messages sent to model: %#v", model.messages)
	}
}

func TestInvestigateRunnerError(t *testing.T) {
	model := &fakeLLM{err: errors.New("model unavailable")}
	req := httptest.NewRequest(http.MethodPost, "/investigate", bytes.NewBufferString(`{"question":"check pods"}`))
	rec := httptest.NewRecorder()

	newHandler(testRunner(model)).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestNewLLMRequiresConfiguration(t *testing.T) {
	t.Setenv("OLLAMA_BASE_URL", "")
	t.Setenv("GROQ_API_KEY", "")

	if _, err := newLLM(); err == nil {
		t.Fatal("newLLM() error = nil, want error")
	}
}

func TestNewLLMUsesOllama(t *testing.T) {
	t.Setenv("OLLAMA_BASE_URL", "")
	t.Setenv("GROQ_API_KEY", "")
	var gotPath, gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		var body struct {
			Model string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
		}
		gotModel = body.Model
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"1","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"hello"},"finish_reason":"stop"}]}`))
	}))
	defer srv.Close()
	t.Setenv("OLLAMA_BASE_URL", srv.URL+"/")
	t.Setenv("OLLAMA_MODEL", "")

	llm, err := newLLM()
	if err != nil {
		t.Fatalf("newLLM() error = %v", err)
	}
	resp, err := llm.GenerateContent(context.Background(), []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeHuman, "hi"),
	})
	if err != nil {
		t.Fatalf("GenerateContent() error = %v", err)
	}
	if gotPath != "/v1/chat/completions" {
		t.Errorf("request path = %q, want %q", gotPath, "/v1/chat/completions")
	}
	if gotModel != "llama3.1" {
		t.Errorf("request model = %q, want %q", gotModel, "llama3.1")
	}
	if len(resp.Choices) != 1 || resp.Choices[0].Content != "hello" {
		t.Errorf("unexpected response: %#v", resp)
	}
}

func TestNewLLMUsesGroqKey(t *testing.T) {
	t.Setenv("OLLAMA_BASE_URL", "")
	t.Setenv("GROQ_API_KEY", "test-key")

	llm, err := newLLM()
	if err != nil {
		t.Fatalf("newLLM() error = %v", err)
	}
	if llm == nil {
		t.Fatal("newLLM() returned nil LLM")
	}
}

func TestNewRunnerDefaultsAndMaxTokens(t *testing.T) {
	t.Setenv("OLLAMA_BASE_URL", "http://127.0.0.1:1/v1")
	t.Setenv("GROQ_API_KEY", "")
	t.Setenv("KUBERNETES_SERVICE_HOST", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", "")
	t.Setenv("KUBECONFIG", filepath.Join(t.TempDir(), "missing"))
	t.Setenv("LLM_MAX_TOKENS", "")

	runner, err := newRunner()
	if err != nil {
		t.Fatalf("newRunner() error = %v", err)
	}
	if runner.LLM == nil {
		t.Error("runner LLM is nil")
	}
	if runner.MaxTokens != 2048 {
		t.Errorf("MaxTokens = %d, want 2048", runner.MaxTokens)
	}
	if runner.MaxIterations != 8 {
		t.Errorf("MaxIterations = %d, want 8", runner.MaxIterations)
	}
	if runner.MaxObsChars != 6000 {
		t.Errorf("MaxObsChars = %d, want 6000", runner.MaxObsChars)
	}
	if len(runner.Tools) < 2 {
		t.Errorf("tools = %d, want at least 2 (calculator + search)", len(runner.Tools))
	}

	t.Setenv("LLM_MAX_TOKENS", "4096")
	runner, err = newRunner()
	if err != nil {
		t.Fatalf("newRunner() error = %v", err)
	}
	if runner.MaxTokens != 4096 {
		t.Errorf("MaxTokens = %d, want 4096", runner.MaxTokens)
	}

	t.Setenv("LLM_MAX_TOKENS", "not-a-number")
	runner, err = newRunner()
	if err != nil {
		t.Fatalf("newRunner() error = %v", err)
	}
	if runner.MaxTokens != 2048 {
		t.Errorf("MaxTokens = %d, want 2048", runner.MaxTokens)
	}
}
