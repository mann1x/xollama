package server

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/manifest"
)

// Upstream no longer creates adapters: a create request with any ADAPTER is a
// 400 ("LoRA adapters are no longer supported"), and a model created before
// keeps its adapter layer, which a load still passes as --lora. A looped-core
// adapter is not a LoRA (opencoti's --loop-adapter, llm/engine_loop.go), so
// the `loop-adapter` hook lets one through: a create whose adapters are all
// looped writes them as the model's adapter layer, the layer loads already
// read (Model.AdapterPaths). Any other adapter keeps upstream's refusal.

const mediaTypeAdapter = "application/vnd.ollama.image.adapter"

// loopAdaptersOnly reports whether every adapter of a create request is a
// looped-core adapter already in the blob store, on a GGUF create: a
// safetensors import carries no adapter.
func loopAdaptersOnly(r api.CreateRequest) bool {
	if len(r.Adapters) == 0 {
		return false
	}
	for name := range r.Files {
		if strings.HasSuffix(strings.ToLower(name), ".safetensors") {
			return false
		}
	}
	for _, digest := range r.Adapters {
		path, err := manifest.BlobsPath(digest)
		if err != nil || !llm.IsLoopAdapterFile(path) {
			return false
		}
	}
	return true
}

// applyLoopAdapters writes a create request's looped adapters as the model's
// adapter layer, in place of any its FROM model carried: the engine runs one
// adapter, and the Modelfile's is the one meant.
func applyLoopAdapters(r *api.CreateRequest, layers []*modelLayer, remote bool) ([]*modelLayer, error) {
	if len(r.Adapters) == 0 {
		return layers, nil
	}
	if remote {
		return nil, errors.New("a looped-core adapter cannot be attached to a remote model")
	}
	if len(r.Adapters) > 1 {
		return nil, fmt.Errorf("%d adapters: the engine runs one looped-core adapter", len(r.Adapters))
	}
	layers = slices.DeleteFunc(layers, func(l *modelLayer) bool { return l.MediaType == mediaTypeAdapter })
	for name, digest := range r.Adapters {
		layer, err := manifest.NewLayerFromLayer(digest, mediaTypeAdapter, name)
		if err != nil {
			return nil, err
		}
		layers = append(layers, &modelLayer{Layer: layer})
	}
	return layers, nil
}
