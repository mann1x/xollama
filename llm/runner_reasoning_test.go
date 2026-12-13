package llm

import (
	"bufio"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// split feeds deltas through a thinkSplit and returns what the client sees.
func split(deltas ...[2]string) (content, reasoning string) {
	var t thinkSplit
	for _, d := range deltas {
		c, r := t.delta(d[0], d[1])
		content += c
		reasoning += r
	}
	return content, reasoning + t.flush()
}

func TestInlineReasoningIsSplitAtTheClosingTag(t *testing.T) {
	for name, c := range map[string]struct {
		deltas           [][2]string
		content, thought string
	}{
		"prompt opened the block": {[][2]string{{"plan ", ""}, {"it</think>\n\nHi", ""}, {" there", ""}}, "Hi there", "plan it"},
		"tag cut between deltas":  {[][2]string{{"plan</th", ""}, {"ink>", ""}, {"\n\n", ""}, {"Hi", ""}}, "Hi", "plan"},
		"model repeats <think>":   {[][2]string{{"<thi", ""}, {"nk>\nplan</think>Hi", ""}}, "Hi", "plan"},
		"cut by length":           {[][2]string{{"plan and plan</thi", ""}}, "", "plan and plan</thi"},
		"a < that is no tag":      {[][2]string{{"a<b</think>c", ""}}, "c", "a<b"},
		"the runner splits":       {[][2]string{{"", "plan"}, {"Hi</think>", ""}}, "Hi</think>", "plan"},
		"no reply":                {nil, "", ""},
	} {
		content, thought := split(c.deltas...)
		if content != c.content || thought != c.thought {
			t.Errorf("%s: content %q reasoning %q, want %q %q", name, content, thought, c.content, c.thought)
		}
	}
}

// inlineRunner answers like RustingStrata 1.8.2's Raon path: the reasoning
// inline in content, after a prompt that opened the think block.
func inlineRunner(t *testing.T) (int, *map[string]any) {
	t.Helper()
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = nil
		json.NewDecoder(r.Body).Decode(&got)
		if got["stream"] == false {
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"plan</think>\n\nHi"},"finish_reason":"stop"}],"usage":{"completion_tokens":3}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, c := range []string{"pla", "n</thi", "nk>\n\nHi"} {
			io.WriteString(w, `data: {"choices":[{"index":0,"delta":{"content":`+strconv.Quote(c)+`},"finish_reason":null}]}`+"\n\n")
			w.(http.Flusher).Flush()
		}
		io.WriteString(w, `data: {"choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"completion_tokens":3},"timings":{"predicted_n":3}}`+"\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(port)
	return p, &got
}

func shimChat(t *testing.T, shimPort int, body string) (content, reasoning string, raw string) {
	t.Helper()
	resp, err := http.Post("http://127.0.0.1:"+strconv.Itoa(shimPort)+"/v1/chat/completions", "application/json", strings.NewReader(body))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("%v %v", err, resp)
	}
	defer resp.Body.Close()
	if !strings.Contains(body, `"stream":true`) {
		var r struct {
			Choices []struct {
				Message struct {
					Content   string `json:"content"`
					Reasoning string `json:"reasoning_content"`
				} `json:"message"`
			} `json:"choices"`
		}
		b, _ := io.ReadAll(resp.Body)
		json.Unmarshal(b, &r)
		return r.Choices[0].Message.Content, r.Choices[0].Message.Reasoning, string(b)
	}
	var all strings.Builder
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		line := sc.Text()
		all.WriteString(line + "\n")
		p, ok := strings.CutPrefix(line, "data: ")
		if !ok || p == "[DONE]" {
			continue
		}
		var c llamaServerChatResponse
		if err := json.Unmarshal([]byte(p), &c); err != nil {
			t.Fatalf("chunk %q: %v", p, err)
		}
		if len(c.Choices) > 0 {
			content += c.Choices[0].Delta.Content
			reasoning += c.Choices[0].Delta.ReasoningContent
		}
	}
	return content, reasoning, all.String()
}

// The manifest names the architecture (inline_reasoning), as RustingStrata
// 1.8.2's does for raon1.
func TestTheShimMovesInlineReasoningToTheThinkingChannel(t *testing.T) {
	port, _ := inlineRunner(t)
	shim, shimPort, err := startRunnerShim(shimManifest(), port, 4096, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	defer shim.Close()

	think := `"chat_template_kwargs":{"enable_thinking":true}`
	content, reasoning, raw := shimChat(t, shimPort, `{"stream":true,"messages":[],`+think+`}`)
	if content != "Hi" || reasoning != "plan" {
		t.Fatalf("stream: content %q reasoning %q\n%s", content, reasoning, raw)
	}
	if !strings.Contains(raw, `"timings":{"predicted_n":3}`) || !strings.Contains(raw, "data: [DONE]") {
		t.Fatalf("the stream lost its other fields:\n%s", raw)
	}
	if content, reasoning, raw := shimChat(t, shimPort, `{"stream":false,"messages":[],`+think+`}`); content != "Hi" || reasoning != "plan" || !strings.Contains(raw, `"completion_tokens":3`) {
		t.Fatalf("whole reply: content %q reasoning %q %s", content, reasoning, raw)
	}

	// A model the manifest does not name: the reply is the runner's, even
	// with thinking on (a runner that splits may answer with no reasoning).
	other, otherPort, err := startRunnerShim(shimManifest(), port, 4096, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if content, reasoning, _ := shimChat(t, otherPort, `{"stream":true,"messages":[],`+think+`}`); content != "plan</think>\n\nHi" || reasoning != "" {
		t.Fatalf("an undeclared model: content %q reasoning %q", content, reasoning)
	}

	// Thinking not asked for: the reply is the runner's, untouched.
	for _, body := range []string{`{"stream":true,"messages":[]}`, `{"stream":true,"messages":[],"chat_template_kwargs":{"enable_thinking":false}}`} {
		if content, reasoning, _ := shimChat(t, shimPort, body); content != "plan</think>\n\nHi" || reasoning != "" {
			t.Fatalf("%s: content %q reasoning %q", body, content, reasoning)
		}
	}
}

// SSE allows "data:" without the space; the split writes it back with one.
func TestTheSplitReadsAnEventWithoutTheSpace(t *testing.T) {
	var ts thinkSplit
	out, ok := splitThinkingEvent(&ts, []byte(`data:{"choices":[{"index":0,"delta":{"content":"plan</think>Hi"}}]}`+"\n"))
	if !ok || !strings.HasPrefix(string(out), "data: ") || !strings.Contains(string(out), `"reasoning_content":"plan"`) || !strings.Contains(string(out), `"content":"Hi"`) {
		t.Fatalf("%q %v", out, ok)
	}
}
