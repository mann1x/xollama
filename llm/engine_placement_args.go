package llm

import (
	"errors"

	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/types/xollama"
)

// appendPlacementArgs keeps the tensors a model's placement names in host
// memory (`placement.cpu_tensors`, -ot <pattern>=CPU) on stock llama.cpp and
// llama.cpp runners. opencoti places tensors itself, from its own fit, so a
// placement on an opencoti load is refused rather than dropped: the model
// would load with its table in VRAM (`runners` hook, plans/llamacpp-runners.md).
func appendPlacementArgs(args []string, cfg *xollama.Config, usedOpencoti bool) ([]string, error) {
	if cfg == nil || cfg.Placement.IsZero() {
		return args, nil
	}
	if usedOpencoti {
		return nil, errors.New("placement.cpu_tensors is for stock llama.cpp and llama.cpp runners, and opencoti serves this load; pin the engine the placement is for (xollama tweak model --engine)")
	}
	return append(args, "--override-tensor", cfg.Placement.OverrideArg()), nil
}

// runnerSettingsOf is a model's llama.cpp runner settings.
func runnerSettingsOf(cfg *xollama.Config) map[string]string {
	if cfg == nil {
		return nil
	}
	return cfg.RunnerSettings
}

// PlacementHostBytes is the size of the tensors a model's placement keeps in
// host memory, which the stock prediction (PredictServerVRAM, the whole file)
// would otherwise price as VRAM: T-Qwen4's 21.8 GB table on a 24 GB card.
func PlacementHostBytes(cfg LlamaServerConfig, f *gguf.Model) uint64 {
	if cfg.Xollama == nil || cfg.Xollama.Placement.IsZero() || f == nil {
		return 0
	}
	var n uint64
	for _, t := range f.Tensors().Items() {
		if cfg.Xollama.Placement.MatchesCPU(t.Name) && t.NumBytes() > 0 {
			n += uint64(t.NumBytes())
		}
	}
	return n
}
