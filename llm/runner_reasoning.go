package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// An openai-chat runner should return a model's reasoning in
// reasoning_content. Some return it inline for some models: RustingStrata
// 1.8.2's Raon path writes everything to content, after a prompt that already
// opened the think block. A manifest names those architectures
// (inline_reasoning), and for them the shim splits the reply at </think> as
// llama-server does, so the reasoning reaches xOllama's thinking channel.
//
// It acts only for a request that asked for thinking (chat_template_kwargs
// enable_thinking true), on a model the manifest names. A reply that starts
// with reasoning_content anyway is passed on untouched.

const (
	thinkOpen  = "<think>"
	thinkClose = "</think>"
)

type thinkState int

const (
	thinkUndecided   thinkState = iota
	thinkInline                 // the runner writes reasoning into content
	thinkAnswer                 // past </think>
	thinkPassThrough            // the runner splits, or the reply has no reasoning
)

// thinkSplit moves inline reasoning out of content, delta by delta.
type thinkSplit struct {
	state    thinkState
	pending  string // a possible tag cut between two deltas
	opened   bool   // a leading <think> was looked for
	trimLead bool   // the newlines after </think> belong to neither part
}

// delta takes one delta's content and reasoning and returns them as the
// client should see them.
func (t *thinkSplit) delta(content, reasoning string) (string, string) {
	switch t.state {
	case thinkPassThrough:
		return content, reasoning
	case thinkUndecided:
		if reasoning != "" {
			t.state = thinkPassThrough
			return content, reasoning
		}
		if content == "" {
			return "", ""
		}
		t.state = thinkInline
	case thinkAnswer:
		if t.trimLead {
			content = strings.TrimLeft(content, "\n")
			t.trimLead = content == ""
		}
		return content, reasoning
	}

	s := t.pending + content
	t.pending = ""
	if !t.opened {
		lead := strings.TrimLeft(s, " \n")
		if strings.HasPrefix(thinkOpen, lead) && len(lead) < len(thinkOpen) {
			t.pending = s // "<thi": wait for the rest
			return "", reasoning
		}
		t.opened = true
		s = strings.TrimPrefix(lead, thinkOpen)
		s = strings.TrimLeft(s, "\n")
	}
	if i := strings.Index(s, thinkClose); i >= 0 {
		t.state = thinkAnswer
		rest := strings.TrimLeft(s[i+len(thinkClose):], "\n")
		t.trimLead = rest == ""
		return rest, reasoning + strings.TrimRight(s[:i], "\n")
	}
	k := tagPrefixSuffix(s, thinkClose)
	t.pending = s[len(s)-k:]
	return "", reasoning + s[:len(s)-k]
}

// flush returns what is still held, as reasoning: a reply cut before
// </think> is all reasoning, as llama-server reports it.
func (t *thinkSplit) flush() string {
	p := t.pending
	t.pending = ""
	if t.state == thinkUndecided || t.state == thinkPassThrough {
		return ""
	}
	return p
}

// tagPrefixSuffix is the length of the longest suffix of s that begins tag.
func tagPrefixSuffix(s, tag string) int {
	for k := min(len(s), len(tag)-1); k > 0; k-- {
		if strings.HasSuffix(s, tag[:k]) {
			return k
		}
	}
	return 0
}

// thinkingRequested reports whether a chat body asks the template to think.
func thinkingRequested(body map[string]json.RawMessage) bool {
	var kw struct {
		EnableThinking *bool `json:"enable_thinking"`
	}
	if raw, ok := body["chat_template_kwargs"]; !ok || json.Unmarshal(raw, &kw) != nil || kw.EnableThinking == nil {
		return false
	}
	return *kw.EnableThinking
}

type splitThinkingKey struct{}

func withSplitThinking(r *http.Request) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), splitThinkingKey{}, true))
}

