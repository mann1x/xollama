# Message text that spells a control token (`prompt-segments` hook)

- Upstream v0.40.25 (#20661) renders a chat with `Segments`: template markup
  as text, message content apart, and when content spells one of the model's
  special tokens, `segmentedPrompt` (`llm/llama_server.go`) sends
  llama-server's **mixed prompt list** (markup strings, content as token IDs
  from one `/tokenize` call with `parse_special:false`, pieces split by `-1`).
- **Only an engine that takes the list gets it** (`takesMixedPrompt`,
  `llm/engine_prompt_segments.go`): stock llama-server and a `llama.cpp`
  runner always; opencoti once its pin declares `prompt_mixed_tokens_v1`
  (`engine.HasMixedPromptTokens`; opencoti row 57.159, c14 r33); any other
  custom runner never. Otherwise the prompt is one string, tokenized whole,
  exactly as before v0.40.25, and `TokenizeSegments` counts it that way.
- Why opencoti waits (#3129): r32 takes the list on its plain `/completion`
  (measured 2026-12-20, solidPC CPU, qwen2.5-1.5b: `-1` passes through,
  28 tokens evaluated, 135 generated), but session prefix reuse, the PolyKV
  pool probes and admission, and the think-budget and notice planting read
  `prompt` as text and were not checked with a list.
- Off means off: `XOLLAMA_ENGINE=llamacpp` is upstream's behaviour.
- Guard: `TestOnlyAnEngineThatTakesItIsSentAMixedPrompt` (mutation-checked).
  Registry row `prompt-segments`.

```sh
go test ./llm/ -run 'MixedPrompt|Segment'
```
