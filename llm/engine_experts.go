package llm

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/types/xollama"
)

// A model's experts block (types/xollama/experts.go) reaches opencoti as the
// --moe-experts family. See docs/xollama/moe-experts.mdx.

// expertsRefusal refuses a load that cannot run the stated expert count as
// stated. Unlike the other policies it is never left off on stock llama.cpp:
// the model would answer with its own routing, and nothing would say the
// publisher's count was dropped. An engine without moe_expert_norm_v1 would
// take the count and normalize it the way r30 did, which is not what the
// setting means either.
func expertsRefusal(e *xollama.Experts, usedOpencoti bool) error {
	if e.IsZero() {
		return nil
	}
	if !usedOpencoti {
		return fmt.Errorf("this model states experts (its routed experts per token), which only the opencoti engine runs; set %s=opencoti, or clear its experts settings with xollama tweak model", engine.EnvSelector)
	}
	if why := policyUnavailable("experts", engine.FeatureMoEExpertNorm); why != "" {
		return fmt.Errorf("%s", why)
	}
	return nil
}

// appendExpertsArgs adds the block's flags. Called from
// appendEnginePolicyArgs, on opencoti only, after expertsRefusal.
func appendExpertsArgs(args []string, e *xollama.Experts) []string {
	if e.IsZero() {
		return args
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	if e.Count > 0 {
		args = append(args, "--moe-experts", strconv.Itoa(e.Count))
	}
	if e.Add > 0 {
		args = append(args, "--moe-experts-add", strconv.Itoa(e.Add))
	}
	if e.Norm != "" {
		args = append(args, "--moe-expert-norm", e.Norm)
	}
	if e.Decay != nil && !*e.Decay {
		args = append(args, "--moe-no-expert-decay")
	}
	if e.DecayEnd > 0 {
		args = append(args, "--moe-expert-decay-end", num(e.DecayEnd))
	}
	if e.Threshold > 0 {
		args = append(args, "--moe-expert-threshold", num(e.Threshold))
	}
	if e.LayerStart > 0 {
		args = append(args, "--moe-expert-layer-start", num(e.LayerStart))
	}
	if e.LayerEnd > 0 {
		args = append(args, "--moe-expert-layer-end", num(e.LayerEnd))
	}
	slog.Info("routed experts", "count", e.Count, "add", e.Add, "norm", e.Norm, "threshold", e.Threshold)
	return args
}
