package server

import (
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ollama/ollama/api"
	gguftest "github.com/ollama/ollama/internal/testutil/gguf"
	"github.com/ollama/ollama/types/xollama"
)

func TestACreateChecksTheExpertCountAgainstTheGGUF(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("OLLAMA_MODELS", t.TempDir())
	var s Server
	_, moe := createBinFile(t, gguftest.KV{"test.expert_count": uint32(64), "test.expert_used_count": uint32(4), "test.block_count": uint32(24)}, nil)
	_, dense := createBinFile(t, gguftest.KV{"test.block_count": uint32(24)}, nil)
	for _, tc := range []struct {
		digest string
		e      xollama.Experts
		want   string
	}{
		{moe, xollama.Experts{Count: 8}, ""},
		{moe, xollama.Experts{Add: 60}, ""},
		{moe, xollama.Experts{Count: 65}, "the model has 64"},
		{moe, xollama.Experts{Count: 4}, "changes nothing"},
		{dense, xollama.Experts{Count: 8}, "no routed experts"},
	} {
		e := tc.e
		w := createRequest(t, s.CreateHandler, api.CreateRequest{
			Name:    "experts",
			Files:   map[string]string{"test.gguf": tc.digest},
			Xollama: &xollama.Config{Version: xollama.SchemaVersion, Experts: &e},
			Stream:  &stream,
		})
		if tc.want == "" {
			if w.Code != http.StatusOK {
				t.Errorf("%+v: %d %s", e, w.Code, w.Body.String())
			}
			continue
		}
		if w.Code == http.StatusOK || !strings.Contains(w.Body.String(), tc.want) {
			t.Errorf("%+v: want a refusal naming %q, got %d %s", e, tc.want, w.Code, w.Body.String())
		}
	}
}
