package runners

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func readHelp(t *testing.T, name string) Help {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return ParseHelp(string(data))
}

// The stock llama-server xOllama ships (b13085), as its --help prints it.
func TestTheStockHelpIsReadFlagByFlag(t *testing.T) {
	h := readHelp(t, "help-stock-b13085.txt")
	for flag, value := range map[string]bool{
		"--model": true, "-m": true, "--port": true, "--ctx-size": true, "-c": true,
		"--no-host": false, "--flash-attn": true, "-fa": true, "--override-tensor": true, "-ot": true,
		"--ple": true, "--shard": true, "--list-devices": false, "-ngl": true, "--n-gpu-layers": true,
		"--cache-type-k": true, "-ctk": true, "--override-tensor-draft": true, "-otd": true,
	} {
		got, ok := h.Arity(flag)
		if !ok {
			t.Errorf("%s is not listed", flag)
			continue
		}
		if got != value {
			t.Errorf("%s takes a value: %v, want %v", flag, got, value)
		}
	}
	for _, f := range h.FlagNames() {
		if !strings.HasPrefix(f, "-") || strings.ContainsAny(f, " ,=<") {
			t.Errorf("not a flag: %q", f)
		}
	}
	want := []string{"f32", "f16", "bf16", "f8_e4m3", "q8_0", "q4_0", "q4_1", "iq4_nl", "q5_0", "q5_1"}
	if !slices.Equal(h.CacheTypesK, want) || !slices.Equal(h.CacheTypesV, want) {
		t.Errorf("cache types K %v V %v, want %v", h.CacheTypesK, h.CacheTypesV, want)
	}
	for _, e := range []string{"LLAMA_ARG_CTX_SIZE", "LLAMA_ARG_CACHE_TYPE_K", "LLAMA_ARG_NO_HOST", "LLAMA_ARG_SHARD"} {
		if !slices.Contains(h.Env, e) {
			t.Errorf("env %s not found", e)
		}
	}
}

func TestDevicesNameTheirBackends(t *testing.T) {
	devs, backends := ParseDevices(`ggml_cuda_init: found 1 CUDA devices:
  Device 0: NVIDIA GeForce RTX 3090, compute capability 8.6, VMM: yes
Available devices:
  CUDA0: NVIDIA GeForce RTX 3090 (24575 MiB, 23741 MiB free)
  Vulkan0: AMD Radeon RX 9070 XT (16304 MiB, 15000 MiB free)
`)
	if len(devs) != 2 {
		t.Errorf("devices %q", devs)
	}
	if !slices.Equal(backends, []string{BackendCPU, BackendCUDA, BackendVulkan}) {
		t.Errorf("backends %v", backends)
	}
}

func TestKnownCacheTypesArePricedAndKVarNNeedsFlashAttention(t *testing.T) {
	for name, want := range map[string]CacheType{
		"q8_0":   {Name: "q8_0", MilliBits: 8500},
		"q6_0":   {Name: "q6_0", MilliBits: 6500},
		"kvarn3": {Name: "kvarn3", MilliBits: 3375, FlashAttention: true},
	} {
		if got, ok := KnownCacheType(name); !ok || got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	for _, name := range []string{"kvarn1", "kvarn9", "tq3_0"} {
		if _, ok := KnownCacheType(name); ok {
			t.Errorf("%s is priced", name)
		}
	}
}

func llamaCppManifest() Manifest {
	return Manifest{
		Schema: SchemaVersion, Name: "beellama", Version: "0.5.1", Protocol: ProtocolLlamaCpp,
		License:  License{File: "LICENSE"},
		Files:    []File{{Platform: "linux-amd64", Path: "llama-server", SHA256: strings.Repeat("a", 64)}},
		Backends: []string{BackendCPU, BackendCUDA},
		LlamaCpp: &LlamaCpp{
			Flags:      []string{"--model", "--port", "--ctx-size", "--reasoning-loop-guard", "--kv-tail-tokens"},
			CacheTypes: []CacheType{{Name: "f16", MilliBits: 16000}, {Name: "kvarn3", MilliBits: 3375, FlashAttention: true}},
		},
	}
}

func TestALlamaCppManifestNeedsNoLaunchLine(t *testing.T) {
	if err := llamaCppManifest().Validate(); err != nil {
		t.Fatal(err)
	}
	m := llamaCppManifest()
	m.Launch.Args = []string{"-m", "{model}", "--port", "{port}"}
	if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "takes no launch") {
		t.Errorf("a launch line was accepted: %v", err)
	}
	m = llamaCppManifest()
	m.LlamaCpp = nil
	if err := m.Validate(); err == nil {
		t.Error("no llamacpp block was accepted")
	}
}

