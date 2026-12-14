package runners

import "slices"

// TakesNVRTC reports whether the runner's launch has an {nvrtc}: the runner
// compiles its CUDA kernels at run time with the NVRTC xOllama ships.
func (m Manifest) TakesNVRTC() bool {
	return slices.ContainsFunc(append(slices.Clone(m.Launch.Args), envValues(m.Launch.Env)...), func(s string) bool {
		return slices.Contains(placeholders(s), "nvrtc")
	})
}
