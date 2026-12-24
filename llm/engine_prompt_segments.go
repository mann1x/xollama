package llm

import (
	"context"

	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/runners"
)

// engineTakesMixedPrompt is the pinned opencoti's answer; a variable so a test
// can state it.
var engineTakesMixedPrompt = engine.HasMixedPromptTokens

// takesMixedPrompt reports whether the process behind this runner may be sent
// llama-server's mixed prompt list, which upstream builds for message text
// that spells a control token (#20661, segmentedPrompt). Stock llama-server
// and a llama.cpp runner take it. opencoti takes it once its pin declares
// prompt_mixed_tokens_v1: r32 serves the list on its plain route, but its
// session, pool and planting paths read the prompt as text (opencoti #3129).
// Any other custom runner only promises its manifest's routes. Without it the
// prompt goes as one string, tokenized whole, as before v0.40.25.
func (s *llamaServerRunner) takesMixedPrompt() bool {
	if s.usedOpencoti {
		return engineTakesMixedPrompt()
	}
	if pin := s.launch.config.enginePin(); IsCustomRunner(pin) {
		m, ok := CustomRunnerManifest(pin)
		return ok && m.Protocol == runners.ProtocolLlamaCpp
	}
	return true
}

// poolTokens is a council pool's tokens: those of the mixed list a member's
// completion sends for the same text when it sends one (segmentedPrompt),
// else the whole string's, as before. Message text that spells a control
// token is IDs of its plain text in the completion; a pool tokenized whole
// read it as the control token, and the two parted there (mail #3189).
func (s *llamaServerRunner) poolTokens(ctx context.Context, prompt string, segments []PromptSegment) ([]int, error) {
	mixed, err := s.segmentedPrompt(ctx, prompt, segments, 0)
	if err != nil {
		return nil, err
	}
	if mixed == nil {
		return s.tokenizePrompt(ctx, prompt)
	}
	// The flags of tokenizePrompt: what the engine does to a prompt it runs.
	parseSpecial := true
	return s.tokenizeRequest(ctx, mixed, true, &parseSpecial)
}

// CutSegments returns the segments of the first n bytes of their text, for a
// pool over a prefix of a rendered prompt. Nil when n falls inside token IDs
// a renderer gave, which cannot be cut, or past the end.
func CutSegments(segments []PromptSegment, n int) []PromptSegment {
	if segments == nil {
		return nil
	}
	var out []PromptSegment
	for _, seg := range segments {
		if n == 0 {
			return out
		}
		if len(seg.Text) <= n {
			out = append(out, seg)
			n -= len(seg.Text)
			continue
		}
		if seg.Tokens != nil {
			return nil
		}
		seg.Text = seg.Text[:n]
		return append(out, seg)
	}
	if n > 0 {
		return nil
	}
	return out
}
