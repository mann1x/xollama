package server

import (
	"bytes"
	"slices"
	"testing"

	"github.com/ollama/ollama/fs/gguf"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/types/xollama"
)

func f8Model(t *testing.T) *Model {
	t.Helper()
	path, _ := createBinFile(t, gguftest.KV{"general.architecture": "llama"}, []*gguftest.Tensor{
		{Name: "blk.0.ffn_up.weight", Type: gguf.TensorTypeF8E4M3, Shape: []uint64{32}, WriterTo: bytes.NewReader(make([]byte, 32))},
	})
	m := &Model{ModelPath: path, ShortName: "f8"}
	loadTestMetadata(t, m)
	return m
}

// withTypesServed stubs the pin's answer: type 43 unserved unless served.
func withTypesServed(t *testing.T, served bool, goos string) {
	t.Helper()
	oldServes, oldGOOS := engineServesTensorTypes, archGOOS
	engineServesTensorTypes = func(ids []int) []int {
		var out []int
		for _, id := range ids {
			if id == 43 && !served {
				out = append(out, id)
			}
		}
		return out
	}
	archGOOS = goos
	t.Cleanup(func() { engineServesTensorTypes, archGOOS = oldServes, oldGOOS })
}

// bug-4537: an F8_E4M3 GGUF goes to stock llama.cpp while the pin lacks
// type_f8_e4m3_v1; it is read from the file, once.
func TestAnF8ModelGoesToStockUntilTheEngineReadsIt(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "")
	m := f8Model(t)

	withTypesServed(t, false, "linux")
	if got := gapEngine(m, nil); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("engine = %+v, want %q", got, xollama.EngineLlamaCpp)
	}
	if got := launchXollama(m); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("the launch config does not name stock: %+v", got)
	}
	stated := &xollama.Config{Engine: xollama.EngineOpencoti}
	if got := gapEngine(m, stated); got.Engine != xollama.EngineOpencoti {
		t.Fatalf("a stated engine was moved: %q", got.Engine)
	}

	withTypesServed(t, false, "darwin")
	if got := gapEngine(m, nil); got != nil {
		t.Fatalf("macOS ships no stock llama-server, yet the load was moved: %+v", got)
	}

	withTypesServed(t, true, "linux")
	if got := gapEngine(m, nil); got != nil {
		t.Fatalf("the pin reads type 43, yet the load was moved: %+v", got)
	}
}

// opencoti #2995: a mistral3 model with Nemotron-Embed's projector goes to
// stock while the pin lacks arch_nemotron_embed_v1; the key is read exactly,
// not qualified with the projector's architecture.
func TestANemotronEmbedProjectorGoesToStock(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "")
	withTypesServed(t, true, "linux")
	served := false
	old := engineServesProjectorLayout
	engineServesProjectorLayout = func(string) bool { return served }
	t.Cleanup(func() { engineServesProjectorLayout = old })

	m := archModel(t, "mistral3")
	m.projectorMetadata = []ggufMetadata{{KV: map[string]any{
		"general.architecture":           "clip",
		"clip.projector_type":            "pixtral",
		"clip.vision.preproc_image_size": 512,
	}}}
	if got := gapEngine(m, nil); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("engine = %+v, want %q", got, xollama.EngineLlamaCpp)
	}
	served = true
	if got := gapEngine(m, nil); got != nil {
		t.Fatalf("the pin reads the layout, yet the load was moved: %+v", got)
	}
	served = false
	m.projectorMetadata[0].KV["clip.vision.image_resize_algo"] = "bilinear"
	if got := gapEngine(m, nil); got != nil {
		t.Fatalf("a Pixtral projector with its resize algorithm was moved: %+v", got)
	}
}

// llama.cpp b13494's projectors the owner slotted for opencoti r33 go to stock
// while the pin lacks each one's feature: Glimmer 1.5 (images and video),
// DeepSeek V4.1 vision and NemoChonk's OpenCV-bicubic Pixtral mmproj.
func TestTheR33ProjectorsGoToStock(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "")
	withTypesServed(t, true, "linux")
	var asked []string
	served := false
	old := engineServesProjectorLayout
	engineServesProjectorLayout = func(l string) bool { asked = append(asked, l); return served }
	t.Cleanup(func() { engineServesProjectorLayout = old })

	for _, tc := range []struct {
		arch, layout string
		kv           map[string]any
	}{
		{"muse-glimmer", "glimmer-1.5", map[string]any{"clip.vision.projector_type": "muse-glimmer-1.5"}},
		{"deepseek41", "deepseek41-vision", map[string]any{"clip.projector_type": "deepseek41v"}},
		{"nemochonk", "nemochonk-vision", map[string]any{
			"clip.projector_type":            "pixtral",
			"clip.vision.preproc_image_size": 1540,
			"clip.vision.image_resize_algo":  "bicubic_opencv",
		}},
	} {
		t.Run(tc.layout, func(t *testing.T) {
			gapSaid.Clear()
			asked, served = nil, false
			m := archModel(t, tc.arch)
			kv := map[string]any{"general.architecture": "clip"}
			for k, v := range tc.kv {
				kv[k] = v
			}
			m.projectorMetadata = []ggufMetadata{{KV: kv}}
			if got := gapEngine(m, nil); got == nil || got.Engine != xollama.EngineLlamaCpp {
				t.Fatalf("engine = %+v, want %q", got, xollama.EngineLlamaCpp)
			}
			if !slices.Equal(asked, []string{tc.layout}) {
				t.Fatalf("asked the pin about %v, want %q", asked, tc.layout)
			}
			served = true
			if got := gapEngine(m, nil); got != nil {
				t.Fatalf("the pin reads the layout, yet the load was moved: %+v", got)
			}
		})
	}

	// Glimmer 1 keeps its own projector on opencoti.
	asked = nil
	m := archModel(t, "muse-glimmer")
	m.projectorMetadata = []ggufMetadata{{KV: map[string]any{"general.architecture": "clip", "clip.projector_type": "muse-glimmer"}}}
	if got := gapEngine(m, nil); got != nil || len(asked) != 0 {
		t.Fatalf("a Glimmer 1 projector was moved (%+v) or asked about (%v)", got, asked)
	}
}
