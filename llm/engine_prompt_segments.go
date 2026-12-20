package llm

import (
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
