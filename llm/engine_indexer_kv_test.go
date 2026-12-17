package llm

import (
	"io"
	"testing"
)

// opencoti c14 on a qwen4exp model with its indexer (solidPC 3090,
// 2026-12-15, /srv/ml/runners-r2/q4ab/t/serve-s4-A-1.log): two sizing
// passes, each the attention cache then the indexer's.
const indexerLoad = `load_tensors:        CUDA0 model buffer size = 19861.46 MiB
llama_kv_cache:      CUDA0 KV buffer size =   160.00 MiB
operator(): creating indexer KV cache, size = 8192 cells
llama_kv_cache:      CUDA0 KV buffer size =    40.00 MiB
sched_reserve:      CUDA0 compute buffer size =   171.37 MiB
llama_kv_cache:      CUDA0 KV buffer size =   160.00 MiB
operator(): creating indexer KV cache, size = 8192 cells
llama_kv_cache:      CUDA0 KV buffer size =    40.00 MiB
sched_reserve:      CUDA0 compute buffer size =   171.37 MiB
`

// TernaryNet's llama.cpp on T-Qwen4 (2026-12-16): the recurrent state comes
// between the two caches.
const indexerAfterState = `load_tensors:        CUDA0 model buffer size =  8483.73 MiB
llama_kv_cache:      CUDA0 KV buffer size =   320.00 MiB
llama_memory_recurrent:      CUDA0 RS buffer size =    63.09 MiB
operator(): creating indexer KV cache, size = 16384 cells
llama_kv_cache:      CUDA0 KV buffer size =    80.00 MiB
sched_reserve:      CUDA0 compute buffer size =   318.17 MiB
`

func TestAnIndexersCacheIsCountedBesideTheAttentionCache(t *testing.T) {
	mib := func(f float64) uint64 { return uint64(f * 1024 * 1024) }
	for name, tc := range map[string]struct {
		log      string
		want     uint64
		upstream uint64
	}{
		"opencoti, restated":    {indexerLoad, mib(19861.46) + mib(160) + mib(40) + mib(171.37), mib(19861.46) + mib(40) + mib(171.37)},
		"after recurrent state": {indexerAfterState, mib(8483.73) + mib(320) + mib(63.09) + mib(80) + mib(318.17), mib(8483.73) + mib(63.09) + mib(80) + mib(318.17)},
	} {
		for _, engine := range []string{"", "llamacpp"} {
			t.Setenv("XOLLAMA_ENGINE", engine)
			want := tc.want
			if engine == "llamacpp" {
				want = tc.upstream
			}
			for _, writes := range [][]string{{tc.log}, splitLines(tc.log)} {
				runner := &llamaServerRunner{}
				w := &memoryParsingWriter{inner: io.Discard, runner: runner}
				for _, b := range writes {
					w.Write([]byte(b))
				}
				if runner.memGPU != want {
					t.Errorf("%s, XOLLAMA_ENGINE=%q: GPU = %.2f MiB, want %.2f", name, engine,
						float64(runner.memGPU)/(1<<20), float64(want)/(1<<20))
				}
			}
		}
	}
}
