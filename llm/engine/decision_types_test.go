package engine

import (
	"os"
	"regexp"
	"testing"
)

func TestADecisionTypeNeedsItsFeature(t *testing.T) {
	withPin(t, Pin{Tag: "c14 r30", Features: []string{"systemone_v1"}})
	if ServesDecisionType("nvidia-nemotron-decision") {
		t.Fatal("a pin without decision_nvidia_nemotron_v1 serves nvidia-nemotron-decision")
	}
	if !ServesDecisionType("clef") {
		t.Fatal("a type with no row is the engine's, yet it was refused")
	}
	withPin(t, Pin{Tag: "c14 r31", Features: []string{"systemone_v1", "decision_nvidia_nemotron_v1"}})
	if !ServesDecisionType("nvidia-nemotron-decision") {
		t.Fatal("the pin declares decision_nvidia_nemotron_v1, yet the type is not served")
	}
}

// Every type stock b13269 scores and opencoti's tree lacked (audit
// 2026-12-18) goes to stock on a pin without its feature: under c14 r30 each
// was sent to opencoti and refused by name.
func TestEveryTypeTheEngineLacksIsGated(t *testing.T) {
	withPin(t, Pin{Tag: "c14 r30", Features: []string{"systemone_v1", "clef_score_v1"}})
	for _, d := range []string{"vllm-decision2", "vllm-d3", "granite-switch", "h2o-lightning", "openbmb-minicpm-ocr-jev", "lfm3-d1", "lfm3-d1-omni", "cloudflare-clef-omni"} {
		if ServesDecisionType(d) {
			t.Errorf("%s is served by a pin that declares no %s", d, DecisionTypeFeature(d))
		}
	}
	for _, d := range []string{"openjev", "lev", "kev", "nimble", "laya", "clef", "pplx-decider", "lfm2-d1", "lfm2-d1-omni"} {
		if !ServesDecisionType(d) {
			t.Errorf("%s, which the engine scores, was taken from it", d)
		}
	}
}

// scripts/check-engine-archs.sh reads the table as text, one row per line.
func TestTheSyncCheckCanReadEveryDecisionRow(t *testing.T) {
	src, err := os.ReadFile("decision_types.go")
	if err != nil {
		t.Fatal(err)
	}
	for d, feature := range decisionTypeFeatures {
		row := regexp.MustCompile(`(?m)^\s*"` + regexp.QuoteMeta(d) + `":\s*"` + regexp.QuoteMeta(feature) + `",`)
		if !row.Match(src) {
			t.Errorf("row %q is not written as one line the sync check reads", d)
		}
	}
}

// bug-4537: opencoti r30 reads llama.cpp's F8_E4M3 (type 43) as one of its own
// types; a pin without type_f8_e4m3_v1 does not serve it.
func TestATensorTypeNeedsItsFeature(t *testing.T) {
	withPin(t, Pin{Tag: "c14 r30", Features: []string{"systemone_v1"}})
	if ServesTensorType(43) {
		t.Fatal("a pin without type_f8_e4m3_v1 serves F8_E4M3")
	}
	if got := UnservedTensorTypes([]int{0, 1, 43}); len(got) != 1 || got[0] != 43 {
		t.Fatalf("unserved = %v, want [43]", got)
	}
	withPin(t, Pin{Tag: "c14 r31", Features: []string{"type_f8_e4m3_v1"}})
	if !ServesTensorType(43) || len(UnservedTensorTypes([]int{43})) != 0 {
		t.Fatal("the pin declares type_f8_e4m3_v1, yet F8_E4M3 is not served")
	}
}

// opencoti #2995: Nemotron-Embed's Pixtral mmproj (preproc_image_size, no
// resize algorithm; llama.cpp #30877) is sized by a branch only stock has.
// Pixtral's GDP converter writes both keys with OpenCV's bicubic, which is
// NemoChonk's mmproj (llama.cpp #35028; opencoti r33), and a plain Pixtral
// neither. Glimmer 1.5 and DeepSeek V4.1 vision go by projector type.
func TestTheNemotronEmbedProjectorIsToldApart(t *testing.T) {
	layout := func(kv map[string]string) string {
		return ProjectorLayout(func(k string) string { return kv[k] }, func(k string) bool { _, ok := kv[k]; return ok })
	}
	for want, kv := range map[string]map[string]string{
		"nemotron-embed":    {"clip.projector_type": "pixtral", "clip.vision.preproc_image_size": "512"},
		"nemochonk-vision":  {"clip.projector_type": "pixtral", "clip.vision.preproc_image_size": "1540", "clip.vision.image_resize_algo": "bicubic_opencv"},
		"glimmer-1.5":       {"clip.vision.projector_type": "muse-glimmer-1.5"},
		"deepseek41-vision": {"clip.projector_type": "deepseek41v"},
		"":                  {"clip.projector_type": "muse-glimmer"},
	} {
		if got := layout(kv); got != want {
			t.Errorf("%v: layout %q, want %q", kv, got, want)
		}
	}
	if got := layout(map[string]string{"clip.projector_type": "pixtral"}); got != "" {
		t.Errorf("a plain Pixtral projector is %q", got)
	}
	if got := layout(map[string]string{"clip.vision.projector_type": "pixtral", "clip.vision.preproc_image_size": "512"}); got != "nemotron-embed" {
		t.Errorf("the mixed-modality key is not read: %q", got)
	}
	if got := layout(map[string]string{"clip.projector_type": "idefics3", "clip.vision.preproc_image_size": "512"}); got != "" {
		t.Errorf("another projector type with preproc_image_size is %q", got)
	}

	withPin(t, Pin{Tag: "c14 r31"})
	if ServesProjectorLayout("nemotron-embed") {
		t.Fatal("a pin without arch_nemotron_embed_v1 serves the layout")
	}
	withPin(t, Pin{Tag: "c14 r32", Features: []string{"arch_nemotron_embed_v1"}})
	if !ServesProjectorLayout("nemotron-embed") {
		t.Fatal("the pin declares arch_nemotron_embed_v1, yet the layout is not served")
	}
}
