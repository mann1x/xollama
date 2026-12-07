package server

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/manifest"
	"github.com/ollama/ollama/types/xollama"
)

// writeLoopedAdapter writes a looped adapter's header as opencoti's converter
// does: general.type adapter, adapter.type looped, looped.* unprefixed.
func writeLoopedAdapter(t *testing.T) string {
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
	w(uint64(5))
	for _, kv := range [][2]string{{"general.architecture", "qwen35"}, {"general.type", "adapter"}, {"adapter.type", "looped"}} {
		str(kv[0])
		w(uint32(8))
		str(kv[1])
	}
	for _, kv := range []struct {
		k string
		v uint32
	}{{"looped.core_start", 24}, {"looped.default_passes", 3}} {
		str(kv.k)
		w(uint32(4))
		w(kv.v)
	}
	path := filepath.Join(t.TempDir(), "sha256-loop")
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// A model whose ADAPTER is a looped-core adapter launches with it as one, at
// the passes its config states; a model without one launches as upstream's.
func TestALoopedAdapterReachesTheLaunch(t *testing.T) {
	path := writeLoopedAdapter(t)
	m := &Model{AdapterPaths: []string{path}, Xollama: &xollama.Config{Version: 12, Loop: &xollama.Loop{Passes: 2}}}
	l := llamaServerConfigForModel(m).LoopAdapter
	if l == nil || l.Path != path || l.Passes != 2 {
		t.Fatalf("launch config loop adapter = %+v", l)
	}
	if l := llamaServerConfigForModel(&Model{}).LoopAdapter; l != nil {
		t.Fatalf("a model without an adapter got %+v", l)
	}
}

// A Modelfile whose ADAPTER is a looped-core adapter creates the model with
// it as the adapter layer, which the load reads; a LoRA keeps upstream's 400.
func TestCreateTakesALoopedAdapterAndRefusesALoRA(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	var s Server

	_, model := createBinFile(t, map[string]any{"general.architecture": "qwen35"}, nil)
	looped := writeLoopedAdapter(t)
	f, err := os.Open(looped)
	if err != nil {
		t.Fatal(err)
	}
	digest, _ := GetSHA256Digest(f)
	f.Close()
	blob, err := manifest.BlobsPath(digest)
	if err != nil {
		t.Fatal(err)
	}
	linkOrCopyTestBlob(t, looped, blob)

	w := createRequest(t, s.CreateHandler, api.CreateRequest{
		Model:    "looped",
		Files:    map[string]string{"model.gguf": model},
		Adapters: map[string]string{"loop-adapter.gguf": digest},
		Stream:   &stream,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	m, err := GetModel("looped")
	if err != nil {
		t.Fatal(err)
	}
	if len(m.AdapterPaths) != 1 || m.AdapterPaths[0] != blob {
		t.Fatalf("adapter paths %v, want the looped adapter's blob", m.AdapterPaths)
	}
	if l := llamaServerConfigForModel(m).LoopAdapter; l == nil || l.Path != blob {
		t.Fatalf("the created model does not launch its looped adapter: %+v", l)
	}

	_, lora := createBinFile(t, map[string]any{"general.type": "adapter", "adapter.type": "lora"}, nil)
	w = createRequest(t, s.CreateHandler, api.CreateRequest{
		Model:    "lora",
		Files:    map[string]string{"model.gguf": model},
		Adapters: map[string]string{"lora.gguf": lora},
		Stream:   &stream,
	})
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), errAdaptersUnsupported.Error()) {
		t.Fatalf("a LoRA: status %d: %s", w.Code, w.Body.String())
	}
}
