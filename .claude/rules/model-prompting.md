---
paths:
  - model/renderers/**
  - model/parsers/**
  - thinking/**
  - harmony/**
  - template/**
  - openai/xollama_reasoning_content*.go
---

# Renderers, parsers and thinking

- A renderer implements `Render(messages, tools, think) (string, error)` and
  `LeadingBOS() string` (interface in `model/renderers/renderer.go`). Wire the
  name into `rendererForName`, or call `renderers.Register` for out-of-tree ones.
- Output parsing lives in `model/parsers/parsers.go`. Renderer and parser names
  are resolved from the `Renderer` / `Parser` fields in `types/model/config.go`.
- Optional parser interfaces in `model/parsers/parsers.go`: `ThinkingTags()`
  (read via `ThinkingTagsForParser`) and `ToolCallTags()` (`ToolCallTagger`,
  read via `ToolCallStartTagForParser`, implemented by `model/parsers/gemma4.go`,
  `model/parsers/qwen35.go`, `model/parsers/ripple.go` and
  `model/parsers/deepseek41.go`). The thinking budget is spent across the whole
  response (`reasoning_budget_scope: "response"` in `llm/llama_server.go`), not
  per thinking block; the tool-call open tag rides along as
  `ThinkBudgetResetTag` (`thinkBudgetResetTagForCompletion` in
  `server/routes.go`) so thinking that led to a tool call does not count
  against later thinking.
- **Thinking tags that are ordinary text** (several tokens merging with the
  newline after them, Ripple's in `model/parsers/ripple.go`) say so through
  `ThinkingTagsAsText` (read via `ThinkingTagsAreTextForParser`);
  `thinkingTagsTextForCompletion` (`server/routes.go`) sets
  `CompletionRequest.ThinkingTagsText` (`llm/server.go`), and the runner arms
  the budget on them only when the engine's `GET /props` lists
  `reasoning_tags_text_v1` (`matchesReasoningTagsAsText`,
  `llm/llama_server.go`; opencoti c14 r17 on). Elsewhere (stock
  llama-server, an older opencoti) the budget is left off and not held, though
  the response still reports it as applied: `thinkBudgetApplied` comes from the
  route, which does not know the runner's engine (the fork's known gap, as on
  MLX).
- **An OpenAI message's earlier reasoning is read as `reasoning_content` too**
  (`Message.UnmarshalJSON` in `openai/xollama_reasoning_content.go`, additive,
  owner 2026-12-13): upstream reads only `reasoning`, so a client sending
  `reasoning_content` (llama-server, vLLM, DeepSeek) lost it from the prompt.
  `reasoning` wins when both are present; `XOLLAMA_ENGINE=llamacpp` decodes as
  upstream. Guard: `openai/xollama_reasoning_content_test.go` (fails with the
  file removed).
- **A Windows path in a qwen array/object parameter** (`tool-path-backslash`
  hook, `toolJSON` in `model/parsers/qwen3coder_paths.go`, called from
  `parseTypedToolValue` in `model/parsers/qwen3coder.go`): a path's `\r \t \n`
  keeps its backslash; text still not JSON, for a parameter that takes no
  string, gets its invalid escapes (`\U`, `\m`) doubled once. Never repair other
  text. Guard: `model/parsers/qwen3coder_paths_test.go`.
