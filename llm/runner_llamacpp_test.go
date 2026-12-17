package llm

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// A BeeLlama v0.5.1-like build: b12843 lacks --load-mode, which xOllama's
// b13085 command line passes.
func beeLaunch() *llamaCppLaunch {
	lo, hi := 0, 4096
	return &llamaCppLaunch{
		name: "beellama", version: "0.5.1",
		build: runners.LlamaCpp{
			Flags: []string{
				"--model", "--port", "--ctx-size", "-c", "-np", "--flash-attn", "-fa",
				"--cache-type-k", "--cache-type-v", "--override-tensor", "--reasoning-loop-guard", "--kv-tail-tokens", "-ngl",
			},
			CacheTypes: []runners.CacheType{{Name: "f16"}, {Name: "q8_0"}, {Name: "q6_0", MilliBits: 6500}, {Name: "kvarn3", MilliBits: 3375, FlashAttention: true}},
			Missing:    []runners.FlagArity{{Flag: "--load-mode", Value: true}, {Flag: "--no-host"}},
			Args:       []string{"--reasoning-loop-guard", "off"},
			ModelSettings: []runners.ModelSetting{
				{Name: "kv_tail_tokens", Flag: "--kv-tail-tokens", Kind: runners.SettingInt, Min: &lo, Max: &hi},
			},
		},
	}
}

