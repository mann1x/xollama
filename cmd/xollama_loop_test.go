package cmd

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
