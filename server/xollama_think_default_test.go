package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/types/model"
	"github.com/ollama/ollama/types/xollama"
)

// thinkPrompt sends one chat or generate request and returns the prompt the
// runner was given.
func thinkPrompt(t *testing.T, s *Server, mock *mockRunner, endpoint, name string, requested any) string {
	t.Helper()
	var think *api.ThinkValue
	if requested != nil {
		think = &api.ThinkValue{Value: requested}
	}
	if endpoint == "chat" {
		w := createRequest(t, s.ChatHandler, api.ChatRequest{Model: name, Messages: []api.Message{{Role: "user", Content: "hello"}}, Think: think, Stream: &stream})
		if w.Code != http.StatusOK {
			t.Fatalf("chat %v: %d %s", requested, w.Code, w.Body.String())
		}
	} else {
		w := createRequest(t, s.GenerateHandler, api.GenerateRequest{Model: name, Prompt: "hello", Think: think, Stream: &stream})
		if w.Code != http.StatusOK {
			t.Fatalf("generate %v: %d %s", requested, w.Code, w.Body.String())
		}
	}
	return mock.CompletionRequest.Prompt
}

// A model's think_default replaces the renderer's medium for a request that
// names no level, sends true, or names one the renderer lacks; a level the
// renderer serves, or false, keeps the request's own. The model's own setting
// (tweak model) wins over the parameter, and show reports the result.
func TestAModelsThinkDefaultIsWhatARequestWithoutALevelGets(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	t.Setenv("OLLAMA_CONTEXT_LENGTH", "4096")
	mock := mockRunner{CompletionResponse: llm.CompletionResponse{Content: "reason</think>answer", Done: true, DoneReason: llm.DoneReasonStop}}
	s := newServerWithMockRunner(t, &mock)
	createMinimalGGUFModel(t, s, "thinking-base", nil, "{{ .Prompt }}", nil)
	w := createRequest(t, s.CreateHandler, api.CreateRequest{Model: "bonsai", From: "thinking-base", Renderer: "qwen3.8", Parser: "qwen3.5", Parameters: map[string]any{"think_default": "xhigh"}, Stream: &stream})
	if w.Code != http.StatusOK {
		t.Fatalf("create: %s", w.Body.String())
	}

	effort := func(prompt string) string {
		for _, l := range []string{"xhigh", "low"} {
			if strings.Contains(prompt, "Reasoning effort is set to "+l) {
				return l
			}
		}
		return "medium"
	}
	for _, endpoint := range []string{"chat", "generate"} {
		for requested, want := range map[any]string{nil: "xhigh", true: "xhigh", "high": "xhigh", "future": "xhigh", "xhigh": "xhigh", "medium": "medium", "low": "low"} {
			if got := effort(thinkPrompt(t, s, &mock, endpoint, "bonsai", requested)); got != want {
				t.Fatalf("%s think %v: effort %s, want %s", endpoint, requested, got, want)
			}
		}
	}

	show, err := GetModelInfo(api.ShowRequest{Model: "bonsai"})
	if err != nil {
		t.Fatal(err)
	}
	if show.Thinking == nil || show.Thinking.Default != "xhigh" {
		t.Fatalf("show reports %#v, want default xhigh", show.Thinking)
	}

	// tweak model's setting wins over the publisher's parameter.
	w = createRequest(t, s.CreateHandler, api.CreateRequest{Model: "bonsai-low", From: "bonsai", Xollama: &xollama.Config{Version: 1, ThinkDefault: "low"}, Stream: &stream})
	if w.Code != http.StatusOK {
		t.Fatalf("create with the setting: %s", w.Body.String())
	}
	if got := effort(thinkPrompt(t, s, &mock, "chat", "bonsai-low", nil)); got != "low" {
		t.Fatalf("the model's setting gave %s, want low", got)
	}

	// Without either, the renderer's medium stands: upstream's resolution.
	w = createRequest(t, s.CreateHandler, api.CreateRequest{Model: "plain", From: "thinking-base", Renderer: "qwen3.8", Parser: "qwen3.5", Stream: &stream})
	if w.Code != http.StatusOK {
		t.Fatal(w.Body.String())
	}
	for _, requested := range []any{nil, true} {
		if got := effort(thinkPrompt(t, s, &mock, "chat", "plain", requested)); got != "medium" {
			t.Fatalf("no think_default, think %v: %s", requested, got)
		}
	}
}

