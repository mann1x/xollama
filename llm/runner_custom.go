package llm

// Custom runners (plans/custom-runners.md, docs/xollama/runners.mdx): a model
// whose engine names an installed runner is started from that runner's
// manifest, behind a shim. The runner listens on a private port; the shim
// listens on the port the llama-server client below talks to and maps each
// llama-server route onto the runner's own route, or answers a route the
// runner does not have with a refusal that names the runner and the job. So
// every runner gets xOllama's whole llama-server client (health, the OpenAI
// chat body and its SSE with reasoning and tool calls, tokenize, embeddings,
// raw completion) through one hook in startLlamaServer, and a later wire
// adapter (a completion served through chat, say) goes in the shim.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/internal/fsowner"
	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// CustomRunnerStore is the server's runners directory (envconfig.RunnersDir),
// one per directory; tests replace it.
var CustomRunnerStore = func() *runners.Store { return runnerStoreFor(envconfig.RunnersDir()) }

var (
	runnerStoresMu sync.Mutex
	runnerStores   = map[string]*runners.Store{}
)

func runnerStoreFor(dir string) *runners.Store {
	runnerStoresMu.Lock()
	defer runnerStoresMu.Unlock()
	if st, ok := runnerStores[dir]; ok {
		return st
	}
	st := runners.NewStore(dir)
	runnerStores[dir] = st
	return st
}

// IsCustomRunner reports whether an engine name names a custom runner rather
// than a built-in engine.
func IsCustomRunner(engineName string) bool {
	return engineName != "" && engineName != xollama.EngineOpencoti && engineName != xollama.EngineLlamaCpp &&
		runners.ValidName(engineName)
}

// CustomRunnerManifest is the active manifest of the custom runner an engine
// name names.
func CustomRunnerManifest(engineName string) (runners.Manifest, bool) {
	if !IsCustomRunner(engineName) {
		return runners.Manifest{}, false
	}
	in, err := CustomRunnerStore().Active(engineName)
	if err != nil {
		return runners.Manifest{}, false
	}
	return in.Manifest, true
}

// RunnerBackend maps a discovered device's library to a manifest backend.
func RunnerBackend(library string) string {
	switch library {
	case "CUDA":
		return runners.BackendCUDA
	case "Vulkan":
		return runners.BackendVulkan
	case "ROCm":
		return runners.BackendHIP
	case "Metal":
		return runners.BackendMetal
	}
	return runners.BackendCPU
}

// customLaunchPlan picks the backend and devices of one load: the backend of
// the GPUs the scheduler gave it, when the runner has it and it is on.
func customLaunchPlan(m runners.Manifest, enabled []string, gpus []ml.DeviceInfo) (backend string, devices []string, envs map[string]string, err error) {
	envs = map[string]string{}
	var lib string
	for _, g := range gpus {
		if lib == "" {
			lib = g.Library
		}
		if g.Library != lib {
			return "", nil, nil, fmt.Errorf("runner %s: a load across two backends (%s and %s) is not supported", m.Name, lib, g.Library)
		}
	}
	backend = RunnerBackend(lib)
	if !slices.Contains(enabled, backend) {
		why := "has no " + backend + " backend"
		if m.HasBackend(backend) {
			why = "has its " + backend + " backend turned off (xollama runners modify " + m.Name + " --enable " + backend + ")"
		}
		return "", nil, nil, fmt.Errorf("runner %s %s, and that is what this load got", m.Name, why)
	}
	if backend == runners.BackendCPU {
		return backend, nil, envs, nil
	}
	// CUDA: the driver's own filter, then the runner numbers what it sees from
	// 0. Other backends: the device's index as discovery found it.
	var filter []string
	for i, g := range gpus {
		id := g.FilterID
		if id == "" {
			id = g.ID
		}
		if backend == runners.BackendCUDA {
			filter = append(filter, id)
			devices = append(devices, strconv.Itoa(i))
		} else {
			devices = append(devices, id)
		}
	}
	switch backend {
	case runners.BackendCUDA:
		envs["CUDA_VISIBLE_DEVICES"] = strings.Join(filter, ",")
	case runners.BackendHIP:
		envs["HIP_VISIBLE_DEVICES"] = strings.Join(devices, ",")
		devices = nil
		for i := range gpus {
			devices = append(devices, strconv.Itoa(i))
		}
	}
	return backend, devices, envs, nil
}

