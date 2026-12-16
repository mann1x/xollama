package server

import (
	"log/slog"
	"strconv"
	"strings"
	"sync"

	"github.com/ollama/ollama/envconfig"
	fsgguf "github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/types/xollama"
)

// A model claimed by its tensor types (`runners` hook, plans/llamacpp-runners.md).
// A GGUF a llama.cpp fork made, such as TernaryNet's T-Qwen4, keeps an
// architecture opencoti serves (qwen4exp) and adds weight types no engine of
// ours has, so the claim by architecture never fires. A llama.cpp runner
// that lists every one of those types serves it with no engine pin.

// modelTypes holds each model file's unknown tensor types, read once per
// process: the blob path names its content.
var modelTypes sync.Map // ModelPath -> []int

// typeClaim names the llama.cpp runner that lists every tensor type of the
// model's GGUF opencoti and stock llama.cpp lack. Nothing is read unless an
// installed runner lists tensor types, and XOLLAMA_ENGINE=llamacpp claims
// nothing.
func typeClaim(m *Model, cfg *xollama.Config) *xollama.Config {
	if m.ModelPath == "" || envconfig.Var(engine.EnvSelector) == xollama.EngineLlamaCpp {
		return cfg
	}
	st := runnerStore()
	if st.Empty() || !st.ListsTensorTypes() {
		return cfg
	}
	types := unknownModelTypes(m)
	if len(types) == 0 {
		return cfg
	}
	in, ok := st.TypeClaimant(types, usableRunnerBackends())
	if !ok {
		return cfg
	}
	out := xollama.Config{}
	if cfg != nil {
		out = *cfg
	}
	out.Engine = in.Manifest.Name
	if _, said := runnerClaimSaid.LoadOrStore(m.ShortName+"\x00"+in.Manifest.Name, true); !said {
		slog.Warn("model is served by a llama.cpp runner: its GGUF has tensor types neither opencoti nor stock llama.cpp has, and the runner lists them",
			"model", m.ShortName, "tensor_types", intList(types), "runner", in.Manifest.Name, "version", in.Manifest.Version)
	}
	return &out
}

func unknownModelTypes(m *Model) []int {
	if v, ok := modelTypes.Load(m.ModelPath); ok {
		return v.([]int)
	}
	var out []int
	f, err := fsgguf.ReadModel(m.ModelPath, 0, m.ModelShardPaths...)
	if err != nil {
		// Not kept: the next request tries again. The load itself names the
		// types, or fails on its own.
		slog.Warn("could not read the model's tensor types for a runner claim", "model", m.ShortName, "error", err)
		return nil
	}
	for _, t := range f.UnknownTypes() {
		out = append(out, int(t))
	}
	modelTypes.Store(m.ModelPath, out)
	return out
}

func intList(v []int) string {
	parts := make([]string, len(v))
	for i, x := range v {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ", ")
}
