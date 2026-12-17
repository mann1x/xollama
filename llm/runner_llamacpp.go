package llm

// llama.cpp runners (plans/llamacpp-runners.md, `runners` hook): a custom
// runner of protocol llama.cpp is a llama.cpp fork's llama-server. It is
// started by startLlamaServer's stock path, flag for flag what stock gets,
// with three differences made here:
//
//   - its executable, and only its own directory on the library path;
//   - its KV cache types, not stock's, decide what a load may ask for;
//   - a flag xOllama passes that its --help does not list is dropped with a
//     warning when the manifest knows it (the fork predates it), and refuses
//     the load by name when it does not.
//
// Then the operator's defaults for the runner and the model's approved
// settings, before XOLLAMA_ENGINE_ARGS, which stays last.

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/ollama/ollama/ml"
	"github.com/ollama/ollama/runners"
)

// llamaCppLaunch is one load's llama.cpp runner.
type llamaCppLaunch struct {
	name, version string
	exe           string
	backend       string
	build         runners.LlamaCpp
}

// llamaCppRunnerFor returns the llama.cpp runner an engine name names, nil
// for any other engine.
func llamaCppRunnerFor(engineName string, gpus []ml.DeviceInfo) (*llamaCppLaunch, error) {
	m, ok := CustomRunnerManifest(engineName)
	if !ok || m.Protocol != runners.ProtocolLlamaCpp || m.LlamaCpp == nil {
		return nil, nil
	}
	st := CustomRunnerStore()
	in, err := st.Active(engineName)
	if err != nil {
		return nil, fmt.Errorf("model's engine is the llama.cpp runner %q: %w", engineName, err)
	}
	exe, err := in.VerifiedExecutable()
	if err != nil {
		return nil, err
	}
	reg, err := st.LoadRegistry()
	if err != nil {
		return nil, err
	}
	backend, _, _, err := customLaunchPlan(in.Manifest, reg.Enabled(in.Manifest), gpus)
	if err != nil {
		return nil, err
	}
	return &llamaCppLaunch{name: m.Name, version: m.Version, exe: exe, backend: backend, build: *in.Manifest.LlamaCpp}, nil
}

// kvRefusal is requiresEngineExtension for the runner: a type it does not
// list, or a sliding-window ring, is refused by the setting that asked.
func (r *llamaCppLaunch) kvRefusal(kv kvCacheTypes) string {
	for _, f := range []struct{ what, val string }{
		{"kv.k / XOLLAMA_K_CACHE_TYPE", kv.K},
		{"kv.v / XOLLAMA_V_CACHE_TYPE", kv.V},
	} {
		if f.val == "" {
			continue
		}
		if _, ok := r.build.CacheType(f.val); !ok {
			return fmt.Sprintf("%s = %q is not a cache type runner %s %s accepts (it takes: %s)", f.what, f.val, r.name, r.version, strings.Join(r.cacheTypeNames(), ", "))
		}
	}
	if (kv.KSWA != "" || kv.VSWA != "") && !r.build.HasFlag("--cache-type-k-swa") {
		return fmt.Sprintf("kv.k_swa / kv.v_swa need a separate sliding-window cache; runner %s %s has no --cache-type-k-swa", r.name, r.version)
	}
	return ""
}

func (r *llamaCppLaunch) cacheTypeNames() []string {
	out := make([]string, 0, len(r.build.CacheTypes))
	for _, c := range r.build.CacheTypes {
		out = append(out, c.Name)
	}
	return out
}

// needsFlashAttention reports a cache type of the runner that works only with
// flash attention, for a load that turned it off.
func (r *llamaCppLaunch) flashAttentionRefusal(kv kvCacheTypes, args []string) string {
	off := false
	for i, a := range args {
		if (a == "--flash-attn" || a == "-fa") && i+1 < len(args) && args[i+1] == "off" {
			off = true
		}
	}
	if !off {
		return ""
	}
	for _, t := range []string{kv.K, kv.V} {
		if c, ok := r.build.CacheType(t); ok && c.FlashAttention {
			return fmt.Sprintf("cache type %s needs flash attention, which this load turned off (flash_attention / OLLAMA_FLASH_ATTENTION)", t)
		}
	}
	return ""
}

