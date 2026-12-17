package llm

import (
	"bytes"

	"github.com/ollama/ollama/envconfig"
)

// A model with a lightning indexer (qwen4exp: T-Qwen4, Qwen4 A3B) has a
// second KV cache, and the engine logs it under the same component as the
// attention cache:
//
//	llama_kv_cache:      CUDA0 KV buffer size =   160.00 MiB
//	operator(): creating indexer KV cache, size = 8192 cells
//	llama_kv_cache:      CUDA0 KV buffer size =    40.00 MiB
//
// Upstream's reading takes the second line as the first restated and keeps
// 40 MiB: ps was 160 MiB low on opencoti c14 (solidPC, 2026-12-15 logs) and
// 320 MiB low on TernaryNet's llama.cpp (2026-12-16). The marker line says
// the next KV run is the indexer's, kept under a component of its own, so a
// later sizing pass still restates each cache in place (`indexer-kv` hook).
// XOLLAMA_ENGINE=llamacpp keeps upstream's reading.

var indexerKVMarker = []byte("creating indexer KV cache")

const indexerKVComponent = "llama_kv_cache.indexer"

// noteIndexerKV reports whether line announces the indexer's KV cache.
func (w *memoryParsingWriter) noteIndexerKV(line []byte) bool {
	if envconfig.Engine() == "llamacpp" || !bytes.Contains(line, indexerKVMarker) {
		return false
	}
	w.indexerNext = true
	return true
}

// indexerComponent is the component a buffer line is kept under: the
// indexer's own for the KV lines right after the marker.
func (w *memoryParsingWriter) indexerComponent(component, kind string) string {
	if !w.indexerNext {
		return component
	}
	if component == "llama_kv_cache" && kind == "KV" {
		return indexerKVComponent
	}
	w.indexerNext = false
	return component
}
