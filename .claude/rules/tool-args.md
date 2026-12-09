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
- **A call the engine takes back is dropped** (`dropAbandonedToolCall`,
  second hook line, before the delta's `tool_calls` are read). opencoti marks
  it with `choices[0].delta.x_tool_call_abandoned` = {index, id, name, reason,
  channel}, and the call held for that index is dropped:
  - `unparsable` (`tool_call_abandon_v1`, bug-3907, pinned since c14): the
    call stopped parsing, and its text arrives as content on the same chunk.
  - `replaced` (`tool_call_args_replace_v1`, 0964, bug-4481, r27): the
    "Invalid diff" case. A bad escape re-parsed into arguments that do not
    extend what was streamed, so the engine sends the call again whole, at the
    same index under a new id. Diverged content is re-sent whole: a
    duplicate, never a loss (the engine's contract).
  Without the drop, a replaced call's arguments were glued to the old ones,
  and an unparsable call came back twice. Guards
  `TestAReplacedToolCallIsTakenAsResent` and
  `TestAnUnparsableToolCallIsNotMadeOrRepeated`, both of which fail with the
  hook disabled.
- **Off means off.** The hook only fires when `s.usedOpencoti` is true, so
  stock llama.cpp keeps upstream's error.
- Registry row `tool-args`. Guards: `llm/engine_tool_args_test.go`, and the
  opencoti test fails with the hook disabled.

```sh
go test ./llm/ -run 'BadToolCallArguments|AccumulatedToolCalls|Replaced|Unparsable'
```
