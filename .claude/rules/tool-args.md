---
paths:
  - llm/engine_tool_args.go
  - llm/engine_tool_args_test.go
  - llm/llama_server.go
---

# Tool-call arguments that are not JSON (`tool-args` hook)

- A model can write a tool call whose arguments are not valid JSON, for
  example `"e:\\Users\ nina"`, a Windows path with a bad escape (mail #2631:
  Cyber Tiel Neuromancer on pandorum, about 25% of one rollout's attempts).
  Upstream's `accumulatedToolCalls` failed the whole turn, so the client got
  an HTTP 500 and the generation was lost.
- **On opencoti the call is returned as content, not made**
  (`badToolCallsAsContent`, `llm/engine_tool_args.go`; owner 2026-12-07:
  "raw text as content"). The content gets a line
  `[tool call <name> not made: its arguments are not valid JSON (<error>)]`
  followed by the raw arguments, and the log gets a Warn. Calls whose
  arguments parse are still made, and the turn ends with its own done reason.
  The agent sees what it sent and can try again.
- **Never repair the escape.** Fixing the escape is the template's and the
  model's job (owner 2026-12-05). Only the generation is kept.
- **The engine half is opencoti's.** `common/chat.cpp`'s `string_diff`
  throws `Invalid diff: ... not found at start of ...` when the partial parse
  decodes an escaped prefix differently between two chunks. The stream then
  ends in an error event, and xOllama reports it as an error
  (`engine-stream-error`). Asked of opencoti in mail #2633: degrade there too.
  Don't work around it here.
- **Off means off.** The hook only fires when `s.usedOpencoti` is true, so
  stock llama.cpp keeps upstream's error.
- Registry row `tool-args`. Guards: `llm/engine_tool_args_test.go`, and the
  opencoti test fails with the hook disabled.

```sh
go test ./llm/ -run 'BadToolCallArguments|AccumulatedToolCalls'
```
