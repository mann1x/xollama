package llm

import (
	"log/slog"
	"strconv"

	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/types/xollama"
)

// MoEBatchBound is the -b a MoE load sends when the engine chooses its own
// prompt chunk. opencoti measured the first token after a 7k prompt at 3.7 s
// with 8192, 5.7 s with 4096 and 9.3 s with 2048 (mail #3232): a smaller bound
// caps the gain. The chunk's buffer is taken from the expert cache, inside
// --vram-target / --fit, so the bound books nothing of its own.
const MoEBatchBound = 8192

// engineBatchBound is the pinned opencoti's answer; a variable so a test can
// state it.
var engineBatchBound = engine.HasBatchBound

// batchBoundArgs lets opencoti choose the prompt chunk of a MoE load: it
// replaces upstream's "-b N -ub N" with "-b max(N, MoEBatchBound)" and no -ub.
// Only when every one of these holds, otherwise args are returned unchanged:
//   - the load runs on opencoti and the pin declares fit_ubatch_batch_bound_v1;
//   - num_batch was chosen automatically (a stated one stays forced);
//   - the scheduler's estimate puts the load on one GPU with part of the
//     model in RAM (ExpertsInRAM): where the engine does not choose (the
//     model fits, two GPUs) it starts from 512, below the 1024 we would force
//     (opencoti #3234);
//   - the model has experts (expert_count > 0), is not an embedding or a
//     decision model;
//   - the expert cache is the engine's to size (fit.moe_cache neither off nor
//     a size): the engine chooses only then, and the fit sets the budget;
//   - DCA is off: its chunk must be a multiple of n_ubatch, which xOllama
//     computes from num_batch (resolveDCAChunk).
//
// When our estimate says "does not fit" and the model does, the engine starts
// at 512: prefill is slower, memory is never overbooked.
func batchBoundArgs(args []string, launch llamaServerLaunchConfig, dca, usedOpencoti bool) []string {
	if !usedOpencoti || !launch.config.BatchAuto || !launch.config.ExpertsInRAM || !launch.moe || launch.embedding || launch.decision || dca {
		return args
	}
	if f := launch.config.xollamaFit(); f != nil && (f.MoECache == xollama.MoECacheOff || xollama.MoECacheMiB(f.MoECache) > 0) {
		return args
	}
	if !engineBatchBound() {
		return args
	}
	b, ub := -1, -1
	for i := 0; i+1 < len(args); i++ {
		switch args[i] {
		case "-b":
			b = i
		case "-ub":
			ub = i
		}
	}
	if b < 0 || ub < 0 {
		return args
	}
	n, err := strconv.Atoi(args[b+1])
	if err != nil {
		return args
	}
	bound := max(n, MoEBatchBound)
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch i {
		case b:
			out = append(out, "-b", strconv.Itoa(bound))
			i++
		case ub:
			i++
		default:
			out = append(out, args[i])
		}
	}
	slog.Info("opencoti chooses the prompt chunk of this MoE load", "num_batch", n, "batch_bound", bound)
	return out
}

// xollamaFit is the model's fit block, nil when it states none.
func (c LlamaServerConfig) xollamaFit() *xollama.Fit {
	if c.Xollama == nil {
		return nil
	}
	return c.Xollama.Fit
}