func TestAFlagTheForkPredatesIsDroppedWithItsValue(t *testing.T) {
	got, err := beeLaunch().filterArgs([]string{"--model", "m.gguf", "--load-mode", "mmap", "--no-host", "-ngl", "-1", "-c", "8192"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"--model", "m.gguf", "-ngl", "-1", "-c", "8192"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

// A flag neither the build nor its record knows is refused by name: passing it
// fails with "unknown argument", dropping it blind could drop what the load
// was sized by.
func TestAFlagNobodyRecordedRefusesTheLoad(t *testing.T) {
	_, err := beeLaunch().filterArgs([]string{"--model", "m", "--kv-unified"})
	if err == nil || !strings.Contains(err.Error(), "--kv-unified") {
		t.Fatalf("err = %v", err)
	}
}

func TestTheForksOwnCacheTypesDecide(t *testing.T) {
	r := beeLaunch()
	if why := r.kvRefusal(kvCacheTypes{K: "kvarn3", V: "q6_0"}); why != "" {
		t.Errorf("its own types refused: %s", why)
	}
	if why := r.kvRefusal(kvCacheTypes{K: "turbo3"}); !strings.Contains(why, "turbo3") || !strings.Contains(why, "kvarn3") {
		t.Errorf("an unknown type: %q", why)
	}
	if why := r.kvRefusal(kvCacheTypes{K: "kvarn3", V: "kvarn3", KSWA: "q4_0", VSWA: "q4_0"}); why == "" {
		t.Error("a ring accepted from a build with no --cache-type-k-swa")
	}
	if why := r.flashAttentionRefusal(kvCacheTypes{K: "kvarn3"}, []string{"--flash-attn", "off"}); why == "" {
		t.Error("kvarn3 with flash attention off accepted")
	}
	if why := r.flashAttentionRefusal(kvCacheTypes{K: "q8_0"}, []string{"--flash-attn", "off"}); why != "" {
		t.Errorf("q8_0 needs nothing: %s", why)
	}
}

func TestTheOperatorsDefaultsAndTheModelsSettingsFollowXOllamasFlags(t *testing.T) {
	got, err := beeLaunch().extraArgs(map[string]string{"kv_tail_tokens": "256"})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"--reasoning-loop-guard", "off", "--kv-tail-tokens", "256"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for _, s := range []map[string]string{{"kv_tail_tokens": "9999"}, {"log_file": "x"}} {
		if _, err := beeLaunch().extraArgs(s); err == nil {
			t.Errorf("%v accepted", s)
		}
	}
}

func TestTensorTypesNoEngineOfOursHasAreRefusedByName(t *testing.T) {
	err := unknownTypesRefusal([]int{64, 66, 67, 68}, nil)
	if err == nil || !strings.Contains(err.Error(), "64, 66, 67, 68") || !strings.Contains(err.Error(), "--llama-cpp") {
		t.Fatalf("err = %v", err)
	}
	r := beeLaunch()
	if err := unknownTypesRefusal([]int{66}, r); err != nil {
		t.Errorf("a pinned runner listing no types is trusted: %v", err)
	}
	r.build.TensorTypes = []runners.TensorTypeID{{ID: 64}, {ID: 66}}
	if err := unknownTypesRefusal([]int{64, 67}, r); err == nil || !strings.Contains(err.Error(), "67") {
		t.Errorf("a type the runner does not list: %v", err)
	}
	if err := unknownTypesRefusal(nil, nil); err != nil {
		t.Errorf("off means off: %v", err)
	}
}

func TestAPlacementKeepsTensorsInHostMemoryAndNeverOnOpencoti(t *testing.T) {
	cfg := &xollama.Config{Placement: &xollama.Placement{CPUTensors: []string{"per_layer_token_embd", "ffn_.*_exps"}}}
	got, err := appendPlacementArgs([]string{"-m", "x"}, cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"-m", "x", "--override-tensor", "per_layer_token_embd=CPU,ffn_.*_exps=CPU"}; !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
	if _, err := appendPlacementArgs(nil, cfg, true); err == nil {
		t.Error("a placement on opencoti was dropped silently")
	}
	if got, _ := appendPlacementArgs([]string{"a"}, nil, false); !slices.Equal(got, []string{"a"}) {
		t.Errorf("off means off: %v", got)
	}
}

// installFork puts a llama.cpp runner named beellama in a store of its own,
// with the given cache types (f16 when none).
func installFork(t *testing.T, types ...runners.CacheType) {
	t.Helper()
	src := t.TempDir()
	exe := []byte("#!/bin/sh\n")
	if err := os.WriteFile(filepath.Join(src, "llama-server"), exe, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "LICENSE"), []byte("MIT"), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(exe)
	m := runners.Manifest{
		Schema: runners.SchemaVersion, Name: "beellama", Version: "0.5.1", Protocol: runners.ProtocolLlamaCpp,
		License:  runners.License{File: "LICENSE"},
		Files:    []runners.File{{Platform: runners.HostPlatform(), Path: "llama-server", SHA256: hex.EncodeToString(sum[:])}},
		Backends: []string{runners.BackendCPU, runners.BackendCUDA},
		LlamaCpp: &runners.LlamaCpp{Flags: []string{"--model", "--port", "--ctx-size"}, CacheTypes: append([]runners.CacheType{{Name: "f16", MilliBits: 16000}}, types...)},
	}
	data, _ := json.Marshal(m)
	if err := os.WriteFile(filepath.Join(src, runners.ManifestFile), data, 0o644); err != nil {
		t.Fatal(err)
	}
	st := runners.NewStore(t.TempDir())
	if _, err := st.InstallDir(src, runners.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	old := CustomRunnerStore
	CustomRunnerStore = func() *runners.Store { return st }
	t.Cleanup(func() { CustomRunnerStore = old })
}

// BeeLlama v0.5.1's lines for a Qwen3.5-9B with its NextN layer, wholly on a
// 3090 (solidPC, 2026-12-16): the second CUDA0 model line is the NextN
// layer's, beside the first, not instead of it.
const beeLoad = `load_tensors:        CUDA0 model buffer size =  5082.94 MiB
load_tensors:    CUDA_Host model buffer size =   545.62 MiB
load_tensors:        CUDA0 model buffer size =     4.12 MiB
llama_kv_cache_kvarn:      CUDA0 KVarN buffer size =   228.00 MiB
sched_reserve:      CUDA0 compute buffer size =   274.31 MiB
`

func TestARepeatedBufferLineOnALlamaCppRunnerIsAdded(t *testing.T) {
	installFork(t)
	mib := func(f float64) uint64 { return uint64(f * 1024 * 1024) }
	for engine, want := range map[string]uint64{
		"beellama": mib(5082.94) + mib(4.12) + mib(228) + mib(274.31),
		"":         mib(4.12) + mib(228) + mib(274.31), // stock and opencoti: upstream's accounting
	} {
		runner := &llamaServerRunner{launch: llamaServerLaunchConfig{config: LlamaServerConfig{Xollama: &xollama.Config{Engine: engine}}}}
		w := &memoryParsingWriter{inner: io.Discard, runner: runner}
		if _, err := w.Write([]byte(beeLoad)); err != nil {
			t.Fatal(err)
		}
		if runner.memGPU != want {
			t.Errorf("engine %q: GPU = %.2f MiB, want %.2f", engine, float64(runner.memGPU)/(1<<20), float64(want)/(1<<20))
		}
	}
}

// A fork's kvarn3 (3.375 bits) is priced as such, not at upstream's f16:
// 32 blocks x 8 KV heads x 128 dims x 4096 cells x 2 bytes is 256 MiB per
// half at f16, 54 MiB at kvarn3.
func TestAForksCacheIsPricedAtItsOwnBits(t *testing.T) {
	installFork(t, runners.CacheType{Name: "kvarn3", MilliBits: 3375, FlashAttention: true})
	f := loadTestGGUF(t, gguftest.KV{
		"general.architecture": "llama", "llama.block_count": uint32(32), "llama.embedding_length": uint32(4096),
		"llama.attention.head_count": uint32(32), "llama.attention.head_count_kv": uint32(8),
	})
	half := uint64(32 * 8 * 128 * 4096 * 2)
	fork := func(k, v string) LlamaServerConfig {
		return LlamaServerConfig{Xollama: &xollama.Config{Engine: "beellama", KV: &xollama.KV{K: k, V: v}}}
	}
	for _, tc := range []struct {
		name string
		cfg  LlamaServerConfig
		want uint64
	}{
		{"kvarn3 both", fork("kvarn3", "kvarn3"), 2 * (half * 12625 / 16000)},
		{"f16 states nothing saved", fork("f16", "f16"), 0},
		{"a type the record has no size for", fork("q6_0", "q6_0"), 0},
		{"stock llama.cpp", LlamaServerConfig{Xollama: &xollama.Config{KV: &xollama.KV{K: "q8_0", V: "q8_0"}}}, 0},
	} {
		if got := ForkKVSavings(tc.cfg, f, 4096); got != tc.want {
			t.Errorf("%s: saved %d, want %d", tc.name, got, tc.want)
		}
	}
}
