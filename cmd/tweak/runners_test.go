package tweak

import (
	"testing"

	"github.com/ollama/ollama/types/xollama"
)

// The engine setting takes a custom runner's name, and its clearing words
// still clear (they also match the runner-name pattern).
func TestTheEngineSettingTakesARunnersName(t *testing.T) {
	var f *field
	for i := range fields {
		if fields[i].name == "engine" {
			f = &fields[i]
		}
	}
	c := &xollama.Config{}
	if err := f.set(c, "rustingstrata"); err != nil || c.Engine != "rustingstrata" {
		t.Fatalf("set runner: %q %v", c.Engine, err)
	}
	for _, w := range []string{"unset", "none", "default", "clear"} {
		c.Engine = "rustingstrata"
		if err := f.set(c, w); err != nil || c.Engine != "" {
			t.Fatalf("set %q: %q %v", w, c.Engine, err)
		}
	}
	if err := f.set(c, "Not A Runner"); err == nil {
		t.Fatal("accepted a name no runner can have")
	}
}
