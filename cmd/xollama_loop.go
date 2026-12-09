package cmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/parser"
	"github.com/ollama/ollama/progress"
)

// Upstream refuses every Modelfile ADAPTER before reading it ("LoRA adapters
// are no longer supported"). A looped-core adapter is not a LoRA: the
// `loop-adapter` hook lets a Modelfile whose ADAPTER lines all name one
// through, and uploads it like a DRAFT file (server/xollama_loop.go writes
// the layer, llm/engine_loop.go runs it).

// loopAdapterLines reports whether every ADAPTER line of the Modelfile names a
// looped-core adapter file. filename is the Modelfile's path; a relative
// ADAPTER is read from its directory, as the parser reads it.
func loopAdapterLines(mf *parser.Modelfile, filename string) bool {
	dir := filepath.Dir(filename)
	found := false
	for _, c := range mf.Commands {
		if c.Name != "adapter" {
			continue
		}
		found = true
		path := c.Args
		if rest, ok := strings.CutPrefix(path, "~/"); ok {
			if home, err := os.UserHomeDir(); err == nil {
				path = filepath.Join(home, rest)
			}
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		if !llm.IsLoopAdapterFile(path) {
			return false
		}
	}
	return found
}

// withoutLoopAdapters is the Modelfile safetensorsCreateOptions is asked about.
// That function runs on EVERY create, only to tell a safetensors import apart,
// and its configFromModelfile refuses any ADAPTER line, so a GGUF create with
// a looped-core adapter stopped there with upstream's "LoRA adapters are no
// longer supported" (solidPC, 2026-12-09, the first live create). By this
// point every ADAPTER has been checked as looped (loopAdapterLines), and
// CreateHandler still refuses an adapter on a safetensors import itself.
func withoutLoopAdapters(mf *parser.Modelfile) *parser.Modelfile {
	out := &parser.Modelfile{}
	for _, c := range mf.Commands {
		if c.Name != "adapter" {
			out.Commands = append(out.Commands, c)
		}
	}
	return out
}

// uploadLoopAdapters sends the request's adapter files to the server and
// names them as the create request carries files.
func uploadLoopAdapters(cmd *cobra.Command, client *api.Client, req *api.CreateRequest, p *progress.Progress, local bool) error {
	if len(req.Adapters) == 0 {
		return nil
	}
	names := createRequestFileNames(req.Adapters)
	adapters := make(map[string]string, len(req.Adapters))
	for f, digest := range req.Adapters {
		if _, err := createBlob(cmd, client, f, digest, p, local); err != nil {
			return err
		}
		adapters[names[f]] = digest
	}
	req.Adapters = adapters
	return nil
}
