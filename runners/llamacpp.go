package runners

// llama.cpp runners: a llama.cpp fork the user adds by pointing xOllama at its
// llama-server (plans/llamacpp-runners.md). xOllama launches it exactly as it
// launches its own stock llama-server, with the fork's executable, and checks
// its command line against what the fork's --help says it accepts.

import (
	"bufio"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// ProtocolLlamaCpp: the runner is a llama.cpp build. xOllama builds its whole
// command line as for stock llama-server and talks to it with no shim.
const ProtocolLlamaCpp Protocol = "llama.cpp"

// LlamaCpp is what a manifest of protocol llama.cpp says about its build.
type LlamaCpp struct {
	// Version is the build's own --version line ("version: 0.5.1 (build
	// 14025, commit 6e10ebe3a)"), shown by `xollama runners`.
	Version string `json:"version,omitempty"`
	// Flags lists every flag the build's --help prints, short and long.
	Flags []string `json:"flags"`
	// Env lists the LLAMA_ARG_* variables its --help names.
	Env []string `json:"env,omitempty"`
	// CacheTypes are the KV cache types its --cache-type-k accepts.
	CacheTypes []CacheType `json:"cache_types"`
	// Missing are flags xOllama's stock launch may pass that the build lacks,
	// and whether each takes a value: they are dropped from its command line,
	// with a warning, instead of failing the load with "unknown argument".
	Missing []FlagArity `json:"missing,omitempty"`
	// Args and EnvSet are the operator's defaults for every load of the
	// runner, put after xOllama's own flags.
	Args   []string          `json:"args,omitempty"`
	EnvSet map[string]string `json:"env_set,omitempty"`
	// ModelSettings are the build's own flags a model may set, each a named,
	// typed value the operator approved when adding the runner.
	ModelSettings []ModelSetting `json:"model_settings,omitempty"`
	// TensorTypes are weight types the build adds; a GGUF whose unknown types
	// are all among them is served by this runner unless it names an engine.
	TensorTypes []TensorTypeID `json:"tensor_types,omitempty"`
	// Devices are what its --list-devices printed when it was added.
	Devices []string `json:"devices,omitempty"`
}

// CacheType is one KV cache type a build accepts.
type CacheType struct {
	Name string `json:"name"`
	// MilliBits is one cached value's size in thousandths of a bit; 0 is
	// unknown, priced as f16 (the high side).
	MilliBits int `json:"milli_bits,omitempty"`
	// FlashAttention: the type only works with flash attention on.
	FlashAttention bool `json:"flash_attention,omitempty"`
}

// FlagArity is a flag and whether it takes a value.
type FlagArity struct {
	Flag  string `json:"flag"`
	Value bool   `json:"value,omitempty"`
}

// TensorTypeID is a ggml type id a build adds, with its name.
type TensorTypeID struct {
	ID   int    `json:"id"`
	Name string `json:"name,omitempty"`
}

// Model setting kinds.
const (
	SettingBool = "bool"
	SettingInt  = "int"
	SettingEnum = "enum"
)

// ModelSetting is a flag of the build a model may set, by name, with a value
// of one kind. Never a path and never free text: a model is pulled and run
// unread, and llama-server's command line can write files (llm/engine_args.go).
type ModelSetting struct {
	Name   string   `json:"name"`
	Flag   string   `json:"flag"`
	Kind   string   `json:"kind"`
	Values []string `json:"values,omitempty"`
	Min    *int     `json:"min,omitempty"`
	Max    *int     `json:"max,omitempty"`
	Help   string   `json:"help,omitempty"`
}

var settingNameRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

func (l LlamaCpp) validate() error {
	var errs []error
	bad := func(format string, a ...any) { errs = append(errs, fmt.Errorf(format, a...)) }
	if len(l.Flags) == 0 {
		bad("llamacpp.flags is empty: probe the build's --help (xollama runners add --llama-cpp)")
	}
	for _, f := range []string{"--model", "--port", "--ctx-size"} {
		if !slices.Contains(l.Flags, f) {
			bad("llamacpp.flags has no %s: not a llama-server", f)
		}
	}
	if len(l.CacheTypes) == 0 {
		bad("llamacpp.cache_types is empty")
	}
	for _, c := range l.CacheTypes {
		if c.Name == "" || strings.ContainsAny(c.Name, " ,=") {
			bad("llamacpp.cache_types: %q is not a type name", c.Name)
		}
		if c.MilliBits < 0 || c.MilliBits > 32000 {
			bad("llamacpp.cache_types %s: milli_bits %d", c.Name, c.MilliBits)
		}
	}
	seen := map[string]bool{}
	for _, s := range l.ModelSettings {
		if !settingNameRE.MatchString(s.Name) {
			bad("llamacpp.model_settings: name %q: want a-z, 0-9 and _", s.Name)
		}
		if seen[s.Name] {
			bad("llamacpp.model_settings: %s named twice", s.Name)
		}
		seen[s.Name] = true
		if !slices.Contains(l.Flags, s.Flag) {
			bad("llamacpp.model_settings %s: flag %s is not one the build lists", s.Name, s.Flag)
		}
		if _, why := guardedFlag(s.Flag); why != "" {
			bad("llamacpp.model_settings %s: %s", s.Name, why)
		}
		switch s.Kind {
		case SettingBool, SettingInt:
		case SettingEnum:
			if len(s.Values) == 0 {
				bad("llamacpp.model_settings %s: an enum needs values", s.Name)
			}
			for _, v := range s.Values {
				if !enumValueRE.MatchString(v) {
					bad("llamacpp.model_settings %s: value %q: want letters, digits, '.', '_' and '-'", s.Name, v)
				}
			}
		default:
			bad("llamacpp.model_settings %s: kind %q: want bool, int or enum", s.Name, s.Kind)
		}
	}
	if err := CheckOperatorArgs(l.Args); err != nil {
		bad("llamacpp.args: %v", err)
	}
	for k := range l.EnvSet {
		if !envNameRE.MatchString(k) {
			bad("llamacpp.env_set: %q is not a variable name", k)
		}
	}
	return errors.Join(errs...)
}

var (
	enumValueRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	envNameRE   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
)

// Flags no operator default and no model setting may carry: xOllama sets them
// itself and sizes, addresses and reads the process by them. The same list
// guards XOLLAMA_ENGINE_ARGS (llm/engine_args.go).
var guardedFlags = map[string]string{
	"-c": "estimate", "--ctx-size": "estimate", "-np": "estimate", "--parallel": "estimate",
	"-ngl": "estimate", "--gpu-layers": "estimate", "--n-gpu-layers": "estimate",
	"-b": "estimate", "--batch-size": "estimate", "-ub": "estimate", "--ubatch-size": "estimate",
	"-m": "address", "--model": "address", "--host": "address", "--port": "address",
	"-lv": "log", "--log-verbosity": "log", "--verbosity": "log", "--verbose": "log", "-v": "log",
	"--log-disable": "log", "--log-file": "log",
}

func guardedFlag(flag string) (string, string) {
	name, _, _ := strings.Cut(flag, "=")
	switch guardedFlags[name] {
	case "estimate":
		return name, name + " is xOllama's: the scheduler sizes the load by it"
	case "address":
		return name, name + " is xOllama's: it starts and addresses the process by it"
	case "log":
		return name, name + " is xOllama's: it reads load progress from the process's log"
	}
	return name, ""
}

// CheckOperatorArgs refuses a runner-wide argument list that sets a flag
// xOllama owns.
func CheckOperatorArgs(args []string) error {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		if _, why := guardedFlag(a); why != "" {
			return errors.New(why)
		}
	}
	return nil
}

