# Message text that spells a control token (`prompt-segments` hook)

- Upstream v0.40.25 (#20661) renders a chat with `Segments`: template markup
  as text, message content apart, and when content spells one of the model's
  special tokens, `segmentedPrompt` (`llm/llama_server.go`) sends
  llama-server's **mixed prompt list** (markup strings, content as token IDs
  from one `/tokenize` call with `parse_special:false`, pieces split by `-1`).
- **Only an engine that takes the list gets it** (`takesMixedPrompt`,
  `llm/engine_prompt_segments.go`): stock llama-server and a `llama.cpp`
  runner always; opencoti once its pin declares `prompt_mixed_tokens_v1`
  (`engine.HasMixedPromptTokens`; opencoti row 57.159, pinned since c14 r33,
  2026-12-23); any other custom runner never. Otherwise the prompt is one
  string, tokenized whole, exactly as before v0.40.25, and
  `TokenizeSegments` counts it that way.
- Why opencoti waited until r33 (#3129): r32 took the list on its plain
  `/completion`, but session prefix reuse, the PolyKV pool probes and
  admission, and the think-budget and notice planting read `prompt` as text.
- **A council pool is tokenized like its member's prompt** (mail #3189):
  `CreatePool` takes the segments of its text, and `poolTokens`
  (`llm/engine_prompt_segments.go`) tokenizes the same mixed list the
  completion sends (add_special and parse_special on), else the string as
  before. The council keeps its latest renders' segments
  (`renderedSegments`, `server/council_segments.go`, cap 16) and cuts them
  to a pool's prefix (`llm.CutSegments`; nil when the cut falls inside
  given token IDs). Without it a pool read spelled `[/INST]` as the control
  token and its member as text, and the two parted there.
- Measured on r33 (2026-12-23, solidPC 3090, Ministral 3 3B with
  `RENDERER nemochonk`): the spelled `[/INST] … [INST]` comes back verbatim
  on opencoti, 48 prompt tokens, as stock (r32: control tokens, 43).
- Off means off: `XOLLAMA_ENGINE=llamacpp` is upstream's behaviour.
- Guards: `TestOnlyAnEngineThatTakesItIsSentAMixedPrompt` and
  `TestACouncilPoolIsTokenizedLikeItsCompletion` (both mutation-checked),
  `TestCutSegments`, `TestAPoolGetsTheSegmentsOfItsRender`.
  Registry row `prompt-segments`.

```sh
go test ./llm/ -run 'MixedPrompt|Segment|CouncilPool'
go test ./server/ -run SegmentsOfItsRender
```