// splitThinkingResponse rewrites a runner's chat reply for a request that
// asked for thinking: an event stream as it arrives, a whole reply at once.
func splitThinkingResponse(resp *http.Response) error {
	if resp.Request == nil || resp.Request.Context().Value(splitThinkingKey{}) == nil || resp.StatusCode != http.StatusOK {
		return nil
	}
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		pr, pw := io.Pipe()
		src := resp.Body
		go func() {
			defer src.Close()
			pw.CloseWithError(splitThinkingStream(src, pw))
		}()
		resp.Body = pr
		return nil
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return err
	}
	data = splitThinkingWhole(data)
	resp.Body = io.NopCloser(bytes.NewReader(data))
	resp.ContentLength = int64(len(data))
	resp.Header.Set("Content-Length", strconv.Itoa(len(data)))
	return nil
}

// splitThinkingStream copies an OpenAI event stream, moving inline reasoning
// to reasoning_content. Every other field of a chunk is kept as sent.
func splitThinkingStream(src io.Reader, dst io.Writer) error {
	var t thinkSplit
	r := bufio.NewReaderSize(src, 64<<10)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 {
			if out, ok := splitThinkingEvent(&t, line); ok {
				line = out
			}
			if _, werr := dst.Write(line); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// splitThinkingEvent rewrites one "data: {...}" line. A chunk that ends the
// reply (finish_reason set) or [DONE] carries what was still held.
func splitThinkingEvent(t *thinkSplit, line []byte) ([]byte, bool) {
	// SSE allows "data:" with or without the space.
	payload, ok := bytes.CutPrefix(bytes.TrimRight(line, "\r\n"), []byte("data:"))
	if !ok {
		return nil, false
	}
	payload = bytes.TrimPrefix(payload, []byte(" "))
	if bytes.Equal(payload, []byte("[DONE]")) {
		if p := t.flush(); p != "" {
			chunk, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"index": 0, "delta": map[string]any{"reasoning_content": p}}}})
			out := append(append([]byte("data: "), chunk...), "\n\n"...)
			return append(out, line...), true
		}
		return nil, false
	}
	var chunk map[string]any
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.UseNumber()
	if dec.Decode(&chunk) != nil {
		return nil, false
	}
	choices, _ := chunk["choices"].([]any)
	if len(choices) == 0 {
		return nil, false
	}
	choice, _ := choices[0].(map[string]any)
	delta, _ := choice["delta"].(map[string]any)
	if choice == nil || delta == nil {
		return nil, false
	}
	content, _ := delta["content"].(string)
	reasoning, _ := delta["reasoning_content"].(string)
	content, reasoning = t.delta(content, reasoning)
	if fin, _ := choice["finish_reason"].(string); fin != "" {
		reasoning += t.flush()
	}
	setOrDrop(delta, "content", content)
	setOrDrop(delta, "reasoning_content", reasoning)
	out, err := json.Marshal(chunk)
	if err != nil {
		return nil, false
	}
	return append(append([]byte("data: "), out...), '\n'), true
}

// splitThinkingWhole does the same for a reply sent whole (stream false).
func splitThinkingWhole(data []byte) []byte {
	var reply map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if dec.Decode(&reply) != nil {
		return data
	}
	choices, _ := reply["choices"].([]any)
	if len(choices) == 0 {
		return data
	}
	choice, _ := choices[0].(map[string]any)
	msg, _ := choice["message"].(map[string]any)
	if msg == nil {
		return data
	}
	var t thinkSplit
	content, _ := msg["content"].(string)
	reasoning, _ := msg["reasoning_content"].(string)
	content, reasoning = t.delta(content, reasoning)
	reasoning += t.flush()
	setOrDrop(msg, "content", content)
	setOrDrop(msg, "reasoning_content", reasoning)
	out, err := json.Marshal(reply)
	if err != nil {
		return data
	}
	return out
}

func setOrDrop(m map[string]any, key, val string) {
	if val == "" {
		if _, ok := m[key].(string); ok {
			m[key] = ""
		}
		return
	}
	m[key] = val
}
