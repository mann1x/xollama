package llm

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ollama/ollama/runners"
)

// An openai-chat runner's health is its status code (docs/xollama/runners.mdx):
// a ready runner whose body is not llama-server's must still read as ready,
// or the load times out (Magnitude's engine answers {"ready":true}).
func TestTheShimReadsARunnersHealthByItsStatus(t *testing.T) {
	status, body := http.StatusOK, `{"model":"m","ready":true}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		io.WriteString(w, body)
	}))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(port)
	health := func(m runners.Manifest) (int, string) {
		shim, shimPort, err := startRunnerShim(m, p, 4096, 1, false)
		if err != nil {
			t.Fatal(err)
		}
		defer shim.Close()
		resp, err := http.Get("http://127.0.0.1:" + strconv.Itoa(shimPort) + "/health")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	m := shimManifest()
	if code, got := health(m); code != 200 || got != `{"status":"ok"}` {
		t.Fatalf("a ready openai-chat runner: %d %s", code, got)
	}

	status, body = http.StatusServiceUnavailable, `{"ready":false}`
	if code, _ := health(m); code != http.StatusServiceUnavailable {
		t.Fatalf("a loading runner: %d, want 503", code)
	}

	m.Protocol = runners.ProtocolLlamaServer
	status, body = http.StatusOK, `{"status":"ok","slots_idle":1}`
	if code, got := health(m); code != 200 || got != body {
		t.Fatalf("a llama-server runner's body changed: %d %s", code, got)
	}
}