// Help is what a llama-server's --help says.
type Help struct {
	Flags []FlagArity
	Env   []string
	// CacheTypesK and CacheTypesV are the allowed values of --cache-type-k
	// and --cache-type-v.
	CacheTypesK, CacheTypesV []string
}

// FlagNames is every flag, short and long.
func (h Help) FlagNames() []string {
	out := make([]string, 0, len(h.Flags))
	for _, f := range h.Flags {
		out = append(out, f.Flag)
	}
	return out
}

// Arity is whether a flag takes a value, and whether the help lists it.
func (h Help) Arity(flag string) (value, ok bool) {
	for _, f := range h.Flags {
		if f.Flag == flag {
			return f.Value, true
		}
	}
	return false, false
}

var envRE = regexp.MustCompile(`\(env: ([A-Z0-9_]+)\)`)

// ParseHelp reads llama-server's --help (common/arg.cpp's usage): an entry
// starts at column 0 with its flags ("-c,    --ctx-size N   text"), and its
// description, "allowed values: ..." and "(env: NAME)" follow on lines
// indented to the description column.
func ParseHelp(text string) Help {
	var h Help
	type entry struct {
		flags []FlagArity
		body  strings.Builder
	}
	var entries []*entry
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), " \r")
		if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "----") {
			head, rest := splitColumns(line)
			e := &entry{flags: parseFlagColumn(head)}
			e.body.WriteString(rest)
			entries = append(entries, e)
			continue
		}
		if len(entries) > 0 && strings.HasPrefix(line, " ") {
			e := entries[len(entries)-1]
			e.body.WriteString(" ")
			e.body.WriteString(strings.TrimSpace(line))
		}
	}
	seenFlag := map[string]bool{}
	for _, e := range entries {
		for _, f := range e.flags {
			if !seenFlag[f.Flag] {
				seenFlag[f.Flag] = true
				h.Flags = append(h.Flags, f)
			}
		}
		body := e.body.String()
		for _, m := range envRE.FindAllStringSubmatch(body, -1) {
			if !slices.Contains(h.Env, m[1]) {
				h.Env = append(h.Env, m[1])
			}
		}
		names := make([]string, 0, len(e.flags))
		for _, f := range e.flags {
			names = append(names, f.Flag)
		}
		switch {
		case slices.Contains(names, "--cache-type-k"):
			h.CacheTypesK = allowedValues(body)
		case slices.Contains(names, "--cache-type-v"):
			h.CacheTypesV = allowedValues(body)
		}
	}
	return h
}

