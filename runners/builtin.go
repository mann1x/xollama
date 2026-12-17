package runners

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/ollama/ollama/api"
	"github.com/ollama/ollama/envconfig"
	"github.com/ollama/ollama/llm/engine"
)

// Kinds of runner.
const (
	KindBuiltin = "builtin"
	KindCustom  = "custom"
)

// Built-in runner names, as `xollama runners` shows them and a model's
// engine setting names them.
const (
	NameOpencoti = "opencoti"
	NameLlamaCpp = "llamacpp"
	NameMLX      = "mlx"
)

// BuiltinVersions are the pinned versions of the native runtimes this binary
// was built with, set by the main package from LLAMA_CPP_VERSION and
// MLX_VERSION.
var BuiltinVersions struct{ LlamaCpp, MLX string }

// Backend and Info are the API's: the CLI reads them without the engine
// packages.
type (
	Backend = api.RunnerBackend
	Info    = api.RunnerInfo
)

// Builtins describes the engines that ship with xOllama, from the pin
// compiled into this binary and the payload in libDir (ml.LibOllamaPath).
func Builtins(libDir string, reg Registry) []Info {
	var out []Info
	if oc, ok := opencotiInfo(libDir, reg); ok {
		out = append(out, oc)
	}
	if runtime.GOOS != "darwin" {
		out = append(out, llamaCppInfo(libDir, reg))
	}
	if mlx, ok := mlxInfo(libDir, reg); ok {
		out = append(out, mlx)
	}
	return out
}

func enabled(reg Registry, runner, backend string) bool {
	return !slices.Contains(reg.Runners[runner].Disabled, backend)
}

func opencotiInfo(libDir string, reg Registry) (Info, bool) {
	pin, err := engine.DefaultPin()
	if err != nil {
		return Info{}, false
	}
	arch, err := engine.PackageArch(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return Info{}, false
	}
	home, _ := os.UserHomeDir()
	exe, findErr := engine.Find(envconfig.Var(engine.EnvPath), engine.DefaultDirs(libDir, home))
	dir := ""
	if findErr == nil {
		dir = filepath.Dir(exe)
	}
	present := func(a engine.Asset) bool {
		if dir == "" {
			return false
		}
		_, err := os.Stat(filepath.Join(dir, filepath.Base(a.Path)))
		return err == nil
	}
	info := Info{
		Name: NameOpencoti, Kind: KindBuiltin, Version: pin.Version, Protocol: string(ProtocolLlamaServer),
		Dir: dir, Claims: true, Upstream: pin.Repo,
		Jobs:  []string{"chat", "completion", "embedding", "tokenize"},
		Reset: "the engine's MoE, drafter and auto-MTP records of every model (records_clear_v1), and the MoE warm-start profiles",
	}
	if findErr != nil {
		info.Broken = findErr.Error()
	}
	info.Backends = append(info.Backends, Backend{Name: BackendCPU, Installed: findErr == nil, Enabled: true})
	add := func(name, detail string, installed bool) {
		info.Backends = append(info.Backends, Backend{Name: name, Installed: installed, Enabled: enabled(reg, NameOpencoti, name), Detail: detail})
	}
	for _, a := range pin.Files(arch) {
		switch {
		case a.Kind == "dso" && strings.HasSuffix(a.Arch, "-vulkan"):
			add(BackendVulkan, "", present(a))
		case a.Kind == "dso" && strings.HasSuffix(a.Arch, "-rocm"):
			add(BackendHIP, "ROCm", present(a))
		case a.Kind == "dso":
			add(BackendCUDA, "CUDA 13, sm "+sassList(pin.CUDASASSOn(arch)), present(a))
		case a.Kind == "dso-cuda12":
			add("cuda12", "legacy CUDA 12, sm "+sassList(pin.CUDA12SASS), present(a))
		}
	}
	if arch == engine.ArchMacOS {
		add(BackendMetal, "", findErr == nil)
	}
	return info, true
}

func sassList(s []int) string {
	var parts []string
	for _, v := range s {
		parts = append(parts, strconv.Itoa(v))
	}
	return strings.Join(parts, " ")
}

// llamaCppDirs maps upstream's backend directories under lib/ollama to a
// backend name.
var llamaCppDirs = []struct{ dir, backend, detail string }{
	{"cuda_v13", BackendCUDA, "CUDA 13"},
	{"cuda_v12", "cuda12", "CUDA 12"},
	{"cuda_jetpack6", BackendCUDA, "JetPack 6"},
	{"rocm", BackendHIP, "ROCm"},
	{"vulkan", BackendVulkan, ""},
}

