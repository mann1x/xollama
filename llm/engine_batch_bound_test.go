package llm

import (
	"slices"
	"testing"

	"github.com/ollama/ollama/types/xollama"
)

// A MoE load whose num_batch was chosen automatically goes to an engine that
// declares fit_ubatch_batch_bound_v1 as "-b 8192" with no -ub, so the engine
// chooses its prompt chunk (opencoti 57.168, mail #3232). Everything else keeps
// upstream's "-b N -ub N": a stated num_batch, a load our estimate fits on
// its GPU or splits over two (the engine would start at 512), a dense model, an embedding or
// decision model, DCA, a cache that is off or of a stated size, stock
// llama.cpp, and a pin without the feature.
func TestOnlyAnAutomaticMoEBatchIsLeftToTheEngine(t *testing.T) {
	declared := true
	old := engineBatchBound
	engineBatchBound = func() bool { return declared }
	t.Cleanup(func() { engineBatchBound = old })

	base := []string{"--model", "m.gguf", "-b", "1024", "-ub", "1024", "-ngl", "99"}
	chosen := []string{"--model", "m.gguf", "-b", "8192", "-ngl", "99"}
	moe := func(mod func(*llamaServerLaunchConfig)) llamaServerLaunchConfig {
		l := llamaServerLaunchConfig{moe: true, config: LlamaServerConfig{BatchAuto: true, ExpertsInRAM: true}}
		if mod != nil {
			mod(&l)
		}
		return l
	}
	fit := func(cache string) func(*llamaServerLaunchConfig) {
		return func(l *llamaServerLaunchConfig) {
			l.config.Xollama = &xollama.Config{Fit: &xollama.Fit{MoECache: cache}}
		}
	}

	for _, tc := range []struct {
		name     string
		launch   llamaServerLaunchConfig
		args     []string
		dca      bool
		opencoti bool
		declared bool
		want     []string
	}{
		{name: "automatic MoE on opencoti with the feature", launch: moe(nil), opencoti: true, declared: true, want: chosen},
		{name: "a stated cache of auto", launch: moe(fit(xollama.MoECacheAuto)), opencoti: true, declared: true, want: chosen},
		{name: "a larger automatic batch is the bound", launch: moe(nil), args: []string{"-b", "16384", "-ub", "16384"}, opencoti: true, declared: true, want: []string{"-b", "16384"}},
		{name: "pin without the feature", launch: moe(nil), opencoti: true, want: base},
		{name: "stock llama.cpp", launch: moe(nil), declared: true, want: base},
		{name: "a stated num_batch", launch: moe(func(l *llamaServerLaunchConfig) { l.config.BatchAuto = false }), opencoti: true, declared: true, want: base},
		{name: "the model fits its GPU, or two GPUs", launch: moe(func(l *llamaServerLaunchConfig) { l.config.ExpertsInRAM = false }), opencoti: true, declared: true, want: base},
		{name: "a dense model", launch: moe(func(l *llamaServerLaunchConfig) { l.moe = false }), opencoti: true, declared: true, want: base},
		{name: "an embedding model", launch: moe(func(l *llamaServerLaunchConfig) { l.embedding = true }), opencoti: true, declared: true, want: base},
		{name: "a decision model", launch: moe(func(l *llamaServerLaunchConfig) { l.decision = true }), opencoti: true, declared: true, want: base},
		{name: "DCA", launch: moe(nil), dca: true, opencoti: true, declared: true, want: base},
		{name: "cache off", launch: moe(fit(xollama.MoECacheOff)), opencoti: true, declared: true, want: base},
		{name: "cache of a stated size", launch: moe(fit("4096")), opencoti: true, declared: true, want: base},
		{name: "no batch flags", launch: moe(nil), args: []string{"--model", "m.gguf"}, opencoti: true, declared: true, want: []string{"--model", "m.gguf"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			declared = tc.declared
			args := tc.args
			if args == nil {
				args = base
			}
			in := slices.Clone(args)
			got := batchBoundArgs(args, tc.launch, tc.dca, tc.opencoti)
			if !slices.Equal(got, tc.want) {
				t.Errorf("args = %v, want %v", got, tc.want)
			}
			if !slices.Equal(args, in) {
				t.Errorf("the caller's args changed: %v", args)
			}
		})
	}
}
