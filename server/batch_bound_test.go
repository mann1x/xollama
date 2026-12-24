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
		var got *bool
		s.newServerFn = func(_ ml.SystemInfo, _ []ml.DeviceInfo, _ string, _ *gguf.Model, _, _ []string, _ api.Options, _ int, c llm.LlamaServerConfig) (llm.LlamaServer, error) {
			got = &c.BatchAuto
			return &mockLlm{vramByGPU: map[ml.DeviceID]uint64{}}, nil
		}
		s.load(req, ml.SystemInfo{}, nil, false)
		if got == nil {
			t.Fatalf("auto=%v: no server was started", auto)
		}
		if *got != auto {
			t.Errorf("BatchAuto = %v, want %v", *got, auto)
		}
	}
}
