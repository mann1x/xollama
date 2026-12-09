package llm

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ollama/ollama/format"
	"github.com/ollama/ollama/types/xollama"
)

// writeAdapter writes a GGUF holding only these keys, unprefixed, the way
// opencoti's convert-looped-adapter.py writes them (gguftest would prefix
// the looped.* keys with the architecture).
func writeAdapter(t *testing.T, kv map[string]any) string {
	t.Helper()
	var b bytes.Buffer
	w := func(v any) {
		if err := binary.Write(&b, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	str := func(s string) { w(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	w(uint32(3))
	w(uint64(0))
	w(uint64(len(kv)))
	keys := make([]string, 0, len(kv))
	for k := range kv {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		str(k)
		switch v := kv[k].(type) {
		case string:
			w(uint32(8))
			str(v)
		case uint32:
			w(uint32(4))
			w(v)
		default:
			t.Fatalf("type %T", v)
		}
	}
	path := filepath.Join(t.TempDir(), "adapter.gguf")
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func loopedAdapterFile(t *testing.T) string {
	return writeAdapter(t, map[string]any{
		"general.architecture":  "qwen35",
		"general.type":          "adapter",
		"adapter.type":          "looped",
		"looped.core_start":     uint32(24),
		"looped.core_end":       uint32(40),
		"looped.default_passes": uint32(3),
	})
}

// A looped adapter is told apart from a LoRA by its header, and takes the
// adapter's own pass count unless the model states one.
func TestALoopedAdapterIsToldApartByItsHeader(t *testing.T) {
	lora := writeAdapter(t, map[string]any{"general.architecture": "qwen35", "general.type": "adapter", "adapter.type": "lora"})
	looped := loopedAdapterFile(t)

	if l := NewLoopAdapter([]string{lora}, nil); l != nil {
		t.Fatalf("a LoRA read as a looped adapter: %+v", l)
	}
	l := NewLoopAdapter([]string{lora, looped}, nil)
	if l == nil || l.Path != looped || l.Passes != 3 || l.CoreStart != 24 || l.CoreEnd != 40 {
		t.Fatalf("looped adapter = %+v", l)
	}
	omega := 0.0
	l = NewLoopAdapter([]string{looped}, &xollama.Config{Loop: &xollama.Loop{Passes: 2, CDOmega: &omega, CDRef: "first"}})
	if l.Passes != 2 || l.CDOmega == nil || *l.CDOmega != 0 || l.CDRef != "first" {
		t.Fatalf("the model's settings were not taken: %+v", l)
	}
	cfg := LlamaServerConfig{LoopAdapter: l}
	if !cfg.isLoopAdapter(looped) || cfg.isLoopAdapter(lora) {
		t.Fatal("isLoopAdapter does not pick the looped adapter alone")
	}
}

// The adapter published as Looped-Qwen3.8-27B, when it is on this host.
func TestTheRealLoopedAdapterIsRead(t *testing.T) {
	path := "/srv/dev-disk-by-uuid-f8b1803e-334f-4f4b-af3b-f802bb6883c5/backup_models/scratch-looped/looped-v3.1-nomtp.gguf"
	if _, err := os.Stat(path); err != nil {
		t.Skip("no looped adapter on this host")
	}
	l := NewLoopAdapter([]string{path}, nil)
	if l == nil || l.Passes != 3 || l.CoreStart != 24 || l.CoreEnd != 40 || l.Bytes == 0 {
		t.Fatalf("looped adapter = %+v", l)
	}
}

func TestALoopedAdapterLaunchesOnlyAsOne(t *testing.T) {
	served := true
	old := loopAdapterServed
	loopAdapterServed = func() bool { return served }
	t.Cleanup(func() { loopAdapterServed = old })

	omega := 0.15
	l := &LoopAdapter{Path: "/blobs/sha256-loop", Passes: 3, CDOmega: &omega, CDRef: "prev", CoreStart: 24, CoreEnd: 40}

	args, err := appendLoopAdapterArgs([]string{"--model", "m"}, l, "qwen35", true)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(args, " "), "--model m --loop-adapter /blobs/sha256-loop --loop-passes 3 --loop-cd-omega 0.15 --loop-cd-ref prev"; got != want {
		t.Errorf("argv %q, want %q", got, want)
	}
	if args, err := appendLoopAdapterArgs([]string{"x"}, nil, "llama", false); err != nil || len(args) != 1 {
		t.Errorf("no adapter changed the argv: %v %v", args, err)
	}

	for name, run := range map[string]func() error{
		"stock llama.cpp": func() error { _, err := appendLoopAdapterArgs(nil, l, "qwen35", false); return err },
		"another base":    func() error { _, err := appendLoopAdapterArgs(nil, l, "llama", true); return err },
		"no feature": func() error {
			served = false
			defer func() { served = true }()
			_, err := appendLoopAdapterArgs(nil, l, "qwen35", true)
			return err
		},
	} {
		if err := run(); err == nil {
			t.Errorf("%s: the load was not refused", name)
		}
	}
}

func TestALoopedAdapterNeedsOpencoti(t *testing.T) {
	if NeedsOpencoti(LlamaServerConfig{LoopAdapter: &LoopAdapter{Passes: 3}}) == "" {
		t.Error("a looped adapter could be placed where only stock llama.cpp runs")
	}
}

// opencoti's doc (looped_qwen.md), Qwen3.8-27B at 16k f16: 1024 MiB of K/V
// at T = 1, 1536 at T = 3 (the 4 full-attention core layers again per extra
// pass), and the recurrent state 25% more per pass (12 of 48 layers).
func TestTheEstimatePricesALoopsExtraPasses(t *testing.T) {
	kv := qwen35KV()
	kv["qwen35.block_count"] = uint32(65) // 64 layers and the NextN block
	kv["qwen35.ssm.conv_kernel"] = uint32(4)
	kv["qwen35.ssm.group_count"] = uint32(16)
	kv["qwen35.ssm.inner_size"] = uint32(6144)
	kv["qwen35.ssm.state_size"] = uint32(128)
	f := loadTestGGUF(t, kv)
	cfg := LlamaServerConfig{Xollama: &xollama.Config{KV: &xollama.KV{K: "f16", V: "f16"}}, DraftOff: true}

	base := PredictOpencotiVRAM("", f, cfg, 16384, 16384, 512, 1, 0)
	if mib(base.KV) != 1024 || base.Loop != 0 {
		t.Fatalf("base: KV %d MiB, loop %d", mib(base.KV), base.Loop)
	}
	cfg.LoopAdapter = &LoopAdapter{Passes: 3, CoreStart: 24, CoreEnd: 40, Bytes: 251 * format.MebiByte}
	looped := PredictOpencotiVRAM("", f, cfg, 16384, 16384, 512, 1, 0)
	want := 251*format.MebiByte + 512*format.MebiByte + base.State/2
	if looped.Loop != want {
		t.Errorf("loop = %d MiB, want %d (the file, 512 MiB of K/V, half the state again)", mib(looped.Loop), mib(want))
	}
	if looped.Total() != base.Total()+looped.Loop {
		t.Error("the loop is not in the total")
	}
	cfg.LoopAdapter.Passes = 1
	if got := PredictOpencotiVRAM("", f, cfg, 16384, 16384, 512, 1, 0).Loop; got != 251*format.MebiByte {
		t.Errorf("one pass costs %d MiB past the file", mib(got)-251)
	}
}
