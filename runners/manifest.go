// Package runners holds xOllama's custom runners: third-party inference
// engines xOllama starts as a subprocess per loaded model, described by a
// manifest (runner.json) at the root of the runner's directory. The built-in
// engines (opencoti, stock llama.cpp, MLX) are described here too, for
// `xollama runners`, but are launched by their own code.
//
// See plans/custom-runners.md and docs/xollama/runners.mdx.
package runners

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

// SchemaVersion is the manifest schema this build reads.
const SchemaVersion = 1

// ManifestFile is the manifest's name at the root of a runner directory.
const ManifestFile = "runner.json"

// Protocol is how xOllama talks to a runner.
type Protocol string

const (
	// ProtocolOpenAIChat: the runner renders its own chat template and
	// returns reasoning and tool calls parsed, on an OpenAI chat route.
	// xOllama sends its models down the native chat path.
	ProtocolOpenAIChat Protocol = "openai-chat"
	// ProtocolLlamaServer: the runner speaks llama-server's API, raw-prompt
	// /completion included; xOllama renders and parses as for its own engines.
	ProtocolLlamaServer Protocol = "llama-server"
)

// Backends a manifest may name, spelled as `xollama runners` shows them.
const (
	BackendCPU    = "cpu"
	BackendCUDA   = "cuda"
	BackendVulkan = "vulkan"
	BackendHIP    = "hip"
	BackendMetal  = "metal"
)

var validBackends = []string{BackendCPU, BackendCUDA, BackendVulkan, BackendHIP, BackendMetal}

// Platforms a manifest file row may name.
var validPlatforms = []string{"linux-amd64", "linux-arm64", "windows-amd64", "darwin-arm64"}

// Reserved names: the built-in engines and the engine selector's own values.
var reservedNames = []string{"opencoti", "llamacpp", "llama.cpp", "mlx", "auto", "stock"}

var (
	nameRE   = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,31}$`)
	sha256RE = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// A version is a dotted release, optionally with a pre-release or build
	// suffix; it names a directory, so no path characters.
	versionRE = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$`)
)

// Manifest describes one runner version.
type Manifest struct {
	Schema        int      `json:"schema"`
	Name          string   `json:"name"`
	Version       string   `json:"version"`
	Protocol      Protocol `json:"protocol"`
	Upstream      string   `json:"upstream,omitempty"`
	License       License  `json:"license"`
	Files         []File   `json:"files"`
	Backends      []string `json:"backends"`
	Architectures []string `json:"architectures,omitempty"`
	// InlineReasoning lists the architectures on which the runner returns a
	// model's reasoning inside content, after a prompt that opened the think
	// block, instead of in reasoning_content. xOllama's shim splits it at
	// </think> for them (openai-chat only).
	InlineReasoning []string `json:"inline_reasoning,omitempty"`
	Launch          Launch   `json:"launch"`
	Routes          Routes   `json:"routes"`
	Reset           []string `json:"reset,omitempty"`
	VersionArgs     []string `json:"version_args,omitempty"`
	// DraftDefault says what a runner whose launch takes {draft_tokens} gets
	// when nobody stated a draft length: "server" (the default) is the
	// server's own default length (xollama tweak server --draft-tokens),
	// "auto" leaves it to the runner. A stated length always reaches it.
	DraftDefault string `json:"draft_default,omitempty"`
	// LlamaCpp describes a protocol llama.cpp runner's build (llamacpp.go).
	LlamaCpp *LlamaCpp `json:"llamacpp,omitempty"`
}

// License names the licence text shipped with the runner and the credit line
// xOllama shows wherever it lists the runner.
type License struct {
	File   string `json:"file"`
	Credit string `json:"credit,omitempty"`
}

// File is one executable of the runner, per platform.
type File struct {
	Platform string `json:"platform"`
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
}

// Launch is the command line and environment of one load. Placeholders in
// braces are filled by Expand.
type Launch struct {
	Args []string          `json:"args"`
	Env  map[string]string `json:"env,omitempty"`
}

