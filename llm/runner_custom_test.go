package llm

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

func shimManifest() runners.Manifest {
	return runners.Manifest{
		Name: "strata", Version: "1.8.2", Protocol: runners.ProtocolOpenAIChat,
		Backends: []string{runners.BackendCUDA, runners.BackendVulkan},
		Routes: runners.Routes{
			Health: "/healthz", Chat: "/v1/chat/completions", Tokenize: "/tok",
		},
	}
}

// fakeRunner answers on its own port and records each path it was asked.
func fakeRunner(t *testing.T) (int, *[]string) {
	t.Helper()
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path)
		if r.URL.Path == "/v1/chat/completions" {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\n")
			w.(http.Flusher).Flush()
			io.WriteString(w, "data: [DONE]\n\n")
			return
		}
		io.WriteString(w, `{"status":"ok"}`)
	}))
	t.Cleanup(srv.Close)
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(port)
	return p, &seen
}

func TestTheShimMapsRoutesAndRefusesWhatTheRunnerLacks(t *testing.T) {
	port, seen := fakeRunner(t)
	shim, shimPort, err := startRunnerShim(shimManifest(), port, 8192, 2, false)
	if err != nil {
		t.Fatal(err)
	}
	defer shim.Close()
	base := "http://127.0.0.1:" + strconv.Itoa(shimPort)

	for path, want := range map[string]string{"/health": "/healthz", "/tokenize": "/tok"} {
		resp, err := http.Post(base+path, "application/json", strings.NewReader("{}"))
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: %v %v", path, err, resp)
		}
		resp.Body.Close()
		if !slices.Contains(*seen, want) {
			t.Fatalf("%s did not reach %s: %v", path, want, *seen)
		}
	}

	resp, err := http.Post(base+"/v1/chat/completions", "application/json", strings.NewReader(`{"stream":true}`))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), `"content":"hi"`) || !strings.Contains(string(body), "[DONE]") {
		t.Fatalf("stream lost: %q", body)
	}

	// No completion and no embedding route: a refusal naming the runner and
	// the job, in llama-server's error shape, and the runner never asked.
	for _, path := range []string{"/completion", "/v1/embeddings", "/apply-template"} {
		before := len(*seen)
		resp, err := http.Post(base+path, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		msg := extractLlamaServerErrorMessage(b)
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(msg, "runner strata 1.8.2 does not support") {
			t.Fatalf("%s: %d %q", path, resp.StatusCode, b)
		}
		if len(*seen) != before {
			t.Fatalf("%s reached the runner", path)
		}
	}

	// No props route: the window and slots xOllama started it with.
	resp, err = http.Get(base + "/props")
	if err != nil {
		t.Fatal(err)
	}
	var props struct {
		Settings struct {
			NCtx int `json:"n_ctx"`
		} `json:"default_generation_settings"`
		Slots int `json:"total_slots"`
	}
	json.NewDecoder(resp.Body).Decode(&props)
	resp.Body.Close()
	if props.Settings.NCtx != 8192 || props.Slots != 2 {
		t.Fatalf("props %+v", props)
	}
}

// A runner that declares the routes is driven through them: the interface,
// not a refusal (owner, 2026-12-11).
func TestTheShimUsesCompletionAndEmbeddingWhenDeclared(t *testing.T) {
	port, seen := fakeRunner(t)
	m := shimManifest()
	m.Routes.Completion, m.Routes.Embedding = "/raw", "/v1/embed"
	shim, shimPort, err := startRunnerShim(m, port, 4096, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	defer shim.Close()
	for path, want := range map[string]string{"/completion": "/raw", "/v1/embeddings": "/v1/embed"} {
		resp, err := http.Post("http://127.0.0.1:"+strconv.Itoa(shimPort)+path, "application/json", strings.NewReader("{}"))
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: %v %v", path, err, resp)
		}
		resp.Body.Close()
		if !slices.Contains(*seen, want) {
			t.Fatalf("%s did not reach %s", path, want)
		}
	}
}

