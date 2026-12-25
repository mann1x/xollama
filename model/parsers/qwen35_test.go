package parsers

import (
	"slices"
	"strings"
	"testing"
	"unicode"

	"github.com/ollama/ollama/api"
)

func TestMolmoWeb2Parser(t *testing.T) {
	p := ParserForName("molmoweb2")
	if p == nil {
		t.Fatal("missing molmoweb2 parser")
	}
	p.Init(nil, nil, nil)
	if p.HasToolSupport() || p.HasThinkingSupport() {
		t.Fatal("expected browser actions in content only")
	}
	if got := p.PreservedTokens(); !slices.Equal(got, []string{"<tool_call>", "</tool_call>"}) {
		t.Fatalf("preserved tokens = %q", got)
	}
	chunks := []string{
		"Type the markup.\n<tool_call>\n",
		`{"name":"computer_use","arguments":{"action":"type","text":"<function=example></function>"}}`,
		"\n</tool_call>",
	}
	for i, chunk := range chunks {
		text, thinking, calls, err := p.Add(chunk, i == len(chunks)-1)
		if err != nil || text != chunk || thinking != "" || len(calls) != 0 {
			t.Fatalf("chunk %d: text=%q thinking=%q calls=%v err=%v", i, text, thinking, calls, err)
		}
	}
}

func TestQwen35ParserXMLToolCall(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	tools := []api.Tool{
		{
			Function: api.ToolFunction{
				Name: "get_weather",
				Parameters: api.ToolFunctionParameters{
					Properties: func() *api.ToolPropertiesMap {
						props := api.NewToolPropertiesMap()
						props.Set("location", api.ToolProperty{Type: api.PropertyType{"string"}})
						props.Set("days", api.ToolProperty{Type: api.PropertyType{"integer"}})
						return props
					}(),
				},
			},
		},
	}

	parser.Init(tools, nil, &api.ThinkValue{Value: false})
	input := "<tool_call><function=get_weather><parameter=location>\nSan Francisco\n</parameter><parameter=days>\n3\n</parameter></function></tool_call>"
	content, thinking, calls, err := parser.Add(input, true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "" {
		t.Fatalf("expected empty thinking, got %q", thinking)
	}
	if len(calls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(calls))
	}

	if calls[0].Function.Name != "get_weather" {
		t.Fatalf("expected tool name %q, got %q", "get_weather", calls[0].Function.Name)
	}

	location, ok := calls[0].Function.Arguments.Get("location")
	if !ok || location != "San Francisco" {
		t.Fatalf("expected location %q, got %v", "San Francisco", location)
	}

	days, ok := calls[0].Function.Arguments.Get("days")
	if !ok || days != 3 {
		t.Fatalf("expected days %d, got %v", 3, days)
	}
}

