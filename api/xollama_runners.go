package api

import (
	"context"
	"encoding/json"
	"net/http"
)

// XollamaRunnersPath lists the runners (GET) and adds, changes or removes
// one (POST). Writes are answered only from the server's own machine, never
// through a proxy: they install executables. See docs/xollama/runners.mdx.
const XollamaRunnersPath = "/api/xollama/runners"

// RunnerBackend is one backend of a runner. Installed: its files are on the
// server's machine. Enabled: the operator has not turned it off.
type RunnerBackend struct {
	Name      string `json:"name"`
	Installed bool   `json:"installed"`
	Enabled   bool   `json:"enabled"`
	Detail    string `json:"detail,omitempty"`
}

// RunnerInfo describes one runner: a built-in engine (opencoti, llamacpp,
// mlx) or an installed custom one.
type RunnerInfo struct {
	Name     string          `json:"name"`
	Kind     string          `json:"kind"`
	Version  string          `json:"version,omitempty"`
	Versions []string        `json:"versions,omitempty"`
	Protocol string          `json:"protocol,omitempty"`
	Backends []RunnerBackend `json:"backends"`
	// Architectures are the GGUF architectures the runner claims; Claims
	// says whether those claims are on.
	Architectures []string `json:"architectures,omitempty"`
	Claims        bool     `json:"claims"`
	Dir           string   `json:"dir,omitempty"`
	Credit        string   `json:"credit,omitempty"`
	Upstream      string   `json:"upstream,omitempty"`
	// Jobs are what the runner takes: chat, completion, embedding, tokenize.
	Jobs []string `json:"jobs,omitempty"`
	// Broken says why the runner cannot be used, when it cannot.
	Broken string `json:"broken,omitempty"`
	// Reset says what `xollama runners modify --reset` deletes.
	Reset string `json:"reset,omitempty"`
	// Loaded is how many models run on it now.
	Loaded int `json:"loaded,omitempty"`
	// DraftDefault is what a runner taking {draft_tokens} gets when nobody
	// stated a draft length: "server" or "auto". Empty: it takes none.
	DraftDefault string `json:"draft_default,omitempty"`
	// Build and CacheTypes describe a llama.cpp runner's build: its
	// --version line and the KV cache types it takes.
	Build      string   `json:"build,omitempty"`
	CacheTypes []string `json:"cache_types,omitempty"`
}

// RunnersResponse is every runner, built-ins first, plus what a request
// did.
type RunnersResponse struct {
	Dir        string       `json:"dir"`
	Runners    []RunnerInfo `json:"runners"`
	ClaimOrder []string     `json:"claim_order,omitempty"`
	// Done says what a POST did, one line per change.
	Done []string `json:"done,omitempty"`
	// Probe is what a probe action found: a runners.Probe.
	Probe json.RawMessage `json:"probe,omitempty"`
}

// Runner actions.
const (
	RunnerAdd    = "add"
	RunnerModify = "modify"
	RunnerRemove = "remove"
	RunnerUpdate = "update"
	// RunnerProbe asks a llama.cpp build (LlamaCpp) what it is, installing
	// nothing.
	RunnerProbe = "probe"
)

// RunnersRequest changes the runners.
//
// add: Name[@Version] from the release feed, or File (an archive) or Dir on
// the server's machine; Force replaces an installed version.
// modify: Active, Enable, Disable, Claims, ClaimOrder, Reset.
// remove: Name, Version (empty: every version).
// update: Name (empty: every installed runner) to the newest published
// version, pre-releases with Prerelease; Check only reports.
type RunnersRequest struct {
	Action     string   `json:"action"`
	Name       string   `json:"name,omitempty"`
	Version    string   `json:"version,omitempty"`
	File       string   `json:"file,omitempty"`
	Dir        string   `json:"dir,omitempty"`
	Force      bool     `json:"force,omitempty"`
	Prerelease bool     `json:"prerelease,omitempty"`
	Active     string   `json:"active,omitempty"`
	Enable     []string `json:"enable,omitempty"`
	Disable    []string `json:"disable,omitempty"`
	Claims     *bool    `json:"claims,omitempty"`
	ClaimOrder []string `json:"claim_order,omitempty"`
	Reset      bool     `json:"reset,omitempty"`
	Check      bool     `json:"check,omitempty"`
	// DraftDefault sets what the runner gets as a draft length when nobody
	// stated one: "server", "auto", or "manifest" to drop the override.
	DraftDefault string `json:"draft_default,omitempty"`
	// LlamaCpp is a llama.cpp build's llama-server, or the directory holding
	// it, on the server's machine: probe asks it what it is, add installs it
	// as a llama.cpp runner with LlamaCppChoices (a runners.LlamaCppChoices).
	LlamaCpp        string          `json:"llamacpp,omitempty"`
	LlamaCppChoices json.RawMessage `json:"llamacpp_choices,omitempty"`
}

// Runners lists the server's runners.
func (c *Client) Runners(ctx context.Context) (*RunnersResponse, error) {
	var resp RunnersResponse
	if err := c.do(ctx, http.MethodGet, XollamaRunnersPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ChangeRunners sends req to the server's XollamaRunnersPath.
func (c *Client) ChangeRunners(ctx context.Context, req *RunnersRequest) (*RunnersResponse, error) {
	var resp RunnersResponse
	if err := c.do(ctx, http.MethodPost, XollamaRunnersPath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
