# Harness Parity Matrix & Improvement Roadmap

Status verified against the repository at release `0.20.0` (`apps/cli/v0.20.0`, the release current on `dev`). The repository's own catalog marker `.gabo/VERSION` reads `0.16.0`. `docs/compatibility.md` now reflects `0.20.0`: it covers `--pre-command`, the hook locks, and the Pi and OpenCode parity merged in intent 0038.

## Legend

- 🟢 Implemented natively / full parity
- 🟡 Adapted or constrained by harness limitations (reason documented in the cell and below)
- 🔴 Not implemented / not supported

## Parity Matrix

```text
┌───────────────────┬───────────────────────────┬───────────────────────────┬───────────────────────────┬───────────────────────────┬─────────────────────┐
│ Capability        │ Claude Code               │ Codex                     │ Pi                        │ OpenCode                  │ Flexible            │
╞═══════════════════╪═══════════════════════════╪═══════════════════════════╪═══════════════════════════╪═══════════════════════════╪═════════════════════╡
│ Plugin / Package  │ 🟢 Yes: gabo@gabo-ai      │ 🟢 Yes: gabo@gabo-ai      │ 🟡 Yes: @gabo-ai/pi, but  │ 🟡 npm:                   │ 🔴 No plugin or     │
│                   │ (plugins/claude-code)     │ (plugins/codex)           │ Pi core lacks subagents:  │ @gabo-ai/opencode@0.20.0, │ package             │
│                   │                           │                           │ requires external pkg     │ publish: owner step.      │                     │
│                   │                           │                           │ (gentle-pi)               │ Fallback: the file copy   │                     │
│                   │                           │                           │                           │ of the plugin:            │                     │
│                   │                           │                           │                           │ .opencode/plugins/gabo-st │                     │
│                   │                           │                           │                           │ age-gate.js               │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ What gabo init    │ 🟢 .claude/settings.json: │ 🟢 .codex/config.toml:    │ 🟡 .pi/settings.json      │ 🟡 opencode.json(c) or    │ 🔴 Nothing: init    │
│ writes            │ marketplace, plugin,      │ marketplaces, plugins,    │ (npm:@gabo-ai/pi@<ver>    │ .opencode/opencode.json(c │ does not know       │
│                   │ agent (if assistant),     │ gabo-credentials profile  │ releases only) +          │ ): default_agent, the     │ engine-specific     │
│                   │ permissions.deny          │                           │ runtime-guardrails.json   │ plugins entry (live       │ files               │
│                   │                           │                           │ (auto): no main-agent key │ on npm) and V2            │                     │
│                   │                           │                           │ or native deny            │ permissions               │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Main-session      │ 🟡                        │ 🟡 GABO_ASSISTANT block   │ 🟡 GABO_ASSISTANT block   │ 🟢                        │ 🟡 Per              │
│ entry             │ .claude/agents/gabo-assis │ in AGENTS.override.md /   │ in AGENTS.override.md /   │ .opencode/agents/gabo-ass │ metadata.main_sessi │
│                   │ tant.md + agent:          │ AGENTS.md: Codex has no   │ AGENTS.md / CLAUDE.md +   │ istant.md (mode: primary) │ on; omitted if      │
│                   │ gabo-assistant; needs     │ project key for default   │ --print warning: no       │ + default_agent in config │ engine supports     │
│                   │ short prompt because      │ agent                     │ default-agent key or mode │                           │ neither agent key   │
│                   │ Claude 2.1.302 does not   │                           │ probe                     │                           │ nor block           │
│                   │ preload skills in main    │                           │                           │                           │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Subagents         │ 🟢 Native in              │ 🟢 Native in              │ 🟡 In .pi/agents/<id>.md, │ 🟢 Native in              │ 🟡 Required: if     │
│                   │ .claude/agents/<id>.md    │ .codex/agents/<id>.toml   │ but Pi core has no        │ .opencode/agents/<id>.md  │ missing subagents   │
│                   │                           │                           │ subagents: requires       │ (mode: subagent)          │ or skills,          │
│                   │                           │                           │ gentle-pi or equivalent   │                           │ gabo-runtime-builde │
│                   │                           │                           │                           │                           │ r refuses           │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Agent tools &     │ 🟢 tools: allowlist +     │ 🟡 No per-agent allowlist │ 🟡 tools: allowlist (no   │ 🟡 No allowlist or        │ 🟡 Per Tool Map and │
│ skills            │ skills: preload in        │ or preload key in Codex:  │ subagent_*), but Pi has   │ preload: restricts via V2 │ engine format in    │
│                   │ frontmatter               │ inherits parent tools;    │ no preload key: Skills:   │ permissions: (deny        │ gabo-runtime-<engin │
│                   │                           │ Skills: in                │ in body                   │ missing, subagent,        │ e>                  │
│                   │                           │ developer_instructions    │                           │ gabo-reviewer) + Skills:  │                     │
│                   │                           │                           │                           │ in body                   │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Skills dir &      │ 🟢 .claude/skills/ ·      │ 🟢 .agents/skills/ ·      │ 🟢 .agents/skills/ ·      │ 🟡 .agents/skills/ · no   │ 🟡 Per skill_dir    │
│ reviewer link     │ user:                     │ user:                     │ user:                     │ reviewer link (OpenCode   │ and reviewer_link   │
│                   │ $CLAUDE_CONFIG_DIR/skills │ ~/.agents/skills/gabo-rev │ $PI_CODING_AGENT_DIR/skil │ reads global skills and   │ (or copy if         │
│                   │ /gabo-reviewer            │ iewer                     │ ls/gabo-reviewer          │ could trigger double      │ symlinks            │
│                   │                           │                           │                           │ review): direct path +    │ unsupported)        │
│                   │                           │                           │                           │ deny rule                 │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Pre-write hook    │ 🟢 PreToolUse Write|Edit  │ 🟢 PreToolUse apply_patch │ 🟢 tool_call on write,    │ 🟢 execute.before         │ 🔴 No hooks         │
│ (--pre-write)     │ (gabo-pre-write.sh)       │ (gabo-pre-write.sh codex) │ edit and read: sends      │ write/edit/patch          │                     │
│                   │                           │                           │ gabo_facts (gabo.ts)      │ (gabo-stage-gate.js)      │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Pre-command hook  │ 🟢 PreToolUse Bash        │ 🟢 PreToolUse Bash        │ 🟢 tool_call bash JSON to │ 🟢 execute.before shell   │ 🔴 No hooks         │
│ (--pre-command)   │ (gabo-pre-command.sh)     │ (gabo-pre-command.sh      │ --pre-command (gabo.ts)   │ JSON to --pre-command     │                     │
│                   │                           │ codex)                    │                           │ (gabo-stage-gate.js)      │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Post-write hook   │ 🟢 PostToolUse Write|Edit │ 🟢 PostToolUse            │ 🟢 tool_result on write   │ 🟢 execute.after on       │ 🔴 No hooks         │
│ (gabo check)      │ (gabo-check.sh)           │ apply_patch               │ and edit: runs gabo check │ write, edit and patch:    │                     │
│                   │                           │ (gabo-check.sh codex)     │ once (gabo.ts)            │ runs gabo check once      │                     │
│                   │                           │                           │                           │ (gabo-stage-gate.js)      │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Coder vs main &   │ 🟡 Distinguishes          │ 🟡 Distinguishes          │ 🟡 No agent_id or ask     │ 🟡 Global sessionID for   │ 🔴 No hooks         │
│ ask (exit 3)      │ subagents via agent_id,   │ subagents via agent_id,   │ prompt in hook: applies   │ parent & child and no ask │                     │
│                   │ but ask blocks: hook      │ but ask blocks (JSON      │ coder rules to all calls  │ prompt: applies coder     │                     │
│                   │ cannot show interactive   │ deny): no hook prompt UI  │ and ask blocks            │ rules to all calls and    │                     │
│                   │ prompt                    │                           │                           │ ask blocks                │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Credential deny   │ 🟢 Read/Edit in           │ 🟡 gabo-credentials       │ 🟡 No native deny list.   │ 🟢 V2 deny rules          │ 🔴 Not written by   │
│ (init)            │ permissions.deny          │ profile (depth 5);        │ Hooks refuse read, write, │ (read/edit) in            │ gabo init           │
│                   │                           │ skipped if sandbox_mode   │ edit and bash on          │ permissions               │                     │
│                   │                           │ or another                │ credential paths          │                           │                     │
│                   │                           │ default_permissions       │ (credentials lock), not   │                           │                     │
│                   │                           │ exists                    │ process isolation         │                           │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Turn cap          │ 🟢 Native: maxTurns: in   │ 🟡 Advisory only in       │ 🟡 Advisory only in       │ 🟢 Native: steps: in      │ 🟡 Depends on       │
│ (max_coder_turns) │ gabo-coder.md             │ prompt: Codex TOML has no │ prompt: Pi/gentle-pi has  │ gabo-coder.md             │ whether engine has  │
│                   │ (--max-turns in evals)    │ native turn-limit key     │ no per-agent native       │                           │ native turn key     │
│                   │                           │                           │ turn-limit key            │                           │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Reviewer role     │ 🟢 Direct in isolated     │ 🟡 Requires one-time      │ 🟢 Direct in isolated     │ 🟡 Requires one-time      │ 🔴 No:              │
│ (runtimes.reviewe │ clone                     │ isolation test            │ clone (read/grep/find/ls  │ isolation test (opencode  │ runtimes.reviewer   │
│ r)                │                           │ (--ignore-user-config     │ only, no extensions or    │ run --standalone in empty │ accepts only the 4  │
│                   │                           │ --ignore-rules -s         │ skills)                   │ dir) to isolate PR        │ Full engines        │
│                   │                           │ read-only) to isolate PR  │                           │ .opencode/                │                     │
│                   │                           │ config/AGENTS.md          │                           │                           │                     │
├───────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼───────────────────────────┼─────────────────────┤
│ Direct sessions   │ 🟢 Opens Orca terminal    │ 🔴 Refusal kept: probe    │ 🟢 Opens Orca terminal    │ 🔴 Refusal kept: reply    │ 🔴 Not supported    │
│ (Orca)            │ with claude               │ passed 5 of 5 steps, but  │ with pi (+                │ step failed, expired API  │                     │
│                   │                           │ D4 needs both engines     │ session_worktree_register │ key (T9, T10)             │                     │
│                   │                           │ (T9, T10)                 │ )                         │                           │                     │
└───────────────────┴───────────────────────────┴───────────────────────────┴───────────────────────────┴───────────────────────────┴─────────────────────┘
```

