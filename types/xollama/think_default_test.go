package xollama

import "testing"

func TestThinkDefaultReadsALevelOrABool(t *testing.T) {
	for in, want := range map[string]any{"xhigh": "xhigh", " low ": "low", "true": true, "false": false} {
		got, ok, err := ParseThinkDefault(in)
		if err != nil || !ok || got != want {
			t.Fatalf("%q: %v %v %v", in, got, ok, err)
		}
	}
	if _, ok, err := ParseThinkDefault(""); ok || err != nil {
		t.Fatal("empty is not stated")
	}
	if _, _, err := ParseThinkDefault("x high"); err == nil {
		t.Fatal("a level with a space was accepted")
	}
	c := &Config{Version: 1, ThinkDefault: "xhigh"}
	if c.IsZero() {
		t.Fatal("a config stating only think_default reads as empty")
	}
	c.ThinkDefault = "x high"
	if c.Validate() == nil {
		t.Fatal("Validate took a bad think_default")
	}
}
