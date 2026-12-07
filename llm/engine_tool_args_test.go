package llm

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ollama/ollama/api"
)

// The third sample of mail #2631: a Windows path with `\ ` in the arguments.
const badArgs = `{"files":[{"path": "e:\\Users\ nina"}]}`

func badArgsEngine(t *testing.T, opencoti bool) *llamaServerRunner {
	t.Helper()
	runner := v3Engine(t, "/v1/chat/completions",
		`{"choices":[{"delta":{"content":"Reading it."}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"read_files","arguments":""}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":`+jsonString(badArgs)+`}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":1,"id":"c2","type":"function","function":{"name":"list","arguments":"{\"dir\":\"e:\\\\\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}],"timings":{"predicted_n":30}}`,
		`[DONE]`,
	)
	runner.usedOpencoti = opencoti
	return runner
}

// mail #2631: on opencoti a call whose arguments are not valid JSON is not
// made but returned as content, the turn ends, and the valid call is made.
func TestBadToolCallArgumentsComeBackAsContentOnOpencoti(t *testing.T) {
	opts := api.DefaultOptions()
	var content strings.Builder
	var last ChatResponse
	err := badArgsEngine(t, true).Chat(t.Context(), ChatRequest{Messages: []api.Message{{Role: "user", Content: "hi"}}, Options: &opts}, func(r ChatResponse) {
		content.WriteString(r.Message.Content)
		last = r
	})
	if err != nil {
		t.Fatalf("the turn failed: %v", err)
	}
	if !last.Done {
		t.Fatal("the turn did not end")
	}
	if len(last.Message.ToolCalls) != 1 || last.Message.ToolCalls[0].Function.Name != "list" {
		t.Fatalf("tool calls %+v, want only the valid list call", last.Message.ToolCalls)
	}
	got := content.String()
	if !strings.HasPrefix(got, "Reading it.") || !strings.Contains(got, "read_files") || !strings.Contains(got, badArgs) {
		t.Fatalf("content %q, want the model's text and the bad call's raw arguments", got)
	}
}

// Stock llama.cpp keeps upstream's error.
func TestBadToolCallArgumentsFailTheTurnOnStockLlamaCpp(t *testing.T) {
	opts := api.DefaultOptions()
	err := badArgsEngine(t, false).Chat(t.Context(), ChatRequest{Messages: []api.Message{{Role: "user", Content: "hi"}}, Options: &opts}, func(ChatResponse) {})
	if err == nil || !strings.Contains(err.Error(), "invalid tool call arguments") {
		t.Fatalf("err = %v, want upstream's invalid arguments error", err)
	}
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"', '\\':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	b.WriteByte('"')
	return b.String()
}

// 0964 (bug-4481): a call the engine re-parsed into arguments that do not
// extend what it streamed is taken back ("replaced") and sent again whole
// under a new id; only the new call is made.
func TestAReplacedToolCallIsTakenAsResent(t *testing.T) {
	runner := v3Engine(t, "/v1/chat/completions",
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"old","type":"function","function":{"name":"read_files","arguments":"{\"files\":[{\"path\": \"e:\\\\Users\n"}}]}}]}`,
		`{"choices":[{"delta":{"x_tool_call_abandoned":{"index":0,"id":"old","name":"read_files","reason":"replaced","channel":"tool_call"}}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"new","type":"function","function":{"name":"read_files","arguments":"{\"files\":[{\"path\": \"e:\\\\Users\\\\nina"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"}]}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`[DONE]`,
	)
	opts := api.DefaultOptions()
	var last ChatResponse
	if err := runner.Chat(t.Context(), ChatRequest{Messages: []api.Message{{Role: "user", Content: "hi"}}, Options: &opts}, func(r ChatResponse) { last = r }); err != nil {
		t.Fatal(err)
	}
	calls := last.Message.ToolCalls
	if len(calls) != 1 || calls[0].ID != "new" || last.Message.Content != "" {
		t.Fatalf("calls %+v content %q, want the re-sent call alone", calls, last.Message.Content)
	}
	files, _ := calls[0].Function.Arguments.Get("files")
	if b, _ := json.Marshal(files); string(b) != `[{"path":"e:\\Users\\nina"}]` {
		t.Fatalf("arguments %s", b)
	}
}

// tool_call_abandon_v1 (bug-3907): a call that stopped parsing comes back as
// content on the chunk that takes it back; it is not made, and its text is
// not added a second time.
func TestAnUnparsableToolCallIsNotMadeOrRepeated(t *testing.T) {
	runner := v3Engine(t, "/v1/chat/completions",
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"c1","type":"function","function":{"name":"read_files","arguments":"{\"path\": \"c:"}}]}}]}`,
		`{"choices":[{"delta":{"content":"<tool_call>read_files c:\\Users","x_tool_call_abandoned":{"index":0,"id":"c1","name":"read_files","reason":"unparsable","channel":"content"}}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		`[DONE]`,
	)
	opts := api.DefaultOptions()
	var content strings.Builder
	var last ChatResponse
	if err := runner.Chat(t.Context(), ChatRequest{Messages: []api.Message{{Role: "user", Content: "hi"}}, Options: &opts}, func(r ChatResponse) {
		content.WriteString(r.Message.Content)
		last = r
	}); err != nil {
		t.Fatal(err)
	}
	if len(last.Message.ToolCalls) != 0 || content.String() != `<tool_call>read_files c:\Users` {
		t.Fatalf("calls %+v content %q", last.Message.ToolCalls, content.String())
	}
}
