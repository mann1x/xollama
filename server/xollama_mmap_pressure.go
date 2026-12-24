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
// Qwen4 ternary held to 7258 MiB of VRAM in a 6 GiB container used all 6 GiB
// with --no-mmap and 1.4 GiB with the mapping kept, at the same decode speed
// (solidPC 3090, 2026-12-24, opencoti #3256). A use_mmap the user states still goes to the engine (the
// rule never overrides one), and stock llama.cpp keeps upstream's rule.
func hostPressureLeftToEngine(req *LlmRequest, gpus []ml.DeviceInfo) bool {
	return req.model != nil && llm.WouldUseOpencoti(llamaServerConfigForModel(req.model), gpus)
}
