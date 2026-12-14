package runners

import (
	"slices"
	"strings"
	"testing"
)

const sha = "52ada220b4dcef5f6aff731ed013ce2900cd9c7e159bdd3b17dae1e32fcac3e4"

func goodManifest() Manifest {
	return Manifest{
		Schema: SchemaVersion, Name: "rustingstrata", Version: "1.8.2", Protocol: ProtocolOpenAIChat,
		License:  License{File: "LICENSE.md", Credit: "Uses RustingStrata by Vasyl Trefilov."},
		Files:    []File{{Platform: "linux-amd64", Path: "rustingstrata", SHA256: sha}},
		Backends: []string{BackendCUDA, BackendVulkan},
		Launch: Launch{
			Args: []string{"serve", "--model", "{model}", "--addr", "127.0.0.1:{port}", "--mmproj", "{mmproj}", "--no-webui"},
			Env:  map[string]string{"XDG_CACHE_HOME": "{state}/cache"},
		},
		Routes: Routes{Health: "/health", Chat: "/v1/chat/completions"},
		Reset:  []string{"{state}/cache"},
	}
}

func TestAGoodManifestValidates(t *testing.T) {
	if err := goodManifest().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestManifestRefusals(t *testing.T) {
	cases := map[string]func(*Manifest){
		"built-in engine's name":   func(m *Manifest) { m.Name = "opencoti" },
		"unknown protocol":         func(m *Manifest) { m.Protocol = "grpc" },
		"openai-chat without chat": func(m *Manifest) { m.Routes.Chat = "" },
		"llama-server without completion": func(m *Manifest) {
			m.Protocol = ProtocolLlamaServer
		},
		"no health":            func(m *Manifest) { m.Routes.Health = "" },
		"relative route":       func(m *Manifest) { m.Routes.Embedding = "v1/embeddings" },
		"no licence":           func(m *Manifest) { m.License.File = "" },
		"file leaves the dir":  func(m *Manifest) { m.Files[0].Path = "../../bin/sh" },
		"absolute file":        func(m *Manifest) { m.Files[0].Path = "/usr/bin/rustingstrata" },
		"bad sha":              func(m *Manifest) { m.Files[0].SHA256 = "abc" },
		"unknown platform":     func(m *Manifest) { m.Files[0].Platform = "plan9-amd64" },
		"unknown backend":      func(m *Manifest) { m.Backends = []string{"opencl"} },
		"no {model}":           func(m *Manifest) { m.Launch.Args = []string{"serve", "127.0.0.1:{port}"} },
		"no {port}":            func(m *Manifest) { m.Launch.Args = []string{"serve", "{model}"} },
		"unknown placeholder":  func(m *Manifest) { m.Launch.Env["X"] = "{home}" },
		"reset outside state":  func(m *Manifest) { m.Reset = []string{"/root/.cache"} },
		"reset climbing out":   func(m *Manifest) { m.Reset = []string{"{state}/../.."} },
		"version with a slash": func(m *Manifest) { m.Version = "1.8/../2" },
		"wrong schema":         func(m *Manifest) { m.Schema = 2 },
		"platform named twice": func(m *Manifest) { m.Files = append(m.Files, m.Files[0]) },
		"a drive in a path":    func(m *Manifest) { m.Files[0].Path = "C:rustingstrata.exe" },
		"a data stream":        func(m *Manifest) { m.License.File = "LICENSE.md:hidden" },
		"inline reasoning on llama-server": func(m *Manifest) {
			m.Protocol, m.Routes.Completion, m.InlineReasoning = ProtocolLlamaServer, "/completion", []string{"raon1"}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := goodManifest()
			m.Launch.Env = map[string]string{"XDG_CACHE_HOME": "{state}/cache"}
			m.Files = slices.Clone(m.Files)
			mutate(&m)
			if err := m.Validate(); err == nil {
				t.Fatal("validated")
			}
		})
	}
}

func TestParseManifestRefusesUnknownFields(t *testing.T) {
	_, err := ParseManifest([]byte(`{"schema":1,"name":"x1","colour":"red"}`))
	if err == nil || !strings.Contains(err.Error(), "colour") {
		t.Fatalf("err = %v", err)
	}
}

func TestExpandDropsAnAbsentPlaceholderWithItsFlag(t *testing.T) {
	m := goodManifest()
	got := m.Launch.Expand(Values{"model": "/m/blob", "port": "40001"})
	want := []string{"serve", "--model", "/m/blob", "--addr", "127.0.0.1:40001", "--no-webui"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = m.Launch.Expand(Values{"model": "/m/blob", "port": "40001", "mmproj": "/m/proj"})
	if !slices.Contains(got, "/m/proj") || !slices.Contains(got, "--mmproj") {
		t.Fatalf("mmproj missing: %q", got)
	}
	if env := m.Launch.ExpandEnv(Values{"state": "/s"}); !slices.Equal(env, []string{"XDG_CACHE_HOME=/s/cache"}) {
		t.Fatalf("env %q", env)
	}
}

func TestInlineReasoningIsPerArchitecture(t *testing.T) {
	m := goodManifest()
	m.InlineReasoning = []string{"raon1"}
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	if !m.ReasonsInline("raon1") || m.ReasonsInline("qwen35") || m.ReasonsInline("") {
		t.Fatal("ReasonsInline names other architectures")
	}
}

func TestADraftDefaultIsCheckedAndReadThroughTheOverride(t *testing.T) {
	m := Manifest{Name: "r", Launch: Launch{Args: []string{"{model}", "{port}", "--draft", "{draft_tokens}"}}}
	if !m.TakesDraftTokens() {
		t.Fatal("{draft_tokens} not seen")
	}
	var reg Registry
	if got := reg.DraftDefaultOf(m); got != DraftDefaultServer {
		t.Fatalf("unstated: %q, want server", got)
	}
	m.DraftDefault = DraftDefaultAuto
	if got := reg.DraftDefaultOf(m); got != DraftDefaultAuto {
		t.Fatalf("manifest: %q", got)
	}
	reg.Runners = map[string]Choice{"r": {DraftDefault: DraftDefaultServer}}
	if got := reg.DraftDefaultOf(m); got != DraftDefaultServer {
		t.Fatalf("override: %q", got)
	}
}

func TestTakesNVRTCReadsTheLaunchArgsAndEnv(t *testing.T) {
	var m Manifest
	if m.TakesNVRTC() {
		t.Fatal("an empty launch takes no {nvrtc}")
	}
	m.Launch.Env = map[string]string{"STRATA_NVRTC": "{nvrtc}"}
	if !m.TakesNVRTC() {
		t.Error("{nvrtc} in the env is not seen")
	}
	m.Launch.Env = nil
	m.Launch.Args = []string{"--nvrtc", "{nvrtc}"}
	if !m.TakesNVRTC() {
		t.Error("{nvrtc} in the args is not seen")
	}
}
