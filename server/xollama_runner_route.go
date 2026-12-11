package server

import (
	"log/slog"
	"slices"
	"sync"

	"github.com/ollama/ollama/discover"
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
	arch := m.metadata.String("general.architecture")
	if arch == "" || engineServesArch(arch) {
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
		var b string
		switch d.Library {
		case "CUDA":
			b = runners.BackendCUDA
		case "Vulkan":
			b = runners.BackendVulkan
		case "ROCm":
			b = runners.BackendHIP
		case "Metal":
			b = runners.BackendMetal
		}
		if b != "" && !slices.Contains(out, b) {
			out = append(out, b)
		}
	}
	return out
}

// runnerChatOnly reports whether a model runs on a custom runner that takes
// chat but no raw prompt: its chats then take the native path (the runner
// renders and parses), whatever template or parser the model carries.
func runnerChatOnly(m *Model) bool {
	if m == nil || m.IsMLX() {
		return false
	}
	cfg := launchXollama(m)
	if cfg == nil || !llm.IsCustomRunner(cfg.Engine) {
		return false
	}
	man, ok := llm.CustomRunnerManifest(cfg.Engine)
	return ok && man.Routes.Chat != "" && man.Routes.Completion == ""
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
