package runners

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Probe is what a llama.cpp build says about itself.
type Probe struct {
	// Executable is the llama-server probed, as an absolute path.
	Executable string `json:"executable"`
	// Version is its --version line, Semver the version in it when there is
	// one ("0.5.1"), Build its build number.
	Version string `json:"version"`
	Semver  string `json:"semver,omitempty"`
	Build   string `json:"build,omitempty"`
	Commit  string `json:"commit,omitempty"`
	Help    Help   `json:"help"`
	// Devices and Backends are what --list-devices found on this host.
	Devices  []string `json:"devices,omitempty"`
	Backends []string `json:"backends"`
	// Libraries are the shared libraries beside the executable, which an
	// install copies with it.
	Libraries []string `json:"libraries,omitempty"`
	// License is a licence file found beside the build, "" when none.
	License string `json:"license,omitempty"`
}

// probeTimeout bounds each run of the build: --list-devices initialises every
// GPU backend it has.
var probeTimeout = 60 * time.Second

// ProbeLlamaServer runs a llama-server's --version, --help and --list-devices.
// path is the executable or the directory holding it.
func ProbeLlamaServer(ctx context.Context, path string) (Probe, error) {
	exe, err := findLlamaServer(path)
	if err != nil {
		return Probe{}, err
	}
	p := Probe{Executable: exe}
	out, err := runProbe(ctx, exe, "--version")
	if err != nil {
		return Probe{}, fmt.Errorf("%s --version: %w", exe, err)
	}
	p.Version, p.Semver, p.Build, p.Commit = parseVersion(out)
	if p.Version == "" {
		return Probe{}, fmt.Errorf("%s --version printed no version line: not a llama.cpp build?\n%s", exe, tail(out, 6))
	}
	if out, err = runProbe(ctx, exe, "--help"); err != nil {
		return Probe{}, fmt.Errorf("%s --help: %w", exe, err)
	}
	p.Help = ParseHelp(out)
	for _, f := range []string{"--model", "--port", "--ctx-size"} {
		if _, ok := p.Help.Arity(f); !ok {
			return Probe{}, fmt.Errorf("%s --help lists no %s: not a llama-server", exe, f)
		}
	}
	if len(p.Help.CacheTypesK) == 0 {
		return Probe{}, fmt.Errorf("%s --help lists no allowed values for --cache-type-k", exe)
	}
	// A build with no GPU backend still lists the CPU; a GPU backend that
	// fails to start (no driver) is the host's, not the build's.
	if out, err = runProbe(ctx, exe, "--list-devices"); err == nil {
		p.Devices, p.Backends = ParseDevices(out)
	} else {
		p.Backends = []string{BackendCPU}
	}
	p.Libraries = siblingLibraries(filepath.Dir(exe))
	p.License = findLicense(filepath.Dir(exe))
	return p, nil
}

func findLlamaServer(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	name := "llama-server"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	fi, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if fi.IsDir() {
		for _, c := range []string{name, filepath.Join("bin", name), filepath.Join("build", "bin", name)} {
			if st, err := os.Stat(filepath.Join(abs, c)); err == nil && st.Mode().IsRegular() {
				return filepath.Join(abs, c), nil
			}
		}
		return "", fmt.Errorf("no %s in %s, its bin or its build/bin", name, abs)
	}
	if !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a file", abs)
	}
	return abs, nil
}

func runProbe(ctx context.Context, exe string, arg string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, arg)
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = LibraryEnv(os.Environ(), filepath.Dir(exe))
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	if ctx.Err() != nil {
		return out.String(), fmt.Errorf("no answer in %s", probeTimeout)
	}
	if err != nil {
		return out.String(), fmt.Errorf("%w\n%s", err, tail(out.String(), 8))
	}
	return out.String(), nil
}

// LibraryEnv puts dir first on the platform's library path, so a build loads
// its own GGML libraries and never another install's.
func LibraryEnv(env []string, dir string) []string {
	key := map[string]string{"windows": "PATH", "darwin": "DYLD_LIBRARY_PATH"}[runtime.GOOS]
	if key == "" {
		key = "LD_LIBRARY_PATH"
	}
	out := make([]string, 0, len(env)+1)
	set := false
	for _, e := range env {
		k, v, _ := strings.Cut(e, "=")
		if strings.EqualFold(k, key) {
			e = k + "=" + dir + string(filepath.ListSeparator) + v
			set = true
		}
		// Another install's backend directory must not reach the build.
		if strings.EqualFold(k, "GGML_BACKEND_PATH") {
			continue
		}
		out = append(out, e)
	}
	if !set {
		out = append(out, key+"="+dir)
	}
	return out
}

var versionLineRE = regexp.MustCompile(`version:\s*(\S+)\s*\(build\s*(\d+),\s*commit\s*([0-9a-fA-F]+)`)

func parseVersion(out string) (line, semver, build, commit string) {
	for _, l := range strings.Split(out, "\n") {
		if m := versionLineRE.FindStringSubmatch(l); m != nil {
			return strings.TrimSpace(l), m[1], m[2], m[3]
		}
	}
	return "", "", "", ""
}

func tail(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// siblingLibraries are the shared libraries in dir: libllama, the GGML core
// and each backend a build with GGML_BACKEND_DL loads from beside itself.
func siblingLibraries(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() {
			continue
		}
		if strings.HasSuffix(n, ".dll") || strings.HasSuffix(n, ".dylib") || strings.HasSuffix(n, ".metallib") ||
			strings.Contains(n, ".so") {
			out = append(out, n)
		}
	}
	slices.Sort(out)
	return out
}

