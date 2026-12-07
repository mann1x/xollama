package xollama

import "testing"

func TestLoopIsValidatedAndRaisesTheSchemaToTwelve(t *testing.T) {
	neg := -0.1
	for name, l := range map[string]*Loop{
		"passes 9":         {Passes: 9},
		"passes -1":        {Passes: -1},
		"negative omega":   {CDOmega: &neg},
		"unknown ref":      {CDRef: "last"},
		"pinned llama.cpp": {Passes: 3},
	} {
		c := &Config{Version: SchemaVersion, Loop: l}
		if name == "pinned llama.cpp" {
			c.Engine = EngineLlamaCpp
		}
		if err := c.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	zero := 0.0
	c := &Config{Version: SchemaVersion, Loop: &Loop{Passes: 3, CDOmega: &zero, CDRef: "first"}}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if v := c.requiredVersion(); v != 12 {
		t.Errorf("a loop block needs v%d, want 12: an older build would run the adapter its own way", v)
	}
	if c.IsZero() {
		t.Error("a config stating loop passes reads as empty")
	}
	if v := (&Config{Version: 1, Loop: &Loop{}}).requiredVersion(); v != SchemaVersionBase {
		t.Errorf("an empty loop block raised the floor to v%d", v)
	}
}
