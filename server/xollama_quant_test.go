package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/types/model"
)

// pandorum's omnimergeloop-v6-tb-192k:iq2_xxs (2026-12-11): its config said
// file_type "unknown", its model GGUF general.file_type 29 (IQ2_M). `list`
// and `show` said IQ2_M, `ps` said "unknown".
func TestPsReportsTheModelGGUFsQuantWhereTheConfigSaysUnknown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	stale := engineRunner("loop:iq2", &mockLlm{})
	stale.model.Load().Config = model.ConfigV2{ModelFormat: "gguf", FileType: "unknown"}
	stale.model.Load().metadata = ggufMetadata{KV: map[string]any{"general.file_type": json.Number("29")}}
	stated := engineRunner("plain:q4", &mockLlm{})
	stated.model.Load().Config = model.ConfigV2{ModelFormat: "gguf", FileType: "Q4_K_M"}
	stated.model.Load().metadata = ggufMetadata{KV: map[string]any{"general.file_type": json.Number("29")}}
	s := &Server{sched: &Scheduler{loaded: map[string]*runnerRef{"a": stale, "b": stated}}}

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
		got[m.Name] = m.Details.QuantizationLevel
	}
	if got["loop:iq2"] != "IQ2_M" {
		t.Errorf("loop:iq2 quant = %q, want the GGUF's IQ2_M", got["loop:iq2"])
	}
	if got["plain:q4"] != "Q4_K_M" {
		t.Errorf("plain:q4 quant = %q, want the config's Q4_K_M kept", got["plain:q4"])
	}
}

// A create whose config arrives saying "unknown" (copied FROM a stale tag)
// stores its model GGUF's file type, so re-creating the tag repairs it.
func TestACreateReplacesAStaleUnknownQuantWithTheModelGGUFs(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	var s Server

	_, gguf := createBinFile(t, map[string]any{"general.architecture": "qwen35", "general.file_type": uint32(29)}, nil)
	w := createRequest(t, s.CreateHandler, api.CreateRequest{
		Model:  "stale",
		Files:  map[string]string{"model.gguf": gguf},
		Info:   map[string]any{"quantization_level": "unknown"},
		Stream: &stream,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	m, err := GetModel("stale")
	if err != nil {
		t.Fatal(err)
	}
	if m.Config.FileType != "IQ2_M" {
		t.Fatalf("stored file_type %q, want the model GGUF's IQ2_M", m.Config.FileType)
	}

	w = createRequest(t, s.CreateHandler, api.CreateRequest{
		Model:  "stated",
		Files:  map[string]string{"model.gguf": gguf},
		Info:   map[string]any{"quantization_level": "Q4_K_M"},
		Stream: &stream,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("status %d: %s", w.Code, w.Body.String())
	}
	if m, err = GetModel("stated"); err != nil {
		t.Fatal(err)
	}
	if m.Config.FileType != "Q4_K_M" {
		t.Fatalf("stored file_type %q, want the stated Q4_K_M kept", m.Config.FileType)
	}
}
