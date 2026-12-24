package server

import (
	"bytes"
	"runtime"
	"testing"
	"time"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/ml"
)

// Under host memory pressure (a container's limit below the model's size)
// upstream turns mmap off; on opencoti the mapping stays, so the engine plans
// its own host memory (mmap-pressure hook, opencoti #3256). Stock llama.cpp
// keeps upstream's rule, and a stated use_mmap is the user's on either.
func TestHostPressureLeavesTheMappingToOpencoti(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("upstream's host-pressure rule is Linux only")
	}
	const gib = uint64(1) << 30
	cuda := ml.DeviceInfo{
		DeviceID: ml.DeviceID{ID: "0", Library: "CUDA"}, PCIID: "0000:01:00.0", Description: "NVIDIA GeForce RTX 3090",
		ComputeMajor: 8, ComputeMinor: 6, TotalMemory: 24 * gib, FreeMemory: 24 * gib,
	}
	// 6 GiB of RAM with almost nothing free: less than the model plus 8 GiB.
	host := ml.SystemInfo{TotalMemory: 6 * gib, FreeMemory: 1 << 20}
	stated := false
	for _, tc := range []struct {
		name   string
		engine string
		stated *bool
		want   *bool // UseMMap at the launch: nil leaves the engine its default (mapped)
	}{
		{"opencoti", "", nil, nil},
		{"stock llama.cpp", "llamacpp", nil, &stated},
		{"opencoti with use_mmap stated false", "", &stated, &stated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XOLLAMA_ENGINE", tc.engine)
			if tc.engine == "" && !llm.WouldUseOpencoti(llm.LlamaServerConfig{}, []ml.DeviceInfo{cuda}) {
				t.Skip("this build's pin does not serve CUDA here; the case does not arise")
			}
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
			opts := api.DefaultOptions()
			opts.UseMMap = tc.stated
			req := &LlmRequest{
				ctx:             t.Context(),
				model:           &Model{ModelPath: modelPath},
				opts:            opts,
				successCh:       make(chan *runnerRef, 1),
				errCh:           make(chan error, 1),
				sessionDuration: &api.Duration{Duration: time.Second},
			}
			var launched *api.Options
			s.newServerFn = func(_ ml.SystemInfo, _ []ml.DeviceInfo, _ string, _ *gguf.Model, _, _ []string, o api.Options, _ int, _ llm.LlamaServerConfig) (llm.LlamaServer, error) {
				launched = &o
				return &mockLlm{vramByGPU: map[ml.DeviceID]uint64{}}, nil
			}
			s.load(req, host, []ml.DeviceInfo{cuda}, false)
			if launched == nil {
				t.Fatal("no server was started")
			}
			switch {
			case tc.want == nil && launched.UseMMap != nil:
				t.Errorf("use_mmap = %v at the launch, want it left to the engine", *launched.UseMMap)
			case tc.want != nil && (launched.UseMMap == nil || *launched.UseMMap != *tc.want):
				t.Errorf("use_mmap = %v at the launch, want %v", launched.UseMMap, *tc.want)
			}
		})
	}
}
