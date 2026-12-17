package server

import (
	"testing"

	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/types/xollama"
)

func decisionModel(t *testing.T, decisionType string) *Model {
	t.Helper()
	kv := gguftest.KV{"general.architecture": "clef"}
	if decisionType != "" {
		kv["clef.decision.type"] = decisionType
	}
	path, _ := createBinFile(t, kv, []*gguftest.Tensor{})
	m := &Model{ModelPath: path, ShortName: "m"}
	loadTestMetadata(t, m)
	return m
}

func withSystemOne(t *testing.T, has bool) {
	t.Helper()
	old := engineHasSystemOne
	engineHasSystemOne = func() bool { return has }
	t.Cleanup(func() { engineHasSystemOne = old })
}

func TestADecisionModelGoesToStockWhileTheEngineHasNoSystemOne(t *testing.T) {
	withSystemOne(t, false)
	for _, kind := range []string{"clef", "nimble", "systemone"} {
		m := decisionModel(t, kind)

		if got := decisionEngine(m, nil); got == nil || got.Engine != xollama.EngineLlamaCpp {
			t.Fatalf("%s with no settings: engine = %+v, want %q", kind, got, xollama.EngineLlamaCpp)
		}

		own := &xollama.Config{FlashAttention: "on"}
		got := decisionEngine(m, own)
		if got.Engine != xollama.EngineLlamaCpp || got.FlashAttention != "on" {
			t.Fatalf("%s with settings: %+v, want its settings kept and engine %q", kind, got, xollama.EngineLlamaCpp)
		}
		if own.Engine != "" {
			t.Fatalf("%s: the model's own config was changed: engine = %q", kind, own.Engine)
		}
	}
}

func TestOnlyADecisionModelWithoutItsOwnEngineIsMoved(t *testing.T) {
	withSystemOne(t, false)

	stated := &xollama.Config{Engine: xollama.EngineOpencoti}
	if got := decisionEngine(decisionModel(t, "clef"), stated); got != stated {
		t.Fatalf("an engine the model states was replaced: %+v", got)
	}
	if got := decisionEngine(decisionModel(t, ""), nil); got != nil {
		t.Fatalf("a chat model was moved: %+v", got)
	}
}

func TestADecisionModelStaysOnAnEngineThatServesSystemOne(t *testing.T) {
	withSystemOne(t, true)
	if got := decisionEngine(decisionModel(t, "clef"), nil); got != nil {
		t.Fatalf("the engine declares systemone_v1, yet the model was moved: %+v", got)
	}
}

// The launch reads the engine from launchXollama; a decisionEngine nobody calls
// would pass every test above.
func TestTheLaunchConfigOfADecisionModelNamesStock(t *testing.T) {
	withSystemOne(t, false)
	if got := launchXollama(decisionModel(t, "nimble")); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("launch config of a decision model: %+v, want engine %q", got, xollama.EngineLlamaCpp)
	}
}

func withDecisionType(t *testing.T, serves func(string) bool) {
	t.Helper()
	old := engineServesDecisionType
	engineServesDecisionType = serves
	t.Cleanup(func() { engineServesDecisionType = old })
}

func withGOOS(t *testing.T, goos string) {
	t.Helper()
	old := archGOOS
	archGOOS = goos
	t.Cleanup(func() { archGOOS = old })
}

// c14 r30 declares systemone_v1 yet refuses a Nemotron 3.5 Decision GGUF by
// name ("unsupported decision model type: nvidia-nemotron-decision"), which
// stock llama.cpp b13263+ scores: the route is not the type.
func TestADecisionTypeThePinLacksGoesToStock(t *testing.T) {
	withSystemOne(t, true)
	withGOOS(t, "linux")
	withDecisionType(t, func(k string) bool { return k != "nvidia-nemotron-decision" })

	if got := decisionEngine(decisionModel(t, "nvidia-nemotron-decision"), nil); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("nvidia-nemotron-decision on a pin without its feature: %+v, want engine %q", got, xollama.EngineLlamaCpp)
	}
	if got := decisionEngine(decisionModel(t, "clef"), nil); got != nil {
		t.Fatalf("a type the engine serves was moved: %+v", got)
	}
	stated := &xollama.Config{Engine: xollama.EngineOpencoti}
	if got := decisionEngine(decisionModel(t, "nvidia-nemotron-decision"), stated); got != stated {
		t.Fatalf("an engine the model states was replaced: %+v", got)
	}
	if got := launchXollama(decisionModel(t, "nvidia-nemotron-decision")); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("launch config: %+v, want engine %q", got, xollama.EngineLlamaCpp)
	}
}

// macOS ships no stock llama-server: the load stays on opencoti, which names
// the type it lacks, rather than the generic stockless refusal.
func TestADecisionTypeThePinLacksStaysOnOpencotiOnMacOS(t *testing.T) {
	withSystemOne(t, true)
	withGOOS(t, "darwin")
	withDecisionType(t, func(string) bool { return false })
	if got := decisionEngine(decisionModel(t, "nvidia-nemotron-decision"), nil); got != nil {
		t.Fatalf("macOS: %+v, want the model left on opencoti", got)
	}
}
