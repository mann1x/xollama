package llm

import (
	"fmt"
	"strings"

	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/llm/engine"
)

// A SINQ-conditioned GGUF (Bee's qk_sinq, e.g. the Bartowski-SINQ Qwen3.5 and
// Qwen3.8 quants) carries a second scale tensor per conditioned weight and
// declares itself with beellama.qk_sinq.version. opencoti loads it from c14
// r27 (patch 0970, feature sinq_gguf_v1), qwen35 only, and refuses row and
// tensor split for it. An older engine stops at "wrong number of tensors",
// which names nothing, so the load is refused here first, by name
// (opencoti #2651).

// FeatureSINQ is the engine's SINQ GGUF loader.
const FeatureSINQ = "sinq_gguf_v1"

// sinqKey is the key the loader reads; its namespace is closed, so this key
// marks the file.
const sinqKey = "beellama.qk_sinq.version"

// isSINQ reports whether the model is a SINQ-conditioned GGUF.
func isSINQ(f *gguf.Model) bool {
	return f != nil && f.KV().ExactKeyValue(sinqKey).Valid()
}

// sinqServed is the pin's word; a var for the tests.
var sinqServed = func() bool { return engine.HasPolicy(FeatureSINQ) }

// sinqRefusal says why opencoti cannot load this SINQ model, or nil. splitMode
// is the --split-mode the launch's environment sets (LLAMA_ARG_SPLIT_MODE,
// from the server's GPU policy). Stock llama.cpp keeps its own failure.
func sinqRefusal(sinq bool, arch, splitMode string, usedOpencoti bool) error {
	if !sinq || !usedOpencoti {
		return nil
	}
	if !sinqServed() {
		build := "the engine this build ships"
		if pin, err := engine.DefaultPin(); err == nil && pin.Tag != "" {
			build = fmt.Sprintf("the engine this build ships (%s)", pin.Tag)
		}
		return fmt.Errorf("this model is a SINQ GGUF (%s), and %s does not declare %s; update xollama", sinqKey, build, FeatureSINQ)
	}
	if arch != "qwen35" {
		return fmt.Errorf("this model is a SINQ GGUF, which the engine loads only for qwen35, and the model is %q", arch)
	}
	switch m := strings.ToLower(strings.TrimSpace(splitMode)); m {
	case "row", "tensor":
		return fmt.Errorf("this model is a SINQ GGUF, which the engine cannot split by %s; set the GPU policy's split_mode to layer", m)
	}
	return nil
}
