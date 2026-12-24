package server

import (
	"strings"
	"sync"

	"github.com/ollama/ollama/llm"
)

// renderedKeep is how many of a council turn's latest renders keep their
// segments: the root, the layers and the members' prompts of one round.
const renderedKeep = 16

// renderedSegments holds the segments of a council turn's latest renders. A
// pool is built over a prefix of a rendered prompt; when the member's
// completion sends that prompt as the mixed list (message text that spells a
// control token, llm's segmentedPrompt), the pool must be tokenized from the
// same segments or the two part at that text (mail #3189).
type renderedSegments struct {
	mu   sync.Mutex
	list []renderedPrompt
}

type renderedPrompt struct {
	text     string
	segments []llm.PromptSegment
}

// keep records a render's segments. A render without segments is not kept:
// its pools are tokenized whole, as its completion is.
func (r *renderedSegments) keep(text string, segments []llm.PromptSegment) {
	if r == nil || segments == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, p := range r.list {
		if p.text == text {
			r.list = append(r.list[:i], r.list[i+1:]...)
			break
		}
	}
	r.list = append(r.list, renderedPrompt{text: text, segments: segments})
	if len(r.list) > renderedKeep {
		r.list = r.list[len(r.list)-renderedKeep:]
	}
}

// cut returns the segments of text, a prefix of a kept render, or nil when
// none was kept: the pool is then tokenized whole.
func (r *renderedSegments) cut(text string) []llm.PromptSegment {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := len(r.list) - 1; i >= 0; i-- {
		if strings.HasPrefix(r.list[i].text, text) {
			return llm.CutSegments(r.list[i].segments, len(text))
		}
	}
	return nil
}