func llamaCppInfo(libDir string, reg Registry) Info {
	exe := "llama-server"
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	_, err := os.Stat(filepath.Join(libDir, exe))
	info := Info{
		Name: NameLlamaCpp, Kind: KindBuiltin, Version: BuiltinVersions.LlamaCpp, Protocol: string(ProtocolLlamaServer),
		Dir: libDir, Upstream: "https://github.com/ggml-org/llama.cpp",
		Jobs: []string{"chat", "completion", "embedding", "tokenize"},
	}
	if err != nil {
		info.Broken = "no stock llama-server in " + libDir
	}
	info.Backends = append(info.Backends, Backend{Name: BackendCPU, Installed: err == nil, Enabled: true})
	for _, d := range llamaCppDirs {
		matches, _ := filepath.Glob(filepath.Join(libDir, d.dir+"*"))
		var installed bool
		for _, m := range matches {
			if st, err := os.Stat(m); err == nil && st.IsDir() && !strings.HasPrefix(filepath.Base(m), "mlx") {
				installed = true
			}
		}
		if !installed && d.dir != "vulkan" && d.dir != "cuda_v13" {
			continue
		}
		info.Backends = append(info.Backends, Backend{
			Name: d.backend, Installed: installed, Enabled: enabled(reg, NameLlamaCpp, d.backend), Detail: d.detail,
		})
	}
	return info
}

func mlxInfo(libDir string, reg Registry) (Info, bool) {
	matches, _ := filepath.Glob(filepath.Join(libDir, "mlx_*"))
	info := Info{
		Name: NameMLX, Kind: KindBuiltin, Version: shortVersion(BuiltinVersions.MLX),
		Dir: libDir, Upstream: "https://github.com/ml-explore/mlx",
		Jobs: []string{"chat", "completion", "embedding"},
	}
	for _, m := range matches {
		base := filepath.Base(m)
		b := Backend{Installed: true, Detail: strings.TrimPrefix(base, "mlx_")}
		switch {
		case strings.HasPrefix(base, "mlx_cuda"):
			b.Name = BackendCUDA
		case strings.HasPrefix(base, "mlx_metal"):
			b.Name = BackendMetal
		default:
			continue
		}
		if id, err := os.ReadFile(filepath.Join(m, "MLX_ID")); err == nil {
			b.Detail += ", MLX_ID " + shortVersion(strings.TrimSpace(string(id)))
		}
		b.Enabled = enabled(reg, NameMLX, b.Name)
		info.Backends = append(info.Backends, b)
	}
	if len(info.Backends) == 0 {
		return Info{}, false
	}
	return info, true
}

func shortVersion(v string) string {
	if len(v) == 40 || len(v) == 64 {
		return v[:12]
	}
	return v
}

// CustomInfo describes an installed custom runner.
func CustomInfo(s *Store, reg Registry, name string, vers []Installed) Info {
	info := Info{Name: name, Kind: KindCustom, Claims: !reg.Runners[name].NoClaims}
	for _, v := range vers {
		if v.Manifest.Name == name {
			info.Versions = append(info.Versions, v.Manifest.Version)
		}
	}
	in, err := s.Active(name)
	if err != nil {
		info.Broken = err.Error()
		return info
	}
	m := in.Manifest
	info.Version, info.Protocol, info.Dir = m.Version, string(m.Protocol), in.Dir
	info.Architectures, info.Credit, info.Upstream = m.Architectures, m.License.Credit, m.Upstream
	info.Jobs = Jobs(m)
	if l := m.LlamaCpp; l != nil {
		info.Build = l.Version
		for _, c := range l.CacheTypes {
			info.CacheTypes = append(info.CacheTypes, c.Name)
		}
	}
	if m.TakesDraftTokens() {
		info.DraftDefault = reg.DraftDefaultOf(m)
	}
	if len(m.Reset) > 0 {
		info.Reset = strings.ReplaceAll(strings.Join(m.Reset, ", "), "{state}", s.StateDir(name))
	}
	for _, b := range m.Backends {
		info.Backends = append(info.Backends, Backend{Name: b, Installed: true, Enabled: enabled(reg, name, b)})
	}
	return info
}

// Jobs lists what a manifest's routes let xOllama ask of the runner.
func Jobs(m Manifest) []string {
	if m.Protocol == ProtocolLlamaCpp { // llama-server's own routes, all of them
		return []string{"chat", "completion", "embedding", "tokenize"}
	}
	var jobs []string
	for _, j := range []struct{ job, route string }{
		{"chat", m.Routes.Chat},
		{"completion", m.Routes.Completion},
		{"embedding", m.Routes.Embedding},
		{"tokenize", m.Routes.Tokenize},
	} {
		if j.route != "" {
			jobs = append(jobs, j.job)
		}
	}
	return jobs
}

// List is every runner on this machine: the built-ins, then the custom ones.
func List(s *Store, libDir string) ([]Info, error) {
	reg, err := s.LoadRegistry()
	if err != nil {
		return nil, err
	}
	out := Builtins(libDir, reg)
	vers, broken := s.Versions()
	var names []string
	for _, v := range vers {
		if !slices.Contains(names, v.Manifest.Name) {
			names = append(names, v.Manifest.Name)
		}
	}
	for _, n := range names {
		out = append(out, CustomInfo(s, reg, n, vers))
	}
	for k, err := range broken {
		out = append(out, Info{Name: k, Kind: KindCustom, Broken: err.Error()})
	}
	return out, nil
}
