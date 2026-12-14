package llm

import (
	"log/slog"

	"github.com/ollama/ollama/api"
)

// applyDraftDefault gives a stock llama.cpp load the server's default draft
// length (`xollama tweak server --draft-tokens`) when nobody stated one.
//
// The default stands where upstream would have chosen alone: 4 for an
// attached DRAFT layer, and no drafting at all for a head built into the
// weights. A head then drafts at the default, since a stated length is what
// turns it on upstream; 0 leaves an attached drafter unloaded. The arguments
// appendDraftArgs wrote are replaced, so the one rule makes them.
//
// opencoti is left alone: it picks its own drafter and depth, and a server
// default never forces one there (owner, 2026-12-13). A model, PARAMETER or
// request that states a length keeps it on every engine. With no server
// default the arguments are upstream's, untouched.
func applyDraftDefault(args []string, draftType, draftModelPath string, opts api.Options, usedOpencoti bool) []string {
	d := opts.DraftServerDefault
	if usedOpencoti || !opts.DraftUnstated || d == nil || (draftType == "" && draftModelPath == "") {
		return args
	}
	out := withoutDraftArgs(args)
	o := opts
	o.DraftNumPredict = *d
	slog.Info("draft length: the server's default", "tokens", *d, "spec_type", draftType)
	return appendDraftArgs(out, draftType, draftModelPath, o)
}

// withoutDraftArgs drops the arguments appendDraftArgs writes.
func withoutDraftArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--spec-type", "--spec-draft-n-max", "--spec-draft-model":
			i++
		case "--spec-draft-backend-sampling":
		default:
			out = append(out, args[i])
		}
	}
	return out
}