// startCustomRunner starts a custom runner and its shim, and returns the
// runner's process and the shim's port.
func startCustomRunner(launch llamaServerLaunchConfig, engineName string, out io.Writer) (*exec.Cmd, int, error) {
	st := CustomRunnerStore()
	in, err := st.Active(engineName)
	if err != nil {
		return nil, 0, fmt.Errorf("model's engine is the custom runner %q: %w", engineName, err)
	}
	m := in.Manifest
	exe, err := in.VerifiedExecutable()
	if err != nil {
		return nil, 0, err
	}
	reg, err := st.LoadRegistry()
	if err != nil {
		return nil, 0, err
	}
	backend, devices, envs, err := customLaunchPlan(m, reg.Enabled(m), launch.gpus)
	if err != nil {
		return nil, 0, err
	}
	state := st.StateDir(m.Name)
	if err := fsowner.MkdirAll(state, 0o755); err != nil {
		return nil, 0, err
	}
	runnerPort := freePort()
	parallel := launch.numParallel
	if parallel < 1 {
		parallel = 1
	}
	v := runners.Values{
		"model": launch.modelPath, "port": strconv.Itoa(runnerPort), "backend": backend,
		"devices": strings.Join(devices, ","), "parallel": strconv.Itoa(parallel),
		"state": state, "dir": in.Dir,
	}
	if launch.opts.NumCtx > 0 {
		v["num_ctx"] = strconv.Itoa(launch.opts.NumCtx)
	}
	v["mmproj"] = runnerProjector(launch.modelPath, launch.projectors)
	if launch.opts.NumThread > 0 {
		v["threads"] = strconv.Itoa(launch.opts.NumThread)
	}
	if t := runnerDraftTokens(reg.DraftDefaultOf(m), launch.opts); t != "" {
		v["draft_tokens"] = t
	}
	v["lib"] = ml.LibOllamaPath
	if backend == runners.BackendCUDA {
		v["nvrtc"] = payloadNVRTC(ml.LibOllamaPath)
	}
	args := m.Launch.Expand(v)
	cmd := exec.Command(exe, args...)
	cmd.Dir = in.Dir
	cmd.Env = runnerEnv(m, envconfig.Environ(), envs, v)
	if out != nil {
		cmd.Stdout = out
		cmd.Stderr = out
	}
	cmd.SysProcAttr = LlamaServerSysProcAttr

	shim, port, err := startRunnerShim(m, runnerPort, launch.opts.NumCtx, parallel, m.ReasonsInline(launch.modelArch))
	if err != nil {
		return nil, 0, err
	}
	slog.Info("starting custom runner", "runner", m.Name, "version", m.Version, "backend", backend, "devices", devices, "cmd", cmd, "shim_port", port, "runner_port", runnerPort)
	if err := cmd.Start(); err != nil {
		shim.Close()
		return nil, 0, fmt.Errorf("runner %s: %w", m.Name, err)
	}
	if err := AddRunnerToJob(cmd.Process.Pid); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		shim.Close()
		return nil, 0, fmt.Errorf("assign runner %s to the runner job: %w", m.Name, err)
	}
	go closeShimWithProcess(shim, cmd.Process.Pid)
	return cmd, port, nil
}

// payloadNVRTC is the NVRTC library xOllama's own CUDA 13 payload ships, for
// a runner that compiles its kernels at run time ({nvrtc}); "" when absent,
// and the runner then looks for one itself.
func payloadNVRTC(lib string) string {
	return payloadNVRTCOn(lib, runtime.GOOS)
}

// payloadNVRTCOn skips the builtins and NVIDIA's ".alt" variant: the Windows
// payload ships nvrtc64_130_0.alt.dll, which sorts first, but not the
// nvrtc-builtins.alt64_130.dll it opens, so every RustingStrata CUDA load
// on Windows failed with "failed to open nvrtc-builtins.alt64_130.dll"
// (eleven2go, 2026-12-15). nvrtc64_130_0.dll has its builtins beside it.
func payloadNVRTCOn(lib, goos string) string {
	pattern := "libnvrtc.so*"
	if goos == "windows" {
		pattern = "nvrtc64_*.dll"
	}
	matches, _ := filepath.Glob(filepath.Join(lib, "cuda_v13", pattern))
	for _, m := range matches {
		if b := filepath.Base(m); !strings.Contains(b, "builtins") && !strings.Contains(b, ".alt") {
			return m
		}
	}
	return ""
}

// closeShimWithProcess closes the shim once the runner's process is gone. The
// process is waited on by the llama-server runner, so it is polled here.
func closeShimWithProcess(shim *http.Server, pid int) {
	for processAlive(pid) {
		time.Sleep(time.Second)
	}
	shim.Close()
}

// shimRoutes maps the llama-server routes xOllama's client calls to the job
// each one is, and the manifest route serving it.
func shimRoutes(m runners.Manifest) map[string]struct{ job, route string } {
	r := m.Routes
	return map[string]struct{ job, route string }{
		"/health":              {"health", r.Health},
		"/v1/chat/completions": {"chat", r.Chat},
		"/completion":          {"raw-prompt completion (/api/generate, a template xOllama renders)", r.Completion},
		"/v1/embeddings":       {"embeddings", r.Embedding},
		"/tokenize":            {"tokenize", r.Tokenize},
		"/detokenize":          {"detokenize", r.Detokenize},
		"/props":               {"props", r.Props},
		// /api/generate renders its prompt here before /completion, and a
		// chat with shift false counts its prompt here.
		"/apply-template": {"raw-prompt completion (/api/generate) or a chat with shift false (both need its chat template rendered for xOllama)", ""},
		"/v1/systemone":   {"decision scoring (/v1/systemone)", ""},
		"/tts":            {"speech (/tts)", ""},
	}
}

