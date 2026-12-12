---
paths:
  - server/xollama_think_default*.go
  - server/model_thinking.go
  - types/xollama/think_default*.go
  - cmd/tweak/agentic*.go
  - docs/xollama/think-budget.mdx
---

# A model's default thinking level (`think-default` hook)

- **Owner, 2026-12-12** (via backup_models #2810, confirmed here): a tag
  states its own default level, so Bonsai 2.5 (measured at xhigh) is not
  served at qwen3.8's fixed `medium`. Both the params (`think_default`, the
  publisher's) and `xollama tweak model --think-default` (the operator's,
  wins) carry it.
- **One place applies it**: `Model.Thinking()` (`withThinkDefault`), so
  `/api/show`, generate, chat, the OpenAI/Anthropic middleware lookup and the
  "supported values" error all see the same default. Never set it a second
  way at a call site. `think: true` is the one thing `ResolveThinking` keeps
  as sent, so `thinkTrueAsDefault` runs after it (upstream reads true as
  `medium` through `ThinkValue.String`).
- **The request wins** when it names a level the renderer serves, or false.
  A level the renderer lacks gets the model's level (upstream: the
  renderer's default).
- **Refused at create** (`checkThinkDefault`, a 400 via `isBadThinkDefault`)
  when the model names a renderer whose levels lack it; a model without a
  renderer is checked at load: Warn once per model and value, the renderer's
  default stands. `true` on a renderer with levels and no `true` keeps the
  renderer's level, never a refusal.
- **Off means off**: no setting, no change; `ThinkDefault` is omitempty.
- **`xollama tweak make-agentic MODEL`** writes the three thinking parameters
  (`think_default`, `think_budget`, `think_budget_message`) through a create
  FROM the model (parameters merge over the inherited ones). Its cap messages
  (`capMessages`) are the ones in use on the published tags (agentic: 28 of
  31 local tags, 2026-12-12; generic: Qwen's wording). It checks the level
  against `/api/show`'s levels before sending. It cannot remove a parameter
  (the merge only adds); say so rather than writing a null.
- Docs: `docs/xollama/think-budget.mdx` ("A model's default thinking level",
  "make-agentic"), `docs/modelfile.mdx` row. Registry row `think-default`.

```sh
go test ./server/ -run 'ThinkDefault|ModelThinking|ThinkingResolved'
go test ./cmd/tweak/ -run 'MakeAgentic|ThinkDefault'
go test ./types/xollama/ -run ThinkDefault
```
