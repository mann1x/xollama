package llm

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/ollama/ollama/runners"
)

func TestARunnerGivenThePayloadsNVRTCFindsItsBuiltins(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the loader path is Linux's")
	}
	nvrtc := "/usr/lib/ollama/cuda_v13/libnvrtc.so"
	cases := []struct {
		name string
		env  []string
		want []string
	}{
		{"none set", []string{"HOME=/h"}, []string{"HOME=/h", "LD_LIBRARY_PATH=/usr/lib/ollama/cuda_v13"}},
		{"empty", []string{"LD_LIBRARY_PATH="}, []string{"LD_LIBRARY_PATH=/usr/lib/ollama/cuda_v13"}},
		{"kept after ours", []string{"LD_LIBRARY_PATH=/opt/x"}, []string{"LD_LIBRARY_PATH=/usr/lib/ollama/cuda_v13:/opt/x"}},
		// exec keeps the last of a repeated variable: that one is extended.
		{"repeated", []string{"LD_LIBRARY_PATH=/a", "X=1", "LD_LIBRARY_PATH=/b"}, []string{"LD_LIBRARY_PATH=/a", "X=1", "LD_LIBRARY_PATH=/usr/lib/ollama/cuda_v13:/b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := slices.Clone(tc.env)
			if got := withNVRTCDir(tc.env, nvrtc); !slices.Equal(got, tc.want) {
				t.Errorf("withNVRTCDir(%q) = %q, want %q", tc.env, got, tc.want)
			}
			if !slices.Equal(tc.env, in) {
				t.Errorf("the caller's slice changed: %q", tc.env)
			}
		})
	}
}

func TestNoNVRTCHandedOverLeavesTheRunnersEnvironmentAlone(t *testing.T) {
	env := []string{"LD_LIBRARY_PATH=/opt/x", "HOME=/h"}
	if got := withNVRTCDir(env, ""); !slices.Equal(got, env) {
		t.Errorf("withNVRTCDir(env, \"\") = %q, want %q", got, env)
	}
}

func TestTheRunnersLaunchEnvironmentCarriesTheNVRTCDirectory(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the loader path is Linux's")
	}
	var m runners.Manifest
	m.Launch.Env = map[string]string{"STRATA_NVRTC": "{nvrtc}"}
	v := runners.Values{"nvrtc": "/usr/lib/ollama/cuda_v13/libnvrtc.so"}
	env := runnerEnv(m, []string{"LD_LIBRARY_PATH=/opt/x"}, map[string]string{"CUDA_VISIBLE_DEVICES": "0"}, v)
	for _, want := range []string{"LD_LIBRARY_PATH=/usr/lib/ollama/cuda_v13:/opt/x", "STRATA_NVRTC=/usr/lib/ollama/cuda_v13/libnvrtc.so", "CUDA_VISIBLE_DEVICES=0"} {
		if !slices.Contains(env, want) {
			t.Errorf("runner env lacks %q: %q", want, env)
		}
	}
	// A runner that does not take {nvrtc} keeps its loader path as it was.
	m.Launch.Env = nil
	env = runnerEnv(m, []string{"LD_LIBRARY_PATH=/opt/x"}, nil, v)
	if !slices.Equal(env, []string{"LD_LIBRARY_PATH=/opt/x"}) {
		t.Errorf("runner without {nvrtc}: env = %q", env)
	}
}

// Windows: the builtins DLL is found through PATH (Path, whatever its case),
// with ';' between entries.
func TestARunnerOnWindowsFindsTheBuiltinsThroughPath(t *testing.T) {
	nvrtc := `C:\xo\lib\ollama\cuda_v13\nvrtc64_130_0.dll`
	for _, tc := range []struct {
		env, want []string
	}{
		{[]string{"Path=C:\\Windows"}, []string{`Path=C:\xo\lib\ollama\cuda_v13;C:\Windows`}},
		{[]string{"USERNAME=m"}, []string{"USERNAME=m", `PATH=C:\xo\lib\ollama\cuda_v13`}},
	} {
		if got := withNVRTCDirOn(tc.env, nvrtc, "windows"); !slices.Equal(got, tc.want) {
			t.Errorf("withNVRTCDirOn(%q, windows) = %q, want %q", tc.env, got, tc.want)
		}
	}
	if got := withNVRTCDirOn([]string{"PATH=/x"}, "/a/libnvrtc.so", "darwin"); !slices.Equal(got, []string{"PATH=/x"}) {
		t.Errorf("darwin: %q", got)
	}
}

// The Windows payload ships nvrtc64_130_0.alt.dll without the builtins it
// opens; the plain library is the one handed over (eleven2go, 2026-12-15).
func TestThePayloadsNVRTCIsNotTheAltVariant(t *testing.T) {
	lib := t.TempDir()
	if err := os.MkdirAll(filepath.Join(lib, "cuda_v13"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"nvrtc-builtins64_130.dll", "nvrtc64_130_0.alt.dll", "nvrtc64_130_0.dll"} {
		if err := os.WriteFile(filepath.Join(lib, "cuda_v13", f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := payloadNVRTCOn(lib, "windows"), filepath.Join(lib, "cuda_v13", "nvrtc64_130_0.dll"); got != want {
		t.Errorf("payloadNVRTCOn = %q, want %q", got, want)
	}
}
