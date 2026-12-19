package server

import (
	"github.com/ollama/ollama/types/xollama"
)

// checkExperts refuses, at create (and so at every `xollama tweak model`
// save), an experts block the model's GGUF cannot take: a model with no
// routed experts, more experts per token than it has, the model's own count
// with nothing else changed, or a layer range that ends before it starts.
// The engine refuses each at load; here the error names the setting. See
// docs/xollama/moe-experts.mdx.
func checkExperts(layers []*modelLayer, x *xollama.Config) error {
	if x == nil || x.Experts.IsZero() {
		return nil
	}
	for _, l := range layers {
		if l.GGUF == nil || l.MediaType != "application/vnd.ollama.image.model" {
			continue
		}
		// Uint prefixes the architecture to a key outside general.
		return x.Experts.CheckModel(l.GGUF.Architecture(), l.GGUF.Uint("expert_count"), l.GGUF.Uint("expert_used_count"), l.GGUF.BlockCount())
	}
	return nil
}