// splitColumns cuts an entry's first line at the gap before its description.
func splitColumns(line string) (string, string) {
	// The flag column is padded with at least two spaces; a flag's own
	// placeholder follows it after one ("--ctx-size N").
	for i := 0; i+1 < len(line); i++ {
		if line[i] == ' ' && line[i+1] == ' ' {
			// "-c,    --ctx-size": a comma before the gap continues the column.
			if i > 0 && line[i-1] == ',' {
				for i+1 < len(line) && line[i+1] == ' ' {
					i++
				}
				continue
			}
			return line[:i], strings.TrimSpace(line[i:])
		}
	}
	return line, ""
}

// parseFlagColumn reads "-ctk,  --cache-type-k TYPE" or "--no-host" or
// "-fa,   --flash-attn [on|off|auto]".
func parseFlagColumn(col string) []FlagArity {
	var out []FlagArity
	for _, part := range strings.Split(col, ",") {
		fields := strings.Fields(part)
		if len(fields) == 0 || !strings.HasPrefix(fields[0], "-") {
			continue
		}
		out = append(out, FlagArity{Flag: fields[0], Value: len(fields) > 1})
	}
	// "-c, --ctx-size N": the value is written once, after the last form.
	value := false
	for _, f := range out {
		value = value || f.Value
	}
	for i := range out {
		out[i].Value = value
	}
	return out
}

