package engine

import "testing"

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