func TestTheLaunchPlanFollowsTheLoadsGPUs(t *testing.T) {
	m := shimManifest()
	cuda := []ml.DeviceInfo{
		{DeviceID: ml.DeviceID{ID: "GPU-a", Library: "CUDA"}, FilterID: "1"},
		{DeviceID: ml.DeviceID{ID: "GPU-b", Library: "CUDA"}, FilterID: "0"},
	}
	b, devs, envs, err := customLaunchPlan(m, m.Backends, cuda)
	if err != nil || b != runners.BackendCUDA || !slices.Equal(devs, []string{"0", "1"}) || envs["CUDA_VISIBLE_DEVICES"] != "1,0" {
		t.Fatalf("cuda plan %s %v %v %v", b, devs, envs, err)
	}
	vk := []ml.DeviceInfo{{DeviceID: ml.DeviceID{ID: "1", Library: "Vulkan"}}}
	if b, devs, _, err := customLaunchPlan(m, m.Backends, vk); err != nil || b != runners.BackendVulkan || !slices.Equal(devs, []string{"1"}) {
		t.Fatalf("vulkan plan %s %v %v", b, devs, err)
	}
	if _, _, _, err := customLaunchPlan(m, []string{runners.BackendCUDA}, vk); err == nil || !strings.Contains(err.Error(), "turned off") {
		t.Fatalf("a disabled backend: %v", err)
	}
	if _, _, _, err := customLaunchPlan(m, m.Backends, nil); err == nil || !strings.Contains(err.Error(), "no cpu backend") {
		t.Fatalf("a CPU load on a GPU-only runner: %v", err)
	}
	if _, _, _, err := customLaunchPlan(m, m.Backends, append(cuda, vk...)); err == nil {
		t.Fatal("a load across two backends")
	}
}

func TestOnlyACustomRunnersNameIsOne(t *testing.T) {
	for name, want := range map[string]bool{"rustingstrata": true, "opencoti": false, "llamacpp": false, "": false, "mlx": false} {
		if IsCustomRunner(name) != want {
			t.Errorf("IsCustomRunner(%q) = %v", name, !want)
		}
	}
}

// xOllama writes llama-server's dialect; an openai-chat runner reads OpenAI's.
func TestTheShimSpeaksOpenAIToAChatRunner(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = nil
		json.NewDecoder(r.Body).Decode(&got)
		io.WriteString(w, "{}")
	}))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	p, _ := strconv.Atoi(port)
	shim, shimPort, err := startRunnerShim(shimManifest(), p, 4096, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	defer shim.Close()
	post := func(body string) {
		resp, err := http.Post("http://127.0.0.1:"+strconv.Itoa(shimPort)+"/v1/chat/completions", "application/json", strings.NewReader(body))
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%v %v", err, resp)
		}
		resp.Body.Close()
	}
	post(`{"messages":[],"n_predict":320,"seed":-1,"temperature":0}`)
	if got["max_tokens"] != float64(320) || got["seed"] != nil || got["n_predict"] != nil || got["temperature"] != float64(0) {
		t.Fatalf("body %v", got)
	}
	post(`{"messages":[],"n_predict":-1,"seed":7}`)
	if got["max_tokens"] != nil || got["seed"] != float64(7) {
		t.Fatalf("unlimited reply or a real seed changed: %v", got)
	}
}

// A model on a custom runner is never priced, placed or evicted by
// opencoti's rules, even where opencoti would serve it.
func TestACustomRunnerIsNotPricedAsOpencoti(t *testing.T) {
	t.Setenv("XOLLAMA_ENGINE", "opencoti")
	cfg := LlamaServerConfig{Xollama: &xollama.Config{Engine: "rustingstrata"}}
	if wouldUseOpencoti(cfg, nil) {
		t.Fatal("a runner's load was read as opencoti's")
	}
}

func TestARunnerGetsAModelsOwnProjectorOnlyAsTheModel(t *testing.T) {
	m := runners.Launch{Args: []string{"--model", "{model}", "--projector", "{mmproj}", "--port", "{port}"}}
	for _, tc := range []struct {
		name       string
		projectors []string
		want       []string
	}{
		{"no projector", nil, []string{"--model", "/m.gguf", "--port", "1"}},
		{"projector in the model file", []string{"/m.gguf"}, []string{"--model", "/m.gguf", "--port", "1"}},
		{"projector file of its own", []string{"/p.gguf"}, []string{"--model", "/m.gguf", "--projector", "/p.gguf", "--port", "1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := m.Expand(runners.Values{"model": "/m.gguf", "port": "1", "mmproj": runnerProjector("/m.gguf", tc.projectors)})
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