// filterArgs drops what the build cannot take. A flag xOllama passes that the
// build lacks and the manifest records (its probe found stock has it) goes,
// with its value, at Warn; one the manifest does not know refuses the load:
// passing it would fail with "unknown argument", and dropping it blind could
// drop what the load was sized by.
func (r *llamaCppLaunch) filterArgs(args []string) ([]string, error) {
	out := make([]string, 0, len(args))
	var dropped, unknown []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || isNegativeNumber(a) {
			out = append(out, a)
			continue
		}
		name, _, inline := strings.Cut(a, "=")
		if r.build.HasFlag(name) {
			out = append(out, a)
			continue
		}
		takesValue, known := r.build.MissingArity(name)
		if !known {
			unknown = append(unknown, name)
			out = append(out, a)
			continue
		}
		dropped = append(dropped, name)
		if takesValue && !inline && i+1 < len(args) {
			i++
		}
	}
	if len(unknown) > 0 {
		return nil, fmt.Errorf("runner %s %s does not list %s, which xOllama passes for this load; re-probe it (xollama runners add --llama-cpp ... --force) or turn off the setting that adds it",
			r.name, r.version, strings.Join(unknown, ", "))
	}
	if len(dropped) > 0 {
		slog.Warn("llama.cpp runner predates flags xOllama passes; dropped from its command line",
			"runner", r.name, "version", r.version, "flags", dropped)
	}
	return out, nil
}

func isNegativeNumber(s string) bool {
	if len(s) < 2 || s[0] != '-' {
		return false
	}
	for _, c := range s[1:] {
		if (c < '0' || c > '9') && c != '.' {
			return false
		}
	}
	return true
}

// extraArgs are the runner's defaults and the model's settings, checked
// against what the operator approved.
func (r *llamaCppLaunch) extraArgs(settings map[string]string) ([]string, error) {
	out := slices.Clone(r.build.Args)
	names := slices.Collect(maps.Keys(settings))
	sort.Strings(names)
	var errs []error
	for _, name := range names {
		s, ok := r.build.ModelSetting(name)
		if !ok {
			errs = append(errs, fmt.Errorf("runner %s %s has no model setting %q (it has: %s)", r.name, r.version, name, strings.Join(r.settingNames(), ", ")))
			continue
		}
		a, err := s.Args(settings[name])
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, a...)
	}
	return out, errors.Join(errs...)
}

func (r *llamaCppLaunch) settingNames() []string {
	if len(r.build.ModelSettings) == 0 {
		return []string{"none"}
	}
	out := make([]string, 0, len(r.build.ModelSettings))
	for _, s := range r.build.ModelSettings {
		out = append(out, s.Name)
	}
	return out
}

// envs are the load's environment plus the operator's for the runner.
func (r *llamaCppLaunch) envs(base map[string]string) map[string]string {
	out := cloneStringMap(base)
	if out == nil {
		out = map[string]string{}
	}
	maps.Copy(out, r.build.EnvSet)
	return out
}

// sumRepeatedBuffer adds a buffer line repeating a key within one run of
// lines on a llama.cpp runner's load. BeeLlama v0.5.1 logs the NextN layer's
// weights as a second "CUDA0 model buffer size" line after the host's, and
// upstream's per-key overwrite kept the 4 MiB line and lost the 5083 MiB one:
// ps said 584 MB of VRAM for a 5.7 GiB model wholly on the 3090 (2026-12-16).
// Stock llama.cpp and opencoti keep upstream's accounting.
func (s *llamaServerRunner) sumRepeatedBuffer(buffers map[memoryBufferKey]memoryBuffer, key memoryBufferKey, b memoryBuffer, newRun bool) memoryBuffer {
	if newRun || s == nil {
		return b
	}
	m, ok := CustomRunnerManifest(s.launch.config.enginePin())
	if !ok || m.Protocol != runners.ProtocolLlamaCpp {
		return b
	}
	if held, ok := buffers[key]; ok {
		b.bytes += held.bytes
	}
	return b
}