// The engine-args boundary (llm/engine_args.go): what xOllama sizes, addresses
// and reads the process by is never an operator default or a model setting.
func TestARunnersDefaultsCannotSetWhatXOllamaOwns(t *testing.T) {
	for _, args := range [][]string{{"-c", "8192"}, {"--port=9000"}, {"--log-file", "/etc/passwd"}, {"-ngl", "99"}} {
		m := llamaCppManifest()
		m.LlamaCpp.Args = args
		if err := m.Validate(); err == nil {
			t.Errorf("args %v accepted", args)
		}
	}
	m := llamaCppManifest()
	m.LlamaCpp.Args = []string{"--reasoning-loop-guard", "off"}
	if err := m.Validate(); err != nil {
		t.Errorf("a fork's own flag refused: %v", err)
	}
}

func TestAModelSettingTakesOnlyItsKindOfValue(t *testing.T) {
	lo, hi := 0, 512
	s := ModelSetting{Name: "kv_tail_tokens", Flag: "--kv-tail-tokens", Kind: SettingInt, Min: &lo, Max: &hi}
	if got, err := s.Args("128"); err != nil || !slices.Equal(got, []string{"--kv-tail-tokens", "128"}) {
		t.Errorf("128: %v %v", got, err)
	}
	for _, v := range []string{"999", "-1", "auto", "1; rm -rf /"} {
		if _, err := s.Args(v); err == nil {
			t.Errorf("%q accepted", v)
		}
	}
	e := ModelSetting{Name: "loop_guard", Flag: "--reasoning-loop-guard", Kind: SettingEnum, Values: []string{"off", "force-close"}}
	if _, err := e.Args("/tmp/x"); err == nil {
		t.Error("a path accepted for an enum")
	}
	m := llamaCppManifest()
	m.LlamaCpp.ModelSettings = []ModelSetting{{Name: "log", Flag: "--log-file", Kind: SettingEnum, Values: []string{"a"}}}
	m.LlamaCpp.Flags = append(m.LlamaCpp.Flags, "--log-file")
	if err := m.Validate(); err == nil {
		t.Error("a model setting on --log-file accepted")
	}
}

// The forks' own --help, captured from the builds the live gate ran
// (scripts/gates/llamacpp-runners.sh, solidPC, 2026-12-16): BeeLlama v0.5.1
// and TernaryNet t-qwen4-v1.1-7e92780, read as a probe reads them.
func TestTheForksHelpIsReadAsTheProbeReadsIt(t *testing.T) {
	stock := readHelp(t, "help-stock-b13085.txt")
	for _, tc := range []struct {
		file            string
		types, notTypes []string
		added, missing  []string
	}{
		{
			file:     "help-beellama.txt",
			types:    []string{"f16", "q8_0", "q6_0", "q3_0", "q2_1", "kvarn2", "kvarn3", "kvarn8"},
			notTypes: []string{"kvarn7"},
			added:    []string{"--reasoning-loop-guard", "--kv-tail-tokens"},
			missing:  []string{"--reasoning-budget-scope"},
		},
		{
			file:     "help-ternarynet.txt",
			types:    []string{"f16", "q8_0", "q4_0", "f8_e4m3"},
			notTypes: []string{"q6_0", "kvarn3"},
			missing:  []string{"--reasoning-budget-scope"},
		},
	} {
		h := readHelp(t, tc.file)
		p := Probe{Executable: "llama-server", Semver: "1.0.0", License: "LICENSE", Help: h}
		m, err := LlamaCppManifest(p, &stock, LlamaCppChoices{Name: "fork"})
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		for _, name := range tc.types {
			if _, ok := m.LlamaCpp.CacheType(name); !ok {
				t.Errorf("%s: cache type %s not offered", tc.file, name)
			}
		}
		for _, name := range tc.notTypes {
			if _, ok := m.LlamaCpp.CacheType(name); ok {
				t.Errorf("%s: cache type %s offered, the build has none", tc.file, name)
			}
		}
		added := AddedFlags(h, &stock)
		for _, f := range tc.added {
			if !slices.ContainsFunc(added, func(a FlagArity) bool { return a.Flag == f }) {
				t.Errorf("%s: %s not found as added", tc.file, f)
			}
		}
		for _, f := range tc.missing {
			if _, ok := m.LlamaCpp.MissingArity(f); !ok {
				t.Errorf("%s: %s not recorded as missing", tc.file, f)
			}
		}
	}
}
