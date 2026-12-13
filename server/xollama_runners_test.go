package server

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/klauspost/compress/zstd"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// runnerSource writes a fake runner's directory.
func runnerSource(t *testing.T, name, version string, completion bool, archs ...string) string {
	t.Helper()
	dir := t.TempDir()
	bin := []byte("#!/bin/sh\n")
	sum := sha256.Sum256(bin)
	m := runners.Manifest{
		Schema: runners.SchemaVersion, Name: name, Version: version, Protocol: runners.ProtocolOpenAIChat,
		License:       runners.License{File: "LICENSE", Credit: "Uses " + name + "."},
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
	return dir
}

// withRunner installs a fake runner claiming archs into a store of its own.
func withRunner(t *testing.T, name string, completion bool, archs ...string) *runners.Store {
	t.Helper()
	st := runners.NewStore(t.TempDir())
	old := llm.CustomRunnerStore
	llm.CustomRunnerStore = func() *runners.Store { return st }
	t.Cleanup(func() { llm.CustomRunnerStore = old })
	if _, err := st.InstallDir(runnerSource(t, name, "1.0", completion, archs...), runners.InstallOptions{}); err != nil {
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
// switch that says off and changes nothing. opencoti, because every platform
// lists it: macOS ships no stock llama-server, so llamacpp is not there.
func TestABuiltinsBackendsAreNotSwitchedYet(t *testing.T) {
	withRunner(t, "strata", false)
	w := runnersPost(t, &Server{}, `{"action":"modify","name":"opencoti","disable":["cuda"]}`)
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
	st.Refresh()
	if mode, ok := runnerChatMode(archModel(t, "lfm3")); !ok || mode != chatExecutionModeRendered {
		t.Fatalf("mode %v %v, want rendered", mode, ok)
	}
}

type namedEngine struct {
	*mockLlm
	name string
}

func (e *namedEngine) EngineName() string { return e.name }

func (e *namedEngine) EngineDo(context.Context, llm.EngineCall) (*http.Response, error) {
	return nil, errors.New("not here")
}

// ps names the engine serving each model; stock llama.cpp's entry stays
// upstream's (no engine field, the runner says it).
func TestPsNamesTheEngineServingEachModel(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s := &Server{sched: &Scheduler{loaded: map[string]*runnerRef{
		"a": engineRunner("raon:latest", &namedEngine{mockLlm: &mockLlm{}, name: "rustingstrata"}),
		"b": engineRunner("qwen3:8b", &namedEngine{mockLlm: &mockLlm{}, name: "opencoti"}),
		"c": engineRunner("gemma3:4b", &namedEngine{mockLlm: &mockLlm{}, name: "llamacpp"}),
	}}}
	r := gin.New()
	r.GET("/api/ps", s.PsHandler)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/ps", nil))
	var resp api.ProcessResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, m := range resp.Models {
		got[m.Name] = m.Engine
	}
	if got["raon:latest"] != "rustingstrata" || got["qwen3:8b"] != "opencoti" || got["gemma3:4b"] != "" {
		t.Fatalf("engines %v", got)
	}
	if strings.Contains(w.Body.String(), `"engine":"llamacpp"`) {
		t.Fatal("stock llama.cpp got an engine field: upstream's response changed")
	}
}

// runnerArchive packs a runner directory as a release archive.
func runnerArchive(t *testing.T, dir string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw, _ := zstd.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		b, _ := os.ReadFile(filepath.Join(dir, e.Name()))
		tw.WriteHeader(&tar.Header{Name: e.Name(), Mode: 0o755, Size: int64(len(b)), Typeflag: tar.TypeReg})
		tw.Write(b)
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

// update moves an installed runner to the newest published version, beside
// the old one, and moves a chosen version with it; --check only says so.
func TestUpdateMovesARunnerToItsNewestRelease(t *testing.T) {
	st := withRunner(t, "strata", false)
	if _, err := st.InstallDir(runnerSource(t, "other", "2.0", false), runners.InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	// The operator chose 1.0: update moves the choice.
	st.Update(func(r *runners.Registry) error {
		r.Runners = map[string]runners.Choice{"strata": {Active: "1.0"}}
		return nil
	})
	archive := runnerArchive(t, runnerSource(t, "strata", "1.1", false))
	asset := runners.AssetName("strata", "1.1", runners.HostPlatform())
	sum := sha256.Sum256(archive)
	mux := http.NewServeMux()
	mux.HandleFunc("/releases", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"tag_name":"runner-strata-1.1"},{"tag_name":"runner-strata-1.0"},{"tag_name":"runner-strata-1.2-rc1","prerelease":true},{"tag_name":"v0.40.21-xollama.4"}]`)
	})
	mux.HandleFunc("/dl/runner-strata-1.1/sha256sum.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s  %s\n", hex.EncodeToString(sum[:]), asset)
	})
	mux.HandleFunc("/dl/runner-strata-1.1/"+asset, func(w http.ResponseWriter, r *http.Request) { w.Write(archive) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	oldFeed := runnerFeed
	runnerFeed = func() runners.Feed { return runners.Feed{API: srv.URL + "/releases", Download: srv.URL + "/dl"} }
	t.Cleanup(func() { runnerFeed = oldFeed })

	w := runnersPost(t, &Server{}, `{"action":"update","check":true}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "1.1 is available") || !strings.Contains(w.Body.String(), "publishes no other") {
		t.Fatalf("check: %d %s", w.Code, w.Body.String())
	}
	if in, _ := st.Active("strata"); in.Manifest.Version != "1.0" {
		t.Fatal("--check installed something")
	}
	w = runnersPost(t, &Server{}, `{"action":"update","name":"strata"}`)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "1.1; new loads use 1.1") || !strings.Contains(w.Body.String(), "Uses strata.") {
		t.Fatalf("update: %d %s", w.Code, w.Body.String())
	}
	if in, _ := st.Active("strata"); in.Manifest.Version != "1.1" {
		t.Fatalf("active %s, want 1.1", in.Manifest.Version)
	}
	if vers, _ := st.Versions(); len(vers) != 3 {
		t.Fatalf("the old version was not kept: %d versions", len(vers))
	}
	if w := runnersPost(t, &Server{}, `{"action":"update","name":"strata"}`); !strings.Contains(w.Body.String(), "up to date") {
		t.Fatalf("again: %s", w.Body.String())
	}
}
