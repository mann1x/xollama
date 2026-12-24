package server

import (
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/ml"
)

// hostPressureLeftToEngine says whether upstream's host-pressure rule
// (disableMmapForHostPressure: free RAM below the model's size plus headroom
// turns mmap off) is left out for this load (mmap-pressure hook). opencoti
// plans its own host memory from the mapping: its fit and its MoE expert cache
// read the free memory, a container's limit included, and choose between
// mapped and direct reads. --no-mmap takes that choice away and puts every
// expert kept in RAM into anonymous memory, which the limit cannot reclaim:
// Qwen4 ternary in a 6 GiB container, 52.4 tok/s with all 6 GiB used, against
// 75.0 tok/s at 1.4 GiB with the mapping kept (solidPC 3090, 2026-12-24,
// opencoti #3256). A use_mmap the user states still goes to the engine (the
// rule never overrides one), and stock llama.cpp keeps upstream's rule.
func hostPressureLeftToEngine(req *LlmRequest, gpus []ml.DeviceInfo) bool {
	return req.model != nil && llm.WouldUseOpencoti(llamaServerConfigForModel(req.model), gpus)
}
