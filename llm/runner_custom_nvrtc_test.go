package llm

import (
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