// A level the renderer does not serve is refused at create, from the
// parameter and from the model's setting alike.
func TestACreateRefusesAThinkDefaultTheRendererLacks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	s := newServerWithMockRunner(t, &mockRunner{})
	createMinimalGGUFModel(t, s, "thinking-base", nil, "{{ .Prompt }}", nil)
	for _, req := range []api.CreateRequest{
		{Model: "bad-param", From: "thinking-base", Renderer: "qwen3.8", Parser: "qwen3.5", Parameters: map[string]any{"think_default": "high"}, Stream: &stream},
		{Model: "bad-setting", From: "thinking-base", Renderer: "qwen3.8", Parser: "qwen3.5", Xollama: &xollama.Config{Version: 1, ThinkDefault: "max"}, Stream: &stream},
	} {
		w := createRequest(t, s.CreateHandler, req)
		if !strings.Contains(w.Body.String(), "not a thinking level renderer qwen3.8 serves") || w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", req.Model, w.Code, w.Body.String())
		}
	}
	// true is accepted where the renderer has levels: it keeps the renderer's.
	if err := checkThinkDefault(&model.ConfigV2{Renderer: "qwen3.8"}, map[string]any{"think_default": "true"}, nil); err != nil {
		t.Fatal(err)
	}
}

// The two template forms seen in published GGUFs (qwen3.8's official
// template, gpt-oss's), and a template that states none.
func TestTheTemplateStatesItsDefaultEffort(t *testing.T) {
	for tmpl, want := range map[string]string{
		"{%- if enable_thinking is undefined or enable_thinking is true %}\n{%- set resolved_reasoning_effort = reasoning_effort|default('xhigh') %}": "xhigh",
		"{%- set resolved_reasoning_effort = reasoning_effort | default(\"medium\") %}":                                                               "medium",
		"{%- if reasoning_effort is not defined %}\n    {%- set reasoning_effort = \"medium\" %}\n{%- endif %}":                                       "medium",
		"{%- if enable_thinking is defined and enable_thinking is false %}<think>\n\n</think>{%- endif %}":                                            "",
		"": "",
	} {
		if got := templateThinkDefault(tmpl); got != want {
			t.Fatalf("%q: %q, want %q", tmpl, got, want)
		}
	}
}

// A qwen3.8 model whose GGUF template defaults to xhigh is served at xhigh,
// not upstream's hard-coded medium; its parameter beats the template (the
// Omnimerge v6 tags state medium); XOLLAMA_ENGINE=llamacpp keeps upstream's.
func TestTheGGUFTemplatesDefaultEffortBeatsTheHardCodedOne(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	t.Setenv("OLLAMA_CONTEXT_LENGTH", "4096")
	mock := mockRunner{CompletionResponse: llm.CompletionResponse{Content: "reason</think>answer", Done: true, DoneReason: llm.DoneReasonStop}}
	s := newServerWithMockRunner(t, &mock)
	qwenTemplate := "{%- if enable_thinking is undefined or enable_thinking is true %}{%- set resolved_reasoning_effort = reasoning_effort|default('xhigh') %}{%- endif %}"
	createMinimalGGUFModel(t, s, "qwen38-base", gguftest.KV{"tokenizer.chat_template": qwenTemplate}, "{{ .Prompt }}", nil)
	for _, req := range []api.CreateRequest{
		{Model: "qwen38", From: "qwen38-base", Renderer: "qwen3.8", Parser: "qwen3.5", Stream: &stream},
		{Model: "v6", From: "qwen38-base", Renderer: "qwen3.8", Parser: "qwen3.5", Parameters: map[string]any{"think_default": "medium"}, Stream: &stream},
	} {
		if w := createRequest(t, s.CreateHandler, req); w.Code != http.StatusOK {
			t.Fatalf("create %s: %s", req.Model, w.Body.String())
		}
	}
	xhigh := func(name string, think any) bool {
		return strings.Contains(thinkPrompt(t, s, &mock, "chat", name, think), "Reasoning effort is set to xhigh")
	}
	for _, think := range []any{nil, true} {
		if !xhigh("qwen38", think) {
			t.Fatalf("think %v on the template's xhigh: not xhigh", think)
		}
		if xhigh("v6", think) {
			t.Fatalf("think %v on a model stating medium: xhigh", think)
		}
	}
	if xhigh("qwen38", "medium") {
		t.Fatal("a request naming medium got xhigh")
	}
	show, err := GetModelInfo(api.ShowRequest{Model: "qwen38"})
	if err != nil || show.Thinking == nil || show.Thinking.Default != "xhigh" {
		t.Fatalf("show: %#v %v", show.Thinking, err)
	}

	t.Setenv("XOLLAMA_ENGINE", "llamacpp")
	for _, think := range []any{nil, true} {
		if xhigh("qwen38", think) {
			t.Fatalf("XOLLAMA_ENGINE=llamacpp, think %v: xhigh; upstream serves medium", think)
		}
	}
}
