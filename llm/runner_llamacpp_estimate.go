package llm

import (
	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/runners"
)

// ForkKVSavings is what a llama.cpp runner's own KV cache types save on the
// f16 cache PredictServerVRAM prices (`runners` hook, plans/llamacpp-runners.md
// phase G). PredictServerVRAM prices every cache at 16 bits; a fork's
// kvarn3 is 3.375, so a BeeLlama load was predicted with ~4.7x the cache it
// takes. A type whose size the runner's record lacks saves nothing (f16, the
// high side). Zero for any load not on a llama.cpp runner: stock llama.cpp
// keeps upstream's prediction.
func ForkKVSavings(cfg LlamaServerConfig, f *gguf.Model, numCtx int) uint64 {
	if f == nil || numCtx <= 0 {
		return 0
	}
	m, ok := CustomRunnerManifest(cfg.enginePin())
	if !ok || m.Protocol != runners.ProtocolLlamaCpp || m.LlamaCpp == nil {
		return 0
	}
	// One half of PredictServerVRAM's cache, the same arithmetic.
	kvHeads := f.KV().HeadCountKVMin()
	if kvHeads == 0 {
		kvHeads = 1
	}
	headDim := uint64(0)
	if f.KV().HeadCountMax() > 0 {
		headDim = f.KV().EmbeddingLength() / f.KV().HeadCountMax()
	}
	half := f.KV().BlockCount() * kvHeads * headDim * uint64(numCtx) * 2

	kv := resolveKVCacheTypes(cfg, envconfig.KvCacheType())
	var saved uint64
	for _, t := range []string{kv.K, kv.V} {
		c, ok := m.LlamaCpp.CacheType(t)
		if ok && c.MilliBits > 0 && c.MilliBits < 16000 {
			saved += half * uint64(16000-c.MilliBits) / 16000
		}
	}
	return saved
}
