package envconfig

import (
	"os"
	"strings"
)

// CommandVar is Var for a variable that holds a shell command, such as
// OLLAMA_DIFF or OLLAMA_EDITOR: the XOLLAMA_ spelling first, then the OLLAMA_
// one, with surrounding spaces trimmed and quotes kept. Var strips quotes from
// both ends, which turns `nvim -c 'DiffviewOpen main...HEAD'` into a command
// with an unclosed quote. The settings file is not consulted: it holds server
// settings, and these are read by the CLI.
func CommandVar(key string) string {
	if x := XollamaKey(key); x != "" {
		if v := strings.TrimSpace(os.Getenv(x)); v != "" {
			return v
		}
	}
	return strings.TrimSpace(os.Getenv(key))
}
