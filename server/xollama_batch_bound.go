package server

import (
	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/types/xollama"
)

// expertsInRAM is our estimate's answer to opencoti's question for the
// batch-bound hook (llm/engine_batch_bound.go): will this load run on one GPU
// with part of the model left in RAM? Only then does the engine choose the
// prompt chunk of a MoE model, from the expert cache's budget. Where it does
// not choose (the model fits, or a split over two GPUs) it starts from 512,
// below the 1024 xOllama would force, so those loads keep -b N -ub N
// (opencoti #3234).
//
// The VRAM the load gets is the free memory of its one GPU, or the model's
// fit.vram_target_mib when that is smaller: that is what the engine's fit
// sizes against. predicted is the weights and context, without the batch.
func expertsInRAM(predicted uint64, gpus []ml.DeviceInfo, opts api.Options, x *xollama.Config) bool {
	placed := gpusForPlacement(gpus, opts)
	if len(placed) != 1 || opts.NumGPU == 0 {
		return false
	}
	budget := placed[0].FreeMemory
	if x != nil && x.Fit != nil && x.Fit.VRAMTargetMiB > 0 {
		if target := uint64(x.Fit.VRAMTargetMiB) << 20; target < budget {
			budget = target
		}
	}
	return predicted > budget
}
