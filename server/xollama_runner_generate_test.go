package server

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"

	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/ml"
)

// runnerGenerateServer is a server whose scheduler counts its loads, with a
// model "claimed" of the architecture a fake chat-only runner claims.
func runnerGenerateServer(t *testing.T, completion bool) (*Server, *atomic.Int32) {
	t.Helper()
	t.Setenv("OLLAMA_CONTEXT_LENGTH", "4096")
	gin.SetMode(gin.TestMode)
	withArchServed(t, false, "linux")
	withRunner(t, "strata", completion, "lfm3")

	mock := mockRunner{CompletionResponse: llm.CompletionResponse{Done: true, DoneReason: llm.DoneReasonStop}}
	var loads atomic.Int32
	s := &Server{sched: &Scheduler{
		pendingReqCh:    make(chan *LlmRequest, 1),
		finishedReqCh:   make(chan *LlmRequest, 1),
		expiredCh:       make(chan *runnerRef, 1),
		unloadedCh:      make(chan any, 1),
		loaded:          make(map[string]*runnerRef),
		newServerFn:     newMockServer(&mock),
		getGpuFn:        getGpuFn,
		getSystemInfoFn: getSystemInfoFn,
		waitForRecovery: 250 * time.Millisecond,
		loadFn: func(req *LlmRequest, _ ml.SystemInfo, _ []ml.DeviceInfo, _ bool) bool {
			loads.Add(1)
			req.successCh <- &runnerRef{llama: &mock}
			return false
		},
	}}
	go s.sched.Run(t.Context())

	_, digest := createBinFile(t, gguftest.KV{
		"general.architecture":      "lfm3",
		"lfm3.block_count":          uint32(1),
		"lfm3.context_length":       uint32(8192),
		"lfm3.embedding_length":     uint32(64),
		"tokenizer.ggml.tokens":     []string{""},
		"tokenizer.ggml.scores":     []float32{0},
		"tokenizer.ggml.token_type": []int32{0},
	}, []*gguftest.Tensor{
		{Name: "token_embd.weight", Shape: []uint64{1}, WriterTo: bytes.NewReader(make([]byte, 4))},
	})
	if w := createRequest(t, s.CreateHandler, api.CreateRequest{
		Model: "claimed", Files: map[string]string{"file.gguf": digest},
		Template: `{{ .Prompt }}`, Stream: &noStream,
	}); w.Code != http.StatusOK {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	return s, &loads
}

// A generate the runner has no route for is refused before it is scheduled,
// so it never loads (or reloads) the model: G13, 2026-12-25, a raw generate
// to Magnitude with other options reloaded it, and the refusal came after
// the client's 60 s timeout.
func TestAGenerateARunnerCannotServeIsRefusedBeforeItLoads(t *testing.T) {
	s, loads := runnerGenerateServer(t, false)

	for _, raw := range []bool{true, false} {
		w := createRequest(t, s.GenerateHandler, api.GenerateRequest{
			Model: "claimed", Prompt: "hi", Raw: raw, Stream: &noStream,
			Options: map[string]any{"num_ctx": 2048},
		})
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "runner strata 1.0 does not support raw-prompt completion") {
			t.Fatalf("raw=%v: %d %s, want the runner's refusal by name", raw, w.Code, w.Body.String())
		}
	}
	if n := loads.Load(); n != 0 {
		t.Fatalf("the refused generates loaded the model %d times", n)
	}

	// A generate with no prompt only loads the model, which the runner serves.
	if w := createRequest(t, s.GenerateHandler, api.GenerateRequest{Model: "claimed", Stream: &noStream}); w.Code != http.StatusOK {
		t.Fatalf("load: %d %s", w.Code, w.Body.String())
	}
	if n := loads.Load(); n != 1 {
		t.Fatalf("the load request loaded %d times, want 1", n)
	}
}

// A runner with a raw-prompt route serves the generate.
func TestARunnerWithCompletionServesAGenerate(t *testing.T) {
	s, loads := runnerGenerateServer(t, true)
	w := createRequest(t, s.GenerateHandler, api.GenerateRequest{Model: "claimed", Prompt: "hi", Raw: true, Stream: &noStream})
	if w.Code != http.StatusOK || loads.Load() != 1 {
		t.Fatalf("%d %s, loads %d: want it served", w.Code, w.Body.String(), loads.Load())
	}
}

// Embeddings the runner has no route for are refused before they are
// scheduled, on /api/embed and /api/embeddings; a request with no input
// only loads the model and is kept.
func TestEmbeddingsARunnerCannotServeAreRefusedBeforeTheyLoad(t *testing.T) {
	s, loads := runnerGenerateServer(t, false)

	refusals := map[string]*httptest.ResponseRecorder{
		"embed":      createRequest(t, s.EmbedHandler, api.EmbedRequest{Model: "claimed", Input: "hi", Options: map[string]any{"num_ctx": 2048}}),
		"embeddings": createRequest(t, s.EmbeddingsHandler, api.EmbeddingRequest{Model: "claimed", Prompt: "hi", Options: map[string]any{"num_ctx": 2048}}),
	}
	for route, w := range refusals {
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "runner strata 1.0 does not support embeddings") {
			t.Fatalf("%s: %d %s, want the runner's refusal by name", route, w.Code, w.Body.String())
		}
	}
	if n := loads.Load(); n != 0 {
		t.Fatalf("the refused embeddings loaded the model %d times", n)
	}

	if w := createRequest(t, s.EmbedHandler, api.EmbedRequest{Model: "claimed"}); w.Code != http.StatusOK {
		t.Fatalf("load: %d %s", w.Code, w.Body.String())
	}
	if n := loads.Load(); n != 1 {
		t.Fatalf("the load request loaded %d times, want 1", n)
	}
}
