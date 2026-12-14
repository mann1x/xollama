package api

// DraftDefault carries to the load what upstream's options cannot: that no
// PARAMETER, model config or request stated draft_num_predict, and the
// server's default length for such a load (`xollama tweak server
// --draft-tokens`, defaults.draft.tokens).
//
// The engine is known only at launch, after the options are merged, and the
// default applies only where nobody chose a length and the engine would not
// choose one itself: stock llama.cpp, and a custom runner whose runner.json
// takes {draft_tokens} and whose draft_default is "server". opencoti picks its
// own drafter and depth, and a server default never forces one there (owner,
// 2026-12-13). MLX reads no draft length at all.
//
// It is set only while it can matter: a server default exists, or the model
// runs on a custom runner. Otherwise both fields stay zero, so a server with
// no default compares and launches every runner as upstream does. Never
// serialized.
//
// xollama-hook: draft-default (embedded in Runner)
type DraftDefault struct {
	// DraftUnstated is true when nobody stated a draft length for this load.
	DraftUnstated bool `json:"-"`
	// DraftServerDefault is the server's default length, nil for none. 0
	// means off.
	DraftServerDefault *int `json:"-"`
}
