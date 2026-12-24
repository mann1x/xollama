package server

import (
	"bytes"
	"testing"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/types/xollama"
)

// The launch learns whether num_batch was chosen automatically, which decides
// whether opencoti may choose a MoE load's prompt chunk (batch-bound hook).
func TestTheLaunchKnowsAnAutomaticBatch(t *testing.T) {
	for _, auto := range []bool{true, false} {
		s := InitScheduler(t.Context())
		modelPath, _ := createBinFile(t, gguftest.KV{
			"general.architecture":          "llama",
			"llama.context_length":          uint32(32),
			"llama.embedding_length":        uint32(4096),
			"llama.block_count":             uint32(1),
			"llama.attention.head_count":    uint32(32),
			"llama.attention.head_count_kv": uint32(32),
			"tokenizer.ggml.tokens":         []string{" "},
			"tokenizer.ggml.scores":         []float32{0},
			"tokenizer.ggml.token_type":     []int32{0},
		}, []*gguftest.Tensor{
			{Name: "blk.0.attn.weight", Type: gguf.TensorTypeF32, Offset: uint64(0), Shape: []uint64{1, 1, 1, 1}, WriterTo: bytes.NewReader(make([]byte, 4))},
			{Name: "output.weight", Type: gguf.TensorTypeF32, Offset: uint64(0), Shape: []uint64{1, 1, 1, 1}, WriterTo: bytes.NewReader(make([]byte, 4))},
		})
		req := &LlmRequest{
			ctx:             t.Context(),
			model:           &Model{ModelPath: modelPath},
			opts:            api.DefaultOptions(),
			successCh:       make(chan *runnerRef, 1),
			errCh:           make(chan error, 1),
			sessionDuration: &api.Duration{Duration: time.Second},
			numBatchAuto:    auto,
		}
		var got *llm.LlamaServerConfig
		s.newServerFn = func(_ ml.SystemInfo, _ []ml.DeviceInfo, _ string, _ *gguf.Model, _, _ []string, _ api.Options, _ int, c llm.LlamaServerConfig) (llm.LlamaServer, error) {
			got = &c
			return &mockLlm{vramByGPU: map[ml.DeviceID]uint64{}}, nil
		}
		// One GPU with 100 bytes free: even this test model (612 bytes) does not fit it.
		s.load(req, ml.SystemInfo{}, []ml.DeviceInfo{{FreeMemory: 100, TotalMemory: 100}}, false)
		if got == nil {
			t.Fatalf("auto=%v: no server was started", auto)
		}
		if got.BatchAuto != auto {
			t.Errorf("BatchAuto = %v, want %v", got.BatchAuto, auto)
		}
		if !got.ExpertsInRAM {
			t.Errorf("auto=%v: ExpertsInRAM = false for a model larger than its one GPU", auto)
		}
	}
}

// The engine chooses the chunk only for a load on one GPU with part of the
// model in RAM (opencoti #3234); our estimate decides, against the GPU's free
// memory or the model's vram target when that is smaller.
func TestOnlyALoadThatSpillsToRAMOnOneGPULetsTheEngineChoose(t *testing.T) {
	const gib = uint64(1) << 30
	card := func(free uint64) ml.DeviceInfo { return ml.DeviceInfo{FreeMemory: free} }
	opts := api.DefaultOptions()
	cpu := api.DefaultOptions()
	cpu.NumGPU = 0
	target := func(mib int) *xollama.Config { return &xollama.Config{Fit: &xollama.Fit{VRAMTargetMiB: mib}} }
	for _, tc := range []struct {
		name      string
		predicted uint64
		gpus      []ml.DeviceInfo
		opts      api.Options
		x         *xollama.Config
		want      bool
	}{
		{"fits its card", 17 * gib, []ml.DeviceInfo{card(23 * gib)}, opts, nil, false},
		{"spills past its card", 17 * gib, []ml.DeviceInfo{card(8 * gib)}, opts, nil, true},
		{"spills past its vram target", 17 * gib, []ml.DeviceInfo{card(23 * gib)}, opts, target(8493), true},
		{"a target above the card's free memory", 17 * gib, []ml.DeviceInfo{card(8 * gib)}, opts, target(30000), true},
		{"two GPUs", 30 * gib, []ml.DeviceInfo{card(8 * gib), card(8 * gib)}, opts, nil, false},
		{"no GPU", 17 * gib, nil, opts, nil, false},
		{"CPU only", 17 * gib, []ml.DeviceInfo{card(8 * gib)}, cpu, nil, false},
	} {
		if got := expertsInRAM(tc.predicted, tc.gpus, tc.opts, tc.x); got != tc.want {
			t.Errorf("%s: expertsInRAM = %v, want %v", tc.name, got, tc.want)
		}
	}
}
