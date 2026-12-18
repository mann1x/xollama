package llm

import (
	"fmt"
	"strings"

	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/llm/engine"
)

// Tensor types the pinned opencoti reads as something else (`tensor-type-engine`
// hook). llama.cpp's F8_E4M3 is type 43, which opencoti r30 takes for one of
// its own retired types (bug-4537): the file loads wrong instead of failing.
// The server sends such a model to stock llama.cpp (server/type_engine.go);
// a load that still reaches opencoti -- macOS, which ships no stock
// llama-server, or a model pinned to opencoti -- is refused here, by name.

// unservedTensorTypes lists the model's tensor types the pinned engine does
// not declare it reads.
func unservedTensorTypes(f *gguf.Model) []int {
	if f == nil {
		return nil
	}
	var ids []int
	for _, t := range f.TensorTypes() {
		ids = append(ids, int(t))
	}
	return engine.UnservedTensorTypes(ids)
}

// tensorTypeRefusal says why opencoti cannot load a model with these tensor
// types, or nil. Stock llama.cpp and a llama.cpp runner read them.
func tensorTypeRefusal(types []int, usedOpencoti bool) error {
	if len(types) == 0 || !usedOpencoti {
		return nil
	}
	build := "the engine this build ships"
	if pin, err := engine.DefaultPin(); err == nil && pin.Tag != "" {
		build = fmt.Sprintf("the engine this build ships (%s)", pin.Tag)
	}
	names := make([]string, len(types))
	features := make([]string, len(types))
	for i, t := range types {
		names[i] = fmt.Sprintf("%s (type %d)", gguf.TensorType(t), t)
		features[i] = engine.TensorTypeFeature(t)
	}
	return fmt.Errorf("this GGUF has %s tensors, which %s does not read (it declares no %s); serve it on stock llama.cpp: xollama tweak model <model> --engine llamacpp",
		strings.Join(names, ", "), build, strings.Join(features, ", "))
}
