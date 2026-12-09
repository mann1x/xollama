package llm

import (
	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/llm/engine"
)

// FeaturePromptCacheReasons is opencoti's prompt-cache report in the final
// timings (c14 r27, patch 0969): cache_source, cache_reason, cache_lcp_n,
// cache_planned_n and cache_reprocessed_n.
const FeaturePromptCacheReasons = "prompt_cache_reasons_v1"

// llamaServerPromptCache is that report as the engine writes it.
type llamaServerPromptCache struct {
	CacheSource      string `json:"cache_source"`
	CacheReason      string `json:"cache_reason"`
	CacheLCPN        int    `json:"cache_lcp_n"`
	CachePlannedN    int    `json:"cache_planned_n"`
	CacheReprocessed int    `json:"cache_reprocessed_n"`
}

// promptCacheReported is the pin's word; a var for the tests.
var promptCacheReported = func() bool { return engine.HasPolicy(FeaturePromptCacheReasons) }

// promptCache is the response's PromptCache metric: nil unless opencoti
// served the request, its pin declares the feature and the timings carry a
// source, so stock llama.cpp's response is upstream's.
func promptCache(t llamaServerTimings, usedOpencoti bool) *api.PromptCache {
	if !usedOpencoti || t.CacheSource == "" || !promptCacheReported() {
		return nil
	}
	return &api.PromptCache{
		Source:      t.CacheSource,
		Reason:      t.CacheReason,
		Matched:     t.CacheLCPN,
		Planned:     t.CachePlannedN,
		Reprocessed: t.CacheReprocessed,
	}
}
