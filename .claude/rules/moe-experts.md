# A MoE model's routed experts (`moe-experts` hook)

- **Owner, 2026-12-18** (relayed by opencoti #3016, confirmed here):
  opencoti's `--moe-experts` family is a documented model setting, the
  `experts` block of `xollama.json` (`types/xollama/experts.go`, schema v14),
  so an operator never needs `XOLLAMA_ENGINE_ARGS` for it. Names and ranges
  were checked against the engine by opencoti (#3018).
- **Fields → flags**: `count` `--moe-experts`, `add` `--moe-experts-add`
  (exclusive), `norm` `--moe-expert-norm` (`token` | `renorm` |
  `global:ALPHA`, 0 < ALPHA <= 4), `decay: false` `--moe-no-expert-decay`,
  `decay_end` (0, 0.99), `threshold` (0, 10] (needs N >= 2), `layer_start` /
  `layer_end`: a fraction in (0, 1) or a whole layer index from 1, **so 1 is
  layer 1**, never "the whole model"; 0 is unset (first / last layer).
- **Everything but count/add needs one of them**: the engine only takes the
  expansion path when N differs from the native top-K or a threshold is set,
  so `norm` alone, and `count` equal to `expert_used_count` without a
  threshold, are refused as no-ops.
- **Checked at create** against the GGUF (`checkExperts`,
  `server/xollama_experts.go`, hook in `server/create.go`): no
  `expert_count` (dense), N > `expert_count` (add counts the native K),
  the native count unchanged, layer start past end (`CheckModel`, read as
  the engine does: start truncates `x*n`, end is `ceil(x*n)-1`).
- **Never left off at load** (`expertsRefusal`, `llm/engine_experts.go`,
  first in `enginePolicyRefusal`): refused by name on stock llama.cpp and on
  a pin without `moe_expert_norm_v1` (an older engine would normalize the
  same count the r30 way). Unlike the other policies, which stock simply
  does not get. Flags go out from `appendEnginePolicyArgs`, before
  `XOLLAMA_ENGINE_ARGS`.
- **Not a server default** (`ValidateDefaults`), not per request.
- Live check, on the r31 pin (2026-12-19, solidPC 3090): Gemma-4 26B-A4B
  Q4_K_M with `--experts=6`: `--moe-experts 6` on the command line, the
  engine's "routed experts per token: 6 (model default 8)" and "token
  normalization", 256 tokens at 96.9 tok/s.

```sh
go test ./types/xollama/ ./llm/ -run Experts
go test ./server/ -run ExpertCount
```

Prose: `docs/xollama/moe-experts.mdx`.