// RunnerNoRoute is the refusal of a job runner m has no route for, by the
// llama-server path xOllama's client calls for it: the shim answers it, and
// the server says it before a request is scheduled (runnerGenerateRefusal).
func RunnerNoRoute(m runners.Manifest, path string) error {
	job := path
	if rt, ok := shimRoutes(m)[path]; ok {
		job = rt.job
	}
	return fmt.Errorf("runner %s %s does not support %s (its runner.json declares no route for it)", m.Name, m.Version, job)
}

// toOpenAIChat turns xOllama's chat body, written in llama-server's dialect,
// into OpenAI's for an openai-chat runner: a positive n_predict becomes
// max_tokens, and a negative seed (llama-server's "random") is dropped, as
// OpenAI takes only seeds from 0. Every other field is passed as it is.
// It reports whether the request asks the template to think.
func toOpenAIChat(r *http.Request) (bool, error) {
	if r.Body == nil {
		return false, nil
	}
	data, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		return false, err
	}
	thinking := false
	var body map[string]json.RawMessage
	if json.Unmarshal(data, &body) == nil {
		thinking = thinkingRequested(body)
		changed := false
		var n float64
		if raw, ok := body["n_predict"]; ok && json.Unmarshal(raw, &n) == nil {
			if _, has := body["max_tokens"]; !has && n > 0 {
				body["max_tokens"] = raw
			}
			delete(body, "n_predict")
			changed = true
		}
		if raw, ok := body["seed"]; ok && json.Unmarshal(raw, &n) == nil && n < 0 {
			delete(body, "seed")
			changed = true
		}
		if changed {
			if out, err := json.Marshal(body); err == nil {
				data = out
			}
		}
	}
	r.Body = io.NopCloser(bytes.NewReader(data))
	r.ContentLength = int64(len(data))
	r.Header.Set("Content-Length", strconv.Itoa(len(data)))
	return thinking, nil
}

// startRunnerShim listens on a free loopback port and forwards to the runner.
// inline is set for a model whose reasoning the runner returns inside content
// (runners.Manifest.ReasonsInline): the shim then splits it (runner_reasoning.go).
func startRunnerShim(m runners.Manifest, runnerPort, numCtx, parallel int, inline bool) (*http.Server, int, error) {
	target := &url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(runnerPort)}
	routes := shimRoutes(m)
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path = routes[pr.In.URL.Path].route
			pr.Out.URL.RawPath = ""
			// The transport then asks for gzip itself and hands the shim the
			// body decompressed, which the reasoning split has to read.
			pr.Out.Header.Del("Accept-Encoding")
		},
		FlushInterval:  -1,
		ModifyResponse: shimModifyResponse,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			// The runner is not up yet, or gone: llama-server's client reads a
			// 503 on /health as "still loading".
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "runner " + m.Name + ": " + err.Error(), "code": 503}})
		},
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rt, known := routes[r.URL.Path]
		switch {
		case known && rt.route != "":
			if r.URL.Path == "/health" && m.Protocol == runners.ProtocolOpenAIChat {
				r = withRunnerHealth(r)
			}
			if r.URL.Path == "/v1/chat/completions" && m.Protocol == runners.ProtocolOpenAIChat {
				thinking, err := toOpenAIChat(r)
				if err != nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": err.Error(), "code": 400}})
					return
				}
				if thinking && inline {
					r = withSplitThinking(r)
				}
			}
			proxy.ServeHTTP(w, r)
		case r.URL.Path == "/props":
			// No props route: what xOllama started it with.
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"default_generation_settings": map[string]any{"n_ctx": numCtx},
				"total_slots":                 parallel,
			})
		default:
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
				"message": RunnerNoRoute(m, r.URL.Path).Error(),
				"code":    http.StatusBadRequest, "type": "invalid_request_error",
			}})
		}
	})
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, 0, err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 30 * time.Second}
	go func() {
		if err := srv.Serve(l); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Warn("custom runner shim stopped", "runner", m.Name, "error", err)
		}
	}()
	return srv, l.Addr().(*net.TCPAddr).Port, nil
}

// runnerProjector is a custom runner's {mmproj}: a vision projector in a file
// of its own. A GGUF that carries its own projector is handed to the engine by
// upstream as both model and projector; a runner gets it once, as {model}, and
// reads the vision tensors from there. Magnitude refuses the same file twice
// ("target and projector must be distinct package components", 0.3.31 and
// 0.3.44 on qwen3.5:2b, Mac mini 2026-12-20), and so would any runner that
// treats the two as separate components. Empty drops "--mmproj" with it.
func runnerProjector(modelPath string, projectors []string) string {
	if len(projectors) == 0 || projectors[0] == modelPath {
		return ""
	}
	return projectors[0]
}
