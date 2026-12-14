package llm

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/ollama/ollama/runners"
)

// withNVRTCDir puts the directory of the NVRTC handed to a runner ({nvrtc})
// first on the runner's LD_LIBRARY_PATH.
//
// libnvrtc.so opens its builtins (libnvrtc-builtins.so.13.0) by name and has
// no RUNPATH, so beside the library is not where the loader looks. A runner
// given the payload's NVRTC on a host without that CUDA version's toolkit
// failed every CUDA load with "failed to open libnvrtc-builtins.so.13.0"
// (solidPC, 2026-12-14, RustingStrata 1.8.2 on the v0.40.22-xollama payload;
// a host whose loader cache has only other versions fails the same way).
// The directory is the payload's cuda_v13, the one stock llama-server already
// gets. Only Linux, where the failure was measured: Windows resolves DLLs
// another way and is left as it was until a run there shows otherwise, and
// macOS has no CUDA. The runner's environment is otherwise left as it was:
// nothing is added when no NVRTC was handed over.
func withNVRTCDir(env []string, nvrtc string) []string {
	if nvrtc == "" || runtime.GOOS != "linux" {
		return env
	}
	const key = "LD_LIBRARY_PATH="
	dir := filepath.Dir(nvrtc)
	out := slices.Clone(env)
	// exec keeps the last of a repeated variable, so that is the one to extend.
	for i := len(out) - 1; i >= 0; i-- {
		if cur, ok := strings.CutPrefix(out[i], key); ok {
			if cur == "" {
				out[i] = key + dir
			} else {
				out[i] = key + dir + string(filepath.ListSeparator) + cur
			}
			return out
		}
	}
	return append(out, key+dir)
}

// runnerEnv is a custom runner's environment: the server's own, the launch
// plan's device variables, the manifest's env, and the NVRTC directory when
// the manifest takes {nvrtc}.
func runnerEnv(m runners.Manifest, base []string, envs map[string]string, v runners.Values) []string {
	env := slices.Clone(base)
	for k, val := range envs {
		env = append(env, k+"="+val)
	}
	env = append(env, m.Launch.ExpandEnv(v)...)
	if m.TakesNVRTC() {
		env = withNVRTCDir(env, v["nvrtc"])
	}
	return env
}
