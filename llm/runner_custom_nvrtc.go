package llm

import (
	"runtime"
	"slices"
	"strings"

	"github.com/ollama/ollama/runners"
)

// withNVRTCDir puts the directory of the NVRTC handed to a runner ({nvrtc})
// first on the runner's library search path: LD_LIBRARY_PATH on Linux, PATH
// on Windows.
//
// NVRTC opens its builtins by name (libnvrtc-builtins.so.13.0,
// nvrtc-builtins64_130.dll), and neither loader looks beside the library that
// asks: libnvrtc.so has no RUNPATH, and Windows searches the application's
// directory, the system directories and PATH, not the folder of a DLL loaded
// by its full path. A runner given the payload's NVRTC on a host without that
// CUDA version's toolkit failed every CUDA load with "failed to open
// libnvrtc-builtins.so.13.0" (solidPC, 2026-12-14, RustingStrata 1.8.2 on the
// v0.40.22-xollama payload). The directory is the payload's cuda_v13, the one
// stock llama-server already gets. macOS has no CUDA. The runner's
// environment is otherwise left as it was: nothing is added when no NVRTC was
// handed over.
func withNVRTCDir(env []string, nvrtc string) []string {
	return withNVRTCDirOn(env, nvrtc, runtime.GOOS)
}

func withNVRTCDirOn(env []string, nvrtc, goos string) []string {
	if nvrtc == "" {
		return env
	}
	key, sep := "LD_LIBRARY_PATH", ":"
	switch goos {
	case "linux":
	case "windows":
		key, sep = "PATH", ";"
	default:
		return env
	}
	dir := nvrtc[:max(strings.LastIndexAny(nvrtc, `/\`), 0)]
	out := slices.Clone(env)
	// exec keeps the last of a repeated variable, so that is the one to
	// extend. Windows names are case-insensitive (Path, PATH).
	for i := len(out) - 1; i >= 0; i-- {
		name, cur, ok := strings.Cut(out[i], "=")
		if !ok || name != key && (goos != "windows" || !strings.EqualFold(name, key)) {
			continue
		}
		if cur == "" {
			out[i] = name + "=" + dir
		} else {
			out[i] = name + "=" + dir + sep + cur
		}
		return out
	}
	return append(out, key+"="+dir)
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
