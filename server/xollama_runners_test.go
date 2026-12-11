package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// withRunner installs a fake runner claiming archs into a store of its own.
func withRunner(t *testing.T, name string, completion bool, archs ...string) *runners.Store {
	t.Helper()
	st := runners.NewStore(t.TempDir())
	old := llm.CustomRunnerStore
	llm.CustomRunnerStore = func() *runners.Store { return st }
	t.Cleanup(func() { llm.CustomRunnerStore = old })

	dir := t.TempDir()
	bin := []byte("#!/bin/sh\n")
	sum := sha256.Sum256(bin)
	m := runners.Manifest{
		Schema: runners.SchemaVersion, Name: name, Version: "1.0", Protocol: runners.ProtocolOpenAIChat,
		License:       runners.License{File: "LICENSE"},
		Files:         []runners.File{{Platform: runners.HostPlatform(), Path: "run", SHA256: hex.EncodeToString(sum[:])}},
		Backends:      []string{runners.BackendCUDA, runners.BackendVulkan, runners.BackendCPU},
		Architectures: archs,
		Launch:        runners.Launch{Args: []string{"{model}", "{port}"}},
		Routes:        runners.Routes{Health: "/health", Chat: "/v1/chat/completions"},
	}
	if completion {
		m.Protocol, m.Routes.Completion = runners.ProtocolLlamaServer, "/completion"
	}
	data, _ := json.Marshal(m)
	os.WriteFile(filepath.Join(dir, runners.ManifestFile), data, 0o644)
	os.WriteFile(filepath.Join(dir, "run"), bin, 0o755)
	os.WriteFile(filepath.Join(dir, "LICENSE"), []byte("licence"), 0o644)
	if _, err := st.InstallDir(dir, runners.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestARunnerClaimsAnArchitectureAheadOfStock(t *testing.T) {
	withArchServed(t, false, "linux")
	withRunner(t, "strata", false, "lfm3")

	m := archModel(t, "lfm3")
	if got := launchXollama(m); got == nil || got.Engine != "strata" {
		t.Fatalf("claimed arch: %+v, want the runner", got)
	}
	// A model's own engine wins, and an architecture opencoti serves stays.
	stated := &xollama.Config{Engine: xollama.EngineLlamaCpp}
	if got := runnerClaim(m, stated); got != stated {
		t.Fatalf("a stated engine was replaced: %+v", got)
	}
	if got := runnerClaim(archModel(t, "lfm2"), nil); got != nil {
		t.Fatalf("an architecture opencoti serves was claimed: %+v", got)
	}
	// Claims off: back to stock.
	runnerStore().Update(func(r *runners.Registry) error {
		r.Runners = map[string]runners.Choice{"strata": {NoClaims: true}}
		return nil
	})
	if got := launchXollama(m); got == nil || got.Engine != xollama.EngineLlamaCpp {
		t.Fatalf("claims off: %+v, want stock", got)
	}
}

func TestAChatOnlyRunnerTakesTheNativeChatPath(t *testing.T) {
	withArchServed(t, false, "linux")
	withRunner(t, "strata", false, "lfm3")
	m := archModel(t, "lfm3")
	// A parser of xOllama's own sends a model down the rendered path, the
	// one a runner without a completion route cannot serve.
	m.Config.Parser = "qwen3"
	if !runnerChatOnly(m) || chatModeForModel(m) != chatExecutionModeNative {
		t.Fatal("a chat-only runner's model was not sent down the native chat path")
	}
}

func TestARunnerWithCompletionKeepsXollamasRendering(t *testing.T) {
	withArchServed(t, false, "linux")
	withRunner(t, "strata", true, "lfm3")
	if runnerChatOnly(archModel(t, "lfm3")) {
		t.Fatal("a runner with a completion route was treated as chat-only")
	}
}

func TestRunnerWritesAreLoopbackOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	withRunner(t, "strata", false)
	s := &Server{}
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, api.XollamaRunnersPath, strings.NewReader(`{"action":"remove","name":"strata"}`))
	c.Request.RemoteAddr = "192.168.1.5:5000"
	s.RunnersHandler(c)
	if w.Code != http.StatusForbidden {
		t.Fatalf("remote write: %d", w.Code)
	}

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, api.XollamaRunnersPath, nil)
	c.Request.RemoteAddr = "192.168.1.5:5000"
	s.RunnersHandler(c)
	var resp api.RunnersResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	found := false
	for _, r := range resp.Runners {
		found = found || r.Name == "strata"
	}
	if w.Code != http.StatusOK || !found {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	c, _ = gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, api.XollamaRunnersPath, strings.NewReader(`{"action":"remove","name":"opencoti"}`))
	c.Request.RemoteAddr = "127.0.0.1:5000"
	s.RunnersHandler(c)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "ships with xOllama") {
		t.Fatalf("removing a built-in: %d %s", w.Code, w.Body.String())
	}
}

