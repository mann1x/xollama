package server

import (
	"log/slog"
	"sync"

	"github.com/ollama/ollama/envconfig"
	fsgguf "github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/types/xollama"
)

// engineServesTensorTypes is the pinned engine's answer for a model's tensor
// types; a variable so a test can state it.
var engineServesTensorTypes = engine.UnservedTensorTypes

// modelTensorTypes holds each model file's tensor types, read once per
// process: the blob path names its content.
var modelTensorTypes sync.Map // ModelPath -> []int

// typeSaid holds the models already named in the log.
var typeSaid sync.Map

// typeEngine sends a model whose GGUF has a tensor type the pinned opencoti
// reads as something else to stock llama-server, as archEngine does for an
// architecture: llama.cpp's F8_E4M3 is type 43, which c14 r30 takes for one
// of its own types (bug-4537). llm/engine/tensor_types.go lists each such
// type with the pin feature that ends the detour. An engine the model states
// is kept; where no stock llama-server ships (macOS) the load stays on
// opencoti, which refuses it by name (tensorTypeRefusal, llm).
func typeEngine(m *Model, cfg *xollama.Config) *xollama.Config {
	if m == nil || m.IsMLX() || m.ModelPath == "" || m.metadata.String("general.architecture") == "" || !engine.StockShipped(archGOOS) {
		return cfg
	}
	// Off means off: XOLLAMA_ENGINE=llamacpp serves every GGUF on stock already.
	if envconfig.Var(engine.EnvSelector) == xollama.EngineLlamaCpp {
		return cfg
	}
	if cfg != nil && cfg.Engine != "" {
		return cfg
	}
	unserved := engineServesTensorTypes(modelTypeIDs(m))
	if len(unserved) == 0 {
		return cfg
	}
	out := xollama.Config{}
	if cfg != nil {
		out = *cfg
	}
	out.Engine = xollama.EngineLlamaCpp
	if _, said := typeSaid.LoadOrStore(m.ShortName, true); !said {
		features := make([]string, len(unserved))
		for i, t := range unserved {
			features[i] = engine.TensorTypeFeature(t)
		}
		slog.Warn("model is served by stock llama-server: the pinned opencoti engine does not read its tensor types",
			"model", m.ShortName, "tensor_types", intList(unserved), "until_engine_declares", features)
	}
	return &out
}

func modelTypeIDs(m *Model) []int {
	if v, ok := modelTensorTypes.Load(m.ModelPath); ok {
		return v.([]int)
	}
	f, err := fsgguf.ReadModel(m.ModelPath, 0, m.ModelShardPaths...)
	if err != nil {
		// Kept as nothing, said once: the load refuses on opencoti by name
		// if it must.
		slog.Warn("could not read the model's tensor types", "model", m.ShortName, "error", err)
		modelTensorTypes.Store(m.ModelPath, []int(nil))
		return nil
	}
	var out []int
	for _, t := range f.TensorTypes() {
		out = append(out, int(t))
	}
	modelTensorTypes.Store(m.ModelPath, out)
	return out
}
