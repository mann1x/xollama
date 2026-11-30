package api

// DrafterBench is what decided an auto-selected drafter at load (opencoti
// c14 r22, feature drafter_bench_v1, /props opencoti.speculative.drafter_bench):
// the engine kept it or dropped it by measured decode speed, when its
// placement put more weights in RAM than the placement without it.
type DrafterBench struct {
	// Decided is "bench" (measured by this load), "record" (a saved
	// measurement), "prior" (kept by default on a first load, which
	// measures it for the next; no figures) or "rule" (no measurement; the
	// figures are absent).
	Decided string `json:"decided"`
	// Kept says whether the drafter was kept.
	Kept bool `json:"kept"`
	// TPSWith and TPSWithout are the decode rates, tokens per second, with
	// and without the drafter; Accept is the share of drafted tokens
	// accepted, 0 to 1. Each is absent when not measured.
	TPSWith    *float64 `json:"tps_with,omitempty"`
	TPSWithout *float64 `json:"tps_without,omitempty"`
	Accept     *float64 `json:"accept,omitempty"`
}