// Routes are the runner's HTTP routes. Empty means the runner has none.
type Routes struct {
	Health     string `json:"health"`
	Chat       string `json:"chat,omitempty"`
	Completion string `json:"completion,omitempty"`
	Tokenize   string `json:"tokenize,omitempty"`
	Detokenize string `json:"detokenize,omitempty"`
	Props      string `json:"props,omitempty"`
	Unload     string `json:"unload,omitempty"`
	Embedding  string `json:"embedding,omitempty"`
}

// HostPlatform is this binary's platform, spelled as a manifest file row.
func HostPlatform() string { return runtime.GOOS + "-" + runtime.GOARCH }

// ReservedName reports whether name belongs to a built-in engine.
func ReservedName(name string) bool { return slices.Contains(reservedNames, strings.ToLower(name)) }

// ValidName reports whether name can name a custom runner.
func ValidName(name string) bool { return nameRE.MatchString(name) && !ReservedName(name) }

// Validate checks the manifest on its own; VerifyFiles checks it against a
// directory.
func (m Manifest) Validate() error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if m.Schema != SchemaVersion {
		bad("schema %d, this xOllama reads %d", m.Schema, SchemaVersion)
	}
	if !ValidName(m.Name) {
		bad("name %q: want 2-32 of a-z, 0-9, '-' and '_', not a built-in engine's name", m.Name)
	}
	if !versionRE.MatchString(m.Version) {
		bad("version %q is not a version", m.Version)
	}
	switch m.Protocol {
	case ProtocolOpenAIChat:
		if m.Routes.Chat == "" {
			bad("protocol %s needs routes.chat", m.Protocol)
		}
	case ProtocolLlamaServer:
		if m.Routes.Completion == "" {
			bad("protocol %s needs routes.completion", m.Protocol)
		}
	case ProtocolLlamaCpp:
		// xOllama builds the command line and talks to llama-server's own
		// routes: the manifest describes the build instead.
		if m.LlamaCpp == nil {
			bad("protocol %s needs a llamacpp block (xollama runners add --llama-cpp writes it)", m.Protocol)
		} else if err := m.LlamaCpp.validate(); err != nil {
			errs = append(errs, err)
		}
		if len(m.Launch.Args) > 0 || len(m.Launch.Env) > 0 {
			bad("protocol %s takes no launch: xOllama builds its command line; use llamacpp.args and llamacpp.env_set", m.Protocol)
		}
	default:
		bad("protocol %q: want %s, %s or %s", m.Protocol, ProtocolOpenAIChat, ProtocolLlamaServer, ProtocolLlamaCpp)
	}
	if m.LlamaCpp != nil && m.Protocol != ProtocolLlamaCpp {
		bad("a llamacpp block is for protocol %s", ProtocolLlamaCpp)
	}
	if len(m.InlineReasoning) > 0 && m.Protocol != ProtocolOpenAIChat {
		bad("inline_reasoning is for protocol %s: xOllama parses a %s runner's output itself", ProtocolOpenAIChat, ProtocolLlamaServer)
	}
	if m.Routes.Health == "" && m.Protocol != ProtocolLlamaCpp {
		bad("routes.health is required")
	}
	for name, r := range m.Routes.all() {
		if r != "" && !strings.HasPrefix(r, "/") {
			bad("routes.%s %q must start with /", name, r)
		}
	}
	if m.License.File == "" {
		bad("license.file is required: a runner ships its licence")
	} else if err := relPath(m.License.File); err != nil {
		bad("license.file: %v", err)
	}
	if len(m.Files) == 0 {
		bad("files: at least one executable")
	}
	seen := map[string]bool{}
	for i, f := range m.Files {
		if !slices.Contains(validPlatforms, f.Platform) {
			bad("files[%d].platform %q: want one of %v", i, f.Platform, validPlatforms)
		}
		if seen[f.Platform] {
			bad("files[%d]: platform %s named twice", i, f.Platform)
		}
		seen[f.Platform] = true
		if err := relPath(f.Path); err != nil {
			bad("files[%d].path: %v", i, err)
		}
		if !sha256RE.MatchString(f.SHA256) {
			bad("files[%d].sha256 %q is not a lowercase sha256", i, f.SHA256)
		}
	}
	if len(m.Backends) == 0 {
		bad("backends: at least one")
	}
	for _, b := range m.Backends {
		if !slices.Contains(validBackends, b) {
			bad("backend %q: want one of %v", b, validBackends)
		}
	}
	if m.Protocol != ProtocolLlamaCpp {
		if len(m.Launch.Args) == 0 {
			bad("launch.args is empty")
		}
		if !slices.ContainsFunc(m.Launch.Args, func(a string) bool { return strings.Contains(a, "{model}") }) {
			bad("launch.args never names {model}")
		}
		if !slices.ContainsFunc(m.Launch.Args, func(a string) bool { return strings.Contains(a, "{port}") }) {
			bad("launch.args never names {port}")
		}
	}
	for _, s := range append(slices.Clone(m.Launch.Args), envValues(m.Launch.Env)...) {
		for _, p := range placeholders(s) {
			if !slices.Contains(knownPlaceholders, p) {
				bad("launch: unknown placeholder {%s} (known: %v)", p, knownPlaceholders)
			}
		}
	}
	if m.DraftDefault != "" && !slices.Contains(DraftDefaults, m.DraftDefault) {
		bad("draft_default %q: want one of %v", m.DraftDefault, DraftDefaults)
	}
	for _, r := range m.Reset {
		if !strings.HasPrefix(r, "{state}") {
			bad("reset %q: may only name paths under {state}", r)
		}
		if strings.Contains(r, "..") {
			bad("reset %q: no '..'", r)
		}
	}
	return errors.Join(errs...)
}

