package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/runners"
)

// llama.cpp runners (plans/llamacpp-runners.md): the server probes the build,
// since it is the one that will start it, and installs it with the operator's
// answers (xollama runners add --llama-cpp).

// probeLlamaCpp answers a probe action: what the build at path says, with the
// flags xOllama's own llama-server has and it lacks.
func probeLlamaCpp(ctx context.Context, path string) (json.RawMessage, int, error) {
	if path == "" {
		return nil, http.StatusBadRequest, errors.New("probe needs llamacpp: the path of a llama-server, or of its directory")
	}
	if !filepath.IsAbs(path) {
		return nil, http.StatusBadRequest, fmt.Errorf("%s: the path must be absolute", path)
	}
	p, err := runners.ProbeLlamaServer(ctx, path)
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	stock := stockHelp(ctx)
	m, err := runners.LlamaCppManifest(p, stock, runners.LlamaCppChoices{Name: "probe", License: "-"})
	if err != nil {
		return nil, http.StatusBadRequest, err
	}
	out, err := json.Marshal(runners.ProbeReport{
		Probe: p, Missing: m.LlamaCpp.Missing, CacheTypes: m.LlamaCpp.CacheTypes,
		RunnerVersion: m.Version, Added: runners.AddedFlags(p.Help, stock),
	})
	return out, http.StatusOK, err
}

func stockHelp(ctx context.Context) *runners.Help {
	exe, err := llm.FindLlamaServer()
	if err != nil {
		return nil
	}
	return runners.StockHelp(ctx, exe)
}

func (s *Server) installLlamaCpp(ctx context.Context, req api.RunnersRequest, opts runners.InstallOptions) (runners.Installed, error) {
	if !filepath.IsAbs(req.LlamaCpp) {
		return runners.Installed{}, fmt.Errorf("%s: the path must be absolute", req.LlamaCpp)
	}
	var c runners.LlamaCppChoices
	if len(req.LlamaCppChoices) > 0 {
		if err := json.Unmarshal(req.LlamaCppChoices, &c); err != nil {
			return runners.Installed{}, fmt.Errorf("llamacpp_choices: %w", err)
		}
	}
	if c.Name == "" {
		c.Name = req.Name
	}
	if c.Version == "" {
		c.Version = req.Version
	}
	if c.License != "" && !filepath.IsAbs(c.License) {
		return runners.Installed{}, fmt.Errorf("%s: the licence's path must be absolute", c.License)
	}
	p, err := runners.ProbeLlamaServer(ctx, req.LlamaCpp)
	if err != nil {
		return runners.Installed{}, err
	}
	m, err := runners.LlamaCppManifest(p, stockHelp(ctx), c)
	if err != nil {
		return runners.Installed{}, err
	}
	return runnerStore().InstallLlamaCpp(p, m, c.License, opts)
}
