package llm

import (
	"strings"
	"testing"

	"github.com/ollama/ollama/fs/gguf"
)

func withSINQServed(t *testing.T, on bool) {
	old := sinqServed
	sinqServed = func() bool { return on }
	t.Cleanup(func() { sinqServed = old })
}

// A SINQ file is told apart by beellama.qk_sinq.version, written without the
// architecture prefix; a plain qwen35 GGUF is not one.
func TestASINQFileIsToldApartByItsDeclaration(t *testing.T) {
	read := func(kv map[string]any) *gguf.Model {
		f, err := gguf.ReadModel(writeAdapter(t, kv), 0)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	if !isSINQ(read(map[string]any{"general.architecture": "qwen35", "beellama.qk_sinq.version": uint32(1)})) {
		t.Error("a SINQ GGUF was not recognised")
	}
	if isSINQ(read(map[string]any{"general.architecture": "qwen35", "general.type": "model"})) {
		t.Error("a plain GGUF read as SINQ")
	}
	if isSINQ(nil) {
		t.Error("no model read as SINQ")
	}
}

func TestASINQModelIsRefusedByNameWhereOpencotiCannotLoadIt(t *testing.T) {
	withSINQServed(t, true)
	for _, ok := range []struct{ arch, split string }{{"qwen35", ""}, {"qwen35", "layer"}} {
		if err := sinqRefusal(true, ok.arch, ok.split, true); err != nil {
			t.Errorf("%+v refused: %v", ok, err)
		}
	}
	if err := sinqRefusal(false, "llama", "row", true); err != nil {
		t.Errorf("a plain model was refused: %v", err)
	}
	if err := sinqRefusal(true, "qwen35", "row", false); err != nil {
		t.Errorf("stock llama.cpp did not keep its own failure: %v", err)
	}
	for name, c := range map[string]struct{ arch, split, want string }{
		"another base": {"llama", "", "qwen35"},
		"row split":    {"qwen35", "row", "split_mode"},
		"tensor split": {"qwen35", "Tensor", "split_mode"},
	} {
		if err := sinqRefusal(true, c.arch, c.split, true); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want a refusal naming %s", name, err, c.want)
		}
	}

	withSINQServed(t, false)
	if err := sinqRefusal(true, "qwen35", "", true); err == nil || !strings.Contains(err.Error(), FeatureSINQ) || !strings.Contains(err.Error(), "SINQ") {
		t.Errorf("a pin without %s: %v, want a refusal naming SINQ and the feature", FeatureSINQ, err)
	}
}
