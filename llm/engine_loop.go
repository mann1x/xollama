package llm

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"sync"

	"github.com/ollama/ollama/fs/gguf"
	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/types/xollama"
)

// A looped-core adapter (opencoti row 57.68, patch 0921: Looped-Qwen3.8-27B,
// ManniX-ITA's OmnimergeLoop) is a GGUF with general.type = adapter and
// adapter.type = looped. It is not a LoRA: the engine runs the core layers
// [core_start, core_end) T times with the adapter's workspace in between. A
// Modelfile carries it as its ADAPTER, so it is the model's adapter layer like
// any other; here it is told apart by its header, given --loop-adapter
// instead of upstream's --lora, and refused anywhere it cannot run as one.

// FeatureLoopAdapter is the engine's --loop-adapter / --loop-passes /
// --loop-cd-omega / --loop-cd-ref.
const FeatureLoopAdapter = "loop_adapter_v1"

// LoopAdapter is a model's looped-core adapter as the launch and the
// estimate need it: the file, the settings resolved against the adapter's own
// defaults, and the layers each pass repeats.
type LoopAdapter struct {
	Path string
	// Passes is what the load runs: the model's loop.passes, else the
	// adapter's looped.default_passes.
	Passes int
	// CDOmega and CDRef are the model's own, sent only when stated.
	CDOmega *float64
	CDRef   string
	// CoreStart and CoreEnd are the layers [start, end) each extra pass
	// repeats; Bytes is the adapter file, loaded beside the model.
	CoreStart, CoreEnd int
	Bytes              uint64
}

// loopHeader is what a looped adapter's GGUF says about itself.
type loopHeader struct {
	coreStart, coreEnd, defaultPasses int
	bytes                             uint64
}

var loopHeaders sync.Map // path -> loopHeader, or nil for any other adapter

// readLoopHeader reads an adapter's header once per path: ok is false for an
// adapter that is not a looped one (a LoRA) or cannot be read.
func readLoopHeader(path string) (loopHeader, bool) {
	if v, ok := loopHeaders.Load(path); ok {
		h, looped := v.(loopHeader)
		return h, looped
	}
	h, looped, read := parseLoopHeader(path)
	switch {
	case looped:
		loopHeaders.Store(path, h)
	case read:
		// A file that could not be read is asked again: it may be a blob
		// still being written.
		loopHeaders.Store(path, nil)
	}
	return h, looped
}

func parseLoopHeader(path string) (h loopHeader, looped, read bool) {
	f, err := gguf.Open(path)
	if err != nil {
		return loopHeader{}, false, false
	}
	defer f.Close()
	// The adapter's own keys are written without the architecture prefix, so
	// File.KeyValue (which adds it) cannot find them.
	var adapter, kind string
	for _, kv := range f.KeyValues() {
		switch kv.Key {
		case "general.type":
			adapter = kv.String()
		case "adapter.type":
			kind = kv.String()
		case "looped.core_start":
			h.coreStart = int(kv.Uint())
		case "looped.core_end":
			h.coreEnd = int(kv.Uint())
		case "looped.default_passes":
			h.defaultPasses = int(kv.Uint())
		}
	}
	if adapter != "adapter" || kind != "looped" {
		return loopHeader{}, false, true
	}
	if st, err := os.Stat(path); err == nil {
		h.bytes = uint64(st.Size())
	}
	return h, true, true
}

// NewLoopAdapter returns the model's looped adapter among its adapters, nil
// when it has none. More than one is the first: the engine takes one.
func NewLoopAdapter(adapters []string, cfg *xollama.Config) *LoopAdapter {
	for _, path := range adapters {
		h, ok := readLoopHeader(path)
		if !ok {
			continue
		}
		l := &LoopAdapter{Path: path, Passes: h.defaultPasses, CoreStart: h.coreStart, CoreEnd: h.coreEnd, Bytes: h.bytes}
		if cfg != nil && cfg.Loop != nil {
			if cfg.Loop.Passes > 0 {
				l.Passes = cfg.Loop.Passes
			}
			l.CDOmega = cfg.Loop.CDOmega
			l.CDRef = cfg.Loop.CDRef
		}
		if l.Passes <= 0 {
			l.Passes = 1
		}
		return l
	}
	return nil
}

