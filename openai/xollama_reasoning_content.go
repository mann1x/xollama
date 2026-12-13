package openai

// An assistant message's earlier reasoning under the name most OpenAI-style
// servers and clients use: `reasoning_content` (llama-server, vLLM,
// DeepSeek's API). Upstream reads only `reasoning`, so a client that sends
// `reasoning_content` had its reasoning dropped without a word, and the
// model never saw its earlier thinking, which the chat template would have
// shown it (backup_models' req9, 2026-12-12: a 12k-character block missing
// from the prompt). `reasoning` wins when a message carries both.
// XOLLAMA_ENGINE=llamacpp decodes as upstream does. Owner, 2026-12-13.

import (
	"encoding/json"

	"github.com/ollama/ollama/envconfig"
)

// UnmarshalJSON decodes a message as the default decoder does, and takes
// `reasoning_content` as its reasoning when `reasoning` is absent.
func (m *Message) UnmarshalJSON(data []byte) error {
	type plain Message
	var p struct {
		plain
		ReasoningContent *string `json:"reasoning_content"`
	}
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*m = Message(p.plain)
	if m.Reasoning == "" && p.ReasoningContent != nil && envconfig.Var("XOLLAMA_ENGINE") != "llamacpp" {
		m.Reasoning = *p.ReasoningContent
	}
	return nil
}
