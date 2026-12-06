package council

import (
	"encoding/json"
	"strings"

	"github.com/ollama/ollama/api"
)

// A synthesizer sometimes answers with the council's own JSON instead of the
// answer: the planner's plan (`{"plan":…,"tasks":[…]}`) or a report it read,
// copied from its context. The council took any reply as the answer, so the
// user got the plan (bug-376: omni-council-idle, G5 of v0.40.21-xollama.1,
// on c14 r25 and r26 alike). Its content streams as it arrives, so a reply
// that opens with JSON is held back until it is whole: council JSON is asked
// for again, once; any other JSON (a user who asked for JSON) goes out as it
// was, only later.

// jsonAnswerNote asks a synthesizer that answered with council JSON again.
const jsonAnswerNote = "Your last reply was the council's JSON (a plan, a task list or a report), not the answer. The user never sees the plan. Write the answer itself, in prose, from the findings and critiques above, for the user to read."

// councilKeys are the top-level keys of the JSON the council writes for
// itself: plans, routes, reports and verdicts.
var councilKeys = []string{"plan", "briefs", "tasks", "route", "verdict", "findings", "outcome"}

// councilJSON reports whether a reply is the council's own JSON rather than
// an answer: an object, or a list of objects, with one of councilKeys.
func councilJSON(out string) bool {
	s := strings.TrimSpace(withoutVerdict(out))
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(s, "```json"), "```"), "```"))
	var v any
	if json.Unmarshal([]byte(s), &v) != nil {
		return false
	}
	if l, ok := v.([]any); ok && len(l) > 0 {
		v = l[0]
	}
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for _, k := range councilKeys {
		if _, ok := m[k]; ok {
			return true
		}
	}
	return false
}

// jsonHold passes a synthesizer's content through, except a reply whose
// first non-blank character opens JSON: that one is held, its last event
// included, until the caller releases it or drops it for another reply.
type jsonHold struct {
	decided, held bool
	pending       []Event
	done          *Event
}

func (h *jsonHold) wrap(emit Emit) Emit {
	return func(e Event) {
		if e.Kind != Content || e.Role != Synthesizer || (h.decided && !h.held) {
			emit(e)
			return
		}
		if e.Done {
			if h.held {
				d := e
				h.done = &d
				return
			}
			h.release(emit)
			emit(e)
			return
		}
		h.pending = append(h.pending, e)
		if h.decided {
			return
		}
		var b strings.Builder
		for _, p := range h.pending {
			b.WriteString(p.Text)
		}
		s := strings.TrimLeft(b.String(), " \t\r\n")
		if s == "" {
			return
		}
		h.decided = true
		h.held = s[0] == '{' || s[0] == '[' || strings.HasPrefix(s, "```json")
		if !h.held {
			h.release(emit)
		}
	}
}

// release sends what was held, in order.
func (h *jsonHold) release(emit Emit) {
	for _, p := range h.pending {
		emit(p)
	}
	h.pending = nil
	if h.done != nil {
		emit(*h.done)
		h.done = nil
	}
}

// assistant is a member's own earlier reply, shown back to it.
func assistant(s string) api.Message { return api.Message{Role: "assistant", Content: s} }
