package xollama

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Experts changes how many routed experts a MoE model runs per token, and
// how their weights are normalized: opencoti's --moe-experts family (MoE
// expert-budget expansion, c8; the normalization, --moe-expert-norm, since
// c14 r31, feature moe_expert_norm_v1). A model's own setting, never a
// server default: an expert count belongs to one model. Every field unset
// is the model's own routing, bit for bit. See docs/xollama/moe-experts.mdx.
type Experts struct {
	// Count is --moe-experts: routed experts per token, 1..expert_count. 0 is
	// the model's own top-K. Exclusive with Add.
	Count int `json:"count,omitempty"`
	// Add is --moe-experts-add: experts on top of the model's own top-K; the
	// sum must stay within expert_count.
	Add int `json:"add,omitempty"`
	// Norm is --moe-expert-norm: token, renorm (the behaviour before r31) or
	// global:ALPHA, 0 < ALPHA <= 4. Unset is the engine's auto: token, or
	// renorm for a model that softmaxes its selected weights.
	Norm string `json:"norm,omitempty"`
	// Decay false is --moe-no-expert-decay: the experts above the model's
	// own count at full weight. Unset or true is the engine's linear fade.
	Decay *bool `json:"decay,omitempty"`
	// DecayEnd is --moe-expert-decay-end: where the fade ends, 0 < D < 0.99.
	// 0 is the engine's default (0.50).
	DecayEnd float64 `json:"decay_end,omitempty"`
	// Threshold is --moe-expert-threshold: an adaptive count, 0 < T <= 10;
	// it needs a count of 2 or more. 0 is a fixed count.
	Threshold float64 `json:"threshold,omitempty"`
	// LayerStart and LayerEnd are --moe-expert-layer-start and -end: the
	// layers the change applies to. A value in (0, 1) is a fraction of the
	// model's layers, a whole number from 1 a layer index (so 1 is layer 1,
	// not the whole model). 0 is unset: from the first layer, to the last.
	LayerStart float64 `json:"layer_start,omitempty"`
	LayerEnd   float64 `json:"layer_end,omitempty"`
}

// Bounds the engine takes (opencoti c14 r31, mail #3016).
const (
	MaxExpertNormAlpha   = 4.0
	MaxExpertDecayEnd    = 0.99
	MaxExpertThreshold   = 10.0
	ExpertNormToken      = "token"
	ExpertNormRenorm     = "renorm"
	expertNormGlobalPref = "global:"
)

// ValidExpertNorms returns the --moe-expert-norm values a menu offers;
// global:ALPHA is written out by hand.
func ValidExpertNorms() []string {
	return []string{ExpertNormToken, ExpertNormRenorm, expertNormGlobalPref + "1"}
}

// IsZero reports whether e states nothing.
func (e *Experts) IsZero() bool {
	return e == nil || (e.Count == 0 && e.Add == 0 && e.Norm == "" && e.Decay == nil &&
		e.DecayEnd == 0 && e.Threshold == 0 && e.LayerStart == 0 && e.LayerEnd == 0)
}

// ParseExpertNorm checks a --moe-expert-norm value.
func ParseExpertNorm(s string) error {
	switch s {
	case ExpertNormToken, ExpertNormRenorm:
		return nil
	}
	a, ok := strings.CutPrefix(s, expertNormGlobalPref)
	if !ok {
		return fmt.Errorf("unknown experts.norm %q (want token, renorm or global:ALPHA)", s)
	}
	alpha, err := strconv.ParseFloat(a, 64)
	if err != nil || math.IsNaN(alpha) || alpha <= 0 || alpha > MaxExpertNormAlpha {
		return fmt.Errorf("experts.norm %q: ALPHA must be a number in (0, %g]", s, MaxExpertNormAlpha)
	}
	return nil
}

// validLayerBound is a fraction in (0, 1) or a whole layer index from 1.
func validLayerBound(name string, v float64) error {
	switch {
	case v == 0:
		return nil
	case v < 0 || math.IsNaN(v) || math.IsInf(v, 0):
		return fmt.Errorf("xollama config: experts.%s %g: want a fraction in (0, 1) or a layer index from 1", name, v)
	case v >= 1 && v != math.Trunc(v):
		return fmt.Errorf("xollama config: experts.%s %g: from 1 it is a layer index, a whole number", name, v)
	}
	return nil
}

