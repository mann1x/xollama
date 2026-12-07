package llm

import (
	"testing"

	"github.com/ollama/ollama/api"
)

const cacheTimings = `"timings":{"cache_n":1343,"prompt_n":11,"predicted_n":3,"cache_lcp_n":1350,"cache_planned_n":1343,"cache_reprocessed_n":0,"cache_source":"ram","cache_reason":"hit"}`

var wantCache = api.PromptCache{Source: "ram", Reason: "hit", Matched: 1350, Planned: 1343, Reprocessed: 0}

func withPromptCacheReported(t *testing.T, on bool) {
	old := promptCacheReported
	promptCacheReported = func() bool { return on }
	t.Cleanup(func() { promptCacheReported = old })
}

func chatDone(t *testing.T, r *llamaServerRunner) ChatResponse {
	t.Helper()
	opts := api.DefaultOptions()
	var last ChatResponse
	if err := r.Chat(t.Context(), ChatRequest{Messages: []api.Message{{Role: "user", Content: "hi"}}, Options: &opts}, func(c ChatResponse) { last = c }); err != nil {
		t.Fatal(err)
	}
	if !last.Done {
		t.Fatal("the turn did not end")
	}
	return last
}

// opencoti's prompt-cache report reaches the done chunk of a chat and of a
// completion.
func TestThePromptCacheReportReachesTheDoneChunk(t *testing.T) {
	withPromptCacheReported(t, true)

	last := chatDone(t, v3Engine(t, "/v1/chat/completions",
		`{"choices":[{"delta":{"content":"ok"}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"stop"}],`+cacheTimings+`}`,
		`[DONE]`,
	))
	if last.PromptCache == nil || *last.PromptCache != wantCache {
		t.Fatalf("chat prompt cache = %+v, want %+v", last.PromptCache, wantCache)
	}

	opts := api.DefaultOptions()
	var done CompletionResponse
	err := v3Engine(t, "/completion",
		`{"content":"ok","stop":false}`,
		`{"content":"","stop":true,"stop_type":"eos",`+cacheTimings+`}`,
	).Completion(t.Context(), CompletionRequest{Prompt: "p", Options: &opts}, func(r CompletionResponse) { done = r })
	if err != nil {
		t.Fatal(err)
	}
	if done.PromptCache == nil || *done.PromptCache != wantCache {
		t.Fatalf("completion prompt cache = %+v, want %+v", done.PromptCache, wantCache)
	}
}

// Off means off: stock llama.cpp, a pin without the feature and an engine
// that sends no report leave the metric out.
func TestThePromptCacheReportIsOnlyOpencotisWord(t *testing.T) {
	stream := []string{
		`{"choices":[{"delta":{"content":"ok"}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"stop"}],` + cacheTimings + `}`,
		`[DONE]`,
	}

	withPromptCacheReported(t, true)
	stock := v3Engine(t, "/v1/chat/completions", stream...)
	stock.usedOpencoti = false
	if got := chatDone(t, stock).PromptCache; got != nil {
		t.Errorf("stock llama.cpp: prompt cache = %+v", got)
	}

	silent := v3Engine(t, "/v1/chat/completions",
		`{"choices":[{"delta":{"content":"ok"}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"stop"}],"timings":{"cache_n":5,"predicted_n":1}}`,
		`[DONE]`,
	)
	if got := chatDone(t, silent).PromptCache; got != nil {
		t.Errorf("no report: prompt cache = %+v", got)
	}

	withPromptCacheReported(t, false)
	if got := chatDone(t, v3Engine(t, "/v1/chat/completions", stream...)).PromptCache; got != nil {
		t.Errorf("pin without %s: prompt cache = %+v", FeaturePromptCacheReasons, got)
	}
}
