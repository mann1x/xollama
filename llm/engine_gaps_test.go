package llm

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
)

// What the pinned opencoti misreads is refused on opencoti by name, and left
// to stock llama.cpp.
func TestWhatTheEngineMisreadsIsRefusedOnOpencoti(t *testing.T) {
	gaps := []engineGap{
		{"f8_e4m3 tensors (type 43)", "type_f8_e4m3_v1"},
		{"a nemotron-embed projector", "arch_nemotron_embed_v1"},
	}
	err := engineGapRefusal(gaps, true)
	if err == nil {
		t.Fatal("no refusal on opencoti")
	}
	for _, want := range []string{"f8_e4m3 tensors (type 43)", "nemotron-embed projector", "type_f8_e4m3_v1", "arch_nemotron_embed_v1", "--engine llamacpp"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q does not name %q", err, want)
		}
	}
	if err := engineGapRefusal(gaps, false); err != nil {
		t.Fatalf("stock llama.cpp reads them, yet: %v", err)
	}
	if err := engineGapRefusal(nil, true); err != nil {
		t.Fatalf("no gap, yet: %v", err)
	}
}

// The projector's own file is read with exact keys: an mmproj's keys already
// carry "clip.", and an F8_E4M3 tensor is found among the model's.
func TestTheGapsAreReadFromTheFiles(t *testing.T) {
	mmproj, _ := writeTestGGUF(t, gguftest.KV{
		"general.architecture":           "clip",
		"clip.projector_type":            "pixtral",
		"clip.vision.preproc_image_size": uint32(512),
	}, nil)
	_, model := writeTestGGUF(t, gguftest.KV{"general.architecture": "mistral3"}, []*gguftest.Tensor{
		{Name: "blk.0.ffn_up.weight", Type: gguf.TensorTypeF8E4M3, Shape: []uint64{32}, WriterTo: bytes.NewReader(make([]byte, 32))},
	})
	gaps := engineGaps(model, []string{mmproj})
	if len(gaps) != 2 || gaps[0].feature != "type_f8_e4m3_v1" || gaps[1].feature != "arch_nemotron_embed_v1" {
		t.Fatalf("gaps = %+v, want F8_E4M3 then the Nemotron-Embed projector (the pin this build ships declares neither)", gaps)
	}
}
