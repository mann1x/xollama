package llm

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/runners"
)

// Tensor types only a llama.cpp fork has (`runners` hook). fs/gguf sizes such
// a tensor by the file's layout so the model can be created; loading it is
// for an engine that has the type. opencoti and stock llama.cpp would fail
// deep in their loader, so the load is refused first, naming the types and
// the fix.

func unknownTensorTypes(f *gguf.Model) []int {
	if f == nil {
		return nil
	}
	var out []int
	for _, t := range f.UnknownTypes() {
		out = append(out, int(t))
	}
	return out
}

func unknownTypesRefusal(types []int, fork *llamaCppLaunch) error {
	if len(types) == 0 {
		return nil
	}
	if fork == nil {
		return fmt.Errorf("this GGUF has tensor types %s, which neither opencoti nor stock llama.cpp has: a llama.cpp fork made it; add that fork listing them (xollama runners add --llama-cpp <its llama-server> --tensor-type ID=NAME ...) and it serves the model, or pin the model to it (xollama tweak model --engine <runner>)", typeList(types))
	}
	// A runner that lists no types is trusted: the model was pinned to it.
	if len(fork.build.TensorTypes) == 0 {
		return nil
	}
	var missing []int
	for _, t := range types {
		if !slices.ContainsFunc(fork.build.TensorTypes, func(x runners.TensorTypeID) bool { return x.ID == t }) {
			missing = append(missing, t)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("this GGUF has tensor types %s, which runner %s %s does not list (its tensor_types); it was made by another fork or another build", typeList(missing), fork.name, fork.version)
	}
	return nil
}

func typeList(types []int) string {
	parts := make([]string, 0, len(types))
	for _, t := range types {
		parts = append(parts, strconv.Itoa(t))
	}
	return strings.Join(parts, ", ")
}
