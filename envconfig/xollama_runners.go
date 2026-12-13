package envconfig

import (
	"os"
	"path/filepath"
)

// RunnersDir is where custom runners are installed (XOLLAMA_RUNNERS), by
// default ~/.ollama/runners of the account the server runs as. Only the
// server reads it: `xollama runners` writes through /api/xollama/runners.
func RunnersDir() string {
	if s := Var("XOLLAMA_RUNNERS"); s != "" {
		return s
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "xollama-runners")
	}
	return filepath.Join(home, ".ollama", "runners")
}
