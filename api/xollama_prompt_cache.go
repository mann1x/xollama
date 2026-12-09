package api

// PromptCache is how the engine reused a cached prompt for this request:
// opencoti's final timings under feature prompt_cache_reasons_v1 (c14 r27,
// patch 0969). It is on the done chunk of a request served by an engine that
// reports it, and absent everywhere else.
type PromptCache struct {
	// Source is where the reused prefix came from: "slot" (the slot's own
	// cache), "ram" (the host-memory prompt cache) or "none".
	Source string `json:"source"`
	// Reason says why: "hit", or why nothing was reused
	// ("cache_prompt_false", "prompt_cache_off", "no_candidate",
	// "not_restorable", "restore_failed_target", "restore_failed_draft").
	Reason string `json:"reason"`
	// Matched is the prompt's common prefix with the cached one, in tokens;
	// Planned the tokens the engine planned to reuse; Reprocessed the
	// tokens of that prefix it evaluated again.
	Matched     int `json:"matched"`
	Planned     int `json:"planned"`
	Reprocessed int `json:"reprocessed"`
}
