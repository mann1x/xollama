package llm

// runnerOnCPU reports whether this load is a custom runner given no GPU,
// which therefore runs on its CPU backend. A runner prints none of
// llama-server's buffer lines, so MemorySize falls back to the file size, and
// upstream counts that fallback as VRAM: `ps` showed "100% GPU" for a
// Magnitude load on a Raspberry Pi with no GPU (dietpi5, 2026-12-15). Stock
// llama.cpp and opencoti keep upstream's figures.
func (s *llamaServerRunner) runnerOnCPU() bool {
	return IsCustomRunner(s.launch.config.enginePin()) && len(s.gpus) == 0
}