func (c *Config) validateExperts() error {
	e := c.Experts
	if e.IsZero() {
		return nil
	}
	if c.Engine == EngineLlamaCpp {
		return fmt.Errorf("xollama config: experts needs the opencoti engine; this config pins engine %q", c.Engine)
	}
	if e.Count < 0 || e.Add < 0 {
		return fmt.Errorf("xollama config: experts.count and experts.add are counts of experts, not negative")
	}
	if e.Count > 0 && e.Add > 0 {
		return fmt.Errorf("xollama config: experts.count and experts.add are exclusive: one sets the count, the other adds to the model's own")
	}
	// Everything else shapes the experts a count adds or removes; without
	// one the engine keeps the model's own routing and they do nothing.
	if e.Count == 0 && e.Add == 0 {
		return fmt.Errorf("xollama config: experts states no count: set experts.count or experts.add (the rest only shape what a changed count does)")
	}
	if e.Norm != "" {
		if err := ParseExpertNorm(e.Norm); err != nil {
			return fmt.Errorf("xollama config: %w", err)
		}
	}
	if e.DecayEnd < 0 || e.DecayEnd >= MaxExpertDecayEnd || math.IsNaN(e.DecayEnd) {
		return fmt.Errorf("xollama config: experts.decay_end %g: want 0 < D < %g", e.DecayEnd, MaxExpertDecayEnd)
	}
	if e.DecayEnd > 0 && e.Decay != nil && !*e.Decay {
		return fmt.Errorf("xollama config: experts.decay_end has nothing to end with experts.decay off")
	}
	if e.Threshold < 0 || e.Threshold > MaxExpertThreshold || math.IsNaN(e.Threshold) {
		return fmt.Errorf("xollama config: experts.threshold %g: want 0 < T <= %g", e.Threshold, MaxExpertThreshold)
	}
	if e.Threshold > 0 && e.Count == 1 {
		return fmt.Errorf("xollama config: experts.threshold needs a count of 2 or more")
	}
	if err := validLayerBound("layer_start", e.LayerStart); err != nil {
		return err
	}
	if err := validLayerBound("layer_end", e.LayerEnd); err != nil {
		return err
	}
	// Two of the same kind can be ordered here; a fraction against an index
	// needs the model's layer count (CheckModel).
	if e.LayerStart > 0 && e.LayerEnd > 0 && (e.LayerStart < 1) == (e.LayerEnd < 1) && e.LayerStart > e.LayerEnd {
		return fmt.Errorf("xollama config: experts.layer_start %g is past experts.layer_end %g", e.LayerStart, e.LayerEnd)
	}
	return nil
}

// layerOf is the engine's reading of a layer bound against n layers
// (opencoti llama-context.cpp): start truncates x*n, end is ceil(x*n)-1; an
// index is clamped to the last layer.
func layerOf(v float64, n uint64, end bool) uint64 {
	last := n - 1
	switch {
	case v == 0 && end:
		return last
	case v == 0:
		return 0
	case v < 1 && end:
		l := uint64(math.Ceil(v * float64(n)))
		if l == 0 {
			return 0
		}
		return min(l-1, last)
	case v < 1:
		return min(uint64(v*float64(n)), last)
	}
	return min(uint64(v), last)
}

// CheckModel checks e against the model it is stated for: expertCount and
// usedCount are the GGUF's <arch>.expert_count and expert_used_count, layers
// its block_count. The engine refuses each of these at load; refusing them
// when the model is created names the setting instead.
func (e *Experts) CheckModel(arch string, expertCount, usedCount, layers uint64) error {
	if e.IsZero() {
		return nil
	}
	if expertCount == 0 {
		return fmt.Errorf("experts: the model (%s) has no routed experts (no %s.expert_count); the setting is for a MoE model", arch, arch)
	}
	n := uint64(e.Count)
	if e.Add > 0 {
		n = usedCount + uint64(e.Add)
	}
	if n > expertCount {
		return fmt.Errorf("experts: %d experts per token, and the model has %d (its own top-K is %d)", n, expertCount, usedCount)
	}
	if usedCount > 0 && n == usedCount && e.Threshold == 0 {
		return fmt.Errorf("experts.count %d is the model's own top-K, and without a threshold that changes nothing", n)
	}
	if layers > 0 && (e.LayerStart > 0 || e.LayerEnd > 0) {
		if s, t := layerOf(e.LayerStart, layers, false), layerOf(e.LayerEnd, layers, true); s > t {
			return fmt.Errorf("experts: layer_start (layer %d) is past layer_end (layer %d) on this model's %d layers", s, t, layers)
		}
	}
	return nil
}
