package llm

import (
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
