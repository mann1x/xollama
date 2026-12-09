package cmd

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/ollama/ollama/parser"
)

func writeAdapterHeader(t *testing.T, path, kind string) {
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
	w(uint64(3))
	for _, kv := range [][2]string{{"general.architecture", "qwen35"}, {"general.type", "adapter"}, {"adapter.type", kind}} {
		str(kv[0])
		w(uint32(8))
		str(kv[1])
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A Modelfile whose ADAPTER is a looped-core adapter, by a path relative to
// the Modelfile, gets past upstream's adapter refusal; a LoRA does not.
func TestOnlyALoopedAdapterGetsPastTheAdapterRefusal(t *testing.T) {
	dir := t.TempDir()
	writeAdapterHeader(t, filepath.Join(dir, "loop.gguf"), "looped")
	writeAdapterHeader(t, filepath.Join(dir, "lora.gguf"), "lora")
	modelfile := filepath.Join(dir, "Modelfile")

	for adapter, want := range map[string]bool{"loop.gguf": true, "lora.gguf": false, "missing.gguf": false} {
		mf, err := parser.ParseFile(strings.NewReader("FROM ./model.gguf\nADAPTER ./" + adapter + "\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := loopAdapterLines(mf, modelfile); got != want {
			t.Errorf("ADAPTER %s: %v, want %v", adapter, got, want)
		}
	}
	mf, _ := parser.ParseFile(strings.NewReader("FROM ./model.gguf\n"))
	if loopAdapterLines(mf, modelfile) {
		t.Error("a Modelfile without an ADAPTER counted as a looped one")
	}
}

// The whole create path, not only the first refusal: a GGUF Modelfile with a
// looped ADAPTER reaches the server (here: no server, so a connection error),
// and never upstream's adapter refusal from configFromModelfile, which runs on
// every create. A safetensors import with the same adapter is still refused.
// The first live create on solidPC (2026-12-09) stopped there.
func TestALoopedAdapterCreateReachesTheServer(t *testing.T) {
	t.Setenv("XOLLAMA_HOST", "127.0.0.1:1")
	run := func(t *testing.T, dir, from string) error {
		t.Helper()
		writeAdapterHeader(t, filepath.Join(dir, "loop.gguf"), "looped")
		modelfile := filepath.Join(dir, "Modelfile")
		if err := os.WriteFile(modelfile, []byte("FROM "+from+"\nADAPTER ./loop.gguf\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := &cobra.Command{}
		cmd.Flags().String("file", modelfile, "")
		cmd.Flags().String("quantize", "", "")
		cmd.Flags().String("draft-quantize", "", "")
		cmd.Flags().Bool("force", false, "")
		cmd.SetContext(t.Context())
		return CreateHandler(cmd, []string{"looptest"})
	}

	if err := run(t, t.TempDir(), "base"); errors.Is(err, errAdaptersUnsupported) || err == nil {
		t.Fatalf("GGUF create with a looped adapter: %v, want it to reach the (absent) server", err)
	}

	st := t.TempDir()
	for _, f := range []string{"config.json", "model.safetensors"} {
		body := []byte{}
		if f == "config.json" {
			body = []byte(`{"architectures":["Qwen3ForCausalLM"]}`)
		}
		if err := os.WriteFile(filepath.Join(st, f), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(t, st, st); !errors.Is(err, errAdaptersUnsupported) {
		t.Fatalf("safetensors import with a looped adapter: %v, want %v", err, errAdaptersUnsupported)
	}
}
