package llm

import (
	"strconv"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/runners"
)

// runnerDraftTokens is a custom runner's {draft_tokens}: a stated length
// (the model's, a PARAMETER or the request's; 0 is off) always; with none,
// the server's default when the runner's draft_default is "server"; else ""
// and the argument is dropped, leaving the length to the runner.
func runnerDraftTokens(policy string, opts api.Options) string {
	if !opts.DraftUnstated {
		return strconv.Itoa(opts.DraftNumPredict)
	}
	if policy == runners.DraftDefaultServer && opts.DraftServerDefault != nil {
		return strconv.Itoa(*opts.DraftServerDefault)
	}
	return ""
}
