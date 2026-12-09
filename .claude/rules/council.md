---
paths:
  - internal/council/**
  - server/council.go
  - server/council_test.go
  - server/council_polykv.go
  - server/council_polykv_test.go
  - server/council_compaction.go
  - server/council_compaction_prompts.go
  - server/council_compaction_test.go
  - server/council_remote.go
  - server/council_remote_test.go
  - server/council_state.go
  - server/council_state_test.go
  - server/council_continue.go
  - server/council_continue_test.go
  - server/council_tools.go
  - server/council_tools_test.go
  - server/council_cloud.go
  - server/council_cloud_test.go
  - api/xollama_tools.go
  - api/xollama_tools_test.go
  - llm/engine_council.go
  - llm/engine_council_test.go
  - llm/engine_council_slots.go
  - llm/engine_council_slots_test.go
  - llm/engine_window.go
  - llm/engine_window_test.go
  - cmd/council_run.go
  - cmd/council_run_test.go
  - app/ui/council.go
  - app/ui/council_test.go
  - app/ui/app/src/hooks/useCouncil.ts
  - app/ui/app/src/components/CouncilBadge.tsx
  - app/ui/app/src/components/DeliberationButton.tsx
  - docs/xollama/council.mdx
  - docs/features/council.md
  - plans/agentic-council-chat.md
  - plans/council-eval/**
---

# Serving a council turn

- `internal/council/` is the runner and knows nothing about HTTP, the
  scheduler or the engine: a `Model` makes each member's call. `Run` in
  `internal/council/run.go` goes `Decide` (route-only) → `Direct`, or plan →
  researchers ∥ → critics ∥ → synthesizer with a bounded revise loop, on
  `errgroup`; the first member error cancels the rest. It is the runner the
  Phase 1 bake-off chose over eino, langgraphgo and trpc-agent-go
  (`plans/agentic-council-chat.md`); `plans/council-eval/` is its own Go
  module and never touches xollama's `go.mod`.
- `DefaultCharter` in `internal/council/steps.go` matches the Phase 0 probe
  (`plans/council-eval/probe/council_tree.py`). Change its bytes and the
  measured numbers no longer describe the shipped prompt — re-measure.
- **The prompt layout (9.3) is one shared prefix.** Every member sends an
  explicitly empty system message (explicit, or ChatHandler adds the model's
  SYSTEM), then the conversation. The charter opens the route and plan
  requests (`routeRequest`, `planMsg`); without it the route decision sends
  real questions direct (measured: 2 of 6). `Config.System` (the client's,
  else the model's system prompt) goes only to the synthesizer and a direct
  answer, after their role. `conversationEnd` finds the council's first message
  with `council.IsPlannerRequest`, never a bare `HasPrefix("ROLE: PLANNER.")`:
  the charter now precedes it.
- **Keep only a root the engine gave the owner** (`PoolInfo.OwnedBy`). The
  engine answers `owner: null` -- and creates the pool anyway -- when the
  asked session holds no live allocation, and it releases only *owned* pools
  when a session ends. An unowned root kept in `councilRoots` leaks a pinned
  pool seat forever (bug-141: three orphans on b133, half of `pools_max` 6,
  from idle promotions after a client closed its sessions). `buildRoot` keeps
  a root only if owned; `promoteRoot` releases one that came back unowned.
- `server/council.go` is additive; the hook is one `if councilServes(...)` in
  `ChatHandler` (`server/routes.go`), after the remote-model branch and before
  the capability checks. Registry row `council` in
  `docs/protocols/UPSTREAM-SYNC.md`.
- `councilServes` is false for a model without an enabled council, a request
  with no messages, a `format` (the client is steering the output itself),
  a `num_predict` below `councilMinReply` (64: a probe of the model, such as
  Cerebriline's one-token template probe read for `prompt_eval_count`), a
  request without tools and without `council_chat_state` whose messages
  already hold tool calls (a generic client's housekeeping: Cerebriline's
  compaction took 13.5 minutes through the council on 0427; guard
  `TestAToolTasksHousekeepingIsAnsweredPlainly`), and any member's own turn. Tools without `council_chat_state` are a
  generic harness's and ARE the council's (owner, 2026-09-30: a council must
  work driven by a harness that does not know it is one). Members
  are marked with the
  `councilMemberKey` gin context key — never a header, so no client can set it
  and no member can convene the council again.
- Every member is an ordinary chat turn served in process through
  `ChatHandler`, thinking off unless its role states `council.<role>.think`.
  A thinking role is sent an explicit **token** budget
  (`council.ThinkBudget(setting, r.MaxTokens, window)`), never a level, as
  `think: true` plus `options.think_budget` (the fork's split refuses a number
  in `think` with a 400); a cloud model or a stock ollama gets `think: true`
  alone (`councilTakesBudget`). The
  budget is **inside** the reply cap: `num_predict` is the cap, never
  cap + budget (Cerebriline's output budget, 11.29). With a cap, a level is
  its share of the cap, `on` is medium, and a token count is held to 4/5 of
  the cap. Only a member whose own model sets its cap (cap 0) takes a level
  as a share of its window and `on` as `DefaultCouncilThinkBudget` (2048):
  `medium` at 131k of window let a member loop past 29k tokens live.
  Every member's instruction ends with the Output Budget section
  (`budgetNote`, `internal/council/steps.go`); keep its wording Cerebriline's.
- **A reply cap belongs to the model the request runs on** (`maxTok(cfg,
  role, model, host)`, `internal/council/steps.go`). A role's stated
  `max_tokens` holds on its own model only. Every call runs on its role's
  model: the front on the synthesizer's (model, host, `numCtx`), the route
  decision and the direct answer on the planner's; the direct answer's cap is
  `directTok` (the synthesizer's on the council's model, else the planner's
  own). On
  the council's own model an unstated cap is `cfg.OutputBudget()`: the least
  of 3/4 of `cfg.Window`, `cfg.Ceiling` (`council.max_tokens`, default
  16384) and the Modelfile `num_predict` (`cfg.LeadMaxTokens`) -- always a
  number, because the owner's window is booked for it. The server sets
  `cfg.Window` before `Direct` (from num_ctx) and again from the tree. On another model it is 0: nothing is
  sent and that model's template (its Modelfile, or the remote endpoint's)
  decides. `councilReserve` counts only `cfg.OnLead` roles, so a cloud
  role's 128k cap books nothing in the owner; each books its cap, which
  holds its thinking. The builder's levels are shares of the role's cap
  (`builtThink`, `internal/council/build.go`). A member on another model
  sheds the client's `num_predict` and `num_ctx` (they are the council's) and
  takes its role's `num_ctx` (`council.<role>.num_ctx`, needs `model`,
  schema v5). Guards: `TestAReplyCapFollowsTheModelItRunsOn`,
  `TestTheReserveCountsOnlyTheRolesOnTheCouncilsModel`,
  `TestTheReserveBooksTheCapsWithTheThinkingInside`,
  `TestARemoteRoleTakesItsOwnCapAndWindow`, `TestEveryCallRunsOnItsRolesModel`,
  `TestTheDirectAnswerTakesItsModelsCap`. On a tool turn a writer (`writes`) gets at
  least `writeMaxTokens` (16384, `internal/council/cut.go`): an edit carries
  old + new text in one call, and a 3,072 cap cut the medium council's fix
  three times. `done_reason "length"` reaches it as `Reply.Cut`; a cut writer
  with no call is asked again once (`maxCuts`), never more. `Stream` reads only `Message.Content`, so
  the reasoning is dropped. The route-only decision never carries `think`.
  A token budget carries `think_budget_message` (`councilBudgetMessage`: the
  client's, else the council model's), local or remote; never invent one.
  Guard: `TestABudgetGoesWithTheModelsBudgetMessage`. Each parallel member gets its own engine session
  named under the conversation's (`<session>~researcher-1`); the planner keeps
  the conversation's session so a direct answer hits the same cache as a plain
  chat. Deliberation streams as thinking, the answer as content, through
  `writeChatResponse`; `think: false` or `council.show_deliberation off` sends
  the answer alone.
- **Member tags (`council_tags_v1`).** Every thinking chunk carries
  `ChatResponse.Council` (`api.CouncilTag` in `api/xollama_council.go`,
  `council` hook in `api/types.go`): role, index, round of the one member it
  holds, from `thinkingTags.add` in `server/council.go`. Content chunks carry
  none; the headings stay for clients that read thinking as text. Clients gate
  on `XollamaIdentity.Features` (`/api/xollama`, `xollamaFeatures` in
  `server/identity.go`), never on a version — a dev build is `0.0.0`. A name
  never changes meaning; a changed contract is a new `…_v2`. Guards:
  `TestEveryThinkingChunkNamesItsMember`, `TestTheIdentityNamesTheFeatures`.
- **Client placement (`client_placement_v1`).** `ChatRequest.Placement`
  (`api.Placement` in `api/xollama_placement.go`, `council` hook in
  `api/types.go`) is for a client that builds its own pools through
  `/api/engine`. `clientPlacement(c, req)`, the line before `councilServes`
  in `server/routes.go`, hands a plain turn's `pool_id`/`num_ctx`/`num_ctx_min`
  to the engine through `councilPlacementKey`; a member's own turn keeps the
  council's. A council turn reads only `PoolID`: `createRoot` forks the
  conversation root from it when the prompt starts with the pool's tokens,
  else builds its own beside it, and never releases the client's pool. A
  different pool next turn lets the old root go (`samePool`), since the
  engine releases no pool with a child. Guards:
  `TestAPlainTurnCarriesTheClientsPlacement`,
  `TestACouncilRootStandsOnTheClientsPool`,
  `TestAClientPoolThatDoesNotMatchIsLeftAlone`,
  `TestANewClientPoolLetsTheOldRootGo`.
- Parallel members need parallel slots — see
  `.claude/rules/dynamic-slots.md`.
- Guards in `server/council_test.go`: `TestToolsAndFormatBypassTheCouncil`,
  `TestAModelWithoutACouncilIsUntouched`,
  `TestEveryParallelMemberHasItsOwnSession`. Prose: `docs/xollama/council.mdx`
  (users), `docs/features/council.md` (maintainers), `docs/xollama/tweak.mdx`
  (setting it).
- **PolyKV (Phase 4).** `server/council_polykv.go` builds one tree per turn
  when the runner implements `llm.PolyKV` (opencoti, `polykv_subpools_v1` +
  `kv_status_v1`, `CouncilPools > 0`, affinity on). The planner is the owner:
  it books the window on the conversation's session. P1 (the conversation),
  P2r (+ plan), P2f (+ findings) and P3s (+ critiques) are each built once,
  forked from the longest prefix already built, and pinned to the owner.
  Workers attach with `pool_id` and no window. A council is a living thing
  until its client leaves (the owner's ruling, 2026-09-28): `leaveWorker`
  only takes a worker off its layer, and its session stays open across calls,
  trips and turns, so the engine resumes it from its own cache (opencoti #526;
  closed after every call, a resumed synthesizer re-prefilled ~18k of 21k
  tokens, ab-4). `closeSessions` closes the turn's member sessions only when
  the request context ended, i.e. the client left. Pools are released newest
  first, and the owner is never closed. A pool the engine will not release is
  named at Warn by `unreleased()` (`server/council_polykv.go`): its cells stay
  booked in the owner until the session ends (bug-118), the line that explains
  a refusal minutes later. A root the engine still refuses or that nothing
  folded, a root whose text cannot be rendered, and a member that runs unpooled
  are Warn too, never Debug (`server/council_loud_test.go`). Guards:
  `TestAResumedMemberReattachesToItsStage`,
  `TestAClientThatLeavesClosesItsCouncilsSessions`.
- A layer is the rendered prompt up to `councilSentinel`, and must be a byte
  prefix of the member's own rendered prompt, or the member has no layer. On
  an owned tree it then runs on the owner's session inside its window
  (`ownerWindow`), one at a time under `councilTree.onOwner` (`place` returns
  the unlock); booked on its own session it is never admitted beside a full
  owner (b137). Only an unowned tree runs it unpooled. Pool
  id 0 is valid: `Placement.PoolID` is `*int` and never compared `> 0`.
- The owner's window follows `/kv` pressure. `begin` grows it back when nothing
  is refused. `finish` shrinks it, deferred, only under pressure and only if
  that gives back at least 4096 cells or 10 %.
- **Compaction is Cerebriline's, ported** (Phase 8,
  `server/council_compaction.go`). Its numbers are Cerebriline's defaults,
  cited in the constants; change one only against a measurement. The
  prompts (`council_compaction_prompts.go`) are its texts adapted to chat —
  keep the structure. Rules that tests hold:
  - a fold is the writer's one pass by default (owner, 2026-09-30):
    `council.context.review` and `.retrospective` are off when unset (nil
    means off in `types/xollama/council.go`, `review: false,
    retrospective: false` in `newCouncilCompactor`); each is opt-in;
  - the system message is never changed: the summary is a user message
    after it, so the root's system part survives a fold;
  - a record per conversation, applied every turn and dropped on a hash
    mismatch; a later fold folds only what follows the summary
    (`n = prevN + …`);
  - the window is the grant only on an owned tree: an unowned tree's grant
    is per request (2 in the fake) and hung the idle fold;
  - "did it fold" is the record changing, never the message count (a fold of
    one message plus a summary keeps the length);
  - a fold that does not shrink is discarded;
  - nothing is sent that does not fit the window: the writer only when the
    measured conversation + instruction + reply fit, else the text path in
    pieces (bug-134: a 6,656 grant under a 9.5k conversation refused the
    writer three times, and a one-piece text request waited out admission
    while the next turn waited on it). The budget floor is
    `min(4096, window/8)`. The trigger is capped by `compactionWriterTrigger`
    so the writer fits when it fires (conversation + instruction + largest
    budget), never below half the window;
  - on an owned tree, a compaction call that does not read the root (text
    path, its reviewers, the retrospective) runs on the owner's session
    inside its window (`ownerWindow`), never on a session of its own: that
    one is booked beside the owner and is never admitted once the owner holds
    the pool (bug-135). Calls on one session take turns, and the kept root
    goes first (`dropKept`, bug-137): it holds what the fold replaces;
  - a resize's new window is `window_new`; `window` is the old one
    (bug-136). Test the engine client against opencoti's real bodies;
  - a review that cannot fork the conversation on an owned tree is skipped,
    never run unpooled (bug-138): unpooled it reads the whole conversation
    on a booking the engine never admits beside a full owner;
  - idle goroutines join `councilIdle`; a test that serves a council must
    `councilIdle.Wait()` before it reads the fake, or `-race` fires. Folds
    go through `councilCompacting` (`singleflight`).
  Guards in `server/council_compaction_test.go`.
- **The conversation is held once.** The planner runs attached to P1
  (`buildRoot`, before its first call), never with its own copy beside it:
  two copies filled the owner's tree at ~45 % of the window, so compaction
  never fired and refused pools stranded the turn. The first turn's P1 is
  unowned and needs `pool_unowned_v1`; `promoteRoot` gives the owner its own
  while idle, and the next turn `councilRoots.wait`s for it (built beside the
  turn's own, the two filled the window — measured). A kept P1 is adopted
  only while the owner's allocation lives and on the same runner: a closed
  allocation takes its pools with it, and the id may name another's. The
  engine refuses to release a pool with a child, so extending forks and
  keeps the parent; cap the chain (`councilRootChain`) and rebuild on
  recurrent models. The compaction writer is a turn of the conversation on
  the root, never the old turns pasted anew.
  `llm.ErrSessionFull` ("compact the session", a 503) compacts and retries
  the root once. Guards in `server/council_polykv_test.go`.
- **`num_ctx 0` is the whole pool on PolyKV only** (`polykv-window` hook,
  `llm/engine_window.go`). With `pool_unowned_v1` the tree is `unowned`: pools
  carry `"unowned": true`, the planner no placement, and `begin`/`finish`
  never resize the owner. Never let 0 mean this on stock llama.cpp or on
  opencoti without pools: there upstream clamps it to 4.
- **Roles elsewhere (Phase 7).** `council.<role>.model` reaches a cloud model
  through `ChatHandler`'s own cloud branch; `council.<role>.host` (needs
  `model`) is served by `server/council_remote.go` over `api.Client`, with no
  session, placement or pool. A host is called only when
  `XOLLAMA_COUNCIL_HOSTS` lists it: a pulled council would otherwise send every
  conversation to whatever it names. Never relax that to "any" by default.
  The fallback rule lives in `internal/council` `call`: a researcher or critic
  that failed on another model or host is rerun on the council's model; a
  planner or synthesizer failure is the turn's. A canceled turn never retries.
- **A token budget only where it is understood** (`councilTakesBudget`,
  `server/council_remote.go`). ollama.com refuses a numeric `think` ("think
  must be a boolean or string"), and stock ollama has no budget. Cloud is what
  the server reports (`Config.RemoteHost`/`RemoteModel`, `/api/show`
  `remote_host`), never the name alone: a pulled cloud tag can be called
  anything (cline's rule). Another server is asked `/api/xollama`
  (`api.IsXollama`) and `/api/show`, cached 5 min in `councilProbes`; any
  doubt sends `think: true`, which every server accepts. A cloud *reference*
  (`…-cloud`, `…:cloud`) is cloud by name on every server: its `/api/show` is
  answered by ollama.com with no `remote_host` (measured on eleven2go).
- **A role that does not think sends `think: false`, never nil**, on every
  model: nil on a thinking model means true upstream, and `qwen3:8b` spent its
  whole 384-token cap reasoning and answered nothing. False is accepted by a
  model that cannot think.
- **A remote reply is whole only with its `done` line.** A dropped connection
  ends the stream without an error; `remote()` fails it, and the runner treats
  an empty reply from a member elsewhere as a failure too.
- **A council starts with a slot per parallel member** (`CouncilSlots`, from
  `councilSlots` in `server/council_polykv.go`; `councilLive` /
  `councilSlotArgs` in `llm/engine_council_slots.go`, `council` hooks in
  `llm/llama_server.go` and `llm/engine_estimate.go`). Workers are charged to
  the owner, so they need no cells, but each needs a slot: with `-np 1` the
  engine deferred researcher 2 until researcher 1 released slot 0 (ab-3,
  opencoti #501), and the elastic controller did not grow (3 s saturation +
  512 MiB free-VRAM guard). `-np` = the engine's parallel ceiling
  (`resolveSlotPlan(...).Max`: slots.max, `XOLLAMA_MAX_PARALLEL` or 4), never
  below the council's local width (owner's ruling 2026-09-28: a council
  follows the engine's parallel slots). `-c` is unchanged (never × the width),
  and `--kv-unified` is forced. None of this applies on stock, to a
  single-sequence model, or with `kv.unified: false`. The estimate counts the
  live slots as sequences only.
  `councilSlots` is the floor and counts local members only: max(researchers,
  critics + 1 for the synthesizer beside the critics' reviews), at least 1. A
  role with a host, or on a cloud model, takes no slot here.
- **Cloud members are counted apart** (`server/council_cloud.go`):
  `council.cloud_parallel` (default 3, at most 16) at a time, one count per
  council model shared by every turn (`councilCloud`). `takeCloud` in `stream`
  runs after the host branch; a remote host is not counted.
- **Defaults: 2 researchers, 1 critic** (owner's ruling 2026-09-27: a second
  critic of the same model added nothing; it pays when it is another model).
  Server tests state two critics in `councilOn()` to cover indices.
- **Shared reads** (`internal/council/reads.go`): `SharedReads` indexes the
  turn's read-only results from the client's tail (key = tool + canonical
  args → the forwarded id that answered it; a non-read-only result clears
  it); `cfg.result` answers a member from it in place, `forwarded` skips it,
  `once` forwards a repeated read of one step once. Never pushed to a member
  that did not ask (owner's condition). Evidence points at the source ref.
- **`VERDICT: CONFIRMED path:line`** (`Confirmed`, steps.go): offered to
  critics on tool turns; the first confirmation cancels the other critics
  (`stoppedCritique`, their suspensions dropped), overrides `REVISE`, and
  `confirmedNote` tells the synthesizer to make that change first.
- **One council across turns (10.5)**: `internal/council/continue.go`
  (`RouteContinue`, `Kept`, `continueNote`), `server/council_continue.go`
  (`councilKept` per session, `keepDeliberation`, `previousDeliberation`), state
  fields 6-8 (`kept`, `kept_n`, `kept_prefix`). The planner is offered
  `continue` only with `cfg.Previous`; continue runs the synthesizer alone on
  the kept plan + last round, copied into this turn's progress (so a
  suspended synthesizer resumes). A direct answer carries `cfg.Previous`
  forward; a council/continue answer replaces it. Bound to a hash of role +
  content of the messages up to the answered user turn; a newer user message
  must extend it. Guards: `TestAContinuedTurnGoesStraightToTheSynthesizer`,
  `TestTheNextTurnContinuesTheSameCouncil`.
  The continue note (`continuedNote`) quotes the user's reply (`cfg.request`,
  cut at `maxQuotedReply`) and says the record above answered the earlier
  message. Without the quote, on the council gate's "And if the leak were 20
  litres a minute?", the synthesizer repeated the record's 26 min 40 s in 5 of
  6 seeds; with it, 1 of 6 (replay of the logged prompt, 2026-10-09). Guard:
  `TestTheContinueNoteQuotesTheReply`.
- **`slots.live`** replaces `OLLAMA_NUM_PARALLEL` only when opencoti serves
  (`server/slots_live.go`, `slots-live` hook). Never set the parallel env for
  a council on opencoti: `-c` is `num_ctx × slots`, and 4 × 131k did not fit.
- **Recurrent-state models.** When `/kv` reports an `rs` block (`begin` reads
  it on every turn, including the first, before any booking exists) each
  pool holds one of a few state cells. Building a new layer first releases
  every layer that has no worker on it, no child and is not the
  conversation's; the new layer then forks P1. Without this a 131k turn
  deadlocked on its synthesizer (bug-118). Guard:
  `TestARecurrentModelReleasesEachStageItHasFinished`. A released layer is
  never a parent and never released again at the turn's end.
- The launch adds `councilPoolSeats` (`2 + 2 × rounds` + `councilRootChain`) pool seats, and only
  for a council whose `polykv` is not `off`. Guards:
  `server/council_polykv_test.go` (a fake engine records the tree) and
  `llm/engine_council_test.go`. Measured result: plan Phase 4.
- **Chat only.** The hook is in `ChatHandler`; `/api/generate` and
  `/v1/completions` serve a council model as the plain model. Upstream's
  one-shot `xollama run <model> "…"` uses `/api/generate`, so `RunHandler`
  sends it through `chat()` when `/api/show` says the council is on
  (`runsAsCouncil` / `runCouncilOnce` in `cmd/council_run.go`, one `council`
  hook line in `cmd/cmd.go`); `--format` keeps generate. Guarded by
  `cmd/council_run_test.go`. Found by the Phase 5 CLI walkthrough, where the
  one-shot run silently answered without the council.
- **Desktop app (option C, 2026-09-26).** The app does not change what a
  council is; it only shows it:
  - a `CouncilBadge` in the model picker, from `/api/show`
    `xollama.council.enabled` (`useIsCouncil`). Only pulled local models are
    asked;
  - a `DeliberationButton` in place of upstream's think buttons, whose flags
    are false for a council. It is on by default, like `show_deliberation`,
    and kept per browser in `localStorage`, never in upstream's
    `ThinkEnabled`, which defaults to off.
  The app backend drops every `think:false` ("only set Think if it's actually
  requesting thinking"), so `councilThink` (`app/ui/council.go`, `council`
  hook in `app/ui/ui.go`) puts it back for a council only. `app/ui` is built
  only for Windows and macOS; `council.go` has no build tag so its test runs
  on Linux. Never a per-chat council switch or a write of the model's config
  from the UI: those were options A and B, and the owner chose C. Do not
  Prettier-format upstream's `ChatForm.tsx`; it rewrites about 160 lines.
- **A member's read ends with the context, never only with its handler.**
  Upstream's `processPending` skips a pending request whose context ended
  without answering it, so a member being scheduled when the client leaves
  never returns from `ChatHandler`. `councilMembers.Stream` closes the pipe
  through `context.AfterFunc`; every send on the turn's `ch` selects on the
  request context. A turn left hanging holds its root, and the next turn on
  the conversation waits on it in `rootRegistry.wait` (bug-142, found by the
  live resume check). Guarded by `TestALeftTurnEndsWhileAMemberIsUnanswered`.
- **`council_chat_state_v1`** (`server/council_state.go`): opt-in by a
  present `council_chat_state` on the request (even `""`). A sealed blob goes
  on a chunk of its own at each checkpoint of `council.RunFrom`, and on the
  done chunk with empty progress plus the compaction record. It is bound to
  the history before the last user message and to that message. Anything
  unreadable is a fresh start, never an error. Add a field with a new protobuf
  number; a changed meaning is a new feature name. The key is
  `<models>/council-state.key`, written through `fsowner`.
- **A generic client** (tools, no `council_chat_state`; `server/council_held.go`,
  `internal/council/generic.go`): the server keeps the sealed resume point by
  the conversation's session (`councilHeld`, 64 conversations, 2 h) and sends
  none. Tools no client marked read-only are marked from their names
  (`InferReadOnly`; a client that marks any is taken at its word). Check
  words (`check`, `lint`, `validate`, `verify`, `diagnose`) read: a parse
  check is how members find a syntax error's line, and 0428 had no member
  able to call `check_file` (guard `TestReadOnlyIsInferredOnlyWhenTheClientMarksNone`).
  A write still wins (`run_check` is a change). With no
  stated check, the check is the non-reading call a member repeats unchanged
  across a change (`inferredCheck`), and then runs as a stated one would.
  Past assistant thinking is stripped from what members read
  (`councilMembersView`), after the fold: the retrospective reads it. Guard:
  `TestAGenericClientsToolTurnIsTheCouncilsAndResumes`, failing with the held
  point off. Never gate the council on an xOllama field again.
- **Tools on council turns (9.5, `council_tools_v1`).** A member that calls
  one is suspended into the state, the client's or the held one. Every
  member request carries the client's tools (`councilMembers.tools`), and so
  does `councilRenderer`, or the PolyKV root stops being the members' prefix
  (`TestAToolTurnsRootHoldsTheTools`). The policy lives in
  `internal/council/tools.go`: researchers and critics call only
  `api.ToolFunction.ReadOnly` tools, the synthesizer and a direct answer call
  any; a refused call is answered in place and never forwarded. The read-only
  mark is `json:"-"` on purpose -- a marshalled mark would change every
  rendered tool prompt; tests must send it as wire JSON (`toolChat`), since
  re-encoding an `api.ChatRequest` drops it. Forwarded ids are
  `MemberKey + ":" + id`; ChatHandler gives parsed calls random ids, so tests
  match the prefix. A step's resume points are read under the lock before it
  launches (bug-143). A researcher's or critic's reply carries its evidence
  (calls and results): the members after it must read what it read, or the
  synthesizer edits blind. A result over `inlineEvidence` travels as its ref
  (the forwarded id, a key of `cfg.Results`) with a preview, read back with
  `council_evidence` (`internal/council/evidence.go`), which `WithEvidence`
  appends to `req.Tools` once, in `councilChat`, so every member and the
  renderer carry the same list. It is answered in `transcript`, never
  forwarded (`local`), and a turn of lookups only loops in-process, bounded by
  `maxLookups`. A member's own results fold to refs past `ResultBudget`
  (window*3/2 chars, set in `councilChat`; `ownBudget` without a tree):
  older turns first (earlier look-ups dropped), then the last turn's largest
  (`folded`) -- or a member that read big files outgrows the owner's window.
  A refusal that needs more cells than its whole window is `llm.ErrNeverFits`
  at once, not a 2-minute admission wait (`neverFits`). A researcher whose first reply names a tool but calls none is
  nudged once and its narration dropped (`narrated`); critics are not, since
  they name the tools the findings used. A worker's PolyKV layer is everything
  before its own instruction (the last user message), never before its last
  message: a resumed member ends in tool results. Debug a turn with
  `OLLAMA_DEBUG=1` and the `council member` lines. Live A/Bs compare against
  the same model as a plain chat (no state, `think: false`). Find the dev
  server by its port.
- **Broadcast (10.6, `council.broadcast`, off by default)** is
  `internal/council/broadcast.go`: `council_post` is added to every member's
  tools by `WithBroadcast` (one list, one shared prefix), answered in
  `transcript` (`local`), offered only by `canPost` (a same-role mate exists).
  `unread` inserts the mates' notes before each model call in `callTools`;
  the board persists through `Progress.Notes`/`Seen` (state Progress fields
  5-6). Keep the caps (`maxNoteChars`, `maxNotes`) and the "do not wait"
  wording: the named risk is members chatting instead of working.
- **Test cycles (11.4)**: `Config.MaxTests` (`DefaultMaxTests` 6) bounds a
  tool turn's cycles. A synthesizer ending with `Retest` ("VERDICT: RETEST")
  carries its evidence like a finding, is recorded in `Progress.Tests` (state
  Progress field 7), and starts the next cycle. `base` adds every failed check
  after the first plan, then `Replan`'s plan for the cycle (`replanRequest`,
  run on the owner; `Progress.Replans`, state Progress field 8), so every
  member of a cycle and its re-plan share one prefix. `holdBack` streams the
  synthesizer's content up to the verdict only: the status is the user's, the
  report the council's. The synthesizer
  key and `Request.Round` are the cycle ("s", "s.2"...). Critics' `REVISE` and
  `NeedsRevision` count rounds from `cfg.cycleStart`. The continue route sets
  `MaxTests` 0. Researchers are asked to propose only when a tool that changes
  something exists. Guards: `TestAFailedCheckGoesBackToTheResearchers`,
  `TestATurnResumesPastAFailedCheck`, `TestTheFailedChecksTravelInTheState`.
- **ab-5 fixes (11.6)**:
  - `MaxSteps` (`DefaultMaxSteps` 6; builder `max_steps` 2..16, state Build
    field 5) bounds a testing synthesizer's tool steps in `callTools`: a
    `budgetNote` at the bound, then a forced `Retest` report two steps later.
  - A testing synthesizer's reply without a verdict gets `verdictNudge` once.
    The nudged call streams nowhere (`onToken` is swapped out), and only its
    verdict joins the reply the user read. Never let it stream again: the user
    would read the answer twice.
  - `Progress.Prior` (state Progress field 10) holds failed checks from before
    this council: `Kept` merges Prior+Tests (`lastPrior`, 6 × 6000);
    `previousPrior` marks them `earlierMark`; `RouteRebuild` and the front's
    rebuild drop them (`dropEarlier`); `frontReport` adds the front's own
    attempts. `withPrior` puts them after the conversation for every member,
    the builder and the planner included.
  - The front is bounded by `frontSteps` (4): at the bound it gets
    `frontBudgetNote`, and two steps later it is forwarded.
  - Findings and critiques are introduced as claims (`findingsIntro`,
    `critiquesIntro`). The builder must never name a cause or a fix (it
    anchored the whole council in ab-5).
  - Guards are in `internal/council/checks_test.go`; each was checked by removal.
- **Sources (11.7, `internal/council/sources.go`)**: `user()` is an instruction
  and is headed `[COUNCIL · INSTRUCTIONS FOR YOU]`. Another member's work goes
  through `sourced(source, ...)`, and the plan reply through `planReply`. Never
  add a council message to a member's conversation without a header: a user
  turn without one is the user's. `sourcesNote` rides in the plan request,
  the route decision, the front and the builder. `IsPlannerRequest` strips the
  header. `noted` compares against the headed note.
- **History (11.7, `internal/council/history.go`)**: `server/council.go` runs
  `council.History(conv)` before compaction. It splits the earlier turns'
  forwarded calls by member key (`callMember`, the `ForwardedID` prefix),
  drops the member's text and thinking beside its calls, and points at a
  repeated long result (`repeatAt`). It must stay a pure function of the
  messages, or the shared prefix breaks between turns. Calls without a member
  id pass unchanged.
- **Reviews (11.9, `internal/council/review.go`, `server/council_review.go`)**:
  `ReviewTool` is `local` and only the synthesizer's (`may`). `sendForReview`
  runs after `post` in `callTools`; `Take(cfg.Turn)` runs before every
  synthesizer call. Never make the synthesizer wait on a review except at
  DONE (`Wait`, `reviewWait`); that is the owner's design.
  - A review judges the calls' results (`checkEvidence`), never only the
    synthesizer's account of them.
  - The DONE gate keeps `gatedReply` (the answer the user read) and mutes the
    reply that follows.
  - Job ids are `Turn/key:call`, since the desk outlives turns.
  - A check the synthesizer moved on from unsent is sent for it
    (`unsentCheck`, id `auto_<call>`): a read-only call after a change, with
    no `ReviewTool` call after it, when the next turn changes something
    (measured: the synthesizer never called the tool). At DONE `sendLast`
    sends that check under the same id, else an unchecked last change
    (`uncheckedChange`, `done_<n>`).
  - With the deliberation shown, `callFrom` sets `showReviews`: each review
    taken streams as its critic's thinking, role `council.Reviewer`, named
    with its index by `memberName` in `server/council.go`.
  - The server keeps one desk per session (`councilDesks.get`, remade when
    the critic count changes), closes it when the client leaves, and closes
    it after `reviewIdle` idle.
  - Background members have no tools. `ownWindow` states their window
    on opencoti, where no window books the whole pool.
  - `sendForReview` also sends an `unsentCheck` when the synthesizer's next
    call changes something (id `auto_<check>`; a read is still checking).
    `sendLast` at DONE reuses that id, or sends an `uncheckedChange`.
  - Reviews are shown at delivery through `cfg.show`, as `Reviewer` thinking
    (set in `callFrom` when the deliberation is shown); `memberName` numbers
    reviewers.
- **Loop guards (11.15, `internal/council/loops.go`, from Cerebriline)**:
  `may` refuses a writing call whose old/new text pair is equal (`noChange`,
  answered in place, never forwarded). `sends` counts a writing call sent
  again with the same arguments AND the same result; `transcript` appends
  `strikeNote(n)`, and at `loopStrikes` `callTools` ends the member's steps
  (`strikeStop`, RETEST when testing). Reads keep `repeatedCall`. Keep the
  count reset on a different result: the call did something else.
- **Misquoted changes (11.20, `internal/council/quote.go`)**: `misquotes`
  answers a writer's change in place when its own latest read of the same
  target (gutters dropped) has >= `minQuoted` chars of the quote's start and a
  mid-line mismatch after it, showing the read's text there. The member's own
  changes to the target since the read that went through (not `failedWrite`)
  are replayed onto it (`replay`, oldest first); a whole write (`wholeArgs`)
  is the text itself; a change whose quote is not once in the text, or one
  with no old/new pair, ends the scan. A quote carrying the read's gutters
  (`ungutter(q) != q`) whose unnumbered text the read has is answered with
  `numberedQuote`. Never refuse on a mismatch at a line's end or where
  the read ends: that read showed part. `maxMisquotes` bounds it; an answer
  in place `continue`s `callTools` without spending a refusal. `transcript`
  and `forwarded` must call the same `misquotes`, or a call is both refused
  and sent.
- **The front's handoff (11.15)**: `frontRead` (reads after its last change)
  goes to every member as `frontReadSource` (`Progress.Read`, state 14, never
  kept); `frontReport` is only its changes onward, or "" when it only read.
  `frontSteps` is 3.
- **Changes together, one check (11.14)**: `testNote` asks for every
  non-conflicting proposal in one reply, then one check, and lets the
  synthesizer fix a next failure its check already shows. Researchers report
  every fault in their part. Never bring back "one at a time": it cost a whole
  cycle per fault (medium 1101 s vs plain 91 s). Guard:
  `TestTheSynthesizerAppliesTheProposalsTogether`.
- **Usage per role (`council_usage_v1`, `server/council_usage.go`)**: every
  member call's done metrics go into `councilMembers.usage` (`usageBook`,
  keyed by role, model and host), both locally and through `remote`. The turn's
  done chunk carries `ChatResponse.CouncilUsage` (`council` hook in
  `api/types.go`), plus the desk's reviewers (`councilDesks.usage`, drained).
  `prompt_tokens` = `prompt_eval_count` + cached: what was sent, and what a
  cloud model bills. The manic harness records it per trip and per role.
  Guards: `TestACouncilTurnReportsWhatEachRoleSpent`,
  `TestAUsageBookCountsTheCachedPromptAsSent`.
- **A new task starts clean** (`server/council_fresh.go`): a request with no
  assistant turn on a *derived* session (no `SessionID`) drops what the server
  kept for that session (`councilForget`: kept deliberation, review desk, held
  resume point, compaction record). The derived id comes from the opening, so
  a harness re-sending its task lands on the last run's session: 0422/0424/0426
  shared `xo-efd33195b0dfad24`. Without the reset, a re-sent task resumed the
  past run's held council mid-turn, with no planner. A client-named session
  is never reset. Guard `TestATaskSentAgainStartsClean` (fails with the call
  removed).
- **The done chunk's `prompt_eval_count` is the conversation's**, never a
  member's: the whole request the client sent, this turn's tool round trips
  included, as the client sent it, rendered with its tools and tokenized
  (`councilCompactor.sentTokens`, handed over by `setConvTokens` after each
  compact). **Never through `apply`**: apply drops a record that does not
  match, the raw messages never match the members' view, and that dropped all
  eight folds of 0427/0428 the moment each was made. Else the front's or the planner's prompt
  (`carriesConversation`; the synthesizer's holds the plan and findings too:
  229k on 0418), else the sum. Do not measure the history `compact` folds
  instead: a generic harness's task is one message, so that history is too
  short to measure, and a resumed research round reported the members' 393k
  (0426), which made Cerebriline compact. Guards:
  `TestTheReportedPromptIsTheConversations`,
  `TestTheSentConversationIsMeasuredWhole`,
  `TestTheDoneChunkReportsTheConversationsPrompt`.
- **Every fold and every apply use the members' view** (`hist`, after
  `council.History`): the first compact, the refused-root fold and the idle
  fold after the answer. A record's hash covers role and content, and History
  rewrites forwarded calls, so a fold of the client's raw messages is dropped
  by the next apply and the root is refused again (0428: three six-minute
  folds in its last twenty minutes). Guard
  `TestARefusedRootsFoldIsOfTheMembersView` (both sites fail it alone).
- **The task list (11.10, `internal/council/tasks.go`)**: the planner's plan
  JSON carries `"tasks"`; `mergeTasks` enforces the rules (no deletion, an
  outcome to close, a real researcher to assign, refuted stays refuted, new
  ids after the last). It is a schema field, never a tool: the planner has no
  tool loop. A task is matched by its words before its id (`updates`): a
  planner renumbers from 0 (sixth simple run). Plans are kept with the list's
  ids (`plan.Tasks` set after the merge), so no member reads the planner's 0s. Carried in `Kept` and state Progress 12/13 (Plan 3); every
  rebuild drops it with `dropEarlier`.
- **Stuck checks (11.11, `internal/council/stuck.go`)**: `Progress.Checks`
  (state Progress 11) keeps each failed cycle's check: the first read-only
  result after its last write (`lastCheck`), never a later read -- a search
  after the check read as "moved" six times on an unchanged error;
  `testsBody` marks same/moved and adds `stuckNote` after `stuckAfter` same
  outputs. Keep every note topic-agnostic (owner's condition; the test lists
  forbidden words).
- **A review always has its verdict (11.12)**: `Desk.work` re-asks once with
  `reviewFormatNudge`; a second miss is `REVIEW: UNCLEAR`, never a pass.
- **The builder (11.5, `internal/council/build.go`)**: `Builder` reads
  `builderConversation` only (system + the user's unheaded messages: no
  answers, member work or tool results — it anchored on them twice). It runs
  on its own session `~builder` with `ownWindow`, never on the owner, whose
  cache a different prefix would evict. Before it (and a reviewer) is booked,
  `roomFor` (`server/council_room.go`) has the owner give back the cells it
  needs when `/kv`'s `largest_admissible` is short: never below used + reserve,
  at once or deferred. Without it a whole-window owner refused the builder for
  2 min. Its model/host/think come from
  `builderOn`: `council.builder` (no `prompt` — the JSON contract is the
  runtime's — and no `count`), else the planner's
  (`TestTheBuilderRunsOnItsOwnModel`). It runs before the first plan of a
  council route with no kept build, and on `RouteRebuild`. `apply` appends its
  instructions to `prompt(cfg, r)` ("For this work: ..."), sets think only for
  roles the user left unset (levels map to 1024/2048/4096), and sets `MaxTests`
  (0..12). The user's roles, counts, models, prompts and think settings stand,
  and the tool policy is fixed. `Progress.Build` (state Progress field 9)
  travels in `Kept`, the continue route included. A reply that isn't the JSON
  asked for is an empty build (recorded, shapes nothing, offers no target).
  Guards: `TestTheBuilderShapesTheCouncilTheUserDefined`,
  `TestABuilderThatSaysNothingShapesNothing`.
- **The front (11.5, `internal/council/front.go`)**: on a tool turn,
  `WithRouting` (server, after `WithEvidence`/`WithBroadcast`, same list for
  every member) adds `council_forward`/`council_rebuild`. `fronted` (a
  ToolModel and the forward tool in the list) replaces `Decide` and `direct`
  with the synthesizer's front call (`Front` role, key "f", on the owner
  session like the planner). Only `Front` may call the routing tools
  (`refusedRouting`), and they are `local`. A rebuild runs `MakeBuild` inside
  the front loop, and `rebuilt()` answers it with the new setup. A forward
  sets `p.Route` to council. A direct answer keeps `keptWith(Previous,
  Build)`. The route decision offers `continue` only when `canContinue`.
  Guards: `TestTheSynthesizerTakesTheRequestFirst`,
  `TestTheSynthesizerRebuildsTheCouncilForNewWork`, `TestOnlyTheFrontRoutes`,
  `TestAToolTurnGoesThroughTheSynthesizerFirst` (checked by removal).
- **Preemption (11.4, the owner's ruling: test results and verdicts only)**:
  a `council_post` with `kind` confirmed/refuted (`Note.Kind`, state Note
  field 4) calls `board.preemptLocked`, which cancels each same-role mate's
  call registered by `streamPreemptible` (`board.listen`). The mate keeps its
  partial text as an assistant turn and reads the verdict through `unread`,
  at most `maxPreempts` (2) times. No engine can inject tokens into a running
  generation, so this is the approximation. Guard:
  `TestAVerdictInterruptsTheMateGenerating` (checked by removal).
- **A repeated call (11.2)**: `transcript` appends `repeatedCall` to a result
  that repeats, word for word, an earlier identical call's result in the same
  member's turns. Keep it generic: it serves any tool.
- **The harness directive (`internal/council/directive.go`,
  plans/council-harness.md)**: `ChatRequest.Council` → `Config.Direct`. A
  stated mode sets the route before the front / `Decide` and is never left:
  `answer` = `RouteFront` on a tool turn (no routing tools, `answerMsg`, no
  front step budget) else `direct`; `escalate`/`deliberate` = `RouteCouncil`,
  escalate appending `escalated()` evidence to `Prior`. `makeBuild` returns
  the stated build over `MakeBuild` at every builder call site, including the
  front's rebuild. Unknown mode or slot is an error (400), never ignored.
- **Instructions**: `Config.Instructions[slot]` = `Said{Owner, Client}`.
  `Everyone` goes through `charter()` (the shared prefix) plus the front and
  the direct answer; a role's through `prompt()`. `apply` must use
  `basePrompt`, or the guidance lands twice. Empty guidance must leave every
  member's messages byte-identical (`TestNoInstructionsChangeNothing`).
- **Across the hand-off**: `priorCheck()` (escalate only) is the agent's last
  `evidence.result`; `testsBody` compares the first check with it
  (`sameAgentNote`/`movedAgentNote`), and `stuck()` counts it. `CheckTool`
  restricts `lastCheck` to that tool's calls.
- **Cues (Phase 3)**: `routeCue` in `routeRequest`, `frontCue` in the auto
  front. Topic-agnostic; a stated mode skips both.
- **A full owner compacts, never waits (11.26, `council_owner_full.go`)**:
  an owner-bound member is marked `llm.WithCompactOnFull`. Its full-owner
  refusal is `ErrOwnerFull` at once; it waits only for another owner-bound
  member to land (its own landing is not one). With none in flight, the turn
  calls `dropForCompaction`, folds `hist` (the pre-fold conversation; `apply`
  needs the raw one), rebuilds the root, and resumes from the latest
  checkpoint, once. Never mark reviewers, the builder or compaction calls.
- **A worker's layer ends at its own instruction (11.25, `council.OwnPart`)**:
  the first `[COUNCIL · INSTRUCTIONS FOR YOU]` message after the last plan,
  never the last user message. Mates' notes, the user's system prompt and the
  council's nudges follow the instruction; cut after them, each member's
  instruction lands in its layer and no two members share a stage. Read a
  sharing miss off `council: pool shares a prefix with a sibling`.
- **A turn's layers outlive its round trips (11.24, `council_layers_kept.go`)**:
  a request ending with the members' calls stashes the layers it used (and
  their parents) for the owner. The next request of the same turn adopts them
  on the same runner and kept root. Anything else releases them newest first,
  as does `councilStashIdle`. A root rebuild calls `dropAdopted` before the old
  root goes. Never stash without a kept root (an unowned pool is not the
  owner's). Never keep a layer the round trip did not use, or stale stages pile
  up in the owner's cells.
- **A member sized to its request is sized in tokens (11.23, `ownWindow`)**:
  a background reviewer and the builder state a window of their request plus
  reply cap plus 512, counted by rendering and tokenizing
  (`councilMembers.tokens`); never estimate from characters/3 again (a
  13196-token review was sized 12800 and refused). Half the characters only
  when counting fails.
- **A change of approach shows in the list (11.22, `approachKept`)**: while
  the stuck note is in force, a re-plan that refutes no task or adds none is
  asked again once (`keptNote`, `ReplanAgain`); the second answer stands. Judge
  the ledger diff, never the plan's prose: on hard the prose promised a whole
  replacement and the list kept every task open.
- **Which call is the check (11.19, 11.21, `lastCheck`)**: the read-only
  call (tool and arguments, `readKey`) the member called most after its first
  change, the earliest on a tie; one whose latest output equals the previous
  cycle's check wins; its latest result counts. Never "the last read" (a
  search read as progress) or "the first read after the last change" (a read
  of the file just edited read as progress). Both made every check look
  moved, and the stuck note never fired. Count `same`/`moved` notes in a
  run's log before trusting the stuck path.
- **The reserve books the caps alone** (11.29). A lead member is sent
  `num_predict` = its cap, with the thinking inside it, so
  `councilReserve(cfg, window)` adds no think room. Wherever a budget is sent as a token count (this server's
  models, or a model another xollama serves), the member also gets
  `think_budget_message`: the client's, else the council model template's
  (`councilBudgetMessage`). Cloud and stock ollama take neither. Guards:
  `TestTheReserveBooksTheCapsWithTheThinkingInside`,
  `TestABudgetGoesWithTheModelsBudgetMessage`.
- **A researcher's and a critic's tool steps are bounded** (`stepLimit` in
  `internal/council/tools.go`: `researcherSteps` 4, `criticSteps` 3). A step
  is a turn that called a client-run tool (`toolSteps`), forwarded or answered
  from the shared reads; evidence lookups cost none. Past the bound the call
  is not made: `stepsOutNote` asks for the report, and a second try ends the
  turn as it stands. `toolNote` names the count and asks for every read in one
  step; a critic checks only the claims the answer depends on (20260930-085958:
  one critic made 50 finds in 26 trips).
- **A reply its reasoning took whole is asked again once without thinking**:
  a plan that does not parse (`validPlan` in `MakePlan`) and a reader's empty
  report (`emptied` in `callTools`). A brief the planner left out is numbered
  (`parsePlan`), so no two researchers get the same one. Guards:
  `TestAMembersToolStepsAreBounded`,
  `TestAnEmptyPlanIsAskedAgainWithoutThinking`,
  `TestAnEmptyReportIsAskedAgainWithoutThinking`.
- **A synthesizer that answers with the council's JSON is asked again once**
  (`internal/council/jsonanswer.go`, bug-376). A reply that opens with `{`,
  `[` or a json fence is held back by `jsonHold` (its last event too) instead
  of streaming. If it is council JSON (`councilJSON`: an object, or a list of
  objects, with a key in `councilKeys`: plan, briefs, tasks, route, verdict,
  findings, outcome), it is dropped, the synthesizer gets it back as its own
  turn plus `jsonAnswerNote`, and the second reply streams as it is, JSON or
  not, so a turn never ends empty. Any other JSON (a user who asked for JSON)
  is released unchanged. Logged at Warn ("answered with the council's JSON").
  Found by G5 of v0.40.21-xollama.1: `omni-council-idle` answered its second
  turn with the planner's task list, on c14 r25 and r26 alike;
  `scripts/council-gate.py` now fails a JSON answer (`prose`) even when it
  holds the number. Guards: `TestASynthesizerThatAnswersWithThePlanIsAskedAgain`,
  `TestJSONTheUserAskedForGoesOut` (both fail with the re-ask removed).
- **Every planner call that does not parse is asked again once** (`askPlan`,
  `internal/council/steps.go`, for `MakePlan`, `Replan` and `ReplanAgain`):
  without thinking and on the next seed, since the same seed samples the same
  loop. Not only a thinking planner's: on the v0.40.19-rc.1 council gate
  (xo-55) a planner without thinking wrote a right plan for the follow-up,
  then repeated "/ " inside a brief to its 16384-token cap; the fallback
  briefs sent the researchers to the earlier question and the turn answered
  it again. A reply that never parses reaches the members cut to
  `maxRawPlan` (4000). The re-ask is logged at Info ("the plan did not
  parse"). Guards: `TestABrokenPlanIsAskedAgainOnTheNextSeed`,
  `TestAnUnreadablePlanIsBounded` (both fail with the fix removed).
- **Every member call is retried in one place** (11.29,
  `server/council_retry.go`, wrapped around `councilMembers.StreamTools`):
  - a stream with no line for `councilIdleTimeout` (5 min) is closed with
    `errMemberIdle`, and a call past `councilCallTimeout` (20 min) is ended;
  - a failed call is asked again `councilRetries` (2) times, with backoff;
  - not retried: `llm.ErrOwnerFull` (its own path), a 4xx other than 429
    (`memberStatus` carries the call's own status; never read the shared
    `cm.last`), and a host outside `XOLLAMA_COUNCIL_HOSTS`;
  - the council's fallback to its own model (`fallsBack`) comes after these
    tries.
  Guards: `TestAFailedOrStalledMemberIsAskedAgain`,
  `TestAMemberThatKeepsFailingIsAskedAgainOnlyTwice`.
- **Researcher and critic steps are bounded** (11.29, `stepLimit`, 4 and 3):
  a step is a turn that called a client tool (`toolSteps`), forwarded or
  answered from the shared reads. Evidence lookups are `maxLookups`'. Past the
  bound the call is not made and the member is told (`stepsOutNote`); a
  second try ends its turn. Guard: `TestAMembersToolStepsAreBounded`.
- **Results are records** (11.29, `internal/council/report.go`). The result
  tools are `council_report` (researcher), `council_verdict` (critic),
  `council_done` / `council_retest` (a checking synthesizer):
  - `WithReports` adds them to every member's list, so the rendered tool
    list, and with it the shared prefix, stays one. `may` restricts each to
    its role.
  - `takeResult` takes one only as the turn's one non-local call, and renders
    it into the text and `VERDICT:` markers the flow already routes on.
  - Keep that rendering: findings, critiques, the task list and
    `council_chat_state` all read text.
  - A typed report carries its reads by ref (`evidenceRefs`), not inline.
  - At `stepLimit` the call carries `resultSchema` as `Format`, so the
    grammar admits no call.
  Guards: `TestAResearchersReportIsTyped`, `TestTheForcedAnswerIsTheReportsFormat`.
- **Reasoning between a member's steps** (11.29, `internal/council/replay.go`):
  - `withReasoning` keeps `Thinking` on the latest step only (Cerebriline's
    `last`).
  - `condense` replaces reasoning that ended on `Config.BudgetMessage` (the
    template's `think_budget_message`) with a `Condenser` note once the
    step's results are in.
  - The `Condenser` runs beside the owner (`ownWindow`) with no tools, never
    on the owner: that would evict the conversation's cache.
  Guards: `TestAMembersLastReasoningIsReplayed`, `TestCappedReasoningIsCondensed`.
- **A synthesizer's cycle lasts while its check moves** (`cycleSteps`,
  `internal/council/checkcall.go`): the step bound counts from the latest
  check run whose output differed from the run before, capped at
  `maxCycleSteps` (4) × the cycle's steps. Do not go back to counting every
  step of the cycle: on 0416 that ended six cycles one fix after the check
  named the next error, each paying a full research round. Guard
  `TestACycleLastsWhileItsCheckMoves` (fails with the reset off).
- **An inferred check is the turn's, not one member's**: the server infers
  it from the whole turn's tool traffic (`council.InferCheck` over
  `all[len(conv):]` in `councilChat`), and a synthesizer cycle whose steps
  run out with changes unchecked has the check made before its RETEST
  (0417: nine cycles, one check). Guards
  `TestTheCheckIsInferredAcrossMembers`, `TestASpentCycleIsCheckedBeforeItEnds`.
- **A turn's check can be a single run** (`council.InferTurnCheck`, server
  only): with no call repeated across a change, the turn's first non-reading
  call is the check when its tool's name runs something (`runWords`: run,
  exec, command, shell, bash, test…) — made before any change, it observed.
  An edit tool's call is never taken, and a member's own inference
  (`inferredCheck`) still waits for a repeat. 0418 ran its check at 51 s and
  not again until 1,989 s. Guard `TestATurnsFirstRunIsItsCheck`.
- **A harness's stated check is a call, not a tool name** (`check_call`,
  `internal/council/checkcall.go`, `council_check_call_v1`). `cfg.readOnly`
  answers true for exactly that call (`isCheck`, same `readKey`), so a check
  through a shell tool is a check and every other shell call is still a
  change. Never widen that to the package-level `readOnly(tools, c)`: the
  shared reads would then answer a check from its earlier run. A synthesizer
  that ends a turn with a change unchecked (`uncheckedWrite`) has the call
  made for it (`issueCheck`); nothing is streamed to the answer for it.
- **A model's context should hold at least what its council's roles may write**
  (`councilReserve`: every local seat's cap plus 1024), with or without PolyKV;
  a smaller one still runs. The owner's first booking asks `firstFloor`
  (`server/council_polykv.go`): a stated `council.context.floor` as it is, an
  unstated one the reserve, at most half the window and at least 4096. It used
  to ask the whole window, which no engine can grant once the root pool holds
  cells of the same context ("largest admissible 16371 < num_ctx_min 16384",
  a 503 after two minutes on `omni-council-idle`, 2026-10-04, on two engines).
  A reserve above the window is said at Warn. Guard:
  `TestAnUnstatedFloorDoesNotAskForTheWholeWindow`. The release's council gate
  is `scripts/council-gate.py` on the tags named in
  `docs/protocols/RELEASE.md`.
- **A schema conversion has a window of its own.** A thinking member with a
  format (the planner, when the builder gives it a think level) has its schema
  converted to a grammar by an empty completion first (`schemaGrammar`,
  `llm/llama_server.go`), once per server process. On opencoti that request
  states `llm.GrammarWindow` (512, `llm/engine_grammar.go`); unstated it asked
  for a default window and was refused with the owners holding the pool ("largest
  admissible 185 < this request's minimum window 258", a 429, 4 runs of 7 on
  `gate/council-kv3-384k`, on two engines, 2026-10-05). The council asks the
  owner for that room before the call (`grammarRoom`, `server/council_room.go`).
  A gate that passes once does not clear this kind of fault: it depends on what
  the builder writes, so run the PolyKV tag several times.
