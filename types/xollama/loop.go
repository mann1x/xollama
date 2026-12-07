package xollama

import (
	"fmt"
	"slices"
)

// Loop carries the settings of a looped-core adapter: a Modelfile ADAPTER
// whose GGUF says `adapter.type = looped` (opencoti's --loop-adapter, row
// 57.68: Looped-Qwen3.8-27B, OmnimergeLoop). The adapter itself is the
// model's adapter layer; these only say how it runs. Every field unset is
// the adapter's own defaults, and with no looped adapter the block does
// nothing.
type Loop struct {
	// Passes is --loop-passes, 1..8: how many times the core layers run.
	// 1 is the base model, bit for bit. 0 is the adapter's own default
	// (looped.default_passes, 3 on every adapter published so far). The
	// engine takes it at load only: each pass keeps its own KV.
	Passes int `json:"passes,omitempty"`
	// CDOmega is --loop-cd-omega, LoopCD-Hidden's omega; 0 turns it off.
	// Unset is the engine's default: 0.15 at 3 passes or more, else 0.
	CDOmega *float64 `json:"cd_omega,omitempty"`
	// CDRef is --loop-cd-ref, the reference pass: prev (the pass before the
	// last, the engine's default) or first.
	CDRef string `json:"cd_ref,omitempty"`
}

// MaxLoopPasses is the most passes the engine accepts.
const MaxLoopPasses = 8

var validLoopCDRefs = []string{"prev", "first"}

// ValidLoopCDRefs returns the --loop-cd-ref values.
func ValidLoopCDRefs() []string { return slices.Clone(validLoopCDRefs) }

// IsZero reports whether l states nothing.
func (l *Loop) IsZero() bool { return l == nil || *l == (Loop{}) }

func (c *Config) validateLoop() error {
	l := c.Loop
	if l.IsZero() {
		return nil
	}
	if c.Engine == EngineLlamaCpp {
		return fmt.Errorf("xollama config: loop needs the opencoti engine; this config pins engine %q", c.Engine)
	}
	if l.Passes < 0 || l.Passes > MaxLoopPasses {
		return fmt.Errorf("xollama config: loop.passes %d is out of range (1..%d, or unset for the adapter's own)", l.Passes, MaxLoopPasses)
	}
	if l.CDOmega != nil && *l.CDOmega < 0 {
		return fmt.Errorf("xollama config: loop.cd_omega %g is negative (0 turns it off)", *l.CDOmega)
	}
	if l.CDRef != "" && !slices.Contains(validLoopCDRefs, l.CDRef) {
		return fmt.Errorf("xollama config: unknown loop.cd_ref %q (want one of %v)", l.CDRef, validLoopCDRefs)
	}
	return nil
}