func allowedValues(body string) []string {
	_, after, ok := strings.Cut(body, "allowed values:")
	if !ok {
		return nil
	}
	if i := strings.Index(after, "("); i >= 0 {
		after = after[:i]
	}
	var out []string
	for _, v := range strings.Split(after, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// ParseDevices reads --list-devices ("  CUDA0: NVIDIA GeForce RTX 3090 (24575
// MiB, ...)") into device names, and the backends they belong to.
func ParseDevices(text string) (devices, backends []string) {
	backends = []string{BackendCPU}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		name, _, ok := strings.Cut(line, ": ")
		if !ok || strings.ContainsAny(name, " \t") || name == "" {
			continue
		}
		b := deviceBackend(name)
		if b == "" {
			continue
		}
		devices = append(devices, line)
		if !slices.Contains(backends, b) {
			backends = append(backends, b)
		}
	}
	return devices, backends
}

func deviceBackend(name string) string {
	base := strings.TrimRight(name, "0123456789")
	switch strings.ToLower(base) {
	case "cuda":
		return BackendCUDA
	case "vulkan":
		return BackendVulkan
	case "rocm", "hip":
		return BackendHIP
	case "metal", "mtl":
		return BackendMetal
	}
	return ""
}

// KnownCacheType gives the size of a KV cache type by its name, where xOllama
// knows it, and whether it needs flash attention. It is a default the operator
// confirms when adding a runner: a fork may give a known name another format.
func KnownCacheType(name string) (CacheType, bool) {
	bits := map[string]int{
		"f32": 32000, "f16": 16000, "bf16": 16000, "f8_e4m3": 8000,
		"q8_0": 8500, "q5_1": 6000, "q5_0": 5500, "q4_1": 5000, "q4_0": 4500, "iq4_nl": 4500,
		// BeeLlama's 32-element KV types (ggml-common.h, v0.5.1).
		"q6_0": 6500, "q6_1": 7000, "q3_0": 3500, "q3_1": 4000, "q2_0": 2500, "q2_1": 3000,
	}
	if b, ok := bits[name]; ok {
		return CacheType{Name: name, MilliBits: b}, true
	}
	// KVarN: b + 0.375 bits a value, flash attention only (BeeLlama, opencoti).
	if n, err := strconv.Atoi(strings.TrimPrefix(name, "kvarn")); err == nil && strings.HasPrefix(name, "kvarn") && n >= 2 && n <= 8 {
		return CacheType{Name: name, MilliBits: n*1000 + 375, FlashAttention: true}, true
	}
	return CacheType{Name: name}, false
}

// CacheType returns a runner's KV cache type by name.
func (l LlamaCpp) CacheType(name string) (CacheType, bool) {
	for _, c := range l.CacheTypes {
		if c.Name == name {
			return c, true
		}
	}
	return CacheType{}, false
}

// HasFlag reports whether the build lists a flag.
func (l LlamaCpp) HasFlag(flag string) bool { return slices.Contains(l.Flags, flag) }

// MissingArity is whether a flag the build lacks takes a value, and whether
// the manifest records it.
func (l LlamaCpp) MissingArity(flag string) (value, ok bool) {
	for _, m := range l.Missing {
		if m.Flag == flag {
			return m.Value, true
		}
	}
	return false, false
}

// ModelSetting returns the setting a model names.
func (l LlamaCpp) ModelSetting(name string) (ModelSetting, bool) {
	for _, s := range l.ModelSettings {
		if s.Name == name {
			return s, true
		}
	}
	return ModelSetting{}, false
}

// Args returns a model setting's command-line arguments for value, or why the
// value is refused.
func (s ModelSetting) Args(value string) ([]string, error) {
	switch s.Kind {
	case SettingBool:
		switch value {
		case "true":
			return []string{s.Flag}, nil
		case "false":
			return nil, nil
		}
		return nil, fmt.Errorf("%s takes true or false, not %q", s.Name, value)
	case SettingInt:
		n, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("%s takes a whole number, not %q", s.Name, value)
		}
		if (s.Min != nil && n < *s.Min) || (s.Max != nil && n > *s.Max) {
			return nil, fmt.Errorf("%s = %d is outside %s", s.Name, n, s.rangeText())
		}
		return []string{s.Flag, strconv.Itoa(n)}, nil
	case SettingEnum:
		if !slices.Contains(s.Values, value) {
			return nil, fmt.Errorf("%s takes one of %s, not %q", s.Name, strings.Join(s.Values, ", "), value)
		}
		return []string{s.Flag, value}, nil
	}
	return nil, fmt.Errorf("%s: kind %q", s.Name, s.Kind)
}

func (s ModelSetting) rangeText() string {
	lo, hi := "-inf", "+inf"
	if s.Min != nil {
		lo = strconv.Itoa(*s.Min)
	}
	if s.Max != nil {
		hi = strconv.Itoa(*s.Max)
	}
	return "[" + lo + ", " + hi + "]"
}

// ListsTypes reports whether the build lists every one of types.
func (l LlamaCpp) ListsTypes(types []int) bool {
	if len(types) == 0 || len(l.TensorTypes) == 0 {
		return false
	}
	for _, t := range types {
		if !slices.ContainsFunc(l.TensorTypes, func(x TensorTypeID) bool { return x.ID == t }) {
			return false
		}
	}
	return true
}

// ListsTensorTypes reports, from the snapshot, whether any installed
// llama.cpp runner lists tensor types: only then is a model's GGUF worth
// reading for a claim by type.
func (s *Store) ListsTensorTypes() bool {
	for _, v := range s.view().vers {
		if v.Manifest.LlamaCpp != nil && len(v.Manifest.LlamaCpp.TensorTypes) > 0 {
			return true
		}
	}
	return false
}

// TypeClaimant is the first llama.cpp runner, in claim order, that lists
// every one of a GGUF's tensor types neither opencoti nor stock llama.cpp
// has. Type ids collide between forks and builds, so only a runner listing
// all of them is taken, never one listing some.
func (s *Store) TypeClaimant(types []int, usable []string) (Installed, bool) {
	if len(types) == 0 {
		return Installed{}, false
	}
	return s.claimant(usable, func(m *Manifest) bool {
		return m.Protocol == ProtocolLlamaCpp && m.LlamaCpp != nil && m.LlamaCpp.ListsTypes(types)
	})
}
