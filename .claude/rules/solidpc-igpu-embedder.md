# solidPC's iGPU hosts the claude-hooks embedder

- Since 2026-11-27 (claude-hooks ch-33, mail #2430) the claude-hooks embedder
  (qwen3-embedding-0.6b on :38092) runs on solidPC's Radeon Renoir iGPU
  (Vulkan0, RADV RENOIR, pci `0000:18:00.0`). Every session's memory recall
  and pandorum use it. The RTX 3090 (CUDA0) is not used by it: 3090-only work
  needs no switch.
- **Before any test that touches the iGPU** (the Vulkan gates
  `scripts/gates/vulkan-linux.sh`, `vulkan-cache.sh`, `vulkan-mlock.sh`, an
  iGPU measurement, a Vulkan device listing), claim `solidpc` with `--perf`,
  then move the embedder to the CPU; **always put it back afterwards**, after
  a failed or aborted test too:

  ```sh
  claude-hooks-daemon-ctl embedder switch cpu --reason "xollama: <what you test>"
  # ... the iGPU test ...
  claude-hooks-daemon-ctl embedder reset    # back to the iGPU, mandatory
  claude-hooks-daemon-ctl embedder status   # expect: backend: vulkan (config), Vulkan0 RENOIR
  ```

- The CPU setting survives daemon restarts until `reset`, so a forgotten
  reset leaves every session on a ~10x slower embedder. The switch waits for
  the embedder to go idle (up to 120 s) and takes 5 to 7 s each way. Wrap the
  test so `reset` runs on every exit path (`trap ... EXIT`).
- Reference: claude-hooks `docs/llamafile-integration.md`, "Switching the
  backend at runtime".
