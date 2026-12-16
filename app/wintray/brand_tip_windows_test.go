package wintray

import (
	"testing"

	"github.com/ollama/ollama/app/version"
)

func TestTheTrayTipNamesTheVersion(t *testing.T) {
	old := version.Version
	t.Cleanup(func() { version.Version = old })
	for v, want := range map[string]string{
		"0.40.22-xollama.3":  "xOllama v0.40.22-xollama.3",
		"v0.40.22-xollama.3": "xOllama v0.40.22-xollama.3",
		"0.0.0":              "xOllama",
		"":                   "xOllama",
	} {
		version.Version = v
		if got := trayTip(); got != want {
			t.Errorf("version %q: tip %q, want %q", v, got, want)
		}
	}
}
