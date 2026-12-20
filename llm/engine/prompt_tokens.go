package engine

// FeatureMixedPromptTokens says the engine takes llama-server's mixed prompt
// list (template text and token IDs, ollama #20661) on every path that reads a
// prompt: session prefix reuse, the PolyKV pool probes and admission, the
// think-budget and notice planting. opencoti row 57.159, slotted for c14 r33.
const FeatureMixedPromptTokens = "prompt_mixed_tokens_v1"

// HasMixedPromptTokens reports whether the pinned engine declares
// FeatureMixedPromptTokens.
func HasMixedPromptTokens() bool {
	pin, err := loadPin()
	if err != nil {
		return false
	}
	return pin.HasFeature(FeatureMixedPromptTokens)
}
