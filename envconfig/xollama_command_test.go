package envconfig

import "testing"

func TestCommandVarKeepsQuotes(t *testing.T) {
	t.Setenv("OLLAMA_DIFF", " nvim -c 'DiffviewOpen main...HEAD' ")
	t.Setenv("XOLLAMA_DIFF", "")
	if got := CommandVar("OLLAMA_DIFF"); got != "nvim -c 'DiffviewOpen main...HEAD'" {
		t.Fatalf("CommandVar = %q", got)
	}
	t.Setenv("XOLLAMA_DIFF", "vimdiff")
	if got := CommandVar("OLLAMA_DIFF"); got != "vimdiff" {
		t.Fatalf("the XOLLAMA_ spelling did not win: %q", got)
	}
}