func TestQwen35ParserThinkingWithExplicitOpeningTag(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: true})
	content, thinking, calls, err := parser.Add("<think>\nLet me think...</think>Answer.", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if thinking != "Let me think..." {
		t.Fatalf("expected thinking %q, got %q", "Let me think...", thinking)
	}
	if content != "Answer." {
		t.Fatalf("expected content %q, got %q", "Answer.", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserAssistantPrefillStartsInContent(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	last := &api.Message{Role: "assistant", Content: "Prefilled response start"}
	parser.Init(nil, last, nil)

	content, thinking, calls, err := parser.Add(" and continued", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if thinking != "" {
		t.Fatalf("expected no thinking for assistant prefill continuation, got %q", thinking)
	}
	if content != " and continued" {
		t.Fatalf("expected content %q, got %q", " and continued", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserToolCallEmittedInThinkingIsParsed(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	tools := []api.Tool{
		{
			Function: api.ToolFunction{
				Name: "get_weather",
				Parameters: api.ToolFunctionParameters{
					Properties: func() *api.ToolPropertiesMap {
						props := api.NewToolPropertiesMap()
						props.Set("location", api.ToolProperty{Type: api.PropertyType{"string"}})
						return props
					}(),
				},
			},
		},
	}

	parser.Init(tools, nil, &api.ThinkValue{Value: true})
	input := `Need weather lookup<tool_call><function=get_weather><parameter=location>
SF
</parameter></function></tool_call>`
	content, thinking, calls, err := parser.Add(input, true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "Need weather lookup" {
		t.Fatalf("expected thinking %q, got %q", "Need weather lookup", thinking)
	}
	if len(calls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(calls))
	}

	if calls[0].Function.Name != "get_weather" {
		t.Fatalf("expected tool name %q, got %q", "get_weather", calls[0].Function.Name)
	}

	location, ok := calls[0].Function.Arguments.Get("location")
	if !ok || location != "SF" {
		t.Fatalf("expected location %q, got %v", "SF", location)
	}
}

func TestQwen35ParserToolCallEmittedInThinkingIsParsedWhenToolCallTagIsSplitAcrossChunks(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	tools := []api.Tool{
		{
			Function: api.ToolFunction{
				Name: "get_weather",
				Parameters: api.ToolFunctionParameters{
					Properties: func() *api.ToolPropertiesMap {
						props := api.NewToolPropertiesMap()
						props.Set("location", api.ToolProperty{Type: api.PropertyType{"string"}})
						return props
					}(),
				},
			},
		},
	}

	parser.Init(tools, nil, &api.ThinkValue{Value: true})
	content, thinking, calls, err := parser.Add("Need weather lookup<tool_c", false)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "Need weather lookup" {
		t.Fatalf("expected thinking %q, got %q", "Need weather lookup", thinking)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls in first chunk, got %d", len(calls))
	}

	content, thinking, calls, err = parser.Add(`all><function=get_weather><parameter=location>
SF
</parameter></function></tool_call>`, true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "" {
		t.Fatalf("expected no additional thinking, got %q", thinking)
	}
	if len(calls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(calls))
	}

	if calls[0].Function.Name != "get_weather" {
		t.Fatalf("expected tool name %q, got %q", "get_weather", calls[0].Function.Name)
	}

	location, ok := calls[0].Function.Arguments.Get("location")
	if !ok || location != "SF" {
		t.Fatalf("expected location %q, got %v", "SF", location)
	}
}

func TestQwen35ParserFakeoutPartialToolCallThenThinkCloseAcrossChunks(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	tools := []api.Tool{
		{
			Function: api.ToolFunction{
				Name: "get_weather",
				Parameters: api.ToolFunctionParameters{
					Properties: func() *api.ToolPropertiesMap {
						props := api.NewToolPropertiesMap()
						props.Set("location", api.ToolProperty{Type: api.PropertyType{"string"}})
						return props
					}(),
				},
			},
		},
	}

	parser.Init(tools, nil, &api.ThinkValue{Value: true})
	content, thinking, calls, err := parser.Add("Need weather lookup<tool_c", false)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "Need weather lookup" {
		t.Fatalf("expected thinking %q, got %q", "Need weather lookup", thinking)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls in first chunk, got %d", len(calls))
	}

	content, thinking, calls, err = parser.Add("</thi", false)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "<tool_c" {
		t.Fatalf("expected thinking %q, got %q", "<tool_c", thinking)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls in second chunk, got %d", len(calls))
	}

	content, thinking, calls, err = parser.Add("nk>", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "" {
		t.Fatalf("expected no additional thinking in third chunk, got %q", thinking)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls in third chunk, got %d", len(calls))
	}
}

func TestQwen35ParserToolCallAfterThinkingCloseIsParsed(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	tools := []api.Tool{
		{
			Function: api.ToolFunction{
				Name: "get_weather",
				Parameters: api.ToolFunctionParameters{
					Properties: func() *api.ToolPropertiesMap {
						props := api.NewToolPropertiesMap()
						props.Set("location", api.ToolProperty{Type: api.PropertyType{"string"}})
						return props
					}(),
				},
			},
		},
	}

	parser.Init(tools, nil, &api.ThinkValue{Value: true})
	input := `Need weather lookup</think><tool_call><function=get_weather><parameter=location>
SF
</parameter></function></tool_call>`
	content, thinking, calls, err := parser.Add(input, true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if thinking != "Need weather lookup" {
		t.Fatalf("expected thinking %q, got %q", "Need weather lookup", thinking)
	}
	if len(calls) != 1 {
		t.Fatalf("expected 1 tool call after </think>, got %d", len(calls))
	}
	if calls[0].Function.Name != "get_weather" {
		t.Fatalf("expected tool name %q, got %q", "get_weather", calls[0].Function.Name)
	}

	location, ok := calls[0].Function.Arguments.Get("location")
	if !ok || location != "SF" {
		t.Fatalf("expected location %q, got %v", "SF", location)
	}
}

func TestQwen35ParserThinkingDisabledPassesContentThrough(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: false})
	content, thinking, calls, err := parser.Add("Plain answer without think close tag.", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if thinking != "" {
		t.Fatalf("expected empty thinking, got %q", thinking)
	}
	if content != "Plain answer without think close tag." {
		t.Fatalf("expected content %q, got %q", "Plain answer without think close tag.", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserThinkingDisabledWithCloseTagTreatsAsContent(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: false})
	content, thinking, calls, err := parser.Add("</think>Some content after spurious tag.", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if thinking != "" {
		t.Fatalf("expected empty thinking, got %q", thinking)
	}
	if content != "</think>Some content after spurious tag." {
		t.Fatalf("expected content %q, got %q", "</think>Some content after spurious tag.", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserLeadingThinkCloseProducesContent(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: true})
	content, thinking, calls, err := parser.Add("</think>The final answer.", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if thinking != "" {
		t.Fatalf("expected empty thinking, got %q", thinking)
	}
	if content != "The final answer." {
		t.Fatalf("expected content %q, got %q", "The final answer.", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserStreamingSplitThinkCloseTag(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: true})

	content, thinking, calls, err := parser.Add("Reasoning text</thi", false)
	if err != nil {
		t.Fatalf("parse failed on first chunk: %v", err)
	}
	if thinking != "Reasoning text" {
		t.Fatalf("expected thinking %q, got %q", "Reasoning text", thinking)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}

	content, thinking, calls, err = parser.Add("nk>The final answer.", true)
	if err != nil {
		t.Fatalf("parse failed on second chunk: %v", err)
	}
	if thinking != "" {
		t.Fatalf("expected no additional thinking on second chunk, got %q", thinking)
	}
	if content != "The final answer." {
		t.Fatalf("expected content %q, got %q", "The final answer.", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserStreamingEatsWhitespaceAfterThinkClose(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: true})

	content, thinking, calls, err := parser.Add("Reasoning</think>", false)
	if err != nil {
		t.Fatalf("parse failed on first chunk: %v", err)
	}
	if thinking != "Reasoning" {
		t.Fatalf("expected thinking %q, got %q", "Reasoning", thinking)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}

	content, thinking, calls, err = parser.Add("\n \t", false)
	if err != nil {
		t.Fatalf("parse failed on whitespace chunk: %v", err)
	}
	if thinking != "" {
		t.Fatalf("expected no thinking on whitespace chunk, got %q", thinking)
	}
	if content != "" {
		t.Fatalf("expected whitespace after </think> to be eaten, got content %q", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}

	content, thinking, calls, err = parser.Add("The final answer.", true)
	if err != nil {
		t.Fatalf("parse failed on content chunk: %v", err)
	}
	if thinking != "" {
		t.Fatalf("expected no additional thinking, got %q", thinking)
	}
	if content != "The final answer." {
		t.Fatalf("expected content %q, got %q", "The final answer.", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func TestQwen35ParserThinkingTruncatedWithoutCloseTag(t *testing.T) {
	parser := ParserForName("qwen3.5")
	if parser == nil {
		t.Fatal("expected qwen3.5 parser")
	}

	parser.Init(nil, nil, &api.ThinkValue{Value: true})
	content, thinking, calls, err := parser.Add("Reasoning that never closes", true)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}

	if thinking != "Reasoning that never closes" {
		t.Fatalf("expected thinking %q, got %q", "Reasoning that never closes", thinking)
	}
	if content != "" {
		t.Fatalf("expected empty content, got %q", content)
	}
	if len(calls) != 0 {
		t.Fatalf("expected no tool calls, got %d", len(calls))
	}
}

func qwen35ParseChunks(tools []api.Tool, think *api.ThinkValue, chunks []string) (content, thinking string, calls []api.ToolCall, err error) {
	p := ParserForName("qwen3.5")
	p.Init(tools, nil, think)
	for i, chunk := range chunks {
		c, th, tc, err := p.Add(chunk, i == len(chunks)-1)
		if err != nil {
			return "", "", nil, err
		}
		content += c
		thinking += th
		calls = append(calls, tc...)
	}
	return content, thinking, calls, nil
}

// Fine-tunes such as MolmoWeb 2 write JSON tool calls and parse the text
// themselves, so their clients send no tools.
func TestQwen35ParserUnparsedToolCallWithoutToolsIsContent(t *testing.T) {
	const thought = "I need to find the year the Eiffel Tower was completed."
	const jsonCall = "\n" + `{"name": "computer_use", "arguments": {"action": "left_click", "coordinate": [364.1, 48.6]}}` + "\n"

	for _, tt := range []struct{ name, input string }{
		{"json", thought + "\n" + toolOpenTag + jsonCall + toolCloseTag},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The text comes back exactly as written: clients send it back
			// in the next turn's history.
			for _, chunks := range rippleChunkings(tt.input) {
				content, thinking, calls, err := qwen35ParseChunks(nil, &api.ThinkValue{Value: false}, chunks)
				if err != nil || content != tt.input || thinking != "" || len(calls) != 0 {
					t.Fatalf("chunks %q: content=%q thinking=%q calls=%v err=%v", chunks, content, thinking, calls, err)
				}
			}
		})
	}

	// A call that only dropped a closing tag is repaired, not handed back:
	// parameters do not nest, so the value ends where the next tag begins.
	t.Run("malformed xml", func(t *testing.T) {
		input := "Clicking.\n" + toolOpenTag + "\n<function=computer_use>\n<parameter=action>\nleft_click\n</function>\n" + toolCloseTag + "\nDone."
		want := api.ToolCall{Function: api.ToolCallFunction{Name: "computer_use", Arguments: testArgs(map[string]any{"action": "left_click"})}}
		for _, chunks := range rippleChunkings(input) {
			// The newline after a parsed call depends on where the chunk ends.
			content, thinking, calls, err := qwen35ParseChunks(nil, &api.ThinkValue{Value: false}, chunks)
			if err != nil || strings.ReplaceAll(content, "\n", "") != "Clicking.Done." || thinking != "" || len(calls) != 1 || !toolCallEqual(calls[0], want) {
				t.Fatalf("chunks %q: content=%q thinking=%q calls=%#v err=%v", chunks, content, thinking, calls, err)
			}
		}
	})

	// With thinking on, the model skips </think>; the call is still not lost.
	t.Run("thinking", func(t *testing.T) {
		input := thought + "\n" + toolOpenTag + jsonCall + toolCloseTag
		for _, chunks := range [][]string{{input}, strings.SplitAfter(input, "\n")} {
			content, thinking, calls, err := qwen35ParseChunks(nil, nil, chunks)
			if err != nil || len(calls) != 0 || !strings.Contains(thinking+content, strings.TrimSpace(jsonCall)) {
				t.Fatalf("chunks %q: content=%q thinking=%q calls=%v err=%v", chunks, content, thinking, calls, err)
			}
		}
	})
}

func TestQwen35ParserToolCallWithTools(t *testing.T) {
	tools := []api.Tool{tool("computer_use", map[string]api.ToolProperty{
		"action": {Type: api.PropertyType{"string"}},
	})}
	think := &api.ThinkValue{Value: false}

	input := "Clicking.\n<tool_call>\n<function=computer_use>\n<parameter=action>\nleft_click\n</parameter>\n</function>\n</tool_call>"
	want := api.ToolCall{Function: api.ToolCallFunction{Name: "computer_use", Arguments: testArgs(map[string]any{"action": "left_click"})}}
	for _, chunks := range rippleChunkings(input) {
		content, _, calls, err := qwen35ParseChunks(tools, think, chunks)
		if err != nil || content != "Clicking." || len(calls) != 1 || !toolCallEqual(calls[0], want) {
			t.Fatalf("chunks %q: content=%q calls=%#v err=%v", chunks, content, calls, err)
		}
	}

	// With tools too, a call that doesn't parse comes back as text rather than
	// failing the request: the turn may already have run commands, and the
	// model can correct itself from its own output (mann1x/cline#54).
	bad := toolOpenTag + `{"name": "computer_use", "arguments": {}}` + toolCloseTag
	content, _, calls, err := qwen35ParseChunks(tools, think, []string{bad})
	if err != nil || len(calls) != 0 || content != bad {
		t.Fatalf("content=%q calls=%#v err=%v; want it back as text", content, calls, err)
	}
}

func TestQwen35ToolCallTags(t *testing.T) {
	p := &Qwen35Parser{}
	start, end := p.ToolCallTags()
	if start != "<tool_call>" || end != "</tool_call>" {
		t.Fatalf("tool call tags = %q, %q", start, end)
	}

	// A response-wide thinking budget reads the opening tag through the generic
	// helper, which must find it without knowing the parser's type. Until this
	// parser named its tags the helper returned "", and the budget stayed
	// cumulative across a whole agentic turn with nothing to forgive it.
	if got := ToolCallStartTagForParser(p); got != "<tool_call>" {
		t.Fatalf("ToolCallStartTagForParser = %q, want %q", got, "<tool_call>")
	}
}

func TestQwen35ToolCallTagsArePreserved(t *testing.T) {
	// The sampler matches the reset tag as a token sequence, so the tag has to
	// survive detokenization intact rather than being split into text pieces.
	// PreservedTokens is what keeps llama-server emitting it whole.
	preserved := (&Qwen35Parser{}).PreservedTokens()
	start, _ := (&Qwen35Parser{}).ToolCallTags()
	if !slices.Contains(preserved, start) {
		t.Fatalf("PreservedTokens = %q, missing the tool call open tag %q", preserved, start)
	}
}

// ol-62 (xollama mail 1163): qwen3.5:2b ended a turn with done_reason=stop
// inside a call it never closed. The tool parser held the 1,014 characters of
// it and the end of the stream never reached it, so the response came back
// with no content and no call. An unclosed call is returned as text: not run,
// since it is unfinished, and not lost, so the client can say what went wrong.
func TestQwen35ParserUnclosedToolCallAtEndIsReturnedAsContent(t *testing.T) {
	tools := []api.Tool{{
		Type: "function",
		Function: api.ToolFunction{
			Name: "write_file",
			Parameters: api.ToolFunctionParameters{
				Type: "object",
				Properties: testPropsMap(map[string]api.ToolProperty{
					"path":    {Type: api.PropertyType{"string"}},
					"content": {Type: api.PropertyType{"string"}},
				}),
			},
		},
	}}
	unclosed := "<tool_call>\n<function=write_file>\n<parameter=path>\nnotes/primes.py\n</parameter>\n<parameter=content>\ndef primes(n):\n"

	for _, split := range []struct {
		name   string
		chunks []string
	}{
		{"ends on the last chunk", []string{unclosed[:40], unclosed[40:]}},
		{"ends on an empty final chunk", []string{unclosed[:40], unclosed[40:], ""}},
	} {
		t.Run(split.name, func(t *testing.T) {
			parser := ParserForName("qwen3.5")
			parser.Init(tools, nil, &api.ThinkValue{Value: false})

			var content strings.Builder
			var calls []api.ToolCall
			for i, chunk := range split.chunks {
				c, _, cs, err := parser.Add(chunk, i == len(split.chunks)-1)
				if err != nil {
					t.Fatalf("parse failed: %v", err)
				}
				content.WriteString(c)
				calls = append(calls, cs...)
			}

			if len(calls) != 0 {
				t.Fatalf("an unclosed call must not run, got %d calls", len(calls))
			}
			if got := content.String(); got != strings.TrimRightFunc(unclosed, unicode.IsSpace) && got != unclosed {
				t.Fatalf("expected the unclosed call back as content, got %q", got)
			}
		})
	}
}

func TestQwen35ToolCallTags(t *testing.T) {
	p := &Qwen35Parser{}
	start, end := p.ToolCallTags()
	if start != "<tool_call>" || end != "</tool_call>" {
		t.Fatalf("tool call tags = %q, %q", start, end)
	}

	// A response-wide thinking budget reads the opening tag through the generic
	// helper, which must find it without knowing the parser's type. Until this
	// parser named its tags the helper returned "", and the budget stayed
	// cumulative across a whole agentic turn with nothing to forgive it.
	if got := ToolCallStartTagForParser(p); got != "<tool_call>" {
		t.Fatalf("ToolCallStartTagForParser = %q, want %q", got, "<tool_call>")
	}
}

func TestQwen35ToolCallTagsArePreserved(t *testing.T) {
	// The sampler matches the reset tag as a token sequence, so the tag has to
	// survive detokenization intact rather than being split into text pieces.
	// PreservedTokens is what keeps llama-server emitting it whole.
	preserved := (&Qwen35Parser{}).PreservedTokens()
	start, _ := (&Qwen35Parser{}).ToolCallTags()
	if !slices.Contains(preserved, start) {
		t.Fatalf("PreservedTokens = %q, missing the tool call open tag %q", preserved, start)
	}
}

// ol-62 (xollama mail 1163): qwen3.5:2b ended a turn with done_reason=stop
// inside a call it never closed. The tool parser held the 1,014 characters of
// it and the end of the stream never reached it, so the response came back
// with no content and no call. An unclosed call is returned as text: not run,
// since it is unfinished, and not lost, so the client can say what went wrong.
func TestQwen35ParserUnclosedToolCallAtEndIsReturnedAsContent(t *testing.T) {
	tools := []api.Tool{{
		Type: "function",
		Function: api.ToolFunction{
			Name: "write_file",
			Parameters: api.ToolFunctionParameters{
				Type: "object",
				Properties: testPropsMap(map[string]api.ToolProperty{
					"path":    {Type: api.PropertyType{"string"}},
					"content": {Type: api.PropertyType{"string"}},
				}),
			},
		},
	}}
	unclosed := "<tool_call>\n<function=write_file>\n<parameter=path>\nnotes/primes.py\n</parameter>\n<parameter=content>\ndef primes(n):\n"

	for _, split := range []struct {
		name   string
		chunks []string
	}{
		{"ends on the last chunk", []string{unclosed[:40], unclosed[40:]}},
		{"ends on an empty final chunk", []string{unclosed[:40], unclosed[40:], ""}},
	} {
		t.Run(split.name, func(t *testing.T) {
			parser := ParserForName("qwen3.5")
			parser.Init(tools, nil, &api.ThinkValue{Value: false})

			var content strings.Builder
			var calls []api.ToolCall
			for i, chunk := range split.chunks {
				c, _, cs, err := parser.Add(chunk, i == len(split.chunks)-1)
				if err != nil {
					t.Fatalf("parse failed: %v", err)
				}
				content.WriteString(c)
				calls = append(calls, cs...)
			}

			if len(calls) != 0 {
				t.Fatalf("an unclosed call must not run, got %d calls", len(calls))
			}
			if got := content.String(); got != strings.TrimRightFunc(unclosed, unicode.IsSpace) && got != unclosed {
				t.Fatalf("expected the unclosed call back as content, got %q", got)
			}
		})
	}
}
