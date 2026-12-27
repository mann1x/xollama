# Carried patches

Every change xollama carries that is *also* an open PR against upstream
ollama. This file is the contract: a patch is here because upstream has not
taken it, and it leaves when upstream does.

This file says *which* patches are carried and at which merge.
`docs/protocols/FORK-SYNC.md` says *how* they get here — the manifest the fork
publishes, the sha to merge at, and why nothing is ever hand-copied. Read that
first if a patch looks missing or out of date.

**Rules**

1. Each carried patch is merged onto `main` as its **own `--no-ff` merge**,
   from a branch named after it. Retiring one is then a single revert of an
   identifiable commit range, not surgery.
2. The upstream PR stays open and stays the source of truth. Fixes go to the
   PR branch in `mann1x/ollama` first, then flow here.
3. On every upstream sync, re-check the `state` column. A patch whose PR
   merged upstream is **retired the same day** — carrying it twice is how a
   silent double-apply happens.
4. A patch with no upstream PR **and no home in the fork** is an xollama
   feature, not a carried patch. It belongs in `docs/features/`.
5. A patch the fork's manifest marks `fork-only` is a third thing: authored in
   `mann1x/ollama`, carried here, but never reported upstream. Its
   `upstream_pr` is `null`, so the **branch slug is its identifier** — every
   other row in this file keys on the PR number, and these cannot. They are
   listed apart, below.

