package server

import (
	"log/slog"
	"slices"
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

// gapSaid holds the models already named in the log.
var gapSaid sync.Map

// engineServesProjectorLayout is the pinned engine's answer for a projector
// layout; a variable so a test can state it.
var engineServesProjectorLayout = engine.ServesProjectorLayout

// gapEngine sends a model the pinned opencoti would read as something else to
// stock llama-server, as archEngine does for an architecture: a tensor type
// whose id opencoti uses for its own (llama.cpp's F8_E4M3 is 43, which c14
// r30 takes for TURBO2_0; bug-4537), or a projector layout it sizes
// differently (Nemotron-Embed's Pixtral mmproj; opencoti #2995).
// llm/engine/tensor_types.go and llm/engine/projectors.go list each with the
// pin feature that ends the detour. An engine the model states is kept;
// where no stock llama-server ships (macOS) the load stays on opencoti, which
// refuses it by name (engineGapRefusal, llm).
func gapEngine(m *Model, cfg *xollama.Config) *xollama.Config {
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
	var layouts []string
	for _, md := range m.projectorMetadata {
		// Exact keys: the accessors qualify a key with the architecture, and
		// a projector's keys already carry "clip.".
		str := func(k string) string { v, _ := md.KV[k].(string); return v }
		has := func(k string) bool { _, ok := md.KV[k]; return ok || slices.Contains(md.Omitted, k) }
		if l := engine.ProjectorLayout(str, has); l != "" && !engineServesProjectorLayout(l) {
			layouts = append(layouts, l)
		}
	}
	if len(unserved) == 0 && len(layouts) == 0 {
		return cfg
	}
	out := xollama.Config{}
	if cfg != nil {
		out = *cfg
	}
	out.Engine = xollama.EngineLlamaCpp
	if _, said := gapSaid.LoadOrStore(m.ShortName, true); !said {
		var features []string
		for _, t := range unserved {
			features = append(features, engine.TensorTypeFeature(t))
		}
		for _, l := range layouts {
			features = append(features, engine.ProjectorFeature(l))
		}
		slog.Warn("model is served by stock llama-server: the pinned opencoti engine reads its tensor types or projector differently",
			"model", m.ShortName, "tensor_types", intList(unserved), "projector_layouts", layouts, "until_engine_declares", features)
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