// Off means off: with XOLLAMA_ENGINE=llamacpp the vanilla A/B keeps stock,
// a runner installed or not.
func TestNoClaimUnderTheStockEngineSelector(t *testing.T) {
	withArchServed(t, false, "linux")
	withRunner(t, "strata", false, "lfm3")
	t.Setenv("XOLLAMA_ENGINE", xollama.EngineLlamaCpp)
	if got := runnerClaim(archModel(t, "lfm3"), nil); got != nil {
		t.Fatalf("claimed under XOLLAMA_ENGINE=llamacpp: %+v", got)
	}
}

func TestNoRunnerInstalledClaimsNothing(t *testing.T) {
	withArchServed(t, false, "linux")
	st := runners.NewStore(t.TempDir())
	old := llm.CustomRunnerStore
	llm.CustomRunnerStore = func() *runners.Store { return st }
	t.Cleanup(func() { llm.CustomRunnerStore = old })
	if got := runnerClaim(archModel(t, "lfm3"), nil); got != nil {
		t.Fatalf("claimed with no runner: %+v", got)
	}
	if runnerChatOnly(archModel(t, "lfm3")) {
		t.Fatal("chat-only with no runner")
	}
}

func runnersPost(t *testing.T, s *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, api.XollamaRunnersPath, strings.NewReader(body))
	c.Request.RemoteAddr = "127.0.0.1:5000"
	s.RunnersHandler(c)
	return w
}

// A built-in's backend switch is not read by routing yet: refused, never a
// switch that says off and changes nothing.
func TestABuiltinsBackendsAreNotSwitchedYet(t *testing.T) {
	withRunner(t, "strata", false)
	w := runnersPost(t, &Server{}, `{"action":"modify","name":"llamacpp","disable":["vulkan"]}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "not applied yet") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}

// add --force never replaces a version under loaded models.
func TestAForcedAddWaitsForTheRunnersModels(t *testing.T) {
	st := withRunner(t, "strata", false)
	in, err := st.Active("strata")
	if err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	for _, f := range []string{runners.ManifestFile, "run", "LICENSE"} {
		b, _ := os.ReadFile(filepath.Join(in.Dir, f))
		os.WriteFile(filepath.Join(src, f), b, 0o755)
	}
	old := runnerInUse
	runnerInUse = func(*Server, string) int { return 1 }
	t.Cleanup(func() { runnerInUse = old })
	body := `{"action":"add","dir":` + strconvQuote(src) + `,"force":true}`
	if w := runnersPost(t, &Server{}, body); w.Code != http.StatusConflict {
		t.Fatalf("busy: %d %s", w.Code, w.Body.String())
	}
	runnerInUse = func(*Server, string) int { return 0 }
	if w := runnersPost(t, &Server{}, body); w.Code != http.StatusOK {
		t.Fatalf("idle: %d %s", w.Code, w.Body.String())
	}
}

func strconvQuote(s string) string { b, _ := json.Marshal(s); return string(b) }

// A raw-prompt runner without a chat route gets chats xOllama renders.
func TestARawPromptOnlyRunnerTakesXollamasRendering(t *testing.T) {
	withArchServed(t, false, "linux")
	st := withRunner(t, "strata", true, "lfm3")
	in, _ := st.Active("strata")
	data, _ := os.ReadFile(filepath.Join(in.Dir, runners.ManifestFile))
	var m runners.Manifest
	json.Unmarshal(data, &m)
	m.Routes.Chat = ""
	data, _ = json.Marshal(m)
	os.WriteFile(filepath.Join(in.Dir, runners.ManifestFile), data, 0o644)
	if mode, ok := runnerChatMode(archModel(t, "lfm3")); !ok || mode != chatExecutionModeRendered {
		t.Fatalf("mode %v %v, want rendered", mode, ok)
	}
}
