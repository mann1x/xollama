package llm

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/llm/engine"
)

// What the pinned opencoti reads as something else (`engine-gaps` hook): a
// tensor type whose id opencoti uses for one of its own (llama.cpp's F8_E4M3
// is 43, opencoti r30's retired TURBO2_0; bug-4537), and a projector layout
// it sizes differently (Nemotron-Embed's Pixtral mmproj; opencoti #2995).
// Either loads without an error and gives wrong results. The server sends
// such a model to stock llama.cpp (server/type_engine.go); a load that still
// reaches opencoti -- macOS, which ships no stock llama-server, or a model
// pinned to opencoti -- is refused here, by name.

// engineGap is one thing the pinned engine does not read, with the feature
// that ends it.
type engineGap struct {
	what, feature string
}

// engineGaps lists the model's tensor types and projector layouts the pinned
// engine does not declare it reads.
func engineGaps(f *gguf.Model, projectors []string) []engineGap {
	var out []engineGap
	if f != nil {
		var ids []int
		for _, t := range f.TensorTypes() {
			ids = append(ids, int(t))
		}
		for _, t := range engine.UnservedTensorTypes(ids) {
			out = append(out, engineGap{fmt.Sprintf("%s tensors (type %d)", gguf.TensorType(t), t), engine.TensorTypeFeature(t)})
		}
	}
	for _, p := range projectors {
		pf, err := LoadModel(p, 0)
		if err != nil {
			slog.Warn("could not read the projector's layout", "projector", p, "error", err)
			continue
		}
		layout := engine.ProjectorLayout(
			func(k string) string { return pf.KV().ExactKeyValue(k).Value.String() },
			func(k string) bool { return pf.KV().ExactKeyValue(k).Valid() })
		if layout != "" && !engine.ServesProjectorLayout(layout) {
			out = append(out, engineGap{"a " + layout + " projector", engine.ProjectorFeature(layout)})
		}
	}
	return out
}

// engineGapRefusal says why opencoti cannot load a model with these gaps, or
// nil. Stock llama.cpp and a llama.cpp runner read them.
func engineGapRefusal(gaps []engineGap, usedOpencoti bool) error {
	if len(gaps) == 0 || !usedOpencoti {
		return nil
	}
	build := "the engine this build ships"
	if pin, err := engine.DefaultPin(); err == nil && pin.Tag != "" {
		build = fmt.Sprintf("the engine this build ships (%s)", pin.Tag)
	}
	whats := make([]string, len(gaps))
	features := make([]string, len(gaps))
	for i, g := range gaps {
		whats[i], features[i] = g.what, g.feature
	}
	return fmt.Errorf("this model has %s, which %s reads differently from stock llama.cpp (it declares no %s); serve it on stock llama.cpp: xollama tweak model <model> --engine llamacpp",
		strings.Join(whats, " and "), build, strings.Join(features, ", "))
}