---

## Improvement Roadmap

### Track 1 — `gabo`-owned gaps (implementable without upstream harness changes)

1. **Add post-write `gabo check` hook in Pi and OpenCode**
   - **Status:** Done for Pi (#1095, `tool_result`) and OpenCode (#1099, `execute.after`, patch deletions included). Works now. A check that fails or cannot run is reported to the agent; the write is not undone.
   - **Current gap:** `PostToolUse` runs `gabo check` on gabo paths only in Claude Code (`plugins/claude-code/scripts/gabo-check.sh`) and Codex (`plugins/codex/scripts/gabo-check.sh`).
   - **Action:**
     - In `packages/pi/extensions/gabo.ts`, listen to `tool_result` for `write`/`edit` targeting gabo paths (`gabo.yaml`, `.gabo/*`, `.pi/agents/*`, `.agents/skills/*`, `docs/product/*`) and run `gabo check`, surfacing failures via notification/message.
     - In `apps/cli/internal/skills/gabo-runtime-opencode/plugins/gabo-stage-gate.js`, register `execute.after` for `write`/`edit`/`patch` on gabo paths and run `gabo check` (returning/appending diagnostic context on non-zero exit).

2. **Add `codex` and `opencode` support to `gabo-direct-sessions-orca` (`open session`)**
   - **Status:** Probe done (#1100, `findings.md`, Direct sessions probe): codex passes all five steps; opencode fails the reply step (expired API key). The refusal is kept for both (#1102, D4). Pending: a new opencode probe once its key is renewed, which is the owner's decision.
   - **Current gap:** `send message` and `read state` already work on any Orca terminal, but `open session` in `apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md` only permits `claude` and `pi` and refuses `codex` and `opencode`.
   - **Action:** Define and probe the interactive TUI launch commands (`codex`, `opencode`) for `orca terminal create --command`, verify `tui-idle` readiness and brief submission (`orca terminal send`), and remove the `codex`/`opencode` refusal in `gabo-direct-sessions-orca`.

3. **Enforce credential protection in Pi via `@gabo-ai/pi` + `LockCredentials`**
   - **Status:** Done through hooks (#1093, #1094, #1097, #1098, #1101): the `credentials` lock refuses Pi `read`, `write`, `edit` and `bash` on credential paths. Works now. Pending: it covers the hooked tools and literal credential paths only, not shell indirection and not process isolation.
   - **Current gap:** Pi has no native deny-list config in `.pi/settings.json`, so `gabo init` reports `not run` (`apps/cli/internal/engineconfig/pi.go`).
   - **Action:** Extend `packages/pi/extensions/gabo.ts` to intercept `read` (in addition to `write`, `edit`, `bash`) and enforce `config.LockCredentials` inside `gabo check --pre-write` / `--pre-command` against credential paths (`**/.env`, `**/.env.*`, `**/*.pem`, `**/*.key`, `**/secrets/**`, `~/.ssh/**`, `~/.aws/credentials`, `~/.config/gh/hosts.yml`, `~/Library/Keychains/**`, `~/.credentials/**`).

4. **Update `docs/compatibility.md` from `0.2.10` to `0.6.0`**
   - **Status:** Done by the docs change of intent 0038 T12: `docs/compatibility.md` states 0.8.0, `--pre-command`, the five locks and the current parity, and this roadmap sits under `docs/`.
   - **Current gap:** `docs/compatibility.md` still shows `0.2.10` and omits `--pre-command`, the five deterministic locks (`shell_guard`, `release_gate`, `human_only_paths`, `credentials`, `test_files`), and current Pi/OpenCode behavior.
   - **Action:** Sync `docs/compatibility.md` with current behavior and link to this parity matrix.

---

### Track 2 — Per-harness parity improvements (closing 🟡 cells)

1. **OpenCode — Subagent vs main-session identity in `execute.before`**
   - **Status:** Not feasible on OpenCode v2.4.5 (`findings.md`, Track 2 finding 1): `agent` and `sessionID` do not tell a main session from a coder for both kinds of call, and `agent_id` is absent. Pending: a parent-session signal has to be designed first.
   - **Limitation:** `gabo-stage-gate.js` does not forward an `agent_id`, because OpenCode shares `sessionID` between parent and subagents, causing `CoderSession` (`apps/cli/internal/slices/check/shellcall.go`) to treat main-session calls as coder calls.
   - **Improvement:** Probe whether `event.agent` in OpenCode `execute.before` reliably distinguishes `gabo-assistant` from `gabo-coder` (and other subagents); if verified, pass `agent_id` when `event.agent` is not `gabo-assistant`.

2. **Codex — Deterministic tool restrictions & turn limits**
   - **Status:** Not verified on codex-cli 0.174.0 (`findings.md`, Track 2 finding 2): the binary and the protocol schema show no per-role tool or turn-limit key, and no role-restricted run was made. Pending: such a run.
   - **Limitation:** `.codex/agents/<id>.toml` has no tool allowlist and no turn-limit key; both remain advisory in `developer_instructions`.
   - **Improvement:** Enforce per-role tool restrictions in `plugins/codex` hooks using `agent_id` / role mapping (e.g., blocking write/patch tools for `gabo-plan-reviewer`), and consider external turn/iteration counting in `gabo-eval-runner` for headless Codex runs.

3. **Pi — `--print` mode detection and subagent attribution**
   - **Status:** Detection feasible on Pi 1.8.0: `ctx.mode === "print"` in an extension (`findings.md`, finding 3). Subagent attribution not verified: `parentSession` is the untested candidate. Pending.
   - **Limitation:** Pi sessions cannot read whether they were launched with `--print` (#585), forcing `gabo-assistant` to emit a warning before every wave; `gabo.ts` also does not distinguish subagent vs parent `tool_call` events.
   - **Improvement:** Expose launch-mode and subagent-attribution metadata via Pi/gentle-pi extension context so `gabo-assistant` only refuses true `--print` sessions and `gabo.ts` distinguishes main vs coder calls.

4. **Claude Code & Codex (and Pi/OpenCode) — Native `ask` prompt handling (exit `3`)**
   - **Status:** Claude Code: `permissionDecision: "ask"` is feasible (a real prompt in manual mode; declining stops the call). Exit 3 is not feasible there (a non-blocking hook error; the prompt is the native one). Codex 0.174.0: not verified, because its hook waits for review first (`findings.md`, finding 4). Pending.
   - **Limitation:** `gabo-hook-filter.sh`, `gabo.ts`, and `gabo-stage-gate.js` currently convert exit `3` (`ask`) into a hard block because hook relays do not trigger an interactive user prompt.
   - **Improvement:** Where the harness hook protocol supports returning an `ask` / confirmation decision (e.g., Claude Code/Codex `PreToolUse` permission decision `ask`), forward exit `3` as an interactive prompt in `manual` mode rather than blocking unconditionally.

5. **Flexible tier — Promotion path**
   - **Limitation:** Flexible-tier engines remain without hooks or `runtimes.reviewer` support.
   - **Improvement:** Keep `gabo-runtime-builder` as the discovery/onboarding path; when a flexible engine becomes strategic, promote it to Full tier by adding its `engineconfig` rule, hook adapter, and `gabo-reviewer` isolation profile.