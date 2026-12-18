package server

import (
	"bytes"
	"testing"

	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/types/xollama"
)

func f8Model(t *testing.T) *Model {
	t.Helper()
	path, _ := createBinFile(t, gguftest.KV{"general.architecture": "llama"}, []*gguftest.Tensor{
		{Name: "blk.0.ffn_up.weight", Type: gguf.TensorTypeF8E4M3, Shape: []uint64{32}, WriterTo: bytes.NewReader(make([]byte, 32))},
	})
	m := &Model{ModelPath: path, ShortName: "f8"}
	loadTestMetadata(t, m)
	return m
}

// withTypesServed stubs the pin's answer: type 43 unserved unless served.
func withTypesServed(t *testing.T, served bool, goos string) {
	t.Helper()
	oldServes, oldGOOS := engineServesTensorTypes, archGOOS
	engineServesTensorTypes = func(ids []int) []int {
		var out []int
		for _, id := range ids {
			if id == 43 && !served {
				out = append(out, id)
			}
		}
		return out
	}
	archGOOS = goos
	t.Cleanup(func() { engineServesTensorTypes, archGOOS = oldServes, oldGOOS })
}

// bug-4537: an F8_E4M3 GGUF goes to stock llama.cpp while the pin lacks
// type_f8_e4m3_v1; it is read from the file, once.
func TestAnF8ModelGoesToStockUntilTheEngineReadsIt(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "")
	m := f8Model(t)

	withTypesServed(t, false, "linux")
	if got := typeEngine(m, nil); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("engine = %+v, want %q", got, xollama.EngineLlamaCpp)
	}
	if got := launchXollama(m); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("the launch config does not name stock: %+v", got)
	}
	stated := &xollama.Config{Engine: xollama.EngineOpencoti}
	if got := typeEngine(m, stated); got.Engine != xollama.EngineOpencoti {
		t.Fatalf("a stated engine was moved: %q", got.Engine)
	}

	withTypesServed(t, false, "darwin")
	if got := typeEngine(m, nil); got != nil {
		t.Fatalf("macOS ships no stock llama-server, yet the load was moved: %+v", got)
	}

	withTypesServed(t, true, "linux")
	if got := typeEngine(m, nil); got != nil {
		t.Fatalf("the pin reads type 43, yet the load was moved: %+v", got)
	}
}
