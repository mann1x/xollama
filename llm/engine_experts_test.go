package llm

import (
	"slices"
	"strings"
	"testing"

	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/types/xollama"
)

func withExpertsServed(t *testing.T, served bool) {
	t.Helper()
	old := policyUnavailable
	t.Cleanup(func() { policyUnavailable = old })
	policyUnavailable = func(setting, feature string) string {
		if feature == engine.FeatureMoEExpertNorm && !served {
			return "the engine this build ships does not declare " + feature + ", which " + setting + " needs"
		}
		return ""
	}
}

func TestTheExpertsBlockReachesTheEngine(t *testing.T) {
	off := false
	x := &xollama.Config{Experts: &xollama.Experts{
		Count: 12, Norm: "renorm", Decay: &off, DecayEnd: 0.4, Threshold: 0.8, LayerStart: 0.25, LayerEnd: 40,
	}}
	got := appendEnginePolicyArgs(nil, x, true)
	want := []string{
		"--moe-experts", "12", "--moe-expert-norm", "renorm", "--moe-no-expert-decay",
		"--moe-expert-decay-end", "0.4", "--moe-expert-threshold", "0.8",
		"--moe-expert-layer-start", "0.25", "--moe-expert-layer-end", "40",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("args %q, want %q", got, want)
	}
	if got := appendEnginePolicyArgs(nil, &xollama.Config{Experts: &xollama.Experts{Add: 4}}, true); !slices.Equal(got, []string{"--moe-experts-add", "4"}) {
		t.Fatalf("add: %q", got)
	}
	if got := appendEnginePolicyArgs(nil, &xollama.Config{}, true); len(got) != 0 {
		t.Fatalf("nothing stated added %q", got)
	}
}

// Never left off quietly: stock llama.cpp would run the model's own routing,
// and an engine before r31 would normalize the count the old way.
func TestAStatedExpertCountIsRefusedWhereItCannotRunAsStated(t *testing.T) {
	x := &xollama.Config{Experts: &xollama.Experts{Count: 12}}
	withExpertsServed(t, true)
	if err := enginePolicyRefusal(x, true); err != nil {
		t.Fatalf("served: %v", err)
	}
	if err := enginePolicyRefusal(x, false); err == nil || !strings.Contains(err.Error(), "only the opencoti engine runs") {
		t.Fatalf("stock: %v", err)
	}
	withExpertsServed(t, false)
	if err := enginePolicyRefusal(x, true); err == nil || !strings.Contains(err.Error(), engine.FeatureMoEExpertNorm) {
		t.Fatalf("old pin: %v", err)
	}
	if err := enginePolicyRefusal(&xollama.Config{}, false); err != nil {
		t.Fatalf("nothing stated: %v", err)
	}
}
