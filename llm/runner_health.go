package llm

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strconv"
)

// A custom runner's health route answers 200 when it is ready and 503 (or
// nothing) while it loads (docs/xollama/runners.mdx, "Routes"). The body is
// the runner's own: Magnitude's engine answers {"ready":true,...}. xOllama's
// llama-server client reads llama-server's body, {"status":"ok"}, and took
// any other 200 for an error, so a ready runner timed out its load. For an
// openai-chat runner the shim answers a 200 in llama-server's words; a
// llama-server runner's body is passed as it is.

type runnerHealthKey struct{}

func withRunnerHealth(r *http.Request) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), runnerHealthKey{}, true))
}

// runnerHealthResponse replaces a ready runner's health body with
// llama-server's. Any other status is left for the client to read as before.
func runnerHealthResponse(resp *http.Response) error {
	if resp.Request == nil || resp.Request.Context().Value(runnerHealthKey{}) == nil || resp.StatusCode != http.StatusOK {
		return nil
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	body := []byte(`{"status":"ok"}`)
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	resp.Header.Set("Content-Type", "application/json")
	resp.Header.Del("Content-Encoding")
	return nil
}

// shimModifyResponse is every rewrite the shim makes to a runner's reply.
func shimModifyResponse(resp *http.Response) error {
	if err := runnerHealthResponse(resp); err != nil {
		return err
	}
	return splitThinkingResponse(resp)
}