// isLoopAdapter reports whether path is the config's looped adapter, which
// the launch passes as --loop-adapter, never as --lora.
func (c LlamaServerConfig) isLoopAdapter(path string) bool {
	return c.LoopAdapter != nil && c.LoopAdapter.Path == path
}

// loopAdapterServed is the pin's word; a var for the tests.
var loopAdapterServed = func() bool { return engine.HasPolicy(FeatureLoopAdapter) }

// appendLoopAdapterArgs adds the looped adapter's flags to an opencoti
// launch, and refuses a load that cannot run it as one: on stock llama.cpp
// it would be a LoRA, or nothing; on an engine without the feature, an
// argument error naming nothing.
func appendLoopAdapterArgs(args []string, l *LoopAdapter, arch string, usedOpencoti bool) ([]string, error) {
	if l == nil {
		return args, nil
	}
	if !usedOpencoti {
		return nil, fmt.Errorf("this model's adapter is a looped-core adapter, which only the opencoti engine runs; set %s=opencoti, or remove the ADAPTER", engine.EnvSelector)
	}
	if !loopAdapterServed() {
		build := "the engine this build ships"
		if pin, err := engine.DefaultPin(); err == nil && pin.Tag != "" {
			build = fmt.Sprintf("the engine this build ships (%s)", pin.Tag)
		}
		return nil, fmt.Errorf("this model's adapter is a looped-core adapter, and %s does not declare %s; update xollama", build, FeatureLoopAdapter)
	}
	// The engine's loader refuses any other base; say so before the load.
	if arch != "qwen35" {
		return nil, fmt.Errorf("this model's looped-core adapter needs a qwen35 base, and the model is %q", arch)
	}
	if l.Passes < 1 || l.Passes > xollama.MaxLoopPasses {
		return nil, errors.New("loop passes out of range (1..8)")
	}
	args = append(args, "--loop-adapter", l.Path, "--loop-passes", strconv.Itoa(l.Passes))
	if l.CDOmega != nil {
		args = append(args, "--loop-cd-omega", strconv.FormatFloat(*l.CDOmega, 'f', -1, 64))
	}
	if l.CDRef != "" {
		args = append(args, "--loop-cd-ref", l.CDRef)
	}
	slog.Info("looped-core adapter", "adapter", l.Path, "passes", l.Passes, "core", fmt.Sprintf("%d..%d", l.CoreStart, l.CoreEnd-1))
	return args, nil
}

// loopShare is what the extra passes add, as a share of the cache and of the
// recurrent state: each extra pass keeps its own K/V for the core's
// full-attention layers and its own state for the core's recurrent ones
// (opencoti #2643; measured +256 MiB at 16k f16 and +25% state per pass on
// Qwen3.8-27B, core 4 + 12 of 48 layers). interval is the GGUF's
// full_attention_interval, layers the blocks that keep a cache or state.
func loopShare(l *LoopAdapter, interval, layers int) (kv, state float64) {
	if l == nil || l.Passes <= 1 || layers <= 0 {
		return 0, 0
	}
	var full, recurrent, coreFull, coreRecurrent int
	for i := range layers {
		isFull := interval <= 0 || (i+1)%interval == 0
		inCore := i >= l.CoreStart && i < l.CoreEnd
		switch {
		case isFull:
			full++
			if inCore {
				coreFull++
			}
		default:
			recurrent++
			if inCore {
				coreRecurrent++
			}
		}
	}
	extra := float64(l.Passes - 1)
	if full > 0 {
		kv = extra * float64(coreFull) / float64(full)
	}
	if recurrent > 0 {
		state = extra * float64(coreRecurrent) / float64(recurrent)
	}
	return kv, state
}

// IsLoopAdapterFile reports whether the GGUF at path is a looped-core
// adapter: what create (server/xollama_loop.go) and the CLI accept as an
// ADAPTER, where upstream refuses every adapter.
func IsLoopAdapterFile(path string) bool {
	_, ok := readLoopHeader(path)
	return ok
}
