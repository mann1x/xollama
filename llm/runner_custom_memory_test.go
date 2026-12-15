package llm

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/types/xollama"
)

// A custom runner given no GPU runs on the CPU: ps must not show its model as
// held in VRAM. Stock llama.cpp, and a runner given a GPU, keep upstream's
// file-size fallback.
func TestACustomRunnerOnTheCPUHoldsNothingInVRAM(t *testing.T) {
	model := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(model, make([]byte, 4096), 0o644); err != nil {
		t.Fatal(err)
	}
	runner := func(engine string, gpus []ml.DeviceInfo) *llamaServerRunner {
		s := &llamaServerRunner{modelPath: model, gpus: gpus}
		s.launch.config.Xollama = &xollama.Config{Engine: engine}
		return s
	}
	gpu := []ml.DeviceInfo{{}}
	for _, c := range []struct {
		name     string
		s        *llamaServerRunner
		wantVRAM uint64
	}{
		{"custom runner, no GPU", runner("magnitude", nil), 0},
		{"custom runner, a GPU", runner("magnitude", gpu), 4096},
		{"stock llama.cpp, no GPU", runner("", nil), 4096},
		{"opencoti, no GPU", runner(xollama.EngineOpencoti, nil), 4096},
	} {
		total, vram := c.s.MemorySize()
		if total != 4096 || vram != c.wantVRAM {
			t.Errorf("%s: MemorySize() = %d, %d; want 4096, %d", c.name, total, vram, c.wantVRAM)
		}
	}
}
