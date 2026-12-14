package server

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// withServerDraftTokens writes a settings file whose defaults hold
// draft.tokens n.
func withServerDraftTokens(t *testing.T, n string) {
	t.Helper()
	p := settingsHome(t)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(`{"defaults":{"version":12,"draft":{"tokens":`+n+`}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	envconfig.ReloadSettings()
	if d := serverDraftTokens(); d == nil {
		t.Fatal("the settings file's draft.tokens was not read")
	}
}

// The server's draft length is not a stated one: the engine is not known
// when the options are merged, and opencoti must keep choosing its own
// drafter (owner, 2026-12-13). It rides along to the load instead.
func TestTheServersDraftLengthIsNotAStatedOne(t *testing.T) {
	withServerDraftTokens(t, "3")
	s := &Server{}
	m := &Model{ShortName: "plain"}

	opts, err := s.modelOptions(m, nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.DraftNumPredict != 0 {
		t.Fatalf("draft_num_predict %d: the server's default was applied as stated, which forces opencoti", opts.DraftNumPredict)
	}
	if !opts.DraftUnstated || opts.DraftServerDefault == nil || *opts.DraftServerDefault != 3 {
		t.Fatalf("the load does not carry the server's default: %+v", opts.DraftDefault)
	}

	// A request that states one keeps it, and carries no default.
	opts, _ = s.modelOptions(m, map[string]any{"draft_num_predict": float64(2)})
	if opts.DraftNumPredict != 2 || opts.DraftUnstated {
		t.Fatalf("a request's length: %d %+v", opts.DraftNumPredict, opts.DraftDefault)
	}

	// So does the model's own draft.tokens.
	two := 2
	own := &Model{ShortName: "own", Xollama: &xollama.Config{Draft: &xollama.Draft{Tokens: &two}}}
	opts, _ = s.modelOptions(own, nil)
	if opts.DraftNumPredict != 2 || opts.DraftUnstated {
		t.Fatalf("the model's own length: %d %+v", opts.DraftNumPredict, opts.DraftDefault)
	}
}

// A server default of 0 is not the model's word: it never turns opencoti's
// drafter off.
func TestAServerDraftLengthOfZeroDoesNotTurnOpencotiOff(t *testing.T) {
	withServerDraftTokens(t, "0")
	if draftTurnedOff(&Model{ShortName: "plain"}) {
		t.Fatal("the server's 0 turned the model's drafter off on opencoti")
	}
	zero := 0
	if !draftTurnedOff(&Model{ShortName: "own", Xollama: &xollama.Config{Draft: &xollama.Draft{Tokens: &zero}}}) {
		t.Fatal("the model's own 0 no longer turns its drafter off")
	}
}

// With no server default and no custom runner the load carries nothing, so
// runners compare and launch as upstream's.
func TestWithNoServerDraftLengthTheOptionsAreUpstreams(t *testing.T) {
	settingsHome(t)
	opts, err := (&Server{}).modelOptions(&Model{ShortName: "plain"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.DraftUnstated || opts.DraftServerDefault != nil {
		t.Fatalf("a server with no default carried %+v", opts.DraftDefault)
	}
}

// A model on a custom runner carries "nobody stated" even without a server
// default: the runner then picks its own length.
func TestAModelOnACustomRunnerCarriesThatNobodyStatedALength(t *testing.T) {
	settingsHome(t)
	withRunner(t, "strata", false)
	m := &Model{ShortName: "r", Xollama: &xollama.Config{Engine: "strata"}}
	opts, err := (&Server{}).modelOptions(m, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !opts.DraftUnstated || opts.DraftServerDefault != nil {
		t.Fatalf("custom runner: %+v", opts.DraftDefault)
	}
}

func TestARunnersDraftDefaultIsSetAndRefusedOnABuiltin(t *testing.T) {
	st := withRunner(t, "strata", false)
	w := runnersPost(t, &Server{}, `{"action":"modify","name":"opencoti","draft_default":"auto"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("a built-in's draft default: %d %s", w.Code, w.Body)
	}
	w = runnersPost(t, &Server{}, `{"action":"modify","name":"strata","draft_default":"sometimes"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("an unknown draft default: %d %s", w.Code, w.Body)
	}
	w = runnersPost(t, &Server{}, `{"action":"modify","name":"strata","draft_default":"auto"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("set: %d %s", w.Code, w.Body)
	}
	reg, _ := st.LoadRegistry()
	if got := reg.Runners["strata"].DraftDefault; got != runners.DraftDefaultAuto {
		t.Fatalf("stored %q", got)
	}
	w = runnersPost(t, &Server{}, `{"action":"modify","name":"strata","draft_default":"manifest"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("drop: %d %s", w.Code, w.Body)
	}
	reg, _ = st.LoadRegistry()
	if _, kept := reg.Runners["strata"]; kept {
		t.Fatalf("the override was not dropped: %+v", reg.Runners["strata"])
	}
}
