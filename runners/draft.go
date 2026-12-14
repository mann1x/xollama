package runners

import "slices"

// The draft_default values: what a runner taking {draft_tokens} gets when
// nobody stated a draft length.
const (
	// DraftDefaultServer is the server's default length (xollama tweak server
	// --draft-tokens), or nothing when the server has none.
	DraftDefaultServer = "server"
	// DraftDefaultAuto leaves the length to the runner.
	DraftDefaultAuto = "auto"
	// DraftDefaultManifest drops an operator's override (a request value
	// only, never stored).
	DraftDefaultManifest = "manifest"
)

// DraftDefaults are the values a manifest or an override may state.
var DraftDefaults = []string{DraftDefaultServer, DraftDefaultAuto}

// TakesDraftTokens reports whether the runner's launch has a {draft_tokens}.
func (m Manifest) TakesDraftTokens() bool {
	return slices.ContainsFunc(append(slices.Clone(m.Launch.Args), envValues(m.Launch.Env)...), func(s string) bool {
		return slices.Contains(placeholders(s), "draft_tokens")
	})
}

// DraftDefaultOf is the runner's draft_default in force: the operator's
// override, else the manifest's, else "server".
func (r Registry) DraftDefaultOf(m Manifest) string {
	if d := r.Runners[m.Name].DraftDefault; d != "" {
		return d
	}
	if m.DraftDefault != "" {
		return m.DraftDefault
	}
	return DraftDefaultServer
}
