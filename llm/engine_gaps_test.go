package llm

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/llm/engine"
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
	if !slices.Contains(model.TensorTypes(), gguf.TensorTypeF8E4M3) {
		t.Fatalf("tensor types %v, want F8_E4M3 (type 43) read from the file", model.TensorTypes())
	}
	// What is a gap is the pin's to say (r31 declares type_f8_e4m3_v1, not
	// yet arch_nemotron_embed_v1); what was read is the files'.
	var want []string
	if !engine.ServesTensorType(int(gguf.TensorTypeF8E4M3)) {
		want = append(want, "type_f8_e4m3_v1")
	}
	if !engine.ServesProjectorLayout("nemotron-embed") {
		want = append(want, "arch_nemotron_embed_v1")
	}
	var got []string
	for _, g := range engineGaps(model, []string{mmproj}) {
		got = append(got, g.feature)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("gaps = %v, want %v", got, want)
	}
}