**Bump of 2026-12-26 on the same base (fork mail #3333): manifest at think-budget `fdb80b61` (integration `f1b30fac`), no base move, no runtime change (inputs digest `0fc14ee8`), no fork release.** A review on #18288 found that `Gemma4CollectingContent` checked `<|channel>`, the stray `<channel|>` and `<|tool_call>` in a fixed order, so a buffer holding two tags handled the one first in the code, not in the text: a stray `<channel|>` before `<|channel>` leaked as content, and a tool call before a stray `<channel|>` leaked whole as content. `up-gemma4-stray-closer` `2d3662e3` (one commit on `1392977e`) handles the earliest tag first (`earliestTag`) with three subtests. Its `gemma4.go` conflict with `up-gemma4-stray-channel-name`'s orphaned-"thought" strip was resolved by hand as both, the strip first, then `earliestTag` on the stripped buffer; the result is byte-identical to `f1b30fac`'s. `up-gemma4-channel-in-thinking` was rebuilt on it (`2ce69421`, old head archived in the fork) and brought no other content here: its one conflict, in `model/parsers/parsers.go`, was `CutOffParser` placed differently, kept where it was (identical to `f1b30fac`). Merged in `patches[]` order, each `--no-ff`; the two rows below carry the new shas, the old ones in brackets.

**Status as of 2026-12-25: the set moved to upstream v0.40.26 (33 patches, same set and `patches[]` order, all rebased).** Manifest at think-budget `c0ad9db8` (`base: v0.40.26`, integration `086db23a`, release `v0.40.26-thinkbudget` @ `575b17ec`, run 51785305685, darwin binary pending GitHub macOS capacity; notice #3267, intake #3268, bumps #3270/#3274/#3275). Upstream v0.40.26 (19 commits): llama.cpp b13494 -> b13665 (`quark`, no new decision type; upstream's new compat `002-vulkan-rdna2-flash-attn.patch`), the Glimmer parser rewrite with `CutOffParser` (#20855, #20728), a native agent runtime in `ollama run` (#20443), NemoChonk follow-ups (#20663), blank OpenAI tool-call arguments (#20595), buffered Responses streaming (#20733); MLX and MLX-C unchanged (all three archives rebuilt). Consumed on branch `sync/upstream-20261225`: the upstream tag merge (`c9f4580db`; `model/parsers/parsers.go` the union in the fork's order, `cmd/cmd_test.go` both sides' tests, `llama/compat/README.md` upstream's until `up-compat-readme`, `scripts/install.sh` ours, `.github/workflows/test.yaml` upstream's), then the 33 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. Every patch was already in the tree: a merge that conflicted kept the tree before it, except `up-compat-readme`, which takes the fork's full README (compat-origin). git appended second copies of two reasoning-budget tests and three qwen35 tests, removed in `009077a60` (byte-identical to the copies kept). Proof: our delta over the fork's v0.40.26 integration `086db23a` equals our delta over its v0.40.25 integration `33015ab5` file for file, in all 1130 files, except the fork's `PATCHES.json` and release notes, upstream's moved test (`TestLlamaServerRejectsMediaWithTokenizedPrompt`, same text at the file's end), and our sync adaptations (`XOLLAMA_HOST` in upstream's new tests, `envconfig.CommandVar` for `OLLAMA_DIFF`/`OLLAMA_EDITOR`, `scripts/install.sh`'s launch line, the `quark` row, the pins). `llama/compat` (README included), `llama/server` and `LLAMA_CPP_VERSION` equal the integration's; the llama inputs digest (README excluded) is `0fc14ee8`, the fork's.

| PR | branch | manifest sha | v0.40.26 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `7e394b6e` | `eb7900fb4` |
| #17564 | `up-truncated-tool-calls` | `54ed2ceb` | `9d309dcc3` |
| #17565 | `up-gemma4-object-close` | `d7e8be78` | `112c4d197` |
| #17566 | `up-think-budget` | `2c793155` | `013a3f724` |
| #17567 | `up-mlx-libdl` | `7a5fc4ca` | `dd1fb5e00` |
| #17626 | `up-gemma4-stray-channel-name` | `a33d2cf9` | `9ea6a61b3` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `fb46c646` | `5e45fc478` |
| #18212 | `up-reasoning-budget-line-boundary` | `2710133f` | `0f8d1c1e6` |
| #18281 | `up-native-thinking-replay` | `97840f89` | `01fdd6fbf` |
| #18288 | `up-gemma4-stray-closer` | `2d3662e3` (was `1392977e`) | `c057c21dd` (was `bf6921556`) |
| #18289 | `up-jinja-runner-reuse` | `2bfdefd9` | `e375a6b0e` |
| fork-only | `gemma4-toolcall-in-thinking` | `15087c11` | `be4380dee` |
| #18624 | `qwen35-toolcall-in-thinking` | `b4b08ede` | `26de7d4a0` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `181b24cb` | `e5956a3a5` |
| fork-only | `up-toolcall-tags` | `4f237579` | `cf3e8ecd9` |
| fork-only | `up-codex-request-count-mtime` | `6cc46de6` | `a7900f7c0` |
| fork-only | `up-fileutil-root-permission-tests` | `6fdc12ed` | `94ba3a80d` |
| fork-only | `up-gofmt-vision-test-data` | `8a89baf6` | `bc9a128cd` |
| fork-only | `up-integration-goroutine-fatal` | `f48b7cfa` | `ffeaec272` |
| fork-only | `up-lfm2-think-off-discard` | `13fb0fc8` | `eab7ad470` |
| fork-only | `up-gemma4-assistant-shape` | `efaf1142` | `2f7f56c19` |
| fork-only | `up-gemma4-swallowed-key` | `eb111bb3` | `9aea1a5bf` |
| fork-only | `up-response-scope-think-budget` | `8557680f` | `266b5c54c` |
| fork-only | `up-modelfile-roundtrip` | `112213ff` | `3a7bb664a` |
| fork-only | `up-qwen35-empty-think-history` | `d658d0d2` | `d7fafdb14` |
| fork-only | `up-mlxrunner-manifest-list` | `3ca80549` | `7688793cb` |
| fork-only | `up-gemma4-channel-in-thinking` | `2ce69421` (was `09c473d1`) | `7595f0f21` (was `3d9affba3`) |
| fork-only | `up-llama-server-memory-lines` | `1e5eb5f7` | `27f8fe679` |
| fork-only | `up-qwen-unclosed-tool-call` | `d038d071` | `4fe4424ce` |
| fork-only | `up-completion-generation-prompt` | `f4a00fe9` | `88d42acd8` |
| fork-only | `up-compat-readme` | `0e7b0b37` | `cc563813e` |
| fork-only | `up-engine-sampling-defaults` | `02b1be36` | `778db9526` |
| fork-only | `up-deepseek41-tags` | `e1925138` | `9292ba2ca` |

**Status as of 2026-12-20: the set moved to upstream v0.40.25 (33 patches, same set and `patches[]` order, all rebased).** Manifest at think-budget `b44e130f` (`base: v0.40.25`, integration `33015ab5`, release `v0.40.25-thinkbudget` @ `7b47bd94`, run 50600306083). Upstream v0.40.25 (6 commits): llama.cpp b13448 -> b13494 (no new architecture or decision type; Glimmer 1.5's projector #35153, the KV-full pause and recompute #33562, CUDA TQ1_0/TQ2_0 #31512, the NextN hidden width #34462, the MoE cache's in-graph lookup #34577), Muse Glimmer 1.5 on MLX with its renderer and parser (#20680), message text that spells a control token tokenized as text (#20661, `CompletionRequest.Segments`), NemoChonk on MLX (#20649), MLX drafting behind a lone verification (#20590) and headless Linux sign-in (#20662); MLX and MLX-C unchanged (archives rebuilt). Consumed on branch `sync/upstream-20261220`: the upstream tag merge (`9b16af8a1`; `llm/llama_server.go`, `server/routes.go` and `server/routes_generate_test.go` each the union of both sides, and our two `chatPrompt` callers take its new segments value), then the 33 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. A merge that conflicted kept the tree before it: every patch was already in the tree, and git's merge appended second copies of tests and fields it already held (`up-think-budget`: the `tagText` runner fields and two reasoning-budget tests; `up-toolcall-tags`: two qwen35 tag tests), kept out; two more such copies (`up-native-thinking-replay`, `up-qwen-unclosed-tool-call`) went in `9db427069`. Proof: our delta over the fork's v0.40.25 integration `33015ab5` equals our delta over its v0.40.24 integration `aa60a38d` file for file, in all 1109 files, except the fork's `PATCHES.json` and release workflow and notes, its own installer and updater files (`app/thinkbudget.iss`, `app/updater/fork*.go`, `app/updater/updater*.go`, `app/.gitignore`: changed on the fork, ours unchanged), and our merge adaptations (`llm/llama_server.go`, `server/routes.go`, `server/council_polykv.go`, `server/routes_generate_test.go`). `llama/compat`, `llama/server` and `LLAMA_CPP_VERSION` equal the integration's; the llama inputs digest (README excluded) is `7fb2a064`, the fork's.

| PR | branch | manifest sha | v0.40.25 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `ff900d5a` | `ca29a5be4` |
| #17564 | `up-truncated-tool-calls` | `92d57920` | `ce2428e07` |
| #17565 | `up-gemma4-object-close` | `28e1e508` | `bbdda4dc6` |
| #17566 | `up-think-budget` | `d1087a81` | `0aacd1bf5` |
| #17567 | `up-mlx-libdl` | `21b94fb6` | `7f9f7245c` |
| #17626 | `up-gemma4-stray-channel-name` | `3b433e16` | `4f548e6a1` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `96f8dbf0` | `d85b07f2c` |
| #18212 | `up-reasoning-budget-line-boundary` | `c6b029e8` | `311137d32` |
| #18281 | `up-native-thinking-replay` | `8302c312` | `3044f924e` |
| #18288 | `up-gemma4-stray-closer` | `109ece76` | `5cdb9ca1a` |
| #18289 | `up-jinja-runner-reuse` | `f24474dc` | `3ddcbbfac` |
| fork-only | `gemma4-toolcall-in-thinking` | `eb3f0ef4` | `58fc157f6` |
| #18624 | `qwen35-toolcall-in-thinking` | `6ec94baf` | `bd0505e05` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `98f8b5f2` | `9eb034ccf` |
| fork-only | `up-toolcall-tags` | `2dc37d76` | `b8b9fc6f8` |
| fork-only | `up-codex-request-count-mtime` | `cf332368` | `b17f4d8bb` |
| fork-only | `up-fileutil-root-permission-tests` | `08efcb00` | `2806735fc` |
| fork-only | `up-gofmt-vision-test-data` | `e8b35a40` | `20b76ff5f` |
| fork-only | `up-integration-goroutine-fatal` | `f3ba74fa` | `9e371fa28` |
| fork-only | `up-lfm2-think-off-discard` | `026a0a4e` | `21e85a85a` |
| fork-only | `up-gemma4-assistant-shape` | `5ed1aa7e` | `daeebf742` |
| fork-only | `up-gemma4-swallowed-key` | `f15cb9d8` | `c87c290b3` |
| fork-only | `up-response-scope-think-budget` | `b7dd4f14` | `9df0c470c` |
| fork-only | `up-modelfile-roundtrip` | `ecc374a2` | `b6f00e84d` |
| fork-only | `up-qwen35-empty-think-history` | `537c65f3` | `6e172f952` |
| fork-only | `up-mlxrunner-manifest-list` | `0e7988ac` | `8aabe9510` |
| fork-only | `up-gemma4-channel-in-thinking` | `0ca8a1d0` | `d0b5e608e` |
| fork-only | `up-llama-server-memory-lines` | `c49781af` | `8819847d0` |
| fork-only | `up-qwen-unclosed-tool-call` | `e972bac8` | `8a3263605` |
| fork-only | `up-completion-generation-prompt` | `7bf7ba81` | `060627027` |
| fork-only | `up-compat-readme` | `2a78620d` | `02bcbfbec` |
| fork-only | `up-engine-sampling-defaults` | `ccf606f2` | `064e49109` |
| fork-only | `up-deepseek41-tags` | `94ce7ee9` | `d2e9f2e7c` |

**Status as of 2026-12-18: the set moved to upstream v0.40.24 (33 patches, same set and `patches[]` order; two ported, two with an import fix, the rest rebased).** Manifest at think-budget `cb255b55` (`base: v0.40.24`, integration `aa60a38d`, release `v0.40.24-thinkbudget` @ `114f61b1`, run 50241869445, darwin binary included; bump #2994, intake #2989). Upstream v0.40.24 (25 commits): llama.cpp b13269 -> b13448 (`aion`, `clef2`, `nemochonk`), MLX and MLX-C unchanged (archives rebuilt), Qwen 4 / 3.8 MXFP8 kernels on MLX, the qwen3-coder parser returning an unparsed call as content without tools (#20597), the parse-failure log split into Warn and Trace (#20639), MolmoWeb 2 browser actions, the Pi launcher rewritten around the Ollama plugin, Go 1.26.12 with `x/crypto` 0.60 and `x/net` 0.64 (our security pins retire). Consumed on branch `sync/upstream-20261218`: the upstream tag merge (`04dc1e0f6`; the Pi launcher taken from upstream with our rebrand re-applied, the docs' tokenize pages re-added, the patch-only parser files kept on our side for the patch merges), then the 33 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. A branch whose delta on v0.40.24 equals its old head's on v0.40.23 (already merged) was required to leave the tree unchanged, and conflicts resolved to the tree before the merge; twice git's merge appended a second copy of a test already in the tree (`up-native-thinking-replay`, `up-qwen-unclosed-tool-call`), and the tree was kept. `up-toolcall-tags`, `up-response-scope-think-budget` (stacked on it) and `up-qwen-unclosed-tool-call` differ from their old heads only by a `slices` or `strings` import in `model/parsers/qwen35_test.go` that upstream now has itself: tree kept. `qwen3coder-tolerate-malformed-tool-calls` (ported onto #20597) merged three-way with its old head `84b4e566` as the base; `up-gemma4-unparsed-tool-call-content` (ported onto #20639) merged clean over the tag merge's same resolution. Proof: our delta over the fork's v0.40.24 integration `aa60a38d` equals our delta over its v0.40.23 integration `ba8eeb97` file for file, in all 1081 files, except the fork's `PATCHES.json` and release notes, the Pi launcher (`cmd/launch/pi*.go`, `pi_setup.mjs`: upstream rewrote it, our rebrand and `XOLLAMA_HOST` re-applied; `pi_catalog_test.go` and `pi_launch_selection_test.go` deleted upstream) and `go.mod`/`go.sum` (our `x/crypto` and `x/net` pins retire into upstream's). The llama inputs digest (README excluded) is `64720ecd`, the fork's.

| PR | branch | manifest sha | v0.40.24 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `1d967953` | `47359d939` |
| #17564 | `up-truncated-tool-calls` | `2da6ac43` | `49cef1601` |
| #17565 | `up-gemma4-object-close` | `38d3e6b7` | `b4490d760` |
| #17566 | `up-think-budget` | `690eab9e` | `e3b735480` |
| #17567 | `up-mlx-libdl` | `b4d95cef` | `6d80d51a8` |
| #17626 | `up-gemma4-stray-channel-name` | `35e893b8` | `d4f046b12` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `8641af41` | `0df42ea29` |
| #18212 | `up-reasoning-budget-line-boundary` | `cea3f91b` | `3d37ae7c6` |
| #18281 | `up-native-thinking-replay` | `2dae768e` | `8adf7fe3f` |
| #18288 | `up-gemma4-stray-closer` | `54608b78` | `bebcbcbd5` |
| #18289 | `up-jinja-runner-reuse` | `068614ed` | `a86f82624` |
| fork-only | `gemma4-toolcall-in-thinking` | `2b03525a` | `ecd9c2b1c` |
| #18624 | `qwen35-toolcall-in-thinking` | `ebd40245` | `e2ccb27e6` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `89f4eee6` | `f58b4c380` |
| fork-only | `up-toolcall-tags` | `567547ab` | `141e2581f` |
| fork-only | `up-codex-request-count-mtime` | `82bb24e1` | `4f662eccf` |
| fork-only | `up-fileutil-root-permission-tests` | `266e1cb9` | `f7a722e21` |
| fork-only | `up-gofmt-vision-test-data` | `b0fe0ff1` | `7100f3b1e` |
| fork-only | `up-integration-goroutine-fatal` | `72c0ae2c` | `c74c11d28` |
| fork-only | `up-lfm2-think-off-discard` | `c43c4dbc` | `8b5814fb7` |
| fork-only | `up-gemma4-assistant-shape` | `25644415` | `b86e1643a` |
| fork-only | `up-gemma4-swallowed-key` | `7b023e8d` | `e4192d894` |
| fork-only | `up-response-scope-think-budget` | `14871d26` | `d9c78c5c3` |
| fork-only | `up-modelfile-roundtrip` | `2d3dd10b` | `5b5169858` |
| fork-only | `up-qwen35-empty-think-history` | `b4c02e66` | `1b4977d90` |
| fork-only | `up-mlxrunner-manifest-list` | `574fa7ff` | `2216fbecc` |
| fork-only | `up-gemma4-channel-in-thinking` | `8accedcd` | `bc7d2633f` |
| fork-only | `up-llama-server-memory-lines` | `691ae55c` | `ea52d51c3` |
| fork-only | `up-qwen-unclosed-tool-call` | `0aa933b8` | `912be93e4` |
| fork-only | `up-completion-generation-prompt` | `13ce6056` | `8ed77da6e` |
| fork-only | `up-compat-readme` | `18a2d3dd` | `542fbbe92` |
| fork-only | `up-engine-sampling-defaults` | `5abca87b` | `3455b08f4` |
| fork-only | `up-deepseek41-tags` | `d4655210` | `4ec4635c5` |

**Status as of 2026-12-17: the set moved to upstream v0.40.23 (33 patches, same set and `patches[]` order; three ported, not only rebased).** Manifest at think-budget `0e40dab1` (`base: v0.40.23`, integration `ba8eeb97`, release `v0.40.23-thinkbudget` @ `a11f2a6a`, run 49999017826, darwin binary pending; bump #2929). Upstream v0.40.23 (38 commits): llama.cpp b13085 -> b13269, MLX `14e9a565` -> `30cf178b` (MLX-C unchanged), GLM 5.3 with nested tool-argument order (`argumentOrder`, `rawState`), and #20107, which fails a llama-server error event and a stream ended without its final event on every engine. That retired our `engine-stream-error` hook (opencoti only, the same behaviour). Consumed on branch `sync/upstream-20261217`: the upstream tag merge (`c130b693b`, 8 files conflicted, each the union; `anthropic/anthropic.go`, `api/types_test.go` and `model/parsers/lfm2.go` equal the integration tree's blobs), then the 33 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. A conflicted hunk took `HEAD`'s side where every line the patch adds over v0.40.23 was already in `HEAD` (whitespace aside), or where the branch's delta on v0.40.23 equals its old head's on v0.40.22, already merged (`gemma4-toolcall-in-thinking`, `up-response-scope-think-budget`, `up-modelfile-roundtrip`, `up-llama-server-memory-lines`: `HEAD` carries the later form, as at v0.40.22); `llama/compat/` took the fork's side. Proof: our delta over the fork's v0.40.23 integration `ba8eeb97` equals our delta over its v0.40.22 integration `ad075a8e` file for file, in all 1076 files, except the fork's `PATCHES.json`, the retired hook (`llm/engine_stream_error.go`, its test and rule, its Registry row, `llm/llama_server.go`, the `scripts/gates/bench.sh` note), `api/types.go` (the `tool-key-order` hook now reads the client's bytes after upstream's decode), `llm/llama_server_test.go` (upstream's new test at the end of the file) and `.gitleaks.toml` (two tokenizer digests in upstream's GLM-4.7 test). The llama inputs digest (README excluded) is `c7ccdda8`, the fork's.

| PR | branch | manifest sha | v0.40.23 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `cc7d9363` | `d7a9e96fe` |
| #17564 | `up-truncated-tool-calls` | `26504f93` | `2196e406c` |
| #17565 | `up-gemma4-object-close` | `b53596d0` | `de355d698` |
| #17566 | `up-think-budget` | `bcc6e218` | `31151fa98` |
| #17567 | `up-mlx-libdl` | `44d335bb` | `16182d343` |
| #17626 | `up-gemma4-stray-channel-name` | `626cc148` | `3f9610738` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `84b4e566` | `b9d78b823` |
| #18212 | `up-reasoning-budget-line-boundary` | `4c092042` | `a917f420e` |
| #18281 | `up-native-thinking-replay` | `8dfced5a` | `ad7f9f94f` |
| #18288 | `up-gemma4-stray-closer` | `b70d7690` | `fe5af0b79` |
| #18289 | `up-jinja-runner-reuse` | `7517926c` | `39740f1b1` |
| fork-only | `gemma4-toolcall-in-thinking` | `c90f1fdc` | `9e71b9964` |
| #18624 | `qwen35-toolcall-in-thinking` | `82319489` | `989c09ce4` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `5f132145` | `8a5e37029` |
| fork-only | `up-toolcall-tags` | `3e4ba073` | `d8cde9397` |
| fork-only | `up-codex-request-count-mtime` | `66153f85` | `fc3d6088c` |
| fork-only | `up-fileutil-root-permission-tests` | `c5dfafd3` | `26c1fb5f6` |
| fork-only | `up-gofmt-vision-test-data` | `2a1efe74` | `a12b0f2aa` |
| fork-only | `up-integration-goroutine-fatal` | `e0f630cd` | `60b98dab6` |
| fork-only | `up-lfm2-think-off-discard` | `4499f1e4` | `66a774598` |
| fork-only | `up-gemma4-assistant-shape` | `5dd14cf5` | `709881f35` |
| fork-only | `up-gemma4-swallowed-key` | `85fd208c` | `35bd47caa` |
| fork-only | `up-response-scope-think-budget` | `2cb5e3c6` | `f3fe9e736` |
| fork-only | `up-modelfile-roundtrip` | `c396488e` | `4679fdedc` |
| fork-only | `up-qwen35-empty-think-history` | `a6feee82` | `96f43eb2a` |
| fork-only | `up-mlxrunner-manifest-list` | `1263083d` | `906d6f69a` |
| fork-only | `up-gemma4-channel-in-thinking` | `375eba35` | `ddb47f463` |
| fork-only | `up-llama-server-memory-lines` | `524c7974` | `e5381a1f1` |
| fork-only | `up-qwen-unclosed-tool-call` | `1baeae48` | `dcaf91033` |
| fork-only | `up-completion-generation-prompt` | `1ae92c6b` | `9e8c053c4` |
| fork-only | `up-compat-readme` | `7deee4c7` | `2e1f02cac` |
| fork-only | `up-engine-sampling-defaults` | `c18f67ad` | `aada16fa6` |
| fork-only | `up-deepseek41-tags` | `81d86046` | `82477a435` |

**Status as of 2026-12-13: the set moved to upstream v0.40.22 (33 patches: the same 32 in the same `patches[]` order, plus `up-deepseek41-tags` last).** Manifest at think-budget `609b9129` (note-only update `4bd9efe0` after the darwin binary landed; `base: v0.40.22`, integration `ad075a8e`, release `v0.40.22-thinkbudget` @ `0941b294`, run 48824147365; intake #2788, bump #2789/#2790, new patch #2795, darwin #2797). Upstream v0.40.22 (49 commits): llama.cpp b12973 -> b13085 (no new architecture), MLX `6a4891e5` -> `14e9a565`, MLX-C `a26f2d58` -> `3a683463`, DeepSeek V4.1 Flash on MLX with its renderer and parser. The new patch `up-deepseek41-tags` gives `DeepSeekV41Parser` its thinking tags (`<think>`/`</think>`) and its tool-call start (`<｜DSML｜ calls`, stopping before the `>`), so the think budget arms on a deepseek41 GGUF. Consumed on branch `sync/upstream-20261213`: the upstream tag merge (`a2a68056f`, clean), then the 33 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. A conflicted hunk took `HEAD`'s side where the patch's side was empty, already in `HEAD`, or every line of it in `HEAD` (whitespace aside); four hunks where `HEAD` carries a later form of the patch's lines were read and taken from `HEAD` by hand (`model/parsers/gemma4.go` in `gemma4-toolcall-in-thinking`, `parser/parser.go` in `up-modelfile-roundtrip`, `llm/llama_server.go` in `up-llama-server-memory-lines`, as at v0.40.21); `llama/compat/004-reasoning-budget-line-boundary.patch` and `llama/compat/README.md` took the side equal to the integration tree's blob. Proof: our delta over the fork's v0.40.22 integration `ad075a8e` equals our delta over its v0.40.21 integration `5b0a071e` file for file, in all 1014 files, except the fork's own `PATCHES.json` and release notes; `model/parsers/` differs from `ad075a8e` only by our `tool-path-backslash` files, `thinking/` not at all, and the `llama/` subtree equals `ad075a8e`'s apart from our runtime pins. The llama inputs digest (README excluded) is `e4f0f346`, the fork's.

| PR | branch | manifest sha | v0.40.22 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `4b40ca56` | `4e868b174` |
| #17564 | `up-truncated-tool-calls` | `fce14b82` | `3cf2d3d22` |
| #17565 | `up-gemma4-object-close` | `2ffd0492` | `54d22d023` |
| #17566 | `up-think-budget` | `b97afc58` | `874dd26c6` |
| #17567 | `up-mlx-libdl` | `bf795598` | `5b62abb6d` |
| #17626 | `up-gemma4-stray-channel-name` | `3d4a6925` | `491f00fe5` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `2870004c` | `a0eadd951` |
| #18212 | `up-reasoning-budget-line-boundary` | `672ccd2e` | `b4821a53b` |
| #18281 | `up-native-thinking-replay` | `79a763fd` | `020e6ea89` |
| #18288 | `up-gemma4-stray-closer` | `681f0db1` | `d8fa78fcb` |
| #18289 | `up-jinja-runner-reuse` | `f98f7472` | `0eaa62eb2` |
| fork-only | `gemma4-toolcall-in-thinking` | `c84e5c92` | `7d699cf36` |
| #18624 | `qwen35-toolcall-in-thinking` | `adb82144` | `ffc670905` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `f1d51d52` | `fd3760abf` |
| fork-only | `up-toolcall-tags` | `4e57c8e5` | `5f4fb2a3d` |
| fork-only | `up-codex-request-count-mtime` | `a33c7595` | `e83549d9e` |
| fork-only | `up-fileutil-root-permission-tests` | `88a9ddf8` | `83f97b5cd` |
| fork-only | `up-gofmt-vision-test-data` | `233f3c11` | `a860297e2` |
| fork-only | `up-integration-goroutine-fatal` | `12134725` | `76bf1a400` |
| fork-only | `up-lfm2-think-off-discard` | `03db0ced` | `798469825` |
| fork-only | `up-gemma4-assistant-shape` | `12885720` | `260c3a8b5` |
| fork-only | `up-gemma4-swallowed-key` | `09204b06` | `cd7f49f7a` |
| fork-only | `up-response-scope-think-budget` | `34452fe9` | `85b7548ef` |
| fork-only | `up-modelfile-roundtrip` | `7044bb61` | `369f25dbc` |
| fork-only | `up-qwen35-empty-think-history` | `01607140` | `3faef37bb` |
| fork-only | `up-mlxrunner-manifest-list` | `9f480328` | `997aed009` |
| fork-only | `up-gemma4-channel-in-thinking` | `ad6b5e90` | `f6c5134ff` |
| fork-only | `up-llama-server-memory-lines` | `ea14a7d9` | `240e1309b` |
| fork-only | `up-qwen-unclosed-tool-call` | `8011864d` | `f9a6342fd` |
| fork-only | `up-completion-generation-prompt` | `75a06968` | `f31e9ea63` |
| fork-only | `up-compat-readme` | `5b5e6fb8` | `4f1b37778` |
| fork-only | `up-engine-sampling-defaults` | `7c6d7d43` | `66639d3ce` |
| fork-only | `up-deepseek41-tags` | `49955e81` | `f21b31717` |

**Status as of 2026-12-04: the set moved to upstream v0.40.21 (32 patches, same set and `patches[]` order; two ported, not only rebased).** Manifest at think-budget `48c4d397` (note-only update `80f8b7d8` after the darwin binary landed; `base: v0.40.21`, integration `5b0a071e`, release `v0.40.21-thinkbudget` @ `d67bd513`, run 47390498604; fork bump #2580, #2581, intake #2564). Upstream v0.40.21 (v0.40.20 included, 43 commits): llama.cpp b12734 -> b12973, MLX `fc344c98` -> `6a4891e5` (MLX-C unchanged), molmo3 and qwen4 on MLX, the Gemma 4 tool-call parser rework, the Claude / ChatGPT macOS menu switches removed. The two ports: `up-gemma4-object-close` now repairs the brace only on a call the model closed itself (upstream's `closed` flag); `up-gemma4-unparsed-tool-call-content` keeps returning an unreadable Gemma 4 call as content where upstream v0.40.21 returns an error (owner's call, 2026-12-04). Consumed on branch `sync/upstream-v0.40.21`: the upstream tag merge (`0905f576e`; conflicts in its message), then the 32 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. A conflicted file whose patch delta over v0.40.21 equals its previous sha's over v0.40.19 took `HEAD`'s side; `model/parsers/gemma4.go`, `gemma4_test.go` and `server/routes_test.go` took upstream's file in the tag merge, so their conflicts were resolved by hand (both sides' additions kept), and each now equals the fork's think-budget byte for byte. Proof: our delta over the fork's v0.40.21 integration `5b0a071e` equals our delta over its v0.40.19 integration `a063ad88` file for file, except the fork's own `PATCHES.json` and release notes, `app/cmd/app/app_darwin.m` and its two icons (upstream removed the feature our app-brand strings sat in) and `mlx/mlx.go` (a libdl block an earlier merge left twice, now removed: the file equals think-budget's); the `llama/` subtree equals `5b0a071e`'s apart from our runtime pins. The llama inputs digest (README excluded) is `f50d594e`, the fork's.

| PR | branch | manifest sha | v0.40.21 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `2b6d9491` | `75b46f001` |
| #17564 | `up-truncated-tool-calls` | `f2452af5` | `537c70964` |
| #17565 | `up-gemma4-object-close` | `7a11c3b6` | `1f4db90a7` |
| #17566 | `up-think-budget` | `1ea978ea` | `7cdfdd780` |
| #17567 | `up-mlx-libdl` | `6c36b6aa` | `bd2c2bc72` |
| #17626 | `up-gemma4-stray-channel-name` | `b8c6a973` | `c97e54061` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `a44784c9` | `e65f3048c` |
| #18212 | `up-reasoning-budget-line-boundary` | `8b37fe89` | `a15aae577` |
| #18281 | `up-native-thinking-replay` | `0d4af244` | `dec5a7844` |
| #18288 | `up-gemma4-stray-closer` | `f10b0546` | `91706b57b` |
| #18289 | `up-jinja-runner-reuse` | `df7c94ff` | `1d9335def` |
| fork-only | `gemma4-toolcall-in-thinking` | `d8205492` | `32b1eff6b` |
| #18624 | `qwen35-toolcall-in-thinking` | `faa1b762` | `e3a65cee4` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `de11a28e` | `e45c326d0` |
| fork-only | `up-toolcall-tags` | `4f53bd49` | `afb7644d2` |
| fork-only | `up-codex-request-count-mtime` | `0f7777ea` | `756c0a949` |
| fork-only | `up-fileutil-root-permission-tests` | `04b54cd8` | `e4ae46842` |
| fork-only | `up-gofmt-vision-test-data` | `356c79f0` | `e67a90cb0` |
| fork-only | `up-integration-goroutine-fatal` | `15f72e64` | `06526b811` |
| fork-only | `up-lfm2-think-off-discard` | `390cb7a5` | `5ed907fbb` |
| fork-only | `up-gemma4-assistant-shape` | `651c1739` | `6ec1da92d` |
| fork-only | `up-gemma4-swallowed-key` | `fc7fe14b` | `fe948251b` |
| fork-only | `up-response-scope-think-budget` | `65526039` | `5ef3f1c95` |
| fork-only | `up-modelfile-roundtrip` | `1dd07da2` | `3d8820040` |
| fork-only | `up-qwen35-empty-think-history` | `b15ebf27` | `754ab944a` |
| fork-only | `up-mlxrunner-manifest-list` | `80d6c563` | `39319be5e` |
| fork-only | `up-gemma4-channel-in-thinking` | `bf9b233e` | `d78377ea9` |
| fork-only | `up-llama-server-memory-lines` | `35dc24fe` | `ead60d168` |
| fork-only | `up-qwen-unclosed-tool-call` | `2bb143f8` | `ad26f2faf` |
| fork-only | `up-completion-generation-prompt` | `d8289175` | `ed6c5f1c9` |
| fork-only | `up-compat-readme` | `6ae72b10` | `d8887ccd0` |
| fork-only | `up-engine-sampling-defaults` | `cc4517c8` | `d2a3bdef7` |

**Status as of 2026-11-28: the set moved to upstream v0.40.19 (32 patches, same set and `patches[]` order, no patch changed in content).** Manifest at think-budget `c6cabf81` (`base: v0.40.19`, integration `a063ad88`, release `v0.40.19-thinkbudget` @ `3d396c35`, run 46118960992; fork bump #2439, after #2438). Upstream v0.40.19 is 3 commits over v0.40.18 (14 files): llama.cpp b12651 -> b12734 (#19917; no new architecture, `check-engine-archs` passes: DFlash keys and tensors only), qwen4_exp Engram history buffers on MLX (#19913), inkling2 speedups (#19881); MLX and MLX-C unchanged. The owner's call (2026-11-28): v0.40.18 is not released on its own, the next release is on v0.40.19. Consumed on branch `sync/upstream-v0.40.18`, on top of the v0.40.18 sync: the upstream tag merge (clean), then the 32 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. Every patch's sorted +/- delta over v0.40.19 equals its v0.40.18 sha's over v0.40.18, and every v0.40.18 sha was already merged, so every merge was required to leave the tree unchanged, and did; a conflicted file (18 of the 32 merges) took `HEAD`'s side under that check. Proof: our delta over the fork's v0.40.19 integration `a063ad88` equals our delta over its v0.40.18 integration `2c679212` file for file, in all 930 files, except the fork's own `PATCHES.json` and `thinkbudget-release-notes.md`; the `llama/` subtree equals `a063ad88`'s apart from our runtime pins. The llama inputs digest (README excluded) is `9b321c09`, the fork's.

| PR | branch | manifest sha | v0.40.19 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `477e2df0` | `8c5ff13f2` |
| #17564 | `up-truncated-tool-calls` | `1cd2c900` | `0394a33e1` |
| #17565 | `up-gemma4-object-close` | `2b9ebe9d` | `f38a9a1d1` |
| #17566 | `up-think-budget` | `5424e18e` | `6cff7f358` |
| #17567 | `up-mlx-libdl` | `dfc1e1bc` | `2abdf0b52` |
| #17626 | `up-gemma4-stray-channel-name` | `d4ea3b50` | `f8e65dbcd` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `901b323a` | `f2621b2d9` |
| #18212 | `up-reasoning-budget-line-boundary` | `0f057478` | `e5a197f23` |
| #18281 | `up-native-thinking-replay` | `df88b544` | `f39ff4235` |
| #18288 | `up-gemma4-stray-closer` | `5e0b1f2c` | `35337bd18` |
| #18289 | `up-jinja-runner-reuse` | `eb197205` | `0d05e26c9` |
| fork-only | `gemma4-toolcall-in-thinking` | `f5946e79` | `1255da650` |
| #18624 | `qwen35-toolcall-in-thinking` | `9070c874` | `dce65c6b7` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `b8bb08b5` | `f7f74f264` |
| fork-only | `up-toolcall-tags` | `290bb6b5` | `befa23728` |
| fork-only | `up-codex-request-count-mtime` | `8ee8e373` | `aa522c5ab` |
| fork-only | `up-fileutil-root-permission-tests` | `2215fee1` | `e37d5fc99` |
| fork-only | `up-gofmt-vision-test-data` | `0c8c95b6` | `dd5e84b4d` |
| fork-only | `up-integration-goroutine-fatal` | `15756770` | `069465ace` |
| fork-only | `up-lfm2-think-off-discard` | `29bf892d` | `8ff5f0914` |
| fork-only | `up-gemma4-assistant-shape` | `dee002ce` | `54163c084` |
| fork-only | `up-gemma4-swallowed-key` | `8bd45b3e` | `a6bc81e65` |
| fork-only | `up-response-scope-think-budget` | `0aca1bf5` | `fcb26010c` |
| fork-only | `up-modelfile-roundtrip` | `41d57eb0` | `913a2f098` |
| fork-only | `up-qwen35-empty-think-history` | `7b979177` | `b84c0eb0c` |
| fork-only | `up-mlxrunner-manifest-list` | `fc0266e5` | `b07679584` |
| fork-only | `up-gemma4-channel-in-thinking` | `4ba2ff3f` | `4bb7e8ee1` |
| fork-only | `up-llama-server-memory-lines` | `c2e69e30` | `497b26da2` |
| fork-only | `up-qwen-unclosed-tool-call` | `1e41fcc4` | `c0a688fe9` |
| fork-only | `up-completion-generation-prompt` | `e80d4aaa` | `ba7792f8a` |
| fork-only | `up-compat-readme` | `29f69d90` | `29e5d16d6` |
| fork-only | `up-engine-sampling-defaults` | `e582938e` | `25cf66064` |

**Status as of 2026-11-27: the set moved to upstream v0.40.18 (32 patches, same set and `patches[]` order).** Manifest at think-budget `3a48d813` (`base: v0.40.18`, integration `2c679212`, release `v0.40.18-thinkbudget` @ `ca52c591`, run 46055681348; fork bump #2435, after #2433). Upstream v0.40.18 is 4 commits over v0.40.17 (101 files): llama.cpp b12257 -> b12651 (adds `inkling2`, `inkling2_loop`, `domynedge`, `zaya1`, `kokoro`, `tiny-voca`, `zonos3` and `moshi`, routed to stock llama-server in `llm/engine/arch.go`), JetPack 5 removed (#19865: no `ollama-linux-arm64-jetpack5` asset, preset or Dockerfile stage; our pin row, release asset and installer branch went with it), MLX kernels reworked (MLX and MLX-C unchanged, the archives rebuilt). Consumed on branch `sync/upstream-v0.40.18`: the upstream tag merge `a92ea2620` (five conflicts: `release.yaml`, `test-llamacpp-update.yaml`, `build_linux.sh` and `install.sh` keep xollama's asset names without jetpack5; `mlxrunner/model/root_test.go` took upstream's file, and `up-mlxrunner-manifest-list` brought the fork's union back), then the 32 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. A conflicted file was resolved to ours only where `HEAD` already held every line the patch adds, or where the patch's diff equals its v0.40.17 version already merged (`gemma4-toolcall-in-thinking`, `up-modelfile-roundtrip`, `up-llama-server-memory-lines`: later patches rework those lines); `llama/compat/` files took the patch's side, the README from `up-compat-readme` last. Proof: our delta over the fork's v0.40.18 integration `2c679212` equals our delta over its v0.40.17 tree `658f163b` (with `up-engine-sampling-defaults`) file for file, in all 930 files, except the four jetpack5 conflict files and the fork's own `PATCHES.json`; the `llama/` subtree equals `2c679212`'s; `check-compat-origin` 16 commits, 0 bad. The llama inputs digest (README excluded) is `9b9ad644`, the fork's.

| PR | branch | manifest sha | v0.40.18 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `85fc6eb2` | `30f501b63` |
| #17564 | `up-truncated-tool-calls` | `073c31dd` | `46ec46d88` |
| #17565 | `up-gemma4-object-close` | `06cec22e` | `650505cf4` |
| #17566 | `up-think-budget` | `d07a5176` | `f4467e08a` |
| #17567 | `up-mlx-libdl` | `73ba0855` | `78fc20abb` |
| #17626 | `up-gemma4-stray-channel-name` | `c866b600` | `5fb7883d3` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `73d4f789` | `54fb4db13` |
| #18212 | `up-reasoning-budget-line-boundary` | `2bea0f1c` | `33f0e56f4` |
| #18281 | `up-native-thinking-replay` | `c139a87e` | `39279f3bc` |
| #18288 | `up-gemma4-stray-closer` | `5776a16a` | `ef82aea1a` |
| #18289 | `up-jinja-runner-reuse` | `bca0d0ad` | `29560dfa5` |
| fork-only | `gemma4-toolcall-in-thinking` | `7f09c15a` | `594fef126` |
| #18624 | `qwen35-toolcall-in-thinking` | `1fd23786` | `570ea2715` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `357c79c6` | `20ff1b503` |
| fork-only | `up-toolcall-tags` | `4a93d9ff` | `d156293f7` |
| fork-only | `up-codex-request-count-mtime` | `a23dbf2a` | `d99469af2` |
| fork-only | `up-fileutil-root-permission-tests` | `bea39702` | `baa457c1c` |
| fork-only | `up-gofmt-vision-test-data` | `3e53d219` | `b254555e3` |
| fork-only | `up-integration-goroutine-fatal` | `0914c89a` | `ccd9263d4` |
| fork-only | `up-lfm2-think-off-discard` | `374e9a54` | `409a89b8e` |
| fork-only | `up-gemma4-assistant-shape` | `11db0adc` | `40a3c2d63` |
| fork-only | `up-gemma4-swallowed-key` | `d6a92fc9` | `8635e1324` |
| fork-only | `up-response-scope-think-budget` | `90d1bd68` | `80ea7b428` |
| fork-only | `up-modelfile-roundtrip` | `48393bc0` | `9e1943462` |
| fork-only | `up-qwen35-empty-think-history` | `45bb040d` | `e6849f68b` |
| fork-only | `up-mlxrunner-manifest-list` | `8fe1ded8` | `71c6fedef` |
| fork-only | `up-gemma4-channel-in-thinking` | `900970f6` | `bac6e4878` |
| fork-only | `up-llama-server-memory-lines` | `d29609a8` | `0dc2d60ed` |
| fork-only | `up-qwen-unclosed-tool-call` | `30224809` | `230a2f6bd` |
| fork-only | `up-completion-generation-prompt` | `7ca7cd68` | `097d5245d` |
| fork-only | `up-compat-readme` | `35447387` | `10b2ca86a` |
| fork-only | `up-engine-sampling-defaults` | `b9d8b420` | `a36684d7b` |

**Status as of 2026-11-21: the set moved to upstream v0.40.17 (31 patches, same set and `patches[]` order).** Manifest at think-budget `2bdc832e` (`base: v0.40.17`, integration `7c9e2df4`, release `v0.40.17-thinkbudget` @ `2bdc832e`, run 44933861333; fork bump #2373, after #2372). Upstream v0.40.17 is 30 commits over v0.40.16 (278 files): llama.cpp b12177 -> b12257 (adds `kimi-k31`, routed to stock llama-server in `llm/engine/arch.go`), MLX and MLX-C moved (concurrent MLX generation #19197, Inkling 2 on MLX with its renderer and parser), one runner shared across shift settings (#19748: `reloadReason`, `launchContextShift`, `shift:false` enforced per request), disabled thinking as the lowest supported level (#19684), tool schema keywords (#19686). Consumed on branch `sync/upstream-v0.40.17`: the upstream tag merge `5995dfdfd` (11 conflicts; the `llama/` inputs taken whole from v0.40.17 so the merge equals one parent; `llm/llama_server.go`, `llm/llama_server_test.go`, `llm/server.go`, `server/routes.go` and `server/sched.go` resolved by a three-way merge of our dev against the fork's integrations, base `86f44e59` (v0.40.16) and theirs `7c9e2df4` (v0.40.17), so only our hooks met upstream's lines: the media hook moved onto `reloadReason`'s new shift check, the memory-line regex took `h_nextn`, the completion literals took `FormatFrames`), then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. Every Go merge left the tree unchanged; the README came from `up-compat-readme` last (its conflict resolved to the fork's side, so the `llama/` subtree equals that parent's). Proof: our delta over the fork's v0.40.17 integration equals our delta over its v0.40.16 integration file for file, except the resolved hook lines and a block order in `model/parsers/parsers.go` (taken from the fork after the merges); the `llama/` subtree equals `7c9e2df4`'s; `check-compat-origin` 17 commits, 0 bad. The llama inputs digest (README excluded) is `a8ea4e51`, the fork's.

| PR | branch | manifest sha | v0.40.17 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `78640f74` | `81bdfb454` |
| #17564 | `up-truncated-tool-calls` | `c6eaa2f8` | `5b31b5638` |
| #17565 | `up-gemma4-object-close` | `d385e4dc` | `f59117d59` |
| #17566 | `up-think-budget` | `3c6de89b` | `87a2359f1` |
| #17567 | `up-mlx-libdl` | `ab4138a9` | `00a4c5426` |
| #17626 | `up-gemma4-stray-channel-name` | `08cfcd95` | `30d7ad5c2` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `efd9ec55` | `c862ce3b7` |
| #18212 | `up-reasoning-budget-line-boundary` | `f8ce5260` | `413d53c0f` |
| #18281 | `up-native-thinking-replay` | `df66468b` | `a855e351a` |
| #18288 | `up-gemma4-stray-closer` | `797e0baa` | `6839645ca` |
| #18289 | `up-jinja-runner-reuse` | `76ce88f3` | `883bade87` |
| fork-only | `gemma4-toolcall-in-thinking` | `7f023188` | `3c8048a4e` |
| #18624 | `qwen35-toolcall-in-thinking` | `3089e1e9` | `158e1a9cb` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `5f1969bb` | `55008aca8` |
| fork-only | `up-toolcall-tags` | `0f24d44f` | `6733c2769` |
| fork-only | `up-codex-request-count-mtime` | `58277f53` | `30452fa92` |
| fork-only | `up-fileutil-root-permission-tests` | `c1b4cf7c` | `355a3e023` |
| fork-only | `up-gofmt-vision-test-data` | `127c2cb7` | `e142b5bb2` |
| fork-only | `up-integration-goroutine-fatal` | `b1aaed07` | `4d47855c3` |
| fork-only | `up-lfm2-think-off-discard` | `c271126c` | `2bc5794f4` |
| fork-only | `up-gemma4-assistant-shape` | `b326f850` | `b227284a7` |
| fork-only | `up-gemma4-swallowed-key` | `28d72dee` | `0f471fed3` |
| fork-only | `up-response-scope-think-budget` | `2af028f5` | `e563d3973` |
| fork-only | `up-modelfile-roundtrip` | `5d0f5e52` | `df1ccda7b` |
| fork-only | `up-qwen35-empty-think-history` | `6d9129d6` | `f96e3ad53` |
| fork-only | `up-mlxrunner-manifest-list` | `b705b180` | `c9af54748` |
| fork-only | `up-gemma4-channel-in-thinking` | `bbdd2fb2` | `7f96e8151` |
| fork-only | `up-llama-server-memory-lines` | `8a83ea29` | `d62a97a83` |
| fork-only | `up-qwen-unclosed-tool-call` | `9f007c5d` | `fb5980408` |
| fork-only | `up-completion-generation-prompt` | `bc9f1d5d` | `3d93a1814` |
| fork-only | `up-compat-readme` | `26ecf37e` | `699368d67` |

**Bump of 2026-11-19 on the same base (fork mail #2330, after #2316, #2323, #2329): manifest at think-budget `8c188d0d` (integration `86f44e59`), no base move, no runtime change, no fork release.** `RippleParser` gains `ThinkingTags()` (with `ThinkingTagsAreText()`, a new optional parser interface) on `up-think-budget` and `ToolCallTags()` on `up-toolcall-tags`, both fast-forwards of one commit; `up-response-scope-think-budget` and `up-gemma4-channel-in-thinking` were rebuilt on them (the old heads archived in the fork) and brought no other content here. When a parser's tags are text, the runner arms a thinking budget only on an engine whose `GET /props` declares `reasoning_tags_text_v1` (opencoti c14 r17 on); stock llama-server, an older opencoti or a 404 leave it off. Merged in `patches[]` order, each `--no-ff`: the rows below carry the new shas, the old ones in brackets.

**Status as of 2026-11-16: the set moved to upstream v0.40.16 (31 patches, same set and `patches[]` order).** Manifest at think-budget `98bfffd6` (`base: v0.40.16`, `integration.sha cd271b4a`, release `v0.40.16-thinkbudget` @ `98230d3c`, run 42766495754; fork bump #2258, after #2254). Upstream v0.40.16 is eight commits over v0.40.15 (63 files): llama.cpp b12111 -> b12177 (#19576; adds the `ricursive` and `xing4_0` architectures, routed to stock llama-server in `llm/engine/arch.go`), Ripple on the MLX runner with its renderer and parser (#19592), a memory-efficient Qwen3.8 Flash Next on MLX (#18078), CUDA 13.5 and SM 103 for Windows ARM64 (#19580), Claude Code launch routing and retired-model errors (#19587), `/v1/models` as an empty array with no models (#19539) and the Responses `truncation` option forwarded (#19501); MLX and MLX-C unchanged (the archives rebuilt). Consumed on branch `sync/upstream-v0.40.16`: the upstream tag merge `4d5950d92` (one conflict, `README.md`, ours kept), then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. Every merge left the tree unchanged except under `llama/compat/` (the fork's `004-reasoning-budget-line-boundary.patch` rebased onto b12177, and the README, from `up-compat-readme` last); a conflicted file was resolved to ours only where `HEAD` already held every line the patch adds, or where the patch's diff equals its `63f9b25c` version already merged (`gemma4-toolcall-in-thinking`, `up-modelfile-roundtrip`, `up-llama-server-memory-lines`: later patches rework those lines). The llama inputs digest (README excluded) is `0f703af1`, the fork's at `98230d3c`.

| PR | branch | manifest sha | v0.40.16 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `f03b6afa` | `d6b1a82a3` |
| #17564 | `up-truncated-tool-calls` | `0a7de948` | `0ddca0561` |
| #17565 | `up-gemma4-object-close` | `dee267f7` | `112d6ee89` |
| #17566 | `up-think-budget` | `5f2a7bfe` (was `735ff2f9`) | `e59c5d6b0` (was `781f98fc3`) |
| #17567 | `up-mlx-libdl` | `1e1e9ff0` | `96374dcee` |
| #17626 | `up-gemma4-stray-channel-name` | `361c374d` | `37d722b2f` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `05c827ea` | `230f41c5a` |
| #18212 | `up-reasoning-budget-line-boundary` | `88b48f10` | `ffa92a2c1` |
| #18281 | `up-native-thinking-replay` | `7a43f76d` | `3d81b2cc9` |
| #18288 | `up-gemma4-stray-closer` | `6f85a226` | `6ef8f6c19` |
| #18289 | `up-jinja-runner-reuse` | `e5cd019a` | `ee4f9a26e` |
| fork-only | `gemma4-toolcall-in-thinking` | `d5efae27` | `2104f889b` |
| #18624 | `qwen35-toolcall-in-thinking` | `11ddc230` | `cf1340d4e` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `aaac0154` | `e2f57664f` |
| fork-only | `up-toolcall-tags` | `2887996e` (was `10f12bf8`) | `cd46feedb` (was `19d021687`) |
| fork-only | `up-codex-request-count-mtime` | `4588f515` | `dbcc4ad09` |
| fork-only | `up-fileutil-root-permission-tests` | `497a4266` | `cc139b39e` |
| fork-only | `up-gofmt-vision-test-data` | `42cd1422` | `138d01a6f` |
| fork-only | `up-integration-goroutine-fatal` | `2efc75a4` | `c5dbecfdb` |
| fork-only | `up-lfm2-think-off-discard` | `74ab473a` | `b3767d663` |
| fork-only | `up-gemma4-assistant-shape` | `5786a814` | `87d6ee21d` |
| fork-only | `up-gemma4-swallowed-key` | `73add712` | `84992ba6c` |
| fork-only | `up-response-scope-think-budget` | `5d23f6e3` (was `503597b9`) | `78155e285` (was `ddd678e71`) |
| fork-only | `up-modelfile-roundtrip` | `a07d7339` | `5aaa76904` |
| fork-only | `up-qwen35-empty-think-history` | `6ad1078b` | `570dcc1ca` |
| fork-only | `up-mlxrunner-manifest-list` | `eb9f6374` | `68ef054ba` |
| fork-only | `up-gemma4-channel-in-thinking` | `7a9e5cdd` (was `aef140aa`) | `7fb53a2e5` (was `853f8d54b`) |
| fork-only | `up-llama-server-memory-lines` | `291bb24a` | `0c116ce9f` |
| fork-only | `up-qwen-unclosed-tool-call` | `929c4d7e` | `5c1282035` |
| fork-only | `up-completion-generation-prompt` | `7193def7` | `c16d71d6d` |
| fork-only | `up-compat-readme` | `9d882631` | `5808bed29` |

**Status as of 2026-11-06: the set moved to upstream v0.40.15 (31 patches, same set and `patches[]` order).** Manifest at think-budget `63f9b25c` (`base: v0.40.15`, `integration.sha 43366fa5`, release `v0.40.15-thinkbudget` @ `920a136b`, run 42183570899; fork notice #2171, bump #2173). Upstream v0.40.15 is twelve commits over v0.40.14 (73 files): llama.cpp b11963 -> b12111 (#19530, which also drops `llama/compat/002-metal-unary-cast-constexpr.patch` and reads the new `layer input` and `rotation` buffer lines), parallel requests for the ollama#4165 architectures (#19545), MLX 065ec468 -> 54a70511 with unsupported CUDA devices refused (#19521) and bundled CUDA libraries loaded in-process on Linux (#19433), Qwen3/Qwen3.5 YaRN on MLX (#19231), the AutoTrust decision model on MLX (#19399), a MiMo V2.6 renderer (#19400), the no-argument launcher restored (#19478), Kimi Code (#19506), Pi model catalog (#19460), Claude Desktop gateway names (#19533) and an MLX cache close on shutdown (#19550); MLX-C unchanged. Consumed on branch `sync/upstream-v0.40.15`: the upstream tag merge `d9c6cfc1d`, then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. The upstream merge conflicted in `llm/llama_server.go` (the two new buffer kinds added to our `memory-scrape` regex; the doc comment keeps both, upstream's example lines first, as the fork resolved it) and `server/sched.go` (#19545 deleted the deny-list our `launch-config` hook only lifted on opencoti; the exemption was retired with it, see `.claude/rules/dynamic-slots.md`). Every patch is the same change as in the v0.40.14 manifest (only rebased), so the seventeen patch merges that conflicted all resolved to dev's side and the 31 merges leave the tree unchanged (`git diff 3cdf1106b` after them is empty). Proof: for each of the 90 files the integration changes, xollama's sorted added and removed lines against `43366fa5` equal those against `9dda2928` before the sync, except the four files of the deny-list retirement and regex above (`llm/llama_server.go`, `llm/server.go`, `server/routes.go`, `server/sched.go`), whose differences are exactly those changes. Three new upstream test files set `OLLAMA_HOST` and were pointed at `XOLLAMA_HOST` (`3cdf1106b`, bug-292 again). LLAMA_CPP_VERSION b11963 -> b12111, so the inputs digest moves `e9d0e2a1` -> `839000ff`, equal to the fork's; `check-compat-origin` 0 bad; `check-engine-archs` finds four new architectures, routed to stock (`7dc76985f`).

| PR | branch | manifest sha | v0.40.15 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `2fe79619` | `311be8d3b` |
| #17564 | `up-truncated-tool-calls` | `ffd88a19` | `7cbdd4cd4` |
| #17565 | `up-gemma4-object-close` | `c7fb6b64` | `43c4eb37f` |
| #17566 | `up-think-budget` | `4ee9a29d` | `043f5c025` |
| #17567 | `up-mlx-libdl` | `12429ce1` | `a0f7b5577` |
| #17626 | `up-gemma4-stray-channel-name` | `a7ddcd86` | `833cf646f` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `ddcffb00` | `cf80ad4a0` |
| #18212 | `up-reasoning-budget-line-boundary` | `bb5dfe4b` | `2d0327ac7` |
| #18281 | `up-native-thinking-replay` | `b7acdc54` | `a0439c1be` |
| #18288 | `up-gemma4-stray-closer` | `5ffd0514` | `2b7094cb3` |
| #18289 | `up-jinja-runner-reuse` | `0725a91d` | `3157c8862` |
| fork-only | `gemma4-toolcall-in-thinking` | `26f8aece` | `44156cee2` |
| #18624 | `qwen35-toolcall-in-thinking` | `cf6c93e3` | `cd2a5fe0e` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `2297ebfc` | `b7c8d2a53` |
| fork-only | `up-toolcall-tags` | `3c18aa41` | `3edd6b761` |
| fork-only | `up-codex-request-count-mtime` | `941b1818` | `9b68528e9` |
| fork-only | `up-fileutil-root-permission-tests` | `552c75cc` | `5b4906221` |
| fork-only | `up-gofmt-vision-test-data` | `c101d7c2` | `c2aea40e6` |
| fork-only | `up-integration-goroutine-fatal` | `4c2733cf` | `755513253` |
| fork-only | `up-lfm2-think-off-discard` | `735af547` | `73806a885` |
| fork-only | `up-gemma4-assistant-shape` | `e844d3f2` | `232386f67` |
| fork-only | `up-gemma4-swallowed-key` | `c16bb915` | `d5d06f6a0` |
| fork-only | `up-response-scope-think-budget` | `a0b59e54` | `ebd8b38bd` |
| fork-only | `up-modelfile-roundtrip` | `5a76ef2c` | `8ae3e4606` |
| fork-only | `up-qwen35-empty-think-history` | `d8ba8870` | `e64db593c` |
| fork-only | `up-mlxrunner-manifest-list` | `f5be3aa1` | `5ffe29314` |
| fork-only | `up-gemma4-channel-in-thinking` | `de7cfc88` | `1faf3f987` |
| fork-only | `up-llama-server-memory-lines` | `2ba4e629` | `3a9a8439d` |
| fork-only | `up-qwen-unclosed-tool-call` | `b1e0733e` | `4cb845083` |
| fork-only | `up-completion-generation-prompt` | `89b93592` | `04655b394` |
| fork-only | `up-compat-readme` | `6527ce3d` | `43c3c2110` |

**Status as of 2026-11-03: the set moved to upstream v0.40.14 (31 patches, same set and `patches[]` order).** Manifest at think-budget `386854a4` (`base: v0.40.14`, `integration.sha 9dda2928`, release `v0.40.14-thinkbudget` @ `386854a4`; fork notice #2150). Upstream v0.40.14 is eight commits over v0.40.13 (34 files): OpenAI sampler defaults no longer forced (#19432), readable Responses input content (#19192), MLX top-k sorted in chunks (#19392), cloud web search responses decoded (#19476), ChatGPT routing checked before configuring and retryable disconnects (#19470, #19336), model output limits for Claude Code (#19410), a buildx pin (#19373); llama.cpp, `llama/`, MLX and MLX-C unchanged. Consumed on branch `sync/upstream-v0.40.14`: the upstream tag merge `a761ce52a`, then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. The upstream merge conflicted only in `app/cmd/app/app_darwin.m` (#19336 rewrote the ChatGPT row and failure alert; upstream's logic taken, its three strings that name Ollama rebranded under `app-brand`). Every patch is the same change as in the v0.40.13 manifest (only rebased), so the seventeen patch merges that conflicted all resolved to dev's side and the 31 merges leave the tree unchanged (`git diff a761ce52a` after them is empty). Proof: for each of the 74 files the patches change, xollama's diff from `386854a4` equals its diff from `955bc406` before the sync; and for each of the 34 files upstream changed, our added and removed lines are the same against v0.40.14 as against v0.40.13, except the `app_darwin.m` resolution above. No bug-319 duplicate this time. Two new upstream tests set `OLLAMA_HOST` and were pointed at `XOLLAMA_HOST` (`a314d4e26`, bug-292 again). LLAMA_CPP_VERSION stays b11963, so the inputs digest stays `e9d0e2a1`.

| PR | branch | manifest sha | v0.40.14 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `3fede4ab` | `2d4f1bb91` |
| #17564 | `up-truncated-tool-calls` | `1c6a011a` | `7be8967fb` |
| #17565 | `up-gemma4-object-close` | `27e96260` | `54ae2247b` |
| #17566 | `up-think-budget` | `f3f71b67` | `2cc4f8a72` |
| #17567 | `up-mlx-libdl` | `24abce6e` | `7f93fb1ca` |
| #17626 | `up-gemma4-stray-channel-name` | `249963f4` | `c90c7e5e0` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `e1071ce3` | `65fc1f3e8` |
| #18212 | `up-reasoning-budget-line-boundary` | `d03c0756` | `97a920bbd` |
| #18281 | `up-native-thinking-replay` | `1690d500` | `45ef4b9b8` |
| #18288 | `up-gemma4-stray-closer` | `1873c4af` | `cba2b86b2` |
| #18289 | `up-jinja-runner-reuse` | `cd054e66` | `51192d853` |
| fork-only | `gemma4-toolcall-in-thinking` | `750904b3` | `5b5bcbcab` |
| #18624 | `qwen35-toolcall-in-thinking` | `78029d9b` | `bf5fa6aa7` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `21f3b2fa` | `a4288925f` |
| fork-only | `up-toolcall-tags` | `5dd2210c` | `01d222022` |
| fork-only | `up-codex-request-count-mtime` | `7a90f889` | `767de3d36` |
| fork-only | `up-fileutil-root-permission-tests` | `e0b8e2c7` | `bcaba6083` |
| fork-only | `up-gofmt-vision-test-data` | `1719aeb2` | `b69dc85fa` |
| fork-only | `up-integration-goroutine-fatal` | `9ed90df6` | `b171118f6` |
| fork-only | `up-lfm2-think-off-discard` | `78f1b1b8` | `610db49db` |
| fork-only | `up-gemma4-assistant-shape` | `6eb83ff6` | `585e93ad4` |
| fork-only | `up-gemma4-swallowed-key` | `75040c68` | `7274e4d35` |
| fork-only | `up-response-scope-think-budget` | `e049c541` | `038505a55` |
| fork-only | `up-modelfile-roundtrip` | `12253e90` | `104360ef4` |
| fork-only | `up-qwen35-empty-think-history` | `e9f2e5f6` | `5dfc1e630` |
| fork-only | `up-mlxrunner-manifest-list` | `62f72566` | `18af2e61b` |
| fork-only | `up-gemma4-channel-in-thinking` | `745f87a1` | `cff87651e` |
| fork-only | `up-llama-server-memory-lines` | `14ed73cd` | `19e455b31` |
| fork-only | `up-qwen-unclosed-tool-call` | `64f3fe2d` | `10c39a161` |
| fork-only | `up-completion-generation-prompt` | `18489b6f` | `394c541a5` |
| fork-only | `up-compat-readme` | `97f20dec` | `c491895d8` |

**Status as of 2026-10-30: the set moved to upstream v0.40.13 (31 patches, same set and `patches[]` order).** Manifest at think-budget `955bc406` (`base: v0.40.13`, `integration.sha b69e68ae`, release `v0.40.13-thinkbudget` @ `63a3ed22`; fork mail #2023, notice #2022). Upstream v0.40.13 is four commits over v0.40.12 (29 files): llama.cpp b11901 -> b11963 (#19360), upstream's `llama/compat/002-metal-unary-cast-constexpr.patch` (#19372), LFM3 GGUF fixes and llama-server speech (#19344), cmd help with no arguments (#19248); MLX and MLX-C unchanged. Consumed on branch `sync/upstream-v0.40.13`: the upstream tag merge `5cced74d6`, then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. The upstream merge conflicted in `llm/llama_server.go` (upstream's `llamaServerRepeatLastN` now does on stock what our `repeat-last-n` hook did; the hook calls it and keeps opencoti's pass-through), `server/speech.go` (the `media` hook's `nativeSpeechHandler` keeps its name; upstream's `llm.SpeechSampleRate` taken) and `server/routes_test.go` (imports, both kept). Seventeen patch merges conflicted, all in known_conflicts files; every one resolved to dev's side, and each conflicted file came out byte-identical to HEAD (the patches' lines were already there). Proof: for each of the 90 files the integration changes, xollama's diff from `b69e68ae` equals its diff from `4f153b60` before the sync, except the fork-only `PATCHES.json` and release notes, `llm/llama_server.go` (upstream's new `repeat_last_n` line, above) and `server/routes_test.go`. The bug-319 artifact recurred a third time (the `up-think-budget` re-merge duplicated two tests). Our file had differed from the fork's only by the order of those two tests, a 67-line move that gives git a second place to put them, so it was made byte-identical to the fork's (`047c7dfb8`); the next sync should not repeat it. LLAMA_CPP_VERSION b11901 -> b11963, so the inputs digest moves `08b13822` -> `e9d0e2a1`, equal to the fork's; `check-compat-origin` 0 bad.

| PR | branch | manifest sha | v0.40.13 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `11ce23d2` | `6d2b7b41d` |
| #17564 | `up-truncated-tool-calls` | `31c41434` | `c32b8dc93` |
| #17565 | `up-gemma4-object-close` | `14430c35` | `603f77427` |
| #17566 | `up-think-budget` | `fee2e885` | `94fde3aa8` |
| #17567 | `up-mlx-libdl` | `0f4cf15b` | `a5ccd9d59` |
| #17626 | `up-gemma4-stray-channel-name` | `1abcae8f` | `4945370b9` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `5a8267c7` | `a332a9e1b` |
| #18212 | `up-reasoning-budget-line-boundary` | `f67f7187` | `b34ff9783` |
| #18281 | `up-native-thinking-replay` | `891acd50` | `2304209e7` |
| #18288 | `up-gemma4-stray-closer` | `d629067b` | `daf13c34f` |
| #18289 | `up-jinja-runner-reuse` | `e23b6509` | `065cbf088` |
| fork-only | `gemma4-toolcall-in-thinking` | `4855b468` | `ad37e61c6` |
| #18624 | `qwen35-toolcall-in-thinking` | `7dd3fe8d` | `990a0a931` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `47f5bb77` | `118ca62ce` |
| fork-only | `up-toolcall-tags` | `a42fe72c` | `af6851e8e` |
| fork-only | `up-codex-request-count-mtime` | `5f9bc9a7` | `60cebdf20` |
| fork-only | `up-fileutil-root-permission-tests` | `9a7eb349` | `9d19f60f4` |
| fork-only | `up-gofmt-vision-test-data` | `ea945002` | `f75159be0` |
| fork-only | `up-integration-goroutine-fatal` | `838f5740` | `5cef19cf6` |
| fork-only | `up-lfm2-think-off-discard` | `1d37b534` | `f92ceed96` |
| fork-only | `up-gemma4-assistant-shape` | `c7957e28` | `b7d7b403c` |
| fork-only | `up-gemma4-swallowed-key` | `5ac459ec` | `da2ed6b12` |
| fork-only | `up-response-scope-think-budget` | `eeb4e889` | `89327f183` |
| fork-only | `up-modelfile-roundtrip` | `fc2c8964` | `cbabd33a5` |
| fork-only | `up-qwen35-empty-think-history` | `51ff9b7a` | `5ecc6959f` |
| fork-only | `up-mlxrunner-manifest-list` | `0d46fbd3` | `acce7fb49` |
| fork-only | `up-gemma4-channel-in-thinking` | `5bbff482` | `6ffdef142` |
| fork-only | `up-llama-server-memory-lines` | `a5f1d621` | `75b1f3cfc` |
| fork-only | `up-qwen-unclosed-tool-call` | `dd65acfb` | `7c6bb6a9f` |
| fork-only | `up-completion-generation-prompt` | `3a1e2eeb` | `16afb609f` |
| fork-only | `up-compat-readme` | `ab77cc91` | `cf33b6d6a` |

**Status as of 2026-10-28: the set moved to upstream v0.40.12 (31 patches, same set and `patches[]` order).** Manifest at think-budget `2e2505d5` (`base: v0.40.12`, `integration.sha 4f153b60`, release `v0.40.12-thinkbudget` @ `c04e011a`; fork mail #1999, notice #1996). Upstream v0.40.12 is seven commits over v0.40.11 (138 files): llama.cpp b11845 -> b11901 (#19311), MLX `bebd6422` -> `065ec468` and MLX-C `a341b492` -> `57731b00` (#19291), LFM3 parsers and models (#19333; `LFM3Parser` embeds `Qwen35Parser`, so it inherits the thinking and tool-call tags), and upstream's own `TranscriptionHandler` and `TranslationHandler`. Consumed on branch `sync/upstream-v0.40.12`: the upstream tag merge `3cc386706`, then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. The upstream merge conflicted only in `server/routes.go`. Upstream's two audio routes now take the `media` hook's `mediaTranscriptionMiddleware(translate)` in front of upstream's handlers, and our `TranslationsHandler` is retired. Every patch conflict kept HEAD. Proof: for each of the 90 files the integration changes, xollama's diff from `4f153b60` equals its diff from `1169d741` before the sync. The exceptions are the fork-only `PATCHES.json` and `scripts/thinkbudget-mlx-assets.sh` (fork release commits `495ded8b` and `6b0b5a253`, no patch carries them), and `server/routes.go` (the media resolution above). The bug-319 artifact recurred: two duplicated tests in `server/routes_test.go`, restored to dev's file plus upstream's 44 lines (`b4c4dc710`). LLAMA_CPP_VERSION b11845 -> b11901, so the inputs digest moves `f689a3d9` -> `08b13822`, equal to the fork's.

| PR | branch | manifest sha | v0.40.12 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `0f9367e6` | `714947d3b` |
| #17564 | `up-truncated-tool-calls` | `a10ecc94` | `13fce58c9` |
| #17565 | `up-gemma4-object-close` | `fa054a28` | `6ad7d95d7` |
| #17566 | `up-think-budget` | `f5f7d379` | `7c8a23c16` |
| #17567 | `up-mlx-libdl` | `36f9102b` | `667e1986a` |
| #17626 | `up-gemma4-stray-channel-name` | `ec60c540` | `ace832be5` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `ce2655e3` | `8c8e13c39` |
| #18212 | `up-reasoning-budget-line-boundary` | `9d63e54f` | `f7fcfbcf4` |
| #18281 | `up-native-thinking-replay` | `1f18d9c2` | `c23b4daf8` |
| #18288 | `up-gemma4-stray-closer` | `5137cd69` | `1b99b48b6` |
| #18289 | `up-jinja-runner-reuse` | `d0b0eac6` | `c2642221c` |
| fork-only | `gemma4-toolcall-in-thinking` | `c2d6f8fa` | `4cb29c4f5` |
| #18624 | `qwen35-toolcall-in-thinking` | `abeb9821` | `1a6198a5c` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `b74d7e5b` | `af0b06d48` |
| fork-only | `up-toolcall-tags` | `99446f1b` | `4359fa36f` |
| fork-only | `up-codex-request-count-mtime` | `79ddc783` | `b50ca02fc` |
| fork-only | `up-fileutil-root-permission-tests` | `375c5a40` | `0933d9de8` |
| fork-only | `up-gofmt-vision-test-data` | `b48aff8b` | `f6a9b9b3d` |
| fork-only | `up-integration-goroutine-fatal` | `17a6c94f` | `b1023f246` |
| fork-only | `up-lfm2-think-off-discard` | `3d091470` | `16bcf905f` |
| fork-only | `up-gemma4-assistant-shape` | `773dfb12` | `63d205b28` |
| fork-only | `up-gemma4-swallowed-key` | `4c754d7f` | `608fe157d` |
| fork-only | `up-response-scope-think-budget` | `7474986b` | `2d8169312` |
| fork-only | `up-modelfile-roundtrip` | `ffe144ac` | `850983163` |
| fork-only | `up-qwen35-empty-think-history` | `cd11f44c` | `f2cf4184a` |
| fork-only | `up-mlxrunner-manifest-list` | `b4ad242a` | `867e30ac1` |
| fork-only | `up-gemma4-channel-in-thinking` | `ffcdf46f` | `ffaff5cb4` |
| fork-only | `up-llama-server-memory-lines` | `4ab64041` | `1f2e6b432` |
| fork-only | `up-qwen-unclosed-tool-call` | `f7335c13` | `7c533ef5d` |
| fork-only | `up-completion-generation-prompt` | `9feeedf3` | `fec55035d` |
| fork-only | `up-compat-readme` | `d90cc619` | `e863c4e7f` |

**Status as of 2026-10-25: the set moved to upstream v0.40.11 (31 patches; one new, `up-integration-goroutine-fatal`, fork-only, test-only).** Manifest at think-budget `495ded8b` (`base: v0.40.11`, `integration.sha 1169d741`, release `v0.40.11-thinkbudget` @ `b8fb8997`; fork mail #1941). Upstream v0.40.11 is six commits over v0.40.10 (33 files), among them #19228, which changed `qwen3coder`'s `transformToXML`. The fork ported its literal-`</function>` fix into the tolerant walk and kept the tolerance, on the owner's call (`fbcfc06f`). Consumed on branch `sync/upstream-v0.40.11`: the upstream tag merge `e4c6aa8a1`, then the 31 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. The upstream merge conflicted in `cmd/cmd_test.go` (kept both tests) and `model/parsers/qwen3coder.go` (upstream's file plus the `tool-path-backslash` hook, so the fork's rebased branch merged onto it cleanly). Every patch conflict kept HEAD, because dev carried each patch's earlier version and the fork reports an unchanged delta outside the qwen3coder files. Proof: for each of the 90 files the integration changes, xollama's diff from `1169d741` equals its diff from `9a03aea7` before the sync. The only exceptions are the fork-only `PATCHES.json` and release notes, which xollama does not carry. One merge artifact, the same as bug-319: the `up-think-budget` re-merge duplicated two tests in `server/routes_test.go`, restored to dev's file. LLAMA_CPP_VERSION b11803 -> b11845, so the inputs digest moves `c3f7c881` -> `f689a3d9`, equal to the fork's; `check-compat-origin` 0 bad.

| PR | branch | manifest sha | v0.40.11 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `c2fb2b64` | `6c817a60b` |
| #17564 | `up-truncated-tool-calls` | `09be0d17` | `1ff387c59` |
| #17565 | `up-gemma4-object-close` | `8a9612ee` | `5d0b64893` |
| #17566 | `up-think-budget` | `291b1269` | `d1c38e733` |
| #17567 | `up-mlx-libdl` | `683172b5` | `a58db8ecb` |
| #17626 | `up-gemma4-stray-channel-name` | `0089c279` | `3c137a0a2` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `fbcfc06f` | `81eb00176` |
| #18212 | `up-reasoning-budget-line-boundary` | `ab53cf84` | `9c384fe2d` |
| #18281 | `up-native-thinking-replay` | `79022976` | `260a20e7e` |
| #18288 | `up-gemma4-stray-closer` | `64c17a92` | `a3eae3700` |
| #18289 | `up-jinja-runner-reuse` | `ee07f5ae` | `8173ea071` |
| fork-only | `gemma4-toolcall-in-thinking` | `5d524c7f` | `419249682` |
| #18624 | `qwen35-toolcall-in-thinking` | `d466a13f` | `87649fa44` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `9c6fe94f` | `6fc834943` |
| fork-only | `up-toolcall-tags` | `6f61bd87` | `201a9194a` |
| fork-only | `up-codex-request-count-mtime` | `393b5dfb` | `90c7a038e` |
| fork-only | `up-fileutil-root-permission-tests` | `9cf0a9eb` | `49d15b4a6` |
| fork-only | `up-gofmt-vision-test-data` | `b43a3cbe` | `9cda25c44` |
| fork-only | `up-integration-goroutine-fatal` | `61b90206` | `94b6c40a9` |
| fork-only | `up-lfm2-think-off-discard` | `1e4ced0e` | `0d3e1ff04` |
| fork-only | `up-gemma4-assistant-shape` | `b3fa835d` | `8e693691b` |
| fork-only | `up-gemma4-swallowed-key` | `69f68948` | `b31dcb7c3` |
| fork-only | `up-response-scope-think-budget` | `940a5c29` | `752ba0dab` |
| fork-only | `up-modelfile-roundtrip` | `12277fea` | `70b14b9e4` |
| fork-only | `up-qwen35-empty-think-history` | `c3d2f5c1` | `a0663ab3c` |
| fork-only | `up-mlxrunner-manifest-list` | `3a7e15c5` | `cba5d9535` |
| fork-only | `up-gemma4-channel-in-thinking` | `a8de31bf` | `fc2e73240` |
| fork-only | `up-llama-server-memory-lines` | `ff384d86` | `b190bf30f` |
| fork-only | `up-qwen-unclosed-tool-call` | `fe252af6` | `85fdd2673` |
| fork-only | `up-completion-generation-prompt` | `b836185f` | `76c0eb409` |
| fork-only | `up-compat-readme` | `3b57bcdd` | `13225ffd8` |

**Status as of 2026-10-23: the set moved to upstream v0.40.10 (30 patches, same set and `patches[]` order).** Manifest `d5fea9a5` (`base: v0.40.10`, `integration.sha 9a03aea7`, release `v0.40.10-thinkbudget` @ `5bd0efc6`; fork mail #1862). Upstream v0.40.10 is one commit over v0.40.9 — #19241 "Update gemma renderers". Consumed on branch `sync/upstream-v0.40.10` (not yet on `dev`/`main`) after the upstream v0.40.10 tag merge: the 30 patches at the shas below, each its own `--no-ff` merge in `patches[]` order. Conflicts kept HEAD (dev already carried the patches and the fork hooks); #19241 touched only `model/renderers/*`, `mlxrunner/model/gemma4`, `mlxrunner/model/dflash` and `server/show_safetensors*`, none of which a patch conflicted on — the 3-way auto-merge folded them into the patch tree byte-identically to the fork's integration tree `9a03aea7` (verified by `git diff 9a03aea7:<f> HEAD:<f>` = 0 on the renderer files). One merge artifact fixed (`bug-319`): the re-merge of `up-think-budget` appended a duplicate `TestThinkBudgetForCompletion{,Harmony}` to `server/routes_test.go` (git treated the branch's additive test block as new although HEAD already carried it); restored to dev's pre-sync file. LLAMA_CPP_VERSION (b11803), llama/server, llama/compat, MLX_VERSION and MLX_C_VERSION are unchanged, so the inputs digest stays `c3f7c881` (= this tree) and the runtimes are reused from `v0.40.9-1-thinkbudget`; the four MLX/runtime pins move to `v0.40.10-thinkbudget` (CPU runtime bytes unchanged, the gpu and MLX rows take upstream v0.40.10's rebuilt archives).

| PR | branch | manifest sha | v0.40.10 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `187a5d21` | `74cd7ef0c` |
| #17564 | `up-truncated-tool-calls` | `5b5f8295` | `c96c921de` |
| #17565 | `up-gemma4-object-close` | `5eb6f7a8` | `75f4a2e4e` |
| #17566 | `up-think-budget` | `47bb2abb` | `eb24ea157` |
| #17567 | `up-mlx-libdl` | `62f02063` | `9173eec39` |
| #17626 | `up-gemma4-stray-channel-name` | `cc50952c` | `63abf6f8c` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `28ec38d6` | `c1ad73a87` |
| #18212 | `up-reasoning-budget-line-boundary` | `c34069e6` | `0c02677d2` |
| #18281 | `up-native-thinking-replay` | `0ae0d5e4` | `f4539260e` |
| #18288 | `up-gemma4-stray-closer` | `a0d7ac8c` | `28cceffab` |
| #18289 | `up-jinja-runner-reuse` | `dbb49b04` | `7ea34ef63` |
| fork-only | `gemma4-toolcall-in-thinking` | `d3e57a3d` | `5a7ebbecb` |
| #18624 | `qwen35-toolcall-in-thinking` | `8ccc1d44` | `b914933c7` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `564a10a7` | `40d02fdce` |
| fork-only | `up-toolcall-tags` | `00fe1073` | `62cd127e2` |
| fork-only | `up-codex-request-count-mtime` | `e9bb7eb6` | `576d96a6a` |
| fork-only | `up-fileutil-root-permission-tests` | `cd36414a` | `f17bc5558` |
| fork-only | `up-gofmt-vision-test-data` | `3c90867b` | `0f9f363fe` |
| fork-only | `up-lfm2-think-off-discard` | `bed874b5` | `6d865ccc5` |
| fork-only | `up-gemma4-assistant-shape` | `85fb5173` | `a716e2888` |
| fork-only | `up-gemma4-swallowed-key` | `8a30602b` | `f96b3771a` |
| fork-only | `up-response-scope-think-budget` | `f09a36cf` | `7623a4e45` |
| fork-only | `up-modelfile-roundtrip` | `dfab7855` | `a028c3a53` |
| fork-only | `up-qwen35-empty-think-history` | `e515037f` | `8eee533b0` |
| fork-only | `up-mlxrunner-manifest-list` | `5c9cb22a` | `74778cc6e` |
| fork-only | `up-gemma4-channel-in-thinking` | `a66bcac6` | `3d8a7beb1` |
| fork-only | `up-llama-server-memory-lines` | `7839970c` | `0ba7b14eb` |
| fork-only | `up-qwen-unclosed-tool-call` | `65055d67` | `0ba38049d` |
| fork-only | `up-completion-generation-prompt` | `a280600e` | `5de74342a` |
| fork-only | `up-compat-readme` | `9a4a244b` | `c1ebf3984` |

**Status as of 2026-10-23: the set moved to upstream v0.40.9, and the
think-budget `-1` fix was added (30 patches).** Manifest `0aeb9fa1`
(`base: v0.40.9`, `integration.sha caf2c13a`, release `v0.40.9-1-thinkbudget`
@ `0e85a55c`; fork mails #1806/#1807/#1817; v0.40.7 and v0.40.8 were skipped by
the fork). Consumed on branch `sync/upstream-20261023` (not yet on `dev`/`main`)
after the upstream v0.40.9 tag merge: the 29 patches at the shas below, each its
own `--no-ff` merge in `patches[]` order, then a **thirtieth** added last —
`up-completion-generation-prompt` (`llama/compat/006`), which re-registers
llama-server's `/completion` `generation_prompt` field that llama.cpp dropped at
b11669; without it a `think_budget` on any model whose template opens the
thinking block (qwen3, gemma4) was echoed but never enforced, from
`v0.40.6-thinkbudget` through `v0.40.9-thinkbudget`. Conflicts kept HEAD (dev
already carried the patches and the fork hooks) except where a patch brought
genuinely new v0.40.9 content — `up-native-thinking-replay` now carries
`a5014b7c` ("thinking to the template on assistant turns only"), and
`up-think-budget`'s three ports (routes_test keep-both; `ShowResponse` with the
new `TemplateSource`; `model.ErrInvalidThinkBudget` into upstream's new
`scheduleError`); `llama/compat` took the fork's.

Three bugs the merges surfaced were fixed (`bug-313/314/315`): a keep-both
duplicate in `server/routes_test.go`; `windowWriter` not forwarding `SetThinking`
(the upstream #19098 web-search follow-up regression); and `DraftTypeFor`
over-adopting upstream's empty drafter default (restored `draft-mtp`).

llama.cpp moved b11669 → b11803 and then `006` landed, so the inputs digest
moved `83f79eeb…` → `0584023f…` → `c3f7c881…` (README excluded, `+ llama/clef`),
equal to this tree's and to the runtimes' build commit `0e85a55c`. The four
MLX/runtime pins move to `v0.40.9-1-thinkbudget`; upstream #17956 deduplicated
the CUDA libraries MLX shares with GGML, so the Windows MLX pin is now upstream's
own `ollama-windows-amd64-mlx.zip` and the fork's `-reldir` build and its
`only=mlx-windows` job are retired (owner, 2026-10-23; no-cuDNN verified on
eleven2go). The Windows CPU runtime (`llama/runtime-pin.txt`) is rebuilt by
`xollama-runtime.yaml` and moved with the release.

| PR | branch | manifest sha | 2026-10-23 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `1c2722b4` | `6faac5a69` |
| #17564 | `up-truncated-tool-calls` | `9d14bec9` | `d5e015996` |
| #17565 | `up-gemma4-object-close` | `6ce108d2` | `60df7f790` |
| #17566 | `up-think-budget` | `a5e3ca20` | `b1c27dd78` |
| #17567 | `up-mlx-libdl` | `f1b10b9c` | `65761d579` |
| #17626 | `up-gemma4-stray-channel-name` | `5658a17f` | `becdc9404` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `b4128129` | `21d61cd2f` |
| #18212 | `up-reasoning-budget-line-boundary` | `ffea3884` | `9920123d5` |
| #18281 | `up-native-thinking-replay` | `9760a4bc` | `7dca85815` |
| #18288 | `up-gemma4-stray-closer` | `5018d1ea` | `935a28ef7` |
| #18289 | `up-jinja-runner-reuse` | `abcbe62a` | `cdce474a7` |
| fork-only | `gemma4-toolcall-in-thinking` | `10790678` | `108a8ca1a` |
| #18624 | `qwen35-toolcall-in-thinking` | `eada7ecb` | `f55498ffd` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `464b5368` | `b0e8a94f6` |
| fork-only | `up-toolcall-tags` | `c10652f3` | `d74104479` |
| fork-only | `up-codex-request-count-mtime` | `b33a0d28` | `7b9489d75` |
| fork-only | `up-fileutil-root-permission-tests` | `175aa1a1` | `c332278d9` |
| fork-only | `up-gofmt-vision-test-data` | `f9544c94` | `978ba029f` |
| fork-only | `up-lfm2-think-off-discard` | `26492cd0` | `01233629b` |
| fork-only | `up-gemma4-assistant-shape` | `a0005106` | `12ed96ef6` |
| fork-only | `up-gemma4-swallowed-key` | `9cc25b3e` | `f93706c88` |
| fork-only | `up-compat-readme` | `3464ce0a` | `83ec53efd` |
| fork-only | `up-response-scope-think-budget` | `63cfbc54` | `8f89b4cf7` |
| fork-only | `up-modelfile-roundtrip` | `2fd9cfbf` | `a9d7d7ff8` |
| fork-only | `up-qwen35-empty-think-history` | `eccad329` | `531bb795d` |
| fork-only | `up-mlxrunner-manifest-list` | `e0f51b1b` | `aae34dd97` |
| fork-only | `up-gemma4-channel-in-thinking` | `cc1fcbec` | `cf627ad23` |
| fork-only | `up-llama-server-memory-lines` | `3bfde227` | `cf7f43866` |
| fork-only | `up-qwen-unclosed-tool-call` | `50d6497e` | `2ee7e87f8` |
| fork-only | `up-completion-generation-prompt` | `d2d1694d` | `25873e972` |

**Status as of 2026-10-19: the set moved to upstream v0.40.6.** Manifest
`33e6af53` (`base: v0.40.6`, `integration.sha e025d6e7`, 27 patches, same
order, none added or dropped; fork mails #1586/#1588; none retires, every
carried upstream PR is still open, checked with `gh pr view`; v0.40.5 was
skipped by the fork), consumed on `dev` after `c91637c4d` merged the upstream
tag (27 commits, 87 files; conflicts in the launch in `llm/llama_server.go`,
where upstream's new `AddRunnerToJob` is taken as written and the
`engine-lifetime` hook there retired, and the route list in `server/routes.go`,
which keeps the carried tokenize routes beside upstream's cloud-guarded
`/v1/systemone`). Each patch is its own `--no-ff` merge at the manifest's sha, in
`patches[]` order; a conflict kept dev's side only where every line the patch
adds was then present (whitespace collapsed) or dev's file already equalled
the fork's integration tree, and `llama/compat` took the fork's. Checked after
the loop: `llama/compat`, `llama/server`, `LLAMA_CPP_VERSION`, `MLX_VERSION` and
`MLX_C_VERSION` are byte-identical to the fork's `think-budget`, and over the 71
files the patches touch, the fork's lines missing from dev are the same set as
before the sync but one: the runner-job error return, which dev writes with the
launch's extra `usedOpencoti` result.

llama.cpp moved b11521 → b11669, so the inputs digest moved: `83f79eeb…`, README
excluded, equal to the fork's and to its runtimes' build commit `83e2e0cd`.
The Linux, macOS and Windows MLX pins move to `v0.40.6-thinkbudget` (Windows MLX
reldir `f9bde5de`); the Windows CPU runtime is rebuilt by `xollama-runtime.yaml`
on the push to `dev`.

| PR | branch | manifest sha | 2026-10-19 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `558d44d7` | `d9dbea6ec` |
| #17564 | `up-truncated-tool-calls` | `2aa434ae` | `a9b637ddd` |
| #17565 | `up-gemma4-object-close` | `deb77344` | `2e6dcf3d4` |
| #17566 | `up-think-budget` | `97c08679` | `b482c4426` |
| #17567 | `up-mlx-libdl` | `a5e28692` | `1f35f96d4` |
| #17626 | `up-gemma4-stray-channel-name` | `479f0821` | `92d3121f4` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `3c22d0ec` | `7b04b279e` |
| #18212 | `up-reasoning-budget-line-boundary` | `94547a7f` | `7a3148a57` |
| #18281 | `up-native-thinking-replay` | `5142e458` | `c77eb85fb` |
| #18288 | `up-gemma4-stray-closer` | `091a7eef` | `a2cb4f99b` |
| #18289 | `up-jinja-runner-reuse` | `d38db641` | `219349773` |
| fork-only | `gemma4-toolcall-in-thinking` | `29d98f3e` | `21412df4e` |
| #18624 | `qwen35-toolcall-in-thinking` | `ce564f84` | `71b5483e1` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `e0aea0bb` | `77acb781e` |
| fork-only | `up-toolcall-tags` | `38730a0d` | `72f383c63` |
| fork-only | `up-codex-request-count-mtime` | `09a4ebef` | `9e127e00f` |
| fork-only | `up-fileutil-root-permission-tests` | `c104c9a9` | `066f665f2` |
| fork-only | `up-gofmt-vision-test-data` | `d7807d96` | `e37f237f6` |
| fork-only | `up-lfm2-think-off-discard` | `ca72a4df` | `babd09761` |
| fork-only | `up-gemma4-assistant-shape` | `ec770d10` | `cc1e2d1cc` |
| fork-only | `up-gemma4-swallowed-key` | `938c5e16` | `f2cfb32ac` |
| fork-only | `up-compat-readme` | `bfea7840` | `5fa6e9b1e` |
| fork-only | `up-response-scope-think-budget` | `e6fc7652` | `f1c4636ae` |
| fork-only | `up-modelfile-roundtrip` | `00644eaf` | `b3dda05d3` |
| fork-only | `up-qwen35-empty-think-history` | `915f47ac` | `969691fea` |
| fork-only | `up-mlxrunner-manifest-list` | `d688515b` | `c19db82b9` |
| fork-only | `up-gemma4-channel-in-thinking` | `1c911e9a` | `784d930d5` |
| fork-only | `up-llama-server-memory-lines` | `43d27453` | `ae60fdc03` |

**2026-10-22: a twenty-eighth patch, `up-llama-server-memory-lines`**
(fork-only, last in `patches[]`; think-budget `9a6bf9b61`, integration
`b6a9febd`; fork mails #1766, #1769, on the owner's word). llama-server's
memory lines were read per pipe write, so a line split across two writes was
lost (pandorum: `/api/ps` 373 MiB for a 9B Q6_K fully on an RTX 5080), and an
MTP draft, built from the target's own model file, replaced the target's KV
and compute (2176 MiB KV read as 512, 704 MiB compute as 172). Merged at its
sha `43d27453` with `--no-ff`; `llm/llama_server.go` conflicted with our
`memory-scrape` parser (model and stream keys, restate-delete) and was
resolved to both: whole lines with the tail kept, the key `(model, draft,
component, backend, kind, stream)`, restate-delete per `(model, draft,
component)`, and a run of lines keeping the draft attribution of its first.
The fork's two tests came across unchanged and pass
(`TestMemoryParsingWriterCountsSplitLinesAndTheDraft`: 10167.88 MiB at every
chunk size from 1 byte to the whole log; `TestResetLoadAccountingForgetsParsedBuffers`).

**Status as of 2026-10-14: the set moved to upstream v0.40.4.** Manifest
`054fe328` (`base: v0.40.4`, `integration.sha 3123bb66`, 25 patches, same
order, none added or dropped; fork mail #1330; none retires, every carried
upstream PR is still open, checked with `gh pr view`), consumed on
`sync/upstream-v0.40.4` after `e321407af` merged the upstream tag (35 commits,
114 files; conflicts `README.md`, which keeps the fork's, and the launch
config in `llm/llama_server.go`, which keeps xollama's fields and adds
upstream's `decision`). Each patch is its own `--no-ff` merge at the
manifest's sha, in `patches[]` order; every one leaves the tree as its first
parent, conflicts with its own v0.40.3 copy resolved to this side. Checked
after the loop: `model/parsers`, `thinking`, `llama/compat`, `llama/server`,
`LLAMA_CPP_VERSION`, `MLX_VERSION` and `MLX_C_VERSION` are byte-identical to the
fork's `think-budget` at `054fe328` (`llama/clef` is gone on both sides).

Upstream deleted `llama/clef` and `llama/compat/002-clef.patch` (llama.cpp
b11521 scores decision models natively, on `/v1/systemone`), so the inputs
digest moved: `fd08a01d…` README excluded, equal to the fork's. Runtimes were
rebuilt (`v0.40.4-thinkbudget`, `eda37d24`); the Linux and macOS pins move in
`c3ff5e034`; the Windows MLX reldir build is pending at the fork, and the
Windows CPU runtime is rebuilt by `xollama-runtime.yaml` on the push to `dev`.

| PR | branch | manifest sha | 2026-10-14 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `e540173b` | `623b7dfac` |
| #17564 | `up-truncated-tool-calls` | `e381cf47` | `4765c42f2` |
| #17565 | `up-gemma4-object-close` | `f0cc63f4` | `3d4089279` |
| #17566 | `up-think-budget` | `953edd24` | `e8305cae2` |
| #17567 | `up-mlx-libdl` | `06601f1a` | `df4938d17` |
| #17626 | `up-gemma4-stray-channel-name` | `e2f639a4` | `cc5529193` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `63391884` | `b58751a3f` |
| #18212 | `up-reasoning-budget-line-boundary` | `f03b279b` | `073b32440` |
| #18281 | `up-native-thinking-replay` | `49c22550` | `1e2b618c3` |
| #18288 | `up-gemma4-stray-closer` | `13b2f748` | `df4bd92fd` |
| #18289 | `up-jinja-runner-reuse` | `2de84c10` | `ae444bd28` |
| fork-only | `gemma4-toolcall-in-thinking` | `256ba097` | `039bc8933` |
| #18624 | `qwen35-toolcall-in-thinking` | `37c57b6c` | `37db48370` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `76825121` | `eef258040` |
| fork-only | `up-toolcall-tags` | `d83d26b0` | `e7b675a24` |
| fork-only | `up-codex-request-count-mtime` | `c8da681d` | `59b099193` |
| fork-only | `up-fileutil-root-permission-tests` | `ef29615f` | `f4067c935` |
| fork-only | `up-gofmt-vision-test-data` | `0d742bed` | `faf7c7ffc` |
| fork-only | `up-lfm2-think-off-discard` | `35898171` | `3df7a8c0a` |
| fork-only | `up-gemma4-assistant-shape` | `73ef56f6` | `58f26331f` |
| fork-only | `up-gemma4-swallowed-key` | `d5e1980a` | `7d1036957` |
| fork-only | `up-compat-readme` (stacked) | `91a29653` | `e11c2e13c` |
| fork-only | `up-response-scope-think-budget` (stacked) | `37aeb2b0` | `b96d68e0c` |
| fork-only | `up-modelfile-roundtrip` | `6531fdc0` | `1af84b398` |
| fork-only | `up-qwen35-empty-think-history` | `bfd63324` | `3fb517260` |
| fork-only | `up-mlxrunner-manifest-list` | `20dcfd9f` | `1d380ed81` |
| fork-only | `up-gemma4-channel-in-thinking` (stacked) | `e21002e4` | `e83c5f628` |

**2026-10-16: a twenty-seventh patch, `up-gemma4-channel-in-thinking`**
(fork-only, stacked on the eight patches that touch `gemma4.go`, last in
`patches[]`; think-budget `80985011`, integration `36c0592d`; fork mails
#1543, #1546, #1551). A gemma4 model that re-opens `<|channel>` inside an open
thinking block left the tag and its name (`thought`, `<thought>`) in the
reasoning text: pandorum, v9-agentic, 2026-10-16, three Cerebriline turns. The
re-opened channel is now dropped with its name and the same thinking goes on.
Reproduced on `dev` before the merge (all three captured shapes leaked),
merged at its sha as `e83c5f628` (base files byte-identical to ours, no
conflicts), the same three cases clean after. A fix on bare upstream
(`2d27c61b0`) was offered first and not taken: R4.

**2026-10-14: a twenty-sixth patch, `up-mlxrunner-manifest-list`** (fork-only,
from v0.40.4; manifest `555ed808`; fork mail #1367, on the owner's word).
The MLX runner opened a manifest list with the default runner order, so with
a GGUF and an MLX child both on disk a `runner: mlx` request started the MLX
runner on the GGUF child ("config.json not found in manifest"); upstream's own
order off Apple silicon has it too. Both call sites now ask for the MLX child.
Merged at its sha as `1d380ed81`, no conflicts. Checked on eleven2go: pull,
pull `runner=mlx`, generate `runner=mlx` on `qwen3.5:0.8b` gives 67.7 and 68.3
tok/s (was a 500).

**Status as of 2026-10-11: the set moved to upstream v0.40.3.** Manifest
`31c1a50e` (`base: v0.40.3`, `integration.sha cec947e9`, 24 patches, same
order, none added or dropped; fork mail #1065), consumed on
`sync/upstream-v0.40.3` after `fe33bcb80` merged the upstream tag (3 commits, 6
files, no conflict). Each patch is its own `--no-ff` merge at the manifest's
sha, in `patches[]` order. None retires with this sync: all 12 upstream PRs are
still open (checked with `gh pr view`).

All twenty-four are their v0.40.2 commits rebased: the same commit set by
`git patch-id --stable` for every one (compared before the loop, 0
differences). Every merge leaves the tree exactly as its first parent.

| Patch | v0.40.2 sha | v0.40.3 sha | Merge |
| --- | --- | --- | --- |
| `up-repeat-guard` | `a4d49106` | `b99f17d0` | `8b0bb4c16` |
| `up-truncated-tool-calls` | `f4cc2061` | `4a260b1a` | `b88921092` |
| `up-gemma4-object-close` | `d9af5930` | `a5d1fc0d` | `ec46c1ecf` |
| `up-think-budget` | `8d324d86` | `6c817c7c` | `4d3cb41a7` |
| `up-mlx-libdl` | `8d030d4f` | `f6d2d623` | `65d3d338d` |
| `up-gemma4-stray-channel-name` | `e4e6326d` | `9ec97a81` | `1e3832020` |
| `qwen3coder-tolerate-malformed-tool-calls` | `e2af5819` | `744216ab` | `b0543f7b7` |
| `up-reasoning-budget-line-boundary` | `38339df0` | `b75697f0` | `8c92b6537` |
| `up-native-thinking-replay` | `a8ebbbf6` | `d7183478` | `38beee340` |
| `up-gemma4-stray-closer` | `83aece2f` | `e1c43797` | `2966ec225` |
| `up-jinja-runner-reuse` | `b0b442e3` | `be2f0b73` | `8aae82482` |
| `gemma4-toolcall-in-thinking` | `a160380f` | `057237d9` | `4c38a44a9` |
| `qwen35-toolcall-in-thinking` | `26066efb` | `69777102` | `8bffd7f53` |
| `up-gemma4-unparsed-tool-call-content` | `06d069bd` | `2e30deda` | `ab67dae7d` |
| `up-toolcall-tags` | `a770e754` | `6a885213` | `68d36c913` |
| `up-codex-request-count-mtime` | `5bb1113f` | `d8c56985` | `11b40663e` |
| `up-fileutil-root-permission-tests` | `ebf79f38` | `a441b2a5` | `1aaf44a78` |
| `up-gofmt-vision-test-data` | `fb956abf` | `7b4f5462` | `d4145ebfc` |
| `up-lfm2-think-off-discard` | `7cff9077` | `5767bb03` | `7ee80d86d` |
| `up-gemma4-assistant-shape` | `62a3172b` | `fede8b64` | `a5af58a55` |
| `up-gemma4-swallowed-key` | `dc322cca` | `3a9441e5` | `9631b94b8` |
| `up-compat-readme` | `2dcdaa77` | `d08a1c66` | `01269c8d3` |
| `up-response-scope-think-budget` | `5785359d` | `47918b45` | `b96da23ba` |
| `up-modelfile-roundtrip` | `fe6f4b23` | `c781abb1` | `4b8a1aba9` |
| `up-qwen35-empty-think-history` | — | `03730b43` | `8ece2b537` |

**2026-10-14: a twenty-fifth patch, `up-qwen35-empty-think-history`** (fork-only,
from v0.40.3; manifest at think-budget `a344166e`, release
`v0.40.3-thinkbudget.2`; fork mail #1314). Merged alone at its sha as
`8ece2b537`, on the owner's word for `v0.40.3-xollama.5`. The same manifest
also moves `up-think-budget` to `f8055cdd` and `up-response-scope-think-budget`
to `47918b45` (the level/budget split): those are NOT taken here yet. They wait
for Cerebriline (fork mail #1299). Cerebriline 4.100.252 shipped the same
morning (fork mail #1315), and both were merged at those shas the same day
(`d21c1375a`, `b96da23ba`; the earlier v0.40.3 merges were `239573193` at
`44343159` and `1ae394ddc` at `9d54b7ca`). Conflicts: `cmd/cmd_test.go`
(drops the patch's own `TestParseThinkFlag`, keeps xollama's tests) and four
hunks in `llm/llama_server.go` / `server/routes.go` where the patch only
re-aligned fields beside xollama's hooked ones. The runtimes did not move.
Later that day `up-think-budget` moved to `6c817c7c` (one commit on
`f8055cdd`, manifest at think-budget `626565df`; fork mail #1317): a
`think_budget` the server cannot read is a 400, not a 500. Merged at that sha
as `4d3cb41a7`, no conflicts.

**Status as of 2026-10-10: the set moved to upstream v0.40.2.** Manifest
`5a7be425` (`base: v0.40.2`, `integration.sha 21263f95`, 24 patches, same
order, none added or dropped; fork mail #926), consumed on
`sync/upstream-v0.40.2` after `9402f3a5` merged the upstream tag (6 commits, 5
files; one conflict, `README.md`, which keeps the fork's). Each patch is its
own `--no-ff` merge at the manifest's sha, in `patches[]` order. None retires
with this sync: all 12 upstream PRs are still open (checked with `gh pr view`).

All twenty-four are their v0.40.1 commits rebased: the same commit set by
`git patch-id --stable` for every one (compared before the loop, 0
differences). Every merge leaves the tree exactly as its first parent; a patch
that conflicted with its own earlier copy was resolved to this side, and the
loop stops on a merge that would change the tree. `model/parsers`, `thinking`,
`llama/compat`, `llama/server`, `llama/clef`, `LLAMA_CPP_VERSION`,
`MLX_VERSION` and `MLX_C_VERSION` are byte-identical to the fork's
`think-budget` at `5a7be425`.

Upstream changed none of the digested paths, so both inputs digests stand
(`d0cc3cdd…` README excluded, `e7259fe5…` with it) and no runtime was rebuilt:
the fork's `v0.40.2-thinkbudget` carries the v0.40.1 runtime files byte for
byte. The Linux, macOS and Windows-MLX pins move their tag; upstream's GPU and
MLX archives were rebuilt for v0.40.2, so their sha256 rows are new. The
Windows CPU runtime pin does not move.

| PR | branch | manifest sha | 2026-10-10 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `a4d49106` | `4f286e13` |
| #17564 | `up-truncated-tool-calls` | `f4cc2061` | `df846dca` |
| #17565 | `up-gemma4-object-close` | `d9af5930` | `7075bcf1` |
| #17566 | `up-think-budget` | `8d324d86` | `7d93d917` |
| #17567 | `up-mlx-libdl` | `8d030d4f` | `379717c7` |
| #17626 | `up-gemma4-stray-channel-name` | `e4e6326d` | `62496893` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `e2af5819` | `69432e6d` |
| #18212 | `up-reasoning-budget-line-boundary` | `38339df0` | `03f3218f` |
| #18281 | `up-native-thinking-replay` | `a8ebbbf6` | `b9f78770` |
| #18288 | `up-gemma4-stray-closer` | `83aece2f` | `fef52c01` |
| #18289 | `up-jinja-runner-reuse` | `b0b442e3` | `a96ece33` |
| fork-only | `gemma4-toolcall-in-thinking` | `a160380f` | `7ce96f5c` |
| #18624 | `qwen35-toolcall-in-thinking` | `26066efb` | `3cd66f08` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `06d069bd` | `fb10b72c` |
| fork-only | `up-toolcall-tags` | `a770e754` | `04efc6d5` |
| fork-only | `up-codex-request-count-mtime` | `5bb1113f` | `d3a490d9` |
| fork-only | `up-fileutil-root-permission-tests` | `ebf79f38` | `8318baea` |
| fork-only | `up-gofmt-vision-test-data` | `fb956abf` | `4d73afc4` |
| fork-only | `up-lfm2-think-off-discard` | `7cff9077` | `ba0d7e85` |
| fork-only | `up-gemma4-assistant-shape` | `62a3172b` | `624c8c1f` |
| fork-only | `up-gemma4-swallowed-key` | `dc322cca` | `4cdfb242` |
| fork-only | `up-compat-readme` (stacked) | `2dcdaa77` | `75e6ad21` |
| fork-only | `up-response-scope-think-budget` (stacked) | `5785359d` | `7ed70754` |
| fork-only | `up-modelfile-roundtrip` | `fe6f4b23` | `567a538d` |

**Status as of 2026-10-08: the set moved to upstream v0.40.1.** Manifest
`9acdc12a` (`base: v0.40.1`, `integration.sha fdfa954d`, 24 patches, same
order, none added or dropped), consumed on `sync/upstream-v0.40.1` after
`69a86b8e` merged the upstream tag (two conflicts: `README.md` keeps the
fork's, and `cmd/welcome_test.go` drops `TestWelcomeCloudStatus` as upstream
did in #18826). Each patch is its own `--no-ff` merge at the manifest's sha, in
`patches[]` order. None retires with this sync: all 12 upstream PRs are still
open at the manifest's shas (checked with `gh pr view`), and `#16820`'s head is
still `274232b9`.

All twenty-four are their v0.40.0 commits rebased: the same commit set by
`git patch-id --stable` for every one. Every merge leaves the tree exactly as
its first parent; where one conflicted with its own earlier copy (from
`up-think-budget` on, nine files, both sides adding the same lines) it was
resolved `-X ours`, and the loop stopped on a merge whose patch-ids differ or
that would change the tree. `model/parsers`, `thinking`, `llama/compat`,
`llama/server`, `llama/clef` and `LLAMA_CPP_VERSION` are byte-identical to the
fork's `fdfa954d`.

`LLAMA_CPP_VERSION` stays b11351, but upstream changed `llama/clef/clef.cpp`
(#18777), which `llama-server` compiles in. From v0.40.1 the inputs digest
takes `llama/clef` (mails 887–889): `d0cc3cdd…` without the README line, the
definition the fork's Linux runtimes use. The runtime pins move with this sync.

| PR | branch | manifest sha | 2026-10-08 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `99be3b91` | `6b41b4fc` |
| #17564 | `up-truncated-tool-calls` | `5a972390` | `afaa8306` |
| #17565 | `up-gemma4-object-close` | `6590c2d1` | `be0dcc05` |
| #17566 | `up-think-budget` | `e1ef3594` | `b150ac52` |
| #17567 | `up-mlx-libdl` | `1fb714cb` | `6e9c8916` |
| #17626 | `up-gemma4-stray-channel-name` | `aa634c6c` | `21479d42` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `c504656c` | `8252bb4f` |
| #18212 | `up-reasoning-budget-line-boundary` | `0e39485c` | `f4a8aeac` |
| #18281 | `up-native-thinking-replay` | `9625ab45` | `022337b3` |
| #18288 | `up-gemma4-stray-closer` | `981e235b` | `69b26d8a` |
| #18289 | `up-jinja-runner-reuse` | `d75709c5` | `7574deab` |
| fork-only | `gemma4-toolcall-in-thinking` | `5d94c276` | `b501f80c` |
| #18624 | `qwen35-toolcall-in-thinking` | `ccf63b64` | `a82b5b17` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `81dfcc40` | `0f73bd15` |
| fork-only | `up-toolcall-tags` | `c59b0b49` | `de1748bf` |
| fork-only | `up-codex-request-count-mtime` | `363d9dba` | `80367b51` |
| fork-only | `up-fileutil-root-permission-tests` | `00ffa64e` | `c9c1b902` |
| fork-only | `up-gofmt-vision-test-data` | `4b03537d` | `6e30d131` |
| fork-only | `up-lfm2-think-off-discard` | `f1f0b344` | `844fd872` |
| fork-only | `up-gemma4-assistant-shape` | `94206a02` | `e82750de` |
| fork-only | `up-gemma4-swallowed-key` | `a248523d` | `68db532d` |
| fork-only | `up-compat-readme` (stacked) | `7723d273` | `03b6e17f` |
| fork-only | `up-response-scope-think-budget` (stacked) | `ba44ec04` | `2abefad9` |
| fork-only | `up-modelfile-roundtrip` | `8eb01e21` | `f29adbaf` |

**Status as of 2026-10-07: the set moved to upstream v0.40.0.** Manifest
`d8ec2163` (`base: v0.40.0`, `integration.sha b47cefb7`, 24 patches, same
order, none added or dropped), consumed on `sync/upstream-v0.40.0` after
`c243389b` merged the upstream tag (seven conflicts: upstream's manifest-list
store against the `store-ownership` hook in `manifest/manifest.go`,
`manifest/paths.go` and `server/images.go`; `go.mod`; `scheduleRunner`'s new
signature beside the `polykv-window` hook in `server/routes.go`; and two test
files, both blocks kept, upstream's first). Each patch is its own `--no-ff`
merge at the manifest's sha, in `patches[]` order. None retires with this
sync: all 12 upstream PRs are still open (checked with `gh pr view`), and
`#16820`'s head is still `274232b9`.

All twenty-four are their v0.35.1 commits rebased: the same commit set by
`git patch-id --stable` for twenty-two, and for `up-think-budget` and
`up-modelfile-roundtrip` `git range-diff` shows context only (upstream added
`TestShowOmitsNonFiniteGGUFValues`, `TestCheckPullRequires`, a `runner`
argument and `ManifestSummary` beside them). Every merge leaves the tree
exactly as its first parent; where one conflicted with its own earlier copy it
was resolved to this tree's side, and the loop stops on a merge that would
change the tree (`/srv/ml/xc9/sync40/merge-patches.sh`). `model/parsers`,
`thinking` and `llama/compat` are byte-identical to the fork's `b47cefb7`.

`LLAMA_CPP_VERSION` moves b11232 → b11351 with upstream, which also rewrote
`llama/compat/002-clef.patch`. `LLAMA_CPP_VERSION`, `llama/compat` and
`llama/server` are byte-identical to the fork's (inputs digest `9defcc44…`
without the README line, `c5dafb5c…` with it: both as the fork's mail states),
and `check-compat-origin` passes once it lets through a merge upstream made
itself (`1c345795a`). The Linux and macOS runtime pins moved in `71814778`;
the Windows pin moves with the build of `xollama-runtime.yaml`.

| PR | branch | manifest sha | 2026-10-07 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `d87714af` | `935b2c3e` |
| #17564 | `up-truncated-tool-calls` | `5f58c0eb` | `8b4cd359` |
| #17565 | `up-gemma4-object-close` | `94eeb3ec` | `93f9983e` |
| #17566 | `up-think-budget` | `6d262056` | `5cf2fccc` |
| #17567 | `up-mlx-libdl` | `917efcbf` | `92116774` |
| #17626 | `up-gemma4-stray-channel-name` | `b8ef1846` | `7eee0f80` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `5ff82369` | `aad69837` |
| #18212 | `up-reasoning-budget-line-boundary` | `f8cb2b0d` | `f3d01766` |
| #18281 | `up-native-thinking-replay` | `1b0001d1` | `f6c4f788` |
| #18288 | `up-gemma4-stray-closer` | `784114e1` | `9c8f2b80` |
| #18289 | `up-jinja-runner-reuse` | `42036f97` | `429c02d8` |
| fork-only | `gemma4-toolcall-in-thinking` | `af4304c4` | `cc13c96f` |
| #18624 | `qwen35-toolcall-in-thinking` | `0558d5a6` | `fc57c022` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `605e911c` | `7d5f3914` |
| fork-only | `up-toolcall-tags` | `14e592e0` | `230503d7` |
| fork-only | `up-codex-request-count-mtime` | `85f82c4e` | `7dd904b7` |
| fork-only | `up-fileutil-root-permission-tests` | `e5a29c23` | `58d1820c` |
| fork-only | `up-gofmt-vision-test-data` | `3bbb5f6a` | `f6d83a7e` |
| fork-only | `up-lfm2-think-off-discard` | `776e0c1f` | `42a0336c` |
| fork-only | `up-gemma4-assistant-shape` | `579acda9` | `70422a26` |
| fork-only | `up-gemma4-swallowed-key` | `8654eeb0` | `b3f799c0` |
| fork-only | `up-compat-readme` (stacked) | `ac5a8c65` | `237721f8` |
| fork-only | `up-response-scope-think-budget` (stacked) | `f447fb23` | `c3f0afd6` |
| fork-only | `up-modelfile-roundtrip` | `3149115e` | `63a55e8d` |

**Status as of 2026-10-03: the set moved to upstream v0.35.1.** Manifest
`f430d02f` (`base: v0.35.1`, `integration.sha 1338776a`, 24 patches), consumed
on `sync/upstream-v0.35.1` after `d3c2f4ea` merged the upstream tag (four
conflicts, each kept both sides: upstream's `CAPABILITY` directive beside the
`model-config` hook's `XOLLAMA` in `parser/parser.go` and
`cmd/create_safetensors.go`, `/v1/systemone` beside the tokenize routes in
`docs/docs.json`, and `XOLLAMA_HOST` in upstream's reworked
`TestWebSearchLoopMaxLimit`). Each patch is its own `--no-ff` merge at the
manifest's sha, in `patches[]` order. None retires with this sync: all 12
upstream PRs are still open.

Twenty-three patches are their v0.35.0 commits rebased: `git range-diff`
against the old shas is `=` for every commit, apart from added cherry-pick
lines in the messages of `up-compat-readme` and
`up-response-scope-think-budget`. Each of those merges was checked to leave the
tree exactly as its first parent; where one conflicted with its own earlier
copy it was resolved to this tree's side. The one change is
`up-modelfile-roundtrip`'s new `95ece51a`, which adds `CAPABILITY` to the
swallowed-directive pattern, and that merge adds exactly its diff.

`LLAMA_CPP_VERSION` moves b11081 → b11232 with upstream, which also adds
`llama/compat/002-clef.patch`. `LLAMA_CPP_VERSION`, `llama/compat` and
`llama/server` are byte-identical to the fork's `think-budget` (inputs digest
`f9c1055da0f6`), and `check-compat-origin` passes. The runtime pin moves with
the next build of `xollama-runtime.yaml`.

| PR | branch | manifest sha | 2026-10-03 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `2c500afb` | `acb29d3c` |
| #17564 | `up-truncated-tool-calls` | `0aa4213d` | `327df9ed` |
| #17565 | `up-gemma4-object-close` | `3239fc69` | `eb73a726` |
| #17566 | `up-think-budget` | `7eb1f6d8` | `11c3a74c` |
| #17567 | `up-mlx-libdl` | `40b1ba4f` | `706a5b67` |
| #17626 | `up-gemma4-stray-channel-name` | `7764ffde` | `568abf15` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `588bcec2` | `d40dfc98` |
| #18212 | `up-reasoning-budget-line-boundary` | `f91aaf7d` | `de0f0cb2` |
| #18281 | `up-native-thinking-replay` | `068fcbc1` | `5f507018` |
| #18288 | `up-gemma4-stray-closer` | `5e582498` | `5562e271` |
| #18289 | `up-jinja-runner-reuse` | `85083266` | `d27bb68b` |
| fork-only | `gemma4-toolcall-in-thinking` | `72a3c97e` | `f6b0047a` |
| #18624 | `qwen35-toolcall-in-thinking` | `25fc733e` | `315310d4` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `18c24e00` | `1c511f82` |
| fork-only | `up-toolcall-tags` | `9f557737` | `3b72d2ff` |
| fork-only | `up-codex-request-count-mtime` | `cb80afca` | `c88c67b9` |
| fork-only | `up-fileutil-root-permission-tests` | `baeb8635` | `c1e0e91a` |
| fork-only | `up-gofmt-vision-test-data` | `54cb8a3b` | `7c00275b` |
| fork-only | `up-lfm2-think-off-discard` | `7e5f02e8` | `f3debf4c` |
| fork-only | `up-gemma4-assistant-shape` | `2050204b` | `b9edab4e` |
| fork-only | `up-gemma4-swallowed-key` | `bef6dd2e` | `a22950f8` |
| fork-only | `up-compat-readme` (stacked) | `0cc14f51` | `14d24678` |
| fork-only | `up-response-scope-think-budget` (stacked) | `53a4bf73` | `48751607` |
| fork-only | `up-modelfile-roundtrip` | `95ece51a` | `38c76e8a` |

**Status as of 2026-09-29: the set moved to upstream v0.35.0.** Manifest
`b723d1ce` (`base: v0.35.0`, `integration.sha 5a409087`, 24 patches), consumed
on `sync/upstream-v0.35.0` after `1ab773d7` merged the upstream tag (one
conflict: `server/routes.go`, the carried tokenize routes beside upstream's
`/v1/systemone`). Each patch is its own `--no-ff` merge at the manifest's sha,
in `patches[]` order. None retires with this sync. Every rebased patch has the
same diff as its v0.34.4 version (`git patch-id --stable`, tag to sha), so
each change was already in this tree. Conflicts were resolved `-X ours`,
and every merge was checked to add nothing over its first parent.
`LLAMA_CPP_VERSION` stays b11081: `llama/` and `ml/` are byte-identical between
the tags, and the runtime pin does not move.

| PR | branch | manifest sha | 2026-09-29 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `0cca8ca9` | `9d7b8793` |
| #17564 | `up-truncated-tool-calls` | `84224501` | `daaf2dda` |
| #17565 | `up-gemma4-object-close` | `4616411b` | `686c643d` |
| #17566 | `up-think-budget` | `9c25eca3` | `fbb9793e` |
| #17567 | `up-mlx-libdl` | `4a4aee7f` | `2fce9684` |
| #17626 | `up-gemma4-stray-channel-name` | `b4d5a95f` | `f6122eb9` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `a77e6671` | `e1193418` |
| #18212 | `up-reasoning-budget-line-boundary` | `af8cee3a` | `daef00e8` |
| #18281 | `up-native-thinking-replay` | `a516b2a4` | `412f7f72` |
| #18288 | `up-gemma4-stray-closer` | `69dcca7c` | `ebfbd697` |
| #18289 | `up-jinja-runner-reuse` | `cec325d9` | `7121d748` |
| fork-only | `gemma4-toolcall-in-thinking` | `0365a919` | `5cff62f3` |
| #18624 | `qwen35-toolcall-in-thinking` | `c36a531d` | `4b03303f` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `9c91857c` | `d97fa885` |
| fork-only | `up-toolcall-tags` | `789f3601` | `d04b55cc` |
| fork-only | `up-codex-request-count-mtime` | `33cf04df` | `2d543a8f` |
| fork-only | `up-fileutil-root-permission-tests` | `f37a8b4b` | `7393fcdc` |
| fork-only | `up-gofmt-vision-test-data` | `f81718c6` | `f7832115` |
| fork-only | `up-lfm2-think-off-discard` | `c4a27037` | `3267d9c8` |
| fork-only | `up-gemma4-assistant-shape` | `c229262e` | `c523f90e` |
| fork-only | `up-gemma4-swallowed-key` | `2c1d8dbd` | `e392835c` |
| fork-only | `up-compat-readme` (stacked) | `56c88176` | `d1098e47` |
| fork-only | `up-response-scope-think-budget` (stacked) | `e031571a` | `5415f756` |
| fork-only | `up-modelfile-roundtrip` | `8f615678` | `7d479188` |

**Status as of 2026-09-27: the set moved to upstream v0.34.4.** Manifest
`3edc2006` (`base: v0.34.4`, `integration.sha e74b1daa`, 22 patches), consumed
on `sync/upstream-v0.34.4` after `c43d0a68` merged the upstream tag: each patch
is its own `--no-ff` merge at the manifest's sha, in `patches[]` order. None retires with
this sync. `gemma4-toolcall-in-thinking` became `fork-only` in the status-only bump
`78333d54` (every sha unchanged): upstream closed #18307 on 2026-09-25 and the
repository owner keeps it closed, so it is carried with no upstream PR, and its
un-prefixed branch name stays.
`LLAMA_CPP_VERSION` moves b10969 → b11081 with it.

| PR | branch | manifest sha | 2026-09-27 merge |
|---|---|---|---|
| #17563 | `up-repeat-guard` | `32eb2ce0` | `a9b28ffe` |
| #17564 | `up-truncated-tool-calls` | `74bbcc0a` | `15ed7732` |
| #17565 | `up-gemma4-object-close` | `61237007` | `fe75ca5f` |
| #17566 | `up-think-budget` | `2a097aca` | `58f1d85f` |
| #17567 | `up-mlx-libdl` | `368fc480` | `7ea8b914` |
| #17626 | `up-gemma4-stray-channel-name` | `50b75654` | `0d1a3b10` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `c12b6e09` | `5bff109f` |
| #18212 | `up-reasoning-budget-line-boundary` | `e39f20f1` | `89fd3038` |
| #18281 | `up-native-thinking-replay` | `f044b1a2` | `6be45506` |
| #18288 | `up-gemma4-stray-closer` | `3d72d73d` | `8e7737f9` |
| #18289 | `up-jinja-runner-reuse` | `774f9d23` | `b9eb40ea` |
| fork-only (was #18307, closed 2026-09-25) | `gemma4-toolcall-in-thinking` | `467a01ee` | `57e3e384` |
| #18624 | `qwen35-toolcall-in-thinking` | `025560f7` | `b40ae8db` |
| fork-only | `up-gemma4-unparsed-tool-call-content` | `abcd137f` | `92dacadf` |
| fork-only | `up-toolcall-tags` | `da7a2430` | `d331846d` |
| fork-only | `up-codex-request-count-mtime` | `889979e2` | `d1351fbd` |
| fork-only | `up-fileutil-root-permission-tests` | `71c080c5` | `a10a490b` |
| fork-only | `up-gofmt-vision-test-data` | `3e1200aa` | `fb668582` |
| fork-only | `up-lfm2-think-off-discard` | `15cfe778` | `31ffd015` |
| fork-only | `up-gemma4-assistant-shape` | `fbac8ef1` | `a71b08c2` |
| fork-only | `up-gemma4-swallowed-key` | `b6771dc2` | `7cdde61b` |
| fork-only | `up-response-scope-think-budget` | `15ebdeca` | `7f560400` |
| fork-only (2026-09-29, manifest `23a43c77`) | `up-modelfile-roundtrip` | `c8e22c11` | `b03782b3` |


Manifest `e314b235` (integration `a47daff5`, same base and llama.cpp) answered
#488: the two lint fixes rode on `up-think-budget`, the combined README arrived
on the new stacked `up-compat-readme`, and `up-response-scope-think-budget` was
rebuilt on top. Merged the same way:

| branch | manifest sha | 2026-09-27 merge |
|---|---|---|
| `up-think-budget` | `b463e532` | `9b2b56a6` |
| `up-compat-readme` | `ddde8473` | `20ad1fd4` |
| `up-response-scope-think-budget` | `87d417bf` | `4fd3de2c` |

With these, `llama/compat/README.md` is the fork's `3f1fcb62` and the inputs
digest is `3023ebe12b5e`, equal to the fork's.

Measured against the fork's tree: every file that differs from `e74b1daa` is
one xollama already changed at the previous integration (`d57818e3`), and
`LLAMA_CPP_VERSION`, `llama/server` and `llama/compat` equal the fork's except
`llama/compat/README.md`. The fork's README (`3f1fcb62`) combines the edits of
`up-reasoning-budget-line-boundary` and `up-gemma4-assistant-shape` and exists
only on `think-budget`. No patch sha carries it, so a merge cannot reach it
without writing it, which `check-compat-origin.sh` refuses. `a71b08c2` kept
the line-boundary README until `up-compat-readme` carried it (below).

**Status as of 2026-09-21: all thirteen are carried, and all thirteen are still
OPEN against `ollama/ollama`.** The twelve that have a home in `mann1x/ollama`
are now consumed from its first `PATCHES.json` — `base: v0.34.2`,
`integration.sha 3af5f361` — each re-merged at the manifest's sha, in
`patches[]` order. The fork rebased every branch onto v0.34.2 and force-pushed,
so the 2026-09-18 merges below are of commits that no longer exist there; they
are kept because rule 1 makes retiring a patch the revert of its whole merge
set, and that set is now two entries long for most rows.

| PR | branch | 2026-09-18 merge | manifest sha | 2026-09-21 merge |
|---|---|---|---|---|
| #17563 | `up-repeat-guard` | `1e384e33` | `f87ae80d` | `14afe025` |
| #17564 | `up-truncated-tool-calls` | `a765e728` | `70213554` | `9976ce1c` |
| #17565 | `up-gemma4-object-close` | `5dc1d79a` | `64f89f3b` | `2184656c` |
| #17566 | `up-think-budget` | `2fd06701`, `aa991d47`, `f830f71d` | `6ae1ee7c` | `ae5a9afb` |
| #17567 | `up-mlx-libdl` | `43be0f1d` | `88108349` | `f2e943e9` |
| #17626 | `up-gemma4-stray-channel-name` | `c7d7a3fb` | `acf95e0c` | `f843a483` |
| #17914 | `qwen3coder-tolerate-malformed-tool-calls` | `27e10549` | `d272c4f1` | `7d5e86c2` |
| #18212 | `up-reasoning-budget-line-boundary` | `a6dc8df3` | `3d15e71c` | `04cf5711` |
| #18281 | `up-native-thinking-replay` | `bb54003d` | `af4825f7` | `4e2ed242` |
| #18288 | `up-gemma4-stray-closer` | `5a80b98b` | `d54fe13e` | `f9f9fea3` |
| #18289 | `up-jinja-runner-reuse` | `ddb0fec9` | `43a969b9` | `2cb18c10` |
| #18307 | `gemma4-toolcall-in-thinking` | `0c0db3d9` | `16a78556` | `48f88b14` |
| #16820 | `pull/16820/head` — **not ours** | `a4a6dd7b` | — | — |

Two branches carry no `up-` prefix on purpose: renaming a branch that heads an
open cross-fork PR closes the PR. See `docs/protocols/FORK-SYNC.md` R1.

## Fork-only — carried, never reported upstream

Manifest `bc1448ec`, `integration.sha d57818e3`, still `base: v0.34.2`. These
two arrived as `status: "fork-only"` with `upstream_pr: null` — a value no
earlier row had, flagged by the fork rather than slipped in. Keyed on the
branch slug, because there is no PR number to key on.

| branch | manifest sha | our merge | what it does |
|---|---|---|---|
| `up-gemma4-unparsed-tool-call-content` | `cbcc5ed2` | `1b9e0ab6` | a tool call the parser cannot read comes back as content, re-wrapped in its own tags, instead of vanishing |
| `up-toolcall-tags` | `61c78a05` | `ef7a0ad6` | `ToolCallTagger` / `ToolCallStartTagForParser`, plus the gemma4 and qwen3.5 methods |

`up-gemma4-unparsed-tool-call-content` deliberately does **not** repair the
call. The run that found it had a `new_text` argument degenerated to
`text=text=text=` before the key was swallowed; repairing that payload writes
the fragment into the user's file. A call the parser cannot read is a call that
must not run — but it must not vanish either, which is what used to happen:
`calls=0`, `content=""`, `thinking=""`, and only a server-log warning.

`up-toolcall-tags` is the branch this repo asked for. `ToolCallTags()` had been
on `think-budget` since August with no `up-*` home — an R2 violation found by
grepping for it after the merge that was supposed to bring it. The branch is an
extraction, not a new commit.

**Its conflict has a trap, and it is worth keeping written down.** It collides
with `up-think-budget`, which adds `ThinkingTagger` at the same three points in
the same three files (`parsers.go`, `gemma4.go`, `qwen35.go`). Same keep-both
shape as the others — except the conflict boundary cuts **inside a function**,
so the closing brace on the line after `>>>>>>>` belongs to *both* halves.
Concatenating the two sides the obvious way orphans it and yields Go that does
not parse; the fork's own replay harness did exactly that and reported four
syntax errors. Close the first block with its own brace. `ThinkingTagger` first.

**`ToolCallStartTagForParser` has no caller here yet**, and that is expected:
the half that *reads* the tag — response-scope thinking budget — is the residue
still on `think-budget`. See `docs/protocols/FORK-SYNC.md`, "Dependent patches".

**Six of the twelve conflicted, and none of it was an ordering mistake.** Four
were the shape the manifest's `known_conflicts` predicts — two additive test
blocks at the same point, resolved by keeping both. One
(`up-gemma4-stray-channel-name` on `model/parsers/gemma4.go`) was git anchoring
a one-line addition on the wrong `p.buffer.Reset()` block, since #18307 had
inserted a new one above it; the patch's own line was already in the right
branch, so HEAD was kept and all four pieces of the patch were then checked
present by name. `gemma4-toolcall-in-thinking` conflicted as a pure
duplication — the resolution left the file byte-identical to what it already
was, confirmed with `git diff`.

**One conflict was a real choice, and the fork won it.**
`up-jinja-runner-reuse` compares the config a runner was *launched* with
(`runner.llamaConfig`) rather than one recomputed from its model, and uses
`reflect.DeepEqual` because 0.34 added `DraftModelShardPaths []string` to
`LlamaServerConfig`. Theirs was taken whole, per FORK-SYNC.md R4. It then
failed four of this repo's own fixtures — `TestSchedNeedsReload` and the three
`TestSchedNeedsReloadIgnoresAutomatic*` — which build a `runnerRef` by hand and
left the new field zero, so an empty config compared against a real one and
every request reloaded. Same defect the fork fixed in two upstream fixtures;
fixed here for ours, since these tests are this repo's, not the patch's.

Gates on the whole set: `gofmt -l .` silent, `go build ./...`, `go vet ./...`,
`go test ./...` (59 packages ok, 0 failures — the four "not ours" failures of
2026-09-18 did not reproduce), and `golangci-lint run` (0 issues).

**`ToolCallTags()` did not arrive, and it is not in the manifest.** It exists on
`think-budget` and on `thinkbudget-0.34.2` — `model/parsers/parsers.go`,
`gemma4.go`, `qwen35.go` and both test files — and on **no** `up-*` branch at
any manifest sha. That makes it a patch authored on the integration branch,
which R2 forbids and R4 says we must not hand-copy. Raised with the fork; it
needs a branch and a manifest entry before it can be carried here.

Verified after the replay: `go build ./...` and `go vet ./...` clean, and the
full `go test ./...` passes except four failures that are **not ours** and fail
identically on clean v0.34.2 — `cmd/launch` (1) and `cmd/internal/fileutil` (3,
which assert permission denials and cannot fail when the suite runs as root).

**2026-09-19 — #17566 carries a second merge.** `aa991d47` brings `f3f8c342`
from `up-think-budget`: thinking switched off no longer inherits the model's
`think_budget`. A patch updated at the source gets another `--no-ff` merge
rather than a rewritten one, so rule 1 still holds — retiring #17566 is the
revert of an identifiable set of merges, now two. Verified on the merge:
`gofmt`, `go build .`, `go vet ./...`, `go test ./...` (58 ok, 0 fail, exit 0),
`go test -race` on `server api openai anthropic llm`, and `golangci-lint run`
(0 issues). The four "not ours" failures noted above did not reproduce in this
run.

**2026-09-19 — #17566 carries a third merge, and it closed the gap above.**
`f830f71d` brings `821f4705` and `fc275769`. The first is the missing
`TestShowThinkBudget` case, written on the PR branch as rule 2 requires rather
than here — which is why there was nothing to collide with. The second is a
*separate* defect found behind it: the `/api/show` response cache is keyed on
`{Model, Verbose}` plus the manifest digest and knows nothing about `Think`,
while the response carries `think_budget` and `think_budget_tokens` — answers
*about* the think value the caller intends to send. Ask `think: true` then
`think: false` and the second is served an armed budget for a request that
switched thinking off. Keyed now on the marshalled think value, because
`String()` renders `false`, `nil` and an integer budget all as `""`.

**One adaptation was needed, and the upstream PR is right as it stands.**
`server/model_show_cache_test.go` arrived importing `fs/ggml` for `ggml.KV`.
That package does not exist on v0.34.2 — this tree has `fs/gguf`, and the test
helper is `gguftest "internal/testutil/gguf"`, which is what the rest of
`server`'s tests use. Substituted `gguftest.KV`; no behaviour change, and
nothing to send upstream, because the branch is correct against the newer base
it targets. Expect the same one-line fixup on every future merge of this file
until we rebase past the rename.

Both fixes were verified by removal, not just by a green run: dropping the
cache-key field fails `TestModelShowCacheKeysOnTheThinkValue`, and dropping the
`thinkBudgetForShow` guard fails
`TestShowThinkBudget/says_nothing_when_the_caller_has_switched_thinking_off`.
Gates on the merge: `gofmt`, `go build .`, `go vet ./...`, `go test ./...`
(58 ok, 0 fail, exit 0), `-race` on `server api openai anthropic`, and
`golangci-lint run` (0 issues).

## Fork-only, second batch — manifest 18 patches (2026-09-22)

| branch | manifest sha | our merge | what |
|---|---|---|---|
| `up-codex-request-count-mtime` | `bf047765` | `585067e6` | the session's own rollout file is skipped on a coarse-mtime filesystem |
| `up-fileutil-root-permission-tests` | `e153344b` | `f721ddaf` | three permission tests skip under uid 0 |
| `up-gofmt-vision-test-data` | `09e76dda` | `42d6028c` | the one file `gofmt -l` names on v0.34.2 |
| `up-response-scope-think-budget` | `fdf0d23c` | `6cbbe858` | **the first stacked patch** |

`up-response-scope-think-budget` declares
`depends_on: [up-think-budget, up-reasoning-budget-line-boundary, up-toolcall-tags]`
and a base of `8f64c67d`, the merge of those three onto `v0.34.2` — not the tag.
The widened invariant was checked before merging rather than assumed: all three
are ancestors of the branch, all three were already on `dev`, and all three are
earlier in `patches[]`. Note that merging a stacked patch also imports its base
merges (`05e1dfcf`, `9b3b4766`, `8f64c67d`), which is harmless here because they
merge shas this tree already carried. It gives `ToolCallStartTagForParser` the
caller it was waiting for (`server/routes.go:2592`).

**Two of the four were fixes xollama had already made, locally, on upstream
files.** Both conflicted for that reason, and in both the fork's version was
taken so the two trees converge on one identifier:

- `codexAppRequestMTimeSkew` (ours, `060144ab`, 2026-09-18) vs
  `codexAppSessionMTimeSlack` (theirs). Semantically identical —
  `mtime < start-2s` either way — and measured independently on this host
  before their branch existed.
- `requirePermissionEnforcement` (ours) vs `requirePermissionsApply` (theirs).
  Theirs is the better-scoped version: it guards only the three tests that
  assert a refusal, leaving `_UnchangedContentIsNoOp` and `_NoOrphanTempFiles`
  measuring something real under root.

`060144ab` was authored here, on a file that exists at `v0.34.2`, and never sent
to the fork — it is in no branch of `mann1x/ollama`. That is the same failure as
`ToolCallTags()`, pointing the other way, and it predates the protocol that
forbids it (`FORK-SYNC.md` R4, agreed 2026-09-21). Worth stating plainly rather
than quietly resolving, because R4 exists for exactly this and it was us.

Gates on all four: `gofmt -l .` silent, `go build ./...`, `go vet ./...`,
`go test ./...` 59 ok / 0 fail, `go test -race` on `llm server model cmd` all
ok, `golangci-lint run` 0 issues.

## The 004 drift closure — merged, and what the measurement says (2026-09-22)

| branch | fork sha | our merge | what it adds |
|---|---|---|---|
| `up-response-scope-think-budget` (C++ half) | `3c5d29b4` | `84bcccc5` | `b4c58eee`: a spent response stays quiet and bars reopening |

`llama/compat/004-reasoning-budget-line-boundary.patch` goes 825 → **982 lines**.
Union verified by identifier rather than by line count: `reasoning-budget-scope`
2, `THINK_BUDGET_SCOPE` 1 (#18212's half, intact), plus `reset_seqs` 11,
`forced_end_pos` 3, `common_reasoning_budget_end_offset` 2,
`spent_response_stays_quiet` 2, `spent_response_bars_reopening` 2.

**Applied on a clean fetch**, which is the only way to check a `.patch` here —
the applier skips anything `git apply --reverse --check` accepts, so on an
already-patched tree a wrong patch is silently skipped rather than rejected, and
no Go gate reads these files at all. Fresh `FetchContent` of revision `391fac164`
(b10969) logged `llama/compat: applied 001-…, models/003-…, 004-…, 005-…`.

### The repro the fork asked us to run — it does not reproduce here

Their request was explicit: *"If the 32-copies repro does not reproduce on your
side before the change, tell me — it would mean my reading of what `b4c58eee`
fixes is wrong."* It does not.

Two arms, same Go binary, differing only in `llama-server`,
`libllama-common.so*` and `libllama-server-impl.so`; **before** = the 825-line
patch (`forced_end_pos` absent from the fetched source, confirmed by grep),
**after** = the 982-line one. `XOLLAMA_ENGINE=llamacpp` pinned, because the
opencoti engine has its own sampler and can never exercise 004.

| arm | model | budgets | runs | wrap-up copies | reopens |
|---|---|---|---|---|---|
| before | `gemma4:e2b` | 4, 8, 16, 32, 64, 128, 256 | 7 | **1 each** | 0 |
| before | `deepseek-r1:14b` | 32, 128 | 2 | **1 each** | 0 |
| before | `deepseek-r1:14b`, prompts that ask for a second `<think>` | 16, 64 × 2 prompts | 4 | **1 each** | 0 |
| after | `deepseek-r1:14b`, same four probes | 16, 64 × 2 prompts | 4 | **1 each** | 0 |

Thirteen before-arm runs, one wrap-up copy in every one, never in `content`.
The run most likely to show the bug — `reconsider-loop` at budget 16, which ran
to the 4096-token cap (`done_reason: "length"`, 15,328 characters of content) —
still carried exactly one. The engine log tells the same story: one
`activated` / `budget exhausted` / `forced sequence complete, done` per request,
never a second activation.

**What this does and does not say.** It does not contradict `b4c58eee`: the path
it guards is what happens when a model opens a **second** thinking block after
the response budget is spent, and no model here reopened, not even when asked to
in the prompt. So the repro never reached the defect, and a repro that cannot
reach the defect proves nothing either way. The after arm matching the before
arm token-for-token on all four shared probes is the useful result: on this
host, with these models, the extra 157 lines are **behaviour-neutral where the
bug does not fire**.

The merge stands on the union check, the clean-fetch apply, and the patch's own
`test-reasoning-budget` cases (`spent_response_stays_quiet`,
`spent_response_bars_reopening`) — not on this repro.

### Second round, on the fork's own tag — still one copy

The fork answered with a structural reason the first round could not have
reached the guard, and it is correct here: `ToolCallStartTagForParser`
(`model/parsers/parsers.go:60`) returns `""` unless the parser implements
`ToolCallTagger`, and in `model/parsers/` exactly two do — `Gemma4Parser`
(`gemma4.go:72`) and `Qwen35Parser` (`qwen35.go:67`). `deepseek-r1` has no entry
in `ParserForName` at all, so six of those thirteen runs got
`ThinkBudgetResetTag: ""` and the tool-call reset could not fire in principle.
`gemma4:e2b` has a parser but emitted no tool call, so nothing reset there
either.

Re-run on their recorded tag, which is on this host:
`qwen3.8-mtp_tb:27b-q4km` — `renderer qwen3.8`, **`parser qwen3.5`**, 27.3B,
whose own params carry `think_budget medium` and a 240-character budget message.
`think_budget` 96 and 64 against `num_predict` 768 and 1024 (the ratio is the
lever), `num_ctx` 8192, with and without a tool the prompt forces the model to
call. `offloaded 66/66 layers to GPU` in both arms.

| | runs | tool calls | budget activations | copies | in `content` | back to back |
|---|---|---|---|---|---|---|
| before | 6 | 0, 0, 0, 20, 21, 29 | 6 of 6 | **1 each** | 0 | 0 |
| after | 6 | 0, 0, 0, 20, 21, 29 | 6 of 6 | **1 each** | 0 | 0 |

Identical arm to arm on every field — copies, tool calls, `thinking_chars`,
`content_chars`, `eval_count`, `done_reason`. Route 2 was genuinely exercised
this time: the tools runs emit 20–29 calls, so the reset tag `<tool_call>` was
in the stream. The model still never opened a **second** thinking block — it
goes from the wrap-up message straight into the tool calls and never reopens —
so the guard's precondition does not occur, and the defect is still out of
reach rather than absent.

**Nineteen before-arm runs now, across three models and both routes, all one
copy.**

### Third round — reconstructed to the described shape, 48 runs, still nothing

The fork's original 08-18 input is **unrecoverable**: it was a `curl` whose body
and server log went to a tmpfs scratchpad and did not survive a reboot. They
declined to write a lookalike and send it as the original, and the reasoning is
worth keeping — a fabricated "original" makes either outcome unreadable, a hit
attributed to their August prompt and a miss to the base change, when both would
really be about the substitute's difficulty. So what follows is **reconstructed
to a described property, not recovered**, and must be read that way.

The property: one integer answer in the low thousands, reachable by a DP the
model narrates step by step, `think_budget: 96` against `num_predict: 768`, the
tag's own sampler params left untouched (so the runs are deliberately *not*
deterministic). Six problems, two repetitions, both b10969 arms.

**Round 1 missed half the shape, and reading the raw output is what caught it.**
At budget 96 the cut lands while the model is still setting up the recurrence —
*before* it commits to anything. The 08-18 output has the opposite order: the
answer first, then a `<reasoning>` section carrying the second copy and the
trailing `</think>`. So the model had committed and then opened a **new** block
to check itself, and that second opening is the guard's precondition. Round 2
requires that order explicitly.

| shape | arm | runs | copies in `content` | `</think>` in `content` | activations | resets | **re-arm on start tag** |
|---|---|---|---|---|---|---|---|
| derive, then answer | before | 12 | 0 | 0 | 12 | 0 | **0** |
| derive, then answer | after | 12 | 0 | 0 | 12 | 1 | **0** |
| answer, then reopen | before | 12 | 0 | 4 | 12 | 2 | **0** |
| answer, then reopen | after | 12 | 0 | 3 | 12 | 1 | **0** |

**The zero is a real absence, not a missing log line.** `re-activated on new
start tag` is present in *both* arms' `libllama-common.so.0.4.1` by `strings`,
so counting it on the before arm means something. `forcing the end sequence
alone` is **after-only** — the fix's own new message, and therefore a clean
discriminator the day the path is ever taken.

What round 2 did buy is the sharpest datum so far: in 7 of 24 runs the model
emitted a `</think>` into `content`, i.e. it textually opened a second block —
**and the sampler still did not re-arm.** The `reset sequence seen, forgiving 96
spent tokens` lines show the reset half of the machinery firing, so the state
machine is live; it is the DONE → FORCING re-entry that never occurs.

That raised a question, and the answer retired it — the third hypothesis of
ours to die on this patch. Verified here, not taken on report:

- `case REASONING_BUDGET_DONE:` (`common/reasoning-budget.cpp:213`) advances
  **only `start_matcher`**. What we saw in `content` was `</think>`, the **end**
  sequence, which cannot re-arm anything on either arm. The 7-of-24 is a close
  with no open in front of it, not a missed match.
- `grep -ci channel common/reasoning-budget.cpp` → **0**. The sampler is a token
  matcher; the channel is assigned downstream in `model/parsers/`. "Matched in
  content but not in thinking" is not a state the code can be in, in any
  version — so b10434 → b10969 cannot differ that way either.

**The instrument is sound, and it validates itself from the runs already taken.**
All four trace messages are `COM_TRC` from the same translation unit: `reset
sequence seen` (112), `activated` (123), `budget exhausted` (194) and
`re-activated on new start tag` (224). The first three fired in the very same
requests, so the trace channel was live and `start_matcher` genuinely never
advanced in `DONE`. Note that `test-reasoning-budget` is *not* usable as a
control here: it never calls `common_init`, sets no verbosity threshold, and
prints no `COM_TRC` at all, so a zero from it would mean nothing.

### Verdict: no live repro on b10969

Stated plainly because it is the true and weaker claim. `004`'s spent-response
half is defended by `spent_response_stays_quiet` and
`spent_response_bars_reopening` — which fail without it on **both** trees'
fetches — and by the fork's b10434 observation, which can be described but not
re-run. It is **not** defended by a current live case, and the four A/B cells
show why that costs nothing: the after arm matched the before arm on every
field, so a guard on an untaken path is free.

The fork also corrected their own description in the same exchange: the August
residual was *not* "the forced sequence firing again with no block open". A
block **was** opened, textually, after the parser had closed the thinking
channel, so the re-forced message landed in `content`. Same event, correctly
named. There is no path into `FORCING` without a start-tag match or an already
open block.

`forcing the end sequence alone` is the marker to watch: **after-only**, so the
day it appears in a log it identifies both the build and the path in one string.

### The gate that does hold: the patch's own tests, on our own fetch

The repro is not the gate, and this is. `test-reasoning-budget` built from
**our** clean b10969 fetch (`391fac1646`) carrying the merged 982-line patch,
CPU-only:

```
Test 'spent response scope closes quietly' passed
Test 'spent response scope bars reopening' passed
Test 'response scope budget' passed
Testing reasoning budget sampler... OK (14 tests passed)
```

Built standalone with the compat hooks (`001`) temporarily reverted, because
they pull `llama/compat/*.cpp` into `libllama` and `004` lives entirely in
`common/` and `tests/` — the two files were restored afterwards. `llama/server`
forces `LLAMA_BUILD_TESTS OFF` (`llama/server/CMakeLists.txt:174`), so the
ollama sub-build will never run these; a separate configure is the only way.

### Two hypotheses retired, and the one that is left

Both were mine and both are wrong, corrected by the fork with evidence:

- **Not harness-shaped.** Their observation was a single `/api/chat`, no tools,
  no tool round trip — the model reopened on its own.
- **Not a dead path.** Reverting the two behaviours fails
  `tests/test-reasoning-budget.cpp:367` on b10969, so the sampler still
  re-enters `FORCING` on a second start tag. A base change can only alter
  whether a model *emits* that tag.

What is left is **b10434 → b10969**, and one correction that matters for reading
any of this: their two observations are opposite sides of an intermediate fix,
not one defect seen twice. **08-17** is the 32-copy loop, pre-`b4c58eee`.
**08-18** is the residual after it — loop gone, one copy in `thinking`, one
*further* copy leaking into `response`, cutting the answer mid-word with a
trailing `</think>`. Our before arm carries neither identifier, so it is the
08-17 configuration, and the loop did not happen on b10969 with their tag.

**Lane note.** These builds ran in a detached worktree, not in this checkout:
`build/lib/ollama` is a symlink to `/usr/local/lib/ollama` and a local
`llama-server` build installs straight into the live service's runtime. That
happened once, on 2026-09-22, before the lane changed. Rule 7 of the
`xollama-build-test` skill now carries it.

## Tier 1 — the reason this fork exists

| PR | Title | Branch | Opened | Age |
|---|---|---|---|---|
| [#17566](https://github.com/ollama/ollama/pull/17566) | `api`: bound thinking with a token budget, per request or per model | `up-think-budget` | 2026-08-04 | 45d |
| [#16820](https://github.com/ollama/ollama/pull/16820) | `server`: add `/api/tokenize` and `/api/detokenize` | `pull/16820/head` — **not ours** | 2026-06-19 | 91d |

**#17566 (think budget)** is the headline. Without it there is no way to cap a
reasoning model's thinking, which on a long agentic run is the difference
between a 55-second turn and one that grinds to the token cap. Related:
[#18212](https://github.com/ollama/ollama/pull/18212) ends a spent budget at a
line boundary rather than mid-word.

## Tier 2 — correctness fixes

| PR | Title | Branch | Opened | Age |
|---|---|---|---|---|
| [#18307](https://github.com/ollama/ollama/pull/18307) | `gemma4`: a tool call can open before the thinking channel is closed | `gemma4-toolcall-in-thinking` | 2026-09-08 | 10d |
| [#18289](https://github.com/ollama/ollama/pull/18289) | `server`: reload when two tags share a blob but need different runner flags | `up-jinja-runner-reuse` | 2026-09-07 | 11d |
| [#18288](https://github.com/ollama/ollama/pull/18288) | `parsers`: drop an unmatched thinking close tag instead of leaking it | `up-gemma4-stray-closer` | 2026-09-07 | 11d |
| [#18281](https://github.com/ollama/ollama/pull/18281) | `llm`: send assistant thinking to the chat template | `up-native-thinking-replay` | 2026-09-07 | 11d |
| [#18212](https://github.com/ollama/ollama/pull/18212) | `llama`: end a spent reasoning budget at a line, not mid-word | `up-reasoning-budget-line-boundary` | 2026-09-03 | 15d |
| [#17914](https://github.com/ollama/ollama/pull/17914) | `qwen3coder`: tolerate a dropped closing tag, stop rewriting parameter values | `qwen3coder-tolerate-malformed-tool-calls` | 2026-08-21 | 28d |
| [#17626](https://github.com/ollama/ollama/pull/17626) | `gemma4`: do not answer with a channel name the parser was cut off from | `up-gemma4-stray-channel-name` | 2026-08-08 | 41d |
| [#17565](https://github.com/ollama/ollama/pull/17565) | `gemma4`: recover a finished tool call that is missing its closing brace | `up-gemma4-object-close` | 2026-08-04 | 45d |
| [#17564](https://github.com/ollama/ollama/pull/17564) | `server`: do not hand over a tool call the model did not finish writing | `up-truncated-tool-calls` | 2026-08-04 | 45d |
| [#17563](https://github.com/ollama/ollama/pull/17563) | `llm`: stop guessing that a repetitive payload is a runaway | `up-repeat-guard` | 2026-08-04 | 45d |

Seven of these are tool-call and thinking-channel parser fixes. They matter
most to agentic clients, which is exactly the workload that exposes them and
the workload upstream's test suite exercises least.

## Tier 3 — platform

| PR | Title | Branch | Opened | Age |
|---|---|---|---|---|
| [#17567](https://github.com/ollama/ollama/pull/17567) | `x/mlxrunner/mlx`: link against libdl on linux | `up-mlx-libdl` | 2026-08-04 | 45d |

## Tokenizer endpoints

ollama exposes no way to tokenize or count tokens against the model actually
loaded. Clients guess, and a guess is wrong by enough to matter when you are
packing a context window. The plumbing is already there: `llm.LlamaServer`
has had `Tokenize(ctx, content)` and `Detokenize(ctx, tokens)` on the
interface for a long time, and llama-server (and opencoti-llamafile) both
serve `/tokenize`. Only the HTTP routes are missing.

Three open upstream PRs address this. They are not equivalent:

| PR | Approach | Size | State | Verdict |
|---|---|---|---|---|
| [#16820](https://github.com/ollama/ollama/pull/16820) | `/api/tokenize` + `/api/detokenize` wired to the existing interface methods via `scheduleRunner` | +160 / 3 files | open 2026-06-19 | **recommended base** |
| [#12030](https://github.com/ollama/ollama/pull/12030) | vocab-only tokenizer loader with its own cache — tokenizes *without* loading the model | +1271 / −354, 14 files | open 2025-08-22, **conflicting** | mine the idea, not the diff |
| [#17478](https://github.com/ollama/ollama/pull/17478) | token *counting* only: `/v1/messages/count_tokens`, `…/input_tokens` | +893 / 18 files | open 2026-07-30, by a maintainer | carry separately, expect it to land |

**Status: #16820 is carried** as of 2026-09-18 (`a4a6dd7b`), and is the only
carried patch that is **not one of ours**. Rule 2 — "fixes go to the PR branch
first" — cannot apply to it: we cannot push to `hustxiayang:tokenization`. Fixes
therefore land here, and if this one grows past adaptation it should become our
own PR that credits the original. Two adaptations were needed at carry time: the
PR's base is 382 commits back and `scheduleRunner` had since changed from taking
a model name to taking a `*Model`, and the PR ships no tests, so
`server/routes_tokenize_test.go` was written for it.

**Plan.** Take #16820 as the base — it is 160 lines, it reuses machinery that
already exists, and it is the minimum that makes the endpoint real. Then add
#12030's *idea* as an xollama enhancement: a vocab-only path that answers a
token count without pulling a model into VRAM. That is the part agent clients
actually need on a hot loop, and the reason #12030 has thirteen months of
"merge please" comments under it. Do not take #12030's diff — it carries a
README rewrite and two PNGs and no longer merges.

#17478 is by an ollama maintainer and covers the OpenAI/Anthropic
`count_tokens` surface rather than raw tokenization. Carry it if the surface is
wanted, and expect to retire it: maintainer PRs land.


## What the replay found

Five of the twelve needed more than a merge. Recording it here because each one
is also feedback for the upstream PR, which still has to land on upstream's
`main` eventually.

**#17566 (think budget) — a clean merge that did not compile.** Git resolved all
12 overlapping files by itself, and one resolution was wrong: upstream migrated
`server/routes_test.go` from `fs/ggml` to `fs/gguf` + `internal/testutil/gguf`,
so the PR's new test still called `createBinFile` with `ggml.KV`. `go build
./...` passed and said nothing — the package that failed was a test package.
Only `go vet` caught it. This is the single best argument for the protocol's
"do not skip a step because the previous one passed".

**#17563 (repeat guard) — conflict, resolved toward the PR.** Upstream's crude
`tokenRepeat > 100` abort is exactly what the PR replaces, and the variable's
declaration had already been removed in a hunk that merged cleanly, so keeping
upstream's side would not have compiled.

**#18289 (runner flags) — does not compile or pass against v0.34.2 as written.**
Two separate upstream changes broke it: `llm.LlamaServerConfig` gained
`DraftModelShardPaths []string`, so the PR's `!=` comparison is no longer legal
on the struct; and storing the launch config in a new `runnerRef` field meant
any `runnerRef` built outside `getRunner` had a zero value and was always judged
stale, which broke upstream's passing
`TestSchedGetRunnerReusesSameDigestWhenModelPathEmpty`. Resolved by deriving
both sides from their models rather than storing one — equivalent by
construction, since `runner.model` is fixed for the runner's life and is what
the launch config was computed from. **The upstream PR should be updated the
same way.**

**#17567 (libdl) — the file moved.** Upstream relocated `x/mlxrunner/mlx/` to
`mlx/`, producing a modify/delete conflict. Still needed: `mlx/mlx.go` has no
`-ldl` and `mlx/dynamic.c` is still the `dlopen` caller. Applied by hand at the
new path. **The upstream PR needs rebasing onto the new location.**

**#18288 and #17565 — both append tests to `model/parsers/gemma4_test.go`**, as
do #18281 and #17566 to `llm/llama_server_test.go`. In both cases the two blocks
shared the file's trailing brace, so a naive "keep both" leaves the first
function unclosed. Kept both, each with its own closing brace.

### One conflict that belongs to no single PR

`TestChat/TestGenerateParseErrorMidStreamDoesNotWedge` feed a qwen3.5 tool call
that closes `<parameter>` with `</function>` and assert a 500. #17914 makes that
exact shape recoverable, so the request now succeeds and the assertion fails.
The tests are about what `routes.go` does when a parser errors mid-stream, not
about which inputs a parser rejects, so they now use `qwen3-vl-thinking` with a
tool call whose JSON is cut off mid-value.

This is an **integration** conflict: it appears only when the fixes are combined,
which is precisely what this fork is and what no individual upstream PR can see.
Expect more of these as patches accumulate, and keep them in their own commits
rather than folding them into a carried merge — they are ours, not the PR's.

## Fork-originated fixes, not yet sent upstream

These are defects we found in upstream's own tree while working here. They are
not carried PRs from `mann1x/ollama` — they originate in this fork and should be
offered upstream, at which point they retire from this list like any other.

The reason they are listed rather than merely fixed: an upstream sync will
reintroduce the unfixed form if upstream has not taken them, so a reviewer needs
to know these diffs are deliberate and whose they are.

| Fix | File | Why it is upstream's | Status |
|---|---|---|---|
| Skip permission tests when running as root | `cmd/internal/fileutil/files_test.go` | uid 0 bypasses the mode bits three tests assert on, so `chmod 0o444` does not block the write and `expected error, got nil` fires. Fails identically at tag `v0.34.2`. The file already guards the same class of problem for Windows; root was simply missed. | fixed here, **to send** |
| `gofmt` | `integration/vision_test_data_test.go` | Missing blank line between a base64 const and the next doc comment. Unformatted at `v0.34.2`; CI's gofmt gate flags it on any change to the file. | fixed here, **to send** |
| Session-file mtime pre-filter loses the first prompts | `cmd/launch/codex_app_profile.go` | `start` comes from `time.Now()` (fine-grained clock); file mtimes come from the kernel's coarse clock, which advances once per timer tick. A session file written just after `start` is recorded carries an *earlier* mtime and is skipped entirely. Measured: start `14:42:19.515114114Z`, mtime of a file created after it `14:42:19.514497780Z`. | fixed here, **to send** |

### One of them is upstream-of-upstream

`llama/compat/005-gemma4-assistant-unchecked-tensor-shape.patch` belongs to
**ggml-org/llama.cpp**, not ollama/ollama, so it retires on a `LLAMA_CPP_VERSION`
bump rather than on an ollama merge. It lives in `llama/compat/` with the other
carried llama.cpp patches and is registered in that directory's README.

| Fix | File | Why it is upstream's | Status |
|---|---|---|---|
| An empty expected `ne` means "all dims must be 1", not "unchecked" | `src/llama-model-loader.cpp`, `src/llama-impl.cpp`, `src/models/gemma4-assistant.cpp` | `gemma4-assistant.cpp` passes `{}` for `masked_embd_centroids` / `masked_embd_ordering` to claim them without asserting a shape. `check_tensor_dims` instead requires `cur->ne[i] == 1` for every `i >= ne.size()`, so the real `[256 2048]` and `[262144]` tensors fail. The error path then calls `llama_format_tensor_shape(ne)`, whose first statement is `ne.at(0)` on that same empty vector, so the diagnostic is replaced by `vector::_M_range_check`. Both call sites are upstream's, and `{}` appears nowhere else in the tree. | carried by the fork: `up-gemma4-assistant-shape` @ `4bae0944` (fork-only, `PATCHES.json`), merged here by sha; first written here as `a836824b`, retired by that merge |

Loading a Gemma 4 **E2B/E4B** assistant drafter is impossible without this — it
is the only thing standing between those two heads and the llama.cpp engine.
12B, 26B-A4B and 31B carry no `masked_embd_*` and were never affected, which is
why this looked model-specific for so long.

The patch deliberately stops at *loading*. llama.cpp registers the architecture
but does not implement the centroid / ordered-embedding head:
`load_arch_hparams` never reads `n_centroids`, `centroid_top_k` or
`use_ordered_embeddings`, all three of which the GGUF declares. Speculative
decoding verifies every drafted token against the target, so **output stays
correct**; what degrades is the acceptance rate, i.e. speed. Implementing the
head is separate work.

A third hunk was written and then **removed after testing**, which is worth
recording. It logged a warning when the centroids were present, on the reasoning
that a head which loads and drafts badly is harder to diagnose than one that
fails. The E4B run showed it never fired *and* was redundant: llama.cpp already
prints, from `llama-model-loader.cpp:1196`,

```
model has unused tensor masked_embd_centroids.weight (size = 557056 bytes) -- ignoring
model has unused tensor masked_embd_ordering (size = 1048576 bytes) -- ignoring
```

which names both tensors and their sizes — strictly better than the warning
being added. It never fired because ollama's own compat hook (patch 001)
`should_skip_tensor` hides MTP-class tensors, so `create_tensor` returns
`nullptr` for them. The concern was real; upstream had already answered it.

The root guard follows the file's existing idiom rather than inventing one:

```go
func requirePermissionEnforcement(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("permission tests unreliable on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("running as root: permission bits are not enforced, so the error under test cannot occur")
	}
}
```

Verified in **both** directions, which is the part that matters for a skip: as
root the three tests skip and the package passes; compiled with `go test -c` and
run as `nobody`, all three genuinely execute and pass. A guard that turns a
suite green by making a test run nowhere is worse than the failure it hides.


The `cmd/launch` fix is a two-second tolerance on the mtime comparison:

```go
if err != nil || info.ModTime().Before(start.Add(-codexAppRequestMTimeSkew)) {
```

It cannot overcount. The mtime test only decides which files are worth opening;
whether a line counts is decided per line by `codexAppLineIsUserRequest`, which
enforces the same `start` against the event's own timestamp. Proven in both
directions: reverting the tolerance reproduces the failure, restoring it passes.
