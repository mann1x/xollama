package xollama

import (
	"strings"
	"testing"
)

func ptrBool(b bool) *bool { return &b }

func TestTheExpertsBlockIsCheckedOnItsOwn(t *testing.T) {
	ok := []Experts{
		{Count: 12},
		{Add: 4, Norm: "renorm"},
		{Count: 6, Norm: "global:4"},
		{Count: 16, Decay: ptrBool(false)},
		{Count: 16, DecayEnd: 0.3, Threshold: 0.8, LayerStart: 0.25, LayerEnd: 40},
		{Count: 16, LayerStart: 1, LayerEnd: 1},
	}
	for _, e := range ok {
		c := &Config{Version: SchemaVersion, Experts: &e}
		if err := c.Validate(); err != nil {
			t.Errorf("%+v: %v", e, err)
		}
	}
	bad := map[string]Experts{
		"exclusive":               {Count: 8, Add: 2},
		"states no count":         {Norm: "token"},
		"experts states no count": {Threshold: 0.8},
		"unknown":                 {Count: 8, Norm: "softmax"},
		"ALPHA":                   {Count: 8, Norm: "global:5"},
		"ALPHA must":              {Count: 8, Norm: "global:0"},
		"decay_end 0.99":          {Count: 8, DecayEnd: 0.99},
		"nothing to end":          {Count: 8, DecayEnd: 0.5, Decay: ptrBool(false)},
		"threshold 11":            {Count: 8, Threshold: 11},
		"count of 2":              {Count: 1, Threshold: 0.5},
		"whole number":            {Count: 8, LayerEnd: 1.5},
		"is past":                 {Count: 8, LayerStart: 10, LayerEnd: 4},
		"not negative":            {Count: -1},
	}
	for want, e := range bad {
		c := &Config{Version: SchemaVersion, Experts: &e}
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: want an error naming %q, got %v", e, want, err)
		}
	}
	c := &Config{Version: SchemaVersion, Engine: EngineLlamaCpp, Experts: &Experts{Count: 8}}
	if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "opencoti") {
		t.Errorf("llamacpp pin: %v", err)
	}
}

func TestTheExpertsBlockIsCheckedAgainstTheModel(t *testing.T) {
	// 128 experts, top-8, 48 layers.
	for _, tc := range []struct {
		e    Experts
		want string
	}{
		{Experts{Count: 12}, ""},
		{Experts{Add: 120}, ""},
		{Experts{Count: 8, Threshold: 0.8}, ""},
		{Experts{Count: 12, LayerStart: 0.5, LayerEnd: 30}, ""},
		{Experts{Count: 129}, "the model has 128"},
		{Experts{Add: 121}, "129 experts per token"},
		{Experts{Count: 8}, "changes nothing"},
		{Experts{Count: 12, LayerStart: 0.9, LayerEnd: 10}, "is past"},
	} {
		err := tc.e.CheckModel("qwen3moe", 128, 8, 48)
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%+v: want %q, got %v", tc.e, tc.want, err)
		}
	}
	if err := (&Experts{Count: 4}).CheckModel("llama", 0, 0, 32); err == nil || !strings.Contains(err.Error(), "no routed experts") {
		t.Errorf("dense model: %v", err)
	}
}

// An older build would drop the block and run the model's own routing.
func TestTheExpertsBlockRaisesTheSchemaAndIsNoServerDefault(t *testing.T) {
	c := &Config{Experts: &Experts{Count: 12}}
	if v := c.requiredVersion(); v != 14 {
		t.Fatalf("required version %d, want 14", v)
	}
	if c.IsZero() {
		t.Fatal("a config stating experts reads as empty")
	}
	if err := c.ValidateDefaults(); err == nil || !strings.Contains(err.Error(), "not a server default") {
		t.Fatalf("server default: %v", err)
	}
}
