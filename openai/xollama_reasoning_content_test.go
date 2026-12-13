package openai

import (
	"encoding/json"
	"testing"
)

func thinkingOf(t *testing.T, body string) string {
	t.Helper()
	var r ChatCompletionRequest
	if err := json.Unmarshal([]byte(body), &r); err != nil {
		t.Fatal(err)
	}
	req, err := FromChatRequest(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range req.Messages {
		if m.Role == "assistant" {
			return m.Thinking
		}
	}
	t.Fatal("no assistant message")
	return ""
}

const (
	withReasoningContent = `{"model":"m","messages":[{"role":"user","content":"hi"},` +
		`{"role":"assistant","content":"hello","reasoning_content":"I thought."},{"role":"user","content":"again"}]}`
	withBoth = `{"model":"m","messages":[{"role":"user","content":"hi"},` +
		`{"role":"assistant","content":"hello","reasoning":"Mine.","reasoning_content":"Other."},{"role":"user","content":"again"}]}`
)

// An earlier turn's reasoning sent as reasoning_content reaches the prompt as
// thinking, as reasoning does; reasoning wins when both are sent.
func TestReasoningContentIsTheMessagesReasoning(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "")
	if got := thinkingOf(t, withReasoningContent); got != "I thought." {
		t.Fatalf("thinking = %q, want the reasoning_content", got)
	}
	if got := thinkingOf(t, withBoth); got != "Mine." {
		t.Fatalf("thinking = %q, want reasoning over reasoning_content", got)
	}
}

// XOLLAMA_ENGINE=llamacpp reads only reasoning, as upstream does.
func TestReasoningContentIsUpstreamsUnderTheStockSelector(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "llamacpp")
	if got := thinkingOf(t, withReasoningContent); got != "" {
		t.Fatalf("thinking = %q, want none under the stock selector", got)
	}
}
