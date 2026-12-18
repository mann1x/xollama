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