func (r Routes) all() map[string]string {
	return map[string]string{
		"health": r.Health, "chat": r.Chat, "completion": r.Completion, "tokenize": r.Tokenize,
		"detokenize": r.Detokenize, "props": r.Props, "unload": r.Unload, "embedding": r.Embedding,
	}
}

func envValues(env map[string]string) []string {
	var out []string
	for _, v := range env {
		out = append(out, v)
	}
	return out
}

// relPath refuses an absolute path or one that leaves its directory.
func relPath(p string) error {
	if p == "" {
		return errors.New("empty")
	}
	if filepath.IsAbs(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) {
		return fmt.Errorf("%q must be relative to the runner directory", p)
	}
	// A drive ("C:x") or an alternate data stream ("a:b") on Windows.
	if strings.Contains(p, ":") {
		return fmt.Errorf("%q has a ':'", p)
	}
	for _, part := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return fmt.Errorf("%q leaves the runner directory", p)
		}
	}
	return nil
}

// FileFor is the executable for a platform.
func (m Manifest) FileFor(platform string) (File, bool) {
	for _, f := range m.Files {
		if f.Platform == platform {
			return f, true
		}
	}
	return File{}, false
}

// HasBackend reports whether the manifest names a backend.
func (m Manifest) HasBackend(b string) bool { return slices.Contains(m.Backends, b) }

// Claims reports whether the runner claims a GGUF architecture. An empty
// list claims none: a runner serves any architecture only for models that
// name it.
func (m Manifest) Claims(arch string) bool { return slices.Contains(m.Architectures, arch) }

// ReasonsInline reports whether the runner returns this architecture's
// reasoning inside content (InlineReasoning).
func (m Manifest) ReasonsInline(arch string) bool {
	return m.Protocol == ProtocolOpenAIChat && arch != "" && slices.Contains(m.InlineReasoning, arch)
}

// ParseManifest reads and validates a manifest.
func ParseManifest(data []byte) (Manifest, error) {
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("%s: %w", ManifestFile, err)
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, fmt.Errorf("%s: %w", ManifestFile, err)
	}
	return m, nil
}

// LoadManifest reads the manifest of a runner directory.
func LoadManifest(dir string) (Manifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	if err != nil {
		return Manifest{}, err
	}
	return ParseManifest(data)
}
