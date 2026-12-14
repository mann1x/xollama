# OpenWolf here: what is OpenWolf's, what is ours

- **OpenWolf owns and rewrites on every `openwolf update`:**
  `.claude/rules/openwolf.md` (its template, overwritten whole), the hook
  entries in `.claude/settings.json` (every `.wolf/hooks/` command replaced, by
  design with this checkout's absolute path: OpenWolf 2.5 dropped
  `$CLAUDE_PROJECT_DIR`), `.claude/skills/openwolf/`, `.claude/commands/`
  (`handoff`, `designqc`, `reframe`, `security-audit`) and everything under
  `.wolf/`. Never hand-edit those: the next update reverts it. A project rule
  goes in a file of its own, like this one.
- **OpenWolf leaves CLAUDE.md alone while it contains the word `OpenWolf`**
  (its stub, under the title). Without it, an update prepends the stub above
  the title again. It also only warns about an `@.wolf/OPENWOLF.md` import, so
  that import stays out: the `openwolf` skill carries the protocol.
- **Machine-local, never committed:** `.wolf/` (root `.gitignore`: cerebrum,
  buglog, STATUS and anatomy exist on solidPC only), the skill and the
  commands. The settings' hook paths point at this checkout, so a second
  worktree's session runs the main checkout's hooks.
- **The Do-Not-Repeat list is the owner's corrections.** Check it in
  `.wolf/cerebrum.md` before generating code and before using a host or
  running a gate, and record a correction there the moment it is made
  (OpenWolf 2.5 says "retrieve on demand"; here it is always due).
- **Bug entries** in `.wolf/buglog.json` carry `error_message`, `file`,
  `root_cause`, `fix` and `tags` once the root cause is established.
- **The rule template's `globs: **/*` is gone:** it was not valid YAML (an
  unquoted `*` starts an alias), and Claude Code reads `paths:`, not
  `globs:`. claude-hooks fixed it in OpenWolf itself (`mann1x/openwolf`
  `a54365c`, mail #2838), and the update that deployed it rewrote
  `.claude/rules/openwolf.md` without the line on 2026-12-13. Never fix it
  here by hand: an update reverts a local edit.
- **Memory bridge off:** `openwolf.memory_bridge` stays unset in
  `.wolf/config.json`, so OpenWolf never mirrors cerebrum into Claude's
  auto-memory directory, which this project keeps by hand.
- **After any `openwolf update`, run `git diff -- CLAUDE.md .claude/`:** only
  OpenWolf's own blocks above may change. Anything else (a project rule, the
  settings' `permissions`, a section of CLAUDE.md) is a regression: restore it
  from git and keep it out of OpenWolf's files.
