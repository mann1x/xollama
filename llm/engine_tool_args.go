package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/ollama/ollama/api"
)

// A model sometimes writes a tool call whose arguments are not valid JSON:
// a Windows path with `\n` where it meant `\\n` (mail #2631, Cyber Tiel
// Neuromancer on pandorum, about a quarter of the attempts of one rollout).
// Upstream's accumulatedToolCalls refuses the whole turn, so the client got
// an HTTP 500 and the generation was lost, and an agent cannot correct a
// mistake it never sees. On opencoti such a call is not made: its raw text
// goes into the content, after what the model wrote, with a line saying why,
// and the turn ends as it would have. Calls whose arguments parse are still
// made. The escape itself is the template's and the model's to fix (owner,
// 2026-12-05); this only keeps the generation. Stock llama.cpp keeps
// upstream's error (off means off).

// badToolCallsAsContent is accumulatedToolCalls for opencoti: the calls whose
// arguments parse, and content with every other call appended as text.
func badToolCallsAsContent(accs map[int]*llamaServerToolCallAccumulator, content string) ([]api.ToolCall, string) {
	maxIndex := 0
	for index := range accs {
		maxIndex = max(maxIndex, index)
	}

	var calls []api.ToolCall
	var b strings.Builder
	b.WriteString(content)
	for index := 0; index <= maxIndex; index++ {
		acc := accs[index]
		if acc == nil {
			continue
		}
		var args api.ToolCallFunctionArguments
		if strings.TrimSpace(acc.arguments) != "" {
			if err := json.Unmarshal([]byte(acc.arguments), &args); err != nil {
				slog.Warn("tool call arguments are not valid JSON; the call is returned as content, not made", "tool", acc.name, "error", err, "arguments", acc.arguments)
				if b.Len() > 0 {
					b.WriteString("\n\n")
				}
				fmt.Fprintf(&b, "[tool call %s not made: its arguments are not valid JSON (%v)]\n%s", acc.name, err, acc.arguments)
				continue
			}
		}
		calls = append(calls, api.ToolCall{
			ID: acc.id,
			Function: api.ToolCallFunction{
				Index:     acc.index,
				Name:      acc.name,
				Arguments: args,
			},
		})
	}
	return calls, b.String()
}

// opencoti marks a streamed tool call it takes back with
// `choices[0].delta.x_tool_call_abandoned` = {index, id, name, reason,
// channel}. Its two reasons:
//   - "unparsable" (tool_call_abandon_v1, bug-3907): the call stopped
//     parsing, and its text arrives as content on the same chunk;
//   - "replaced" (tool_call_args_replace_v1, 0964, bug-4481): a bad escape
//     re-parsed into arguments that do not extend what was streamed, and the
//     call arrives again whole at the same index under a new id.
//
// Either way, the partial call held for that index is dropped. Without this,
// a replaced call's new arguments were appended to the old ones, and an
// unparsable call came back twice (as content, and again through
// badToolCallsAsContent).
type abandonedToolCall struct {
	Index   int    `json:"index"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Reason  string `json:"reason"`
	Channel string `json:"channel"`
}

var abandonedMarker = []byte(`"x_tool_call_abandoned"`)

// dropAbandonedToolCall removes the call an engine event takes back from accs.
func dropAbandonedToolCall(evt []byte, accs map[int]*llamaServerToolCallAccumulator) {
	if !bytes.Contains(evt, abandonedMarker) {
		return
	}
	var e struct {
		Choices []struct {
			Delta struct {
				Abandoned *abandonedToolCall `json:"x_tool_call_abandoned"`
			} `json:"delta"`
		} `json:"choices"`
	}
	if json.Unmarshal(evt, &e) != nil || len(e.Choices) == 0 || e.Choices[0].Delta.Abandoned == nil {
		return
	}
	a := e.Choices[0].Delta.Abandoned
	slog.Warn("the engine took back a streamed tool call", "tool", a.Name, "index", a.Index, "id", a.ID, "reason", a.Reason, "channel", a.Channel)
	delete(accs, a.Index)
}
