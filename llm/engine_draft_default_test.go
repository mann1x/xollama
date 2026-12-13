package llm

import (
	"slices"
	"strings"
	"testing"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/runners"
)

func draftOpts(n int, unstated bool, def *int) api.Options {
	o := api.DefaultOptions()
	o.DraftNumPredict = n
	o.DraftUnstated = unstated
	o.DraftServerDefault = def
	return o
}

func ptr(n int) *int { return &n }

// The server's default length is what stock llama.cpp drafts at when nobody
// stated one; opencoti never gets it.
func TestTheServersDraftLengthReachesStockLlamaCppOnly(t *testing.T) {
	base := []string{"--model", "m.gguf", "--port", "1"}
	head := draftOpts(0, true, ptr(3))
	wantHead := "--model m.gguf --port 1 --spec-type draft-mtp --spec-draft-n-max 3 --spec-draft-backend-sampling"

	got := applyDraftDefault(appendDraftArgs(slices.Clone(base), draftTypeMTP, "", head), draftTypeMTP, "", head, false)
	if strings.Join(got, " ") != wantHead {
		t.Fatalf("a built-in head on stock: %v", got)
	}
	got = applyDraftDefault(appendDraftArgs(slices.Clone(base), draftTypeMTP, "", head), draftTypeMTP, "", head, true)
	if strings.Join(got, " ") != strings.Join(base, " ") {
		t.Fatalf("opencoti got the server's length: %v", got)
	}

	// An attached drafter: the default replaces upstream's 4, and 0 leaves
	// it unloaded.
	att := draftOpts(4, true, ptr(2))
	got = applyDraftDefault(appendDraftArgs(slices.Clone(base), "", "d.gguf", att), "", "d.gguf", att, false)
	if strings.Join(got, " ") != "--model m.gguf --port 1 --spec-draft-n-max 2 --spec-draft-model d.gguf" {
		t.Fatalf("an attached drafter: %v", got)
	}
	off := draftOpts(4, true, ptr(0))
	got = applyDraftDefault(appendDraftArgs(slices.Clone(base), "", "d.gguf", off), "", "d.gguf", off, false)
	if strings.Join(got, " ") != strings.Join(base, " ") {
		t.Fatalf("a default of 0: %v", got)
	}
}

// A stated length, no server default, or no drafter: the arguments are
// upstream's, untouched.
func TestWithoutTheServersDraftLengthTheArgumentsAreUpstreams(t *testing.T) {
	base := []string{"--model", "m.gguf"}
	for name, o := range map[string]api.Options{
		"stated":     draftOpts(5, false, ptr(3)),
		"no default": draftOpts(4, true, nil),
		"nothing":    draftOpts(4, false, nil),
	} {
		up := appendDraftArgs(slices.Clone(base), "", "d.gguf", o)
		if got := applyDraftDefault(slices.Clone(up), "", "d.gguf", o, false); !slices.Equal(got, up) {
			t.Fatalf("%s: %v, want upstream's %v", name, got, up)
		}
	}
	o := draftOpts(0, true, ptr(3))
	if got := applyDraftDefault(slices.Clone(base), "", "", o, false); !slices.Equal(got, base) {
		t.Fatalf("a model with no drafter got draft arguments: %v", got)
	}
}

func TestACustomRunnersDraftTokens(t *testing.T) {
	for _, c := range []struct {
		name, policy string
		o            api.Options
		want         string
	}{
		{"stated", runners.DraftDefaultAuto, draftOpts(2, false, nil), "2"},
		{"stated off", runners.DraftDefaultServer, draftOpts(0, false, ptr(3)), "0"},
		{"server default", runners.DraftDefaultServer, draftOpts(0, true, ptr(3)), "3"},
		{"auto ignores the default", runners.DraftDefaultAuto, draftOpts(0, true, ptr(3)), ""},
		{"no default", runners.DraftDefaultServer, draftOpts(0, true, nil), ""},
	} {
		if got := runnerDraftTokens(c.policy, c.o); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// "" drops the placeholder and the flag before it.
	l := runners.Launch{Args: []string{"-m", "{model}", "--draft", "{draft_tokens}"}}
	if got := l.Expand(runners.Values{"model": "x"}); !slices.Equal(got, []string{"-m", "x"}) {
		t.Fatalf("an empty draft length: %v", got)
	}
}
