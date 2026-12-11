package main

import (
	_ "embed"
	"strings"

	"github.com/ollama/ollama/runners"
)

// The native runtimes this binary was built against, shown by
// `xollama runners` for the built-in llama.cpp and MLX runners.
var (
	//go:embed LLAMA_CPP_VERSION
	llamaCppVersion string
	//go:embed MLX_VERSION
	mlxVersion string
)

func init() {
	runners.BuiltinVersions.LlamaCpp = strings.TrimSpace(llamaCppVersion)
	runners.BuiltinVersions.MLX = strings.TrimSpace(mlxVersion)
}
