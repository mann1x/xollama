package server

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/llm"
)

// The engine's prompt-cache report (llm/engine_prompt_cache.go) reaches the
// client's done chunk on generate, a rendered chat and a chat-template chat.
func TestThePromptCacheReportReachesTheClient(t *testing.T) {
	t.Setenv("OLLAMA_CONTEXT_LENGTH", "4096")
	t.Setenv("OLLAMA_GO_TEMPLATE", "")
	gin.SetMode(gin.TestMode)
	want := api.PromptCache{Source: "slot", Reason: "hit", Matched: 40, Planned: 38, Reprocessed: 2}

	mock := &mockRunner{
		CompletionFn: func(_ context.Context, _ llm.CompletionRequest, fn func(llm.CompletionResponse)) error {
			fn(llm.CompletionResponse{Content: "ok", Done: true, DoneReason: llm.DoneReasonStop, PromptCache: &want})
			return nil
		},
		ChatFn: func(_ context.Context, _ llm.ChatRequest, fn func(llm.ChatResponse)) error {
			fn(llm.ChatResponse{Message: api.Message{Role: "assistant", Content: "ok"}, Done: true, DoneReason: llm.DoneReasonStop, PromptCache: &want})
			return nil
		},
	}
	s := newServerWithMockRunner(t, mock)
	createMinimalGGUFModel(t, s, "pc-go", nil, "{{ .Prompt }}", nil)
	createMinimalGGUFModel(t, s, "pc-jinja", gguftest.KV{"tokenizer.chat_template": "{{ messages[0]['content'] }}"}, "", nil)
	stream := false

	check := func(name string, code int, body []byte) {
		t.Helper()
		if code != http.StatusOK {
			t.Fatalf("%s: status %d %s", name, code, body)
		}
		var m struct {
			api.Metrics
		}
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatal(err)
		}
		if m.PromptCache == nil || *m.PromptCache != want {
			t.Errorf("%s: prompt cache = %+v, want %+v", name, m.PromptCache, want)
		}
	}

	w := createRequest(t, s.GenerateHandler, api.GenerateRequest{Model: "pc-go", Prompt: "x", Stream: &stream})
	check("generate", w.Code, w.Body.Bytes())
	w = createRequest(t, s.ChatHandler, api.ChatRequest{Model: "pc-go", Messages: []api.Message{{Role: "user", Content: "x"}}, Stream: &stream})
	check("rendered chat", w.Code, w.Body.Bytes())
	w = createRequest(t, s.ChatHandler, api.ChatRequest{Model: "pc-jinja", Messages: []api.Message{{Role: "user", Content: "x"}}, Stream: &stream})
	check("chat template", w.Code, w.Body.Bytes())
}
