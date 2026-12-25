package server

import (
	"log/slog"
	"slices"
	"sync"

	"github.com/ollama/ollama/discover"
	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/llm"
	"github.com/ollama/ollama/llm/engine"
	"github.com/ollama/ollama/runners"
	"github.com/ollama/ollama/types/xollama"
)

// runnerClaimSaid logs each model's claim once.
var runnerClaimSaid sync.Map

// runnerClaim sends a model whose architecture the pinned opencoti does not
// serve to the custom runner that claims it, ahead of stock llama.cpp
// (owner, 2026-12-11: per model first, then per architecture). An engine the
// model states, a decision model's engine, and an architecture opencoti
// serves are kept. The claim order is the operator's (xollama runners modify
// --claim-order).
func runnerClaim(m *Model, cfg *xollama.Config) *xollama.Config {
	if m == nil || m.IsMLX() || (cfg != nil && cfg.Engine != "") {
		return cfg
	}
	// In memory first: most models end here.
	arch := m.metadata.String("general.architecture")
	if arch == "" {
		return cfg
	}
	if engineServesArch(arch) {
		return typeClaim(m, cfg)
	}
	// Off means off: XOLLAMA_ENGINE=llamacpp is the vanilla A/B.
	if envconfig.Var(engine.EnvSelector) == xollama.EngineLlamaCpp || runnerStore().Empty() {
		return cfg
	}
	in, ok := runnerStore().Claimant(arch, usableRunnerBackends())
	if !ok {
		return cfg
	}
	out := xollama.Config{}
	if cfg != nil {
		out = *cfg
	}
	out.Engine = in.Manifest.Name
	if _, said := runnerClaimSaid.LoadOrStore(m.ShortName+"\x00"+in.Manifest.Name, true); !said {
		slog.Warn("model is served by a custom runner: the pinned opencoti engine does not serve its architecture",
			"model", m.ShortName, "architecture", arch, "runner", in.Manifest.Name, "version", in.Manifest.Version,
			"until_engine_declares", engine.ArchFeature(arch))
	}
	return &out
}

// usableRunnerBackends are the backends of the devices the last discovery
// found, without running one. Before any discovery (nil) every backend
// counts: the load then refuses by name if the runner cannot use the GPUs it
// gets.
func usableRunnerBackends() []string {
	devs := discover.KnownDevices()
	if devs == nil {
		return []string{runners.BackendCPU, runners.BackendCUDA, runners.BackendVulkan, runners.BackendHIP, runners.BackendMetal}
	}
	out := []string{runners.BackendCPU}
	for _, d := range devs {
		if b := llm.RunnerBackend(d.Library); !slices.Contains(out, b) {
			out = append(out, b)
		}
	}
	return out
}

// runnerChatMode is the chat path a model on a custom runner takes, when the
// runner decides it: a runner with chat but no raw prompt renders and parses
// itself (native), one with a raw prompt but no chat takes xOllama's
// rendering. ok is false otherwise, and xOllama's own rule applies.
func runnerChatMode(m *Model) (mode chatExecutionMode, ok bool) {
	// Every chat and generate asks; the store answers from memory.
	if m == nil || m.IsMLX() || runnerStore().Empty() {
		return 0, false
	}
	cfg := launchXollama(m)
	if cfg == nil || !llm.IsCustomRunner(cfg.Engine) {
		return 0, false
	}
	man, found := llm.CustomRunnerManifest(cfg.Engine)
	switch {
	case !found:
		return 0, false
	case man.Routes.Chat != "" && man.Routes.Completion == "":
		return chatExecutionModeNative, true
	case man.Routes.Chat == "" && man.Routes.Completion != "":
		return chatExecutionModeRendered, true
	}
	return 0, false
}

// runnerChatOnly reports whether a model runs on a custom runner that takes
// chat but no raw prompt.
func runnerChatOnly(m *Model) bool {
	mode, ok := runnerChatMode(m)
	return ok && mode == chatExecutionModeNative
}

// runnerGenerateRefusal refuses a generate whose model runs on a custom
// runner without a raw-prompt route, before it is scheduled: every generate
// with a prompt ends at the runner's /completion, which the shim refuses.
// Refused only after the load, a request whose options differed from the
// loaded model's reloaded it first, and Magnitude's minute-long load outlived
// a client's 60 s timeout before the refusal came (G13, 2026-12-25). A
// generate with no prompt only loads the model and is kept.
func runnerGenerateRefusal(m *Model, prompt string) error {
	if prompt == "" {
		return nil
	}
	return runnerRouteRefusal(m, "/completion", func(r runners.Routes) string { return r.Completion })
}

// runnerEmbedRefusal is the same for an embedding request with input, on a
// runner without an embedding route (/api/embed, /api/embeddings and the
// OpenAI route through them).
func runnerEmbedRefusal(m *Model, hasInput bool) error {
	if !hasInput {
		return nil
	}
	return runnerRouteRefusal(m, "/v1/embeddings", func(r runners.Routes) string { return r.Embedding })
}

// runnerEmbedRefusalByName looks the model up only when a runner is
// installed: /api/embeddings schedules by name. A model it cannot find is
// left to the scheduler's own error.
func (s *Server) runnerEmbedRefusalByName(name, runner string, hasInput bool) error {
	if !hasInput || runnerStore().Empty() {
		return nil
	}
	if m, err := s.getExistingModelForRunner(name, runner); err == nil {
		return runnerEmbedRefusal(m, true)
	}
	return nil
}

// runnerRouteRefusal is the shim's refusal of the job at path, said before
// scheduling, when m runs on a custom runner whose manifest has no route for it.
func runnerRouteRefusal(m *Model, path string, route func(runners.Routes) string) error {
	if m == nil || m.IsMLX() || runnerStore().Empty() {
		return nil
	}
	cfg := launchXollama(m)
	if cfg == nil || !llm.IsCustomRunner(cfg.Engine) {
		return nil
	}
	man, found := llm.CustomRunnerManifest(cfg.Engine)
	if !found || route(man.Routes) != "" {
		return nil
	}
	return llm.RunnerNoRoute(man, path)
}

// psEngine names the engine serving a loaded model for ps: opencoti or a
// custom runner. Empty for stock llama.cpp and MLX, whose runner field
// already says it (and XOLLAMA_ENGINE=llamacpp stays upstream's response).
func psEngine(r llm.LlamaServer) string {
	ei, ok := r.(llm.EngineIntrospector)
	if !ok {
		return ""
	}
	if name := ei.EngineName(); name != xollama.EngineLlamaCpp {
		return name
	}
	return ""
}

func init() {
	runnerInUse = func(s *Server, name string) int {
		if s == nil || s.sched == nil {
			return 0
		}
		s.sched.loadedMu.Lock()
		defer s.sched.loadedMu.Unlock()
		n := 0
		for _, r := range s.sched.loaded {
			if ei, ok := r.llama.(llm.EngineIntrospector); ok && ei.EngineName() == name {
				n++
			}
		}
		return n
	}
}