// findLicense looks for the build's licence beside it and up to three
// directories above: a build tree's bin is <src>/build/bin.
func findLicense(dir string) string {
	for range 4 {
		for _, n := range []string{"LICENSE", "LICENSE.txt", "LICENSE.md", "COPYING"} {
			if st, err := os.Stat(filepath.Join(dir, n)); err == nil && st.Mode().IsRegular() {
				return filepath.Join(dir, n)
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// LlamaCppChoices are the answers the operator gives when adding a build.
type LlamaCppChoices struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	// CacheTypes overrides or adds a size, by name; a probed type left out
	// keeps the known size, or none.
	CacheTypes []CacheType `json:"cache_types,omitempty"`
	// OmitCacheTypes are probed types not to offer.
	OmitCacheTypes []string          `json:"omit_cache_types,omitempty"`
	Args           []string          `json:"args,omitempty"`
	EnvSet         map[string]string `json:"env_set,omitempty"`
	ModelSettings  []ModelSetting    `json:"model_settings,omitempty"`
	TensorTypes    []TensorTypeID    `json:"tensor_types,omitempty"`
	Architectures  []string          `json:"architectures,omitempty"`
	// License is the licence file to ship, when none was found beside it.
	License string `json:"license,omitempty"`
	// Backends turned on at install; empty is every backend it has here.
	Backends []string `json:"backends,omitempty"`
}

// LlamaCppManifest builds the manifest of a probed build. stock is the help of
// the llama-server xOllama ships, when it has one: the flags it passes that
// the build lacks go in Missing with their arity.
func LlamaCppManifest(p Probe, stock *Help, c LlamaCppChoices) (Manifest, error) {
	if !ValidName(c.Name) {
		return Manifest{}, fmt.Errorf("name %q: want 2-32 of a-z, 0-9, '-' and '_', not a built-in engine's name", c.Name)
	}
	version := c.Version
	if version == "" {
		version = p.Semver
		if p.Build != "" {
			version += "-b" + p.Build
		}
	}
	types := map[string]CacheType{}
	for _, c := range c.CacheTypes {
		types[c.Name] = c
	}
	l := &LlamaCpp{
		Version: p.Version, Flags: p.Help.FlagNames(), Env: p.Help.Env,
		Args: c.Args, EnvSet: c.EnvSet, ModelSettings: c.ModelSettings, TensorTypes: c.TensorTypes,
		Devices: p.Devices,
	}
	for _, name := range p.Help.CacheTypesK {
		if slices.Contains(c.OmitCacheTypes, name) {
			continue
		}
		// A type for one half only is not one a load can state for both.
		if len(p.Help.CacheTypesV) > 0 && !slices.Contains(p.Help.CacheTypesV, name) {
			continue
		}
		ct, ok := types[name]
		if !ok {
			ct, _ = KnownCacheType(name)
		}
		ct.Name = name
		l.CacheTypes = append(l.CacheTypes, ct)
	}
	if stock != nil {
		for _, f := range stock.Flags {
			if !slices.Contains(l.Flags, f.Flag) {
				l.Missing = append(l.Missing, f)
			}
		}
	}
	backends := c.Backends
	if len(backends) == 0 {
		backends = p.Backends
	}
	m := Manifest{
		Schema: SchemaVersion, Name: c.Name, Version: version, Protocol: ProtocolLlamaCpp,
		License:       License{File: "LICENSE", Credit: p.Version},
		Files:         []File{{Platform: HostPlatform(), Path: filepath.Base(p.Executable)}},
		Backends:      backends,
		Architectures: c.Architectures,
		LlamaCpp:      l,
	}
	if !versionRE.MatchString(m.Version) {
		return Manifest{}, fmt.Errorf("version %q is not a version: give one (--version)", m.Version)
	}
	if p.License == "" && c.License == "" {
		return Manifest{}, errors.New("no licence file beside the build or in the directories above it: name one (--license)")
	}
	return m, nil
}

// StockHelp is the help of the llama-server xOllama ships (exe), against which
// a build's missing flags are found; nil when there is none (macOS).
func StockHelp(ctx context.Context, exe string) *Help {
	if exe == "" {
		return nil
	}
	out, err := runProbe(ctx, exe, "--help")
	if err != nil {
		return nil
	}
	h := ParseHelp(out)
	return &h
}

// ProbeReport is the probe action's answer: the probe, with what xOllama
// would write for it.
type ProbeReport struct {
	Probe
	Missing       []FlagArity `json:"missing,omitempty"`
	CacheTypes    []CacheType `json:"cache_types"`
	RunnerVersion string      `json:"runner_version"`
	// Added are the build's flags stock llama-server does not have: the
	// candidates for model settings.
	Added []FlagArity `json:"added,omitempty"`
}

// AddedFlags are a build's flags the stock help lacks (all of them with no
// stock help to compare).
func AddedFlags(h Help, stock *Help) []FlagArity {
	var out []FlagArity
	for _, f := range h.Flags {
		if stock != nil {
			if _, ok := stock.Arity(f.Flag); ok {
				continue
			}
		}
		out = append(out, f)
	}
	return out
}
