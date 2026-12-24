# Engine conformance probes (intent 0047, T21)

Record of `gabo engines probe` (S14, D12) run on the build host for T21 (#1487). Each line says what really ran. Nothing here is an invented result.

## Run setup

- Binary: `gabo` built from the T21 worktree (`go -C apps/cli build ./cmd/gabo`) into `/tmp/opencode/t021/gabo`. The installed `gabo` was not replaced and no update was run.
- Project: scratch project `/tmp/opencode/t021/project` (not a real checkout). The probe wrote `.gabo/engines.probe.json` there only; that file is not committed.
- Scratch agents: the probe writes them under the user's home (`~/.local/share/gabo/probe/<engine>`), as S14 specifies. No user engine config was edited.
- Command: `gabo engines probe --engine <engine>`, one engine per run.
- Checks: (a) symlinked_agent, (b) no_model_inherits, (c) launch_model_channel, (d) pointer_canary.

## Results per engine

| engine | version | (a) symlinked_agent | (b) no_model_inherits | (c) launch_model_channel | (d) pointer_canary | ran? |
|---|---|---|---|---|---|---|
| Claude Code | 2.1.354 | pass | pass | pass | pass | yes, live (session `sonnet`/`haiku` as the probe asks) |
| OpenCode | 2.6.6 | pass | pass | pass | pass | yes, live, on the build with the driver fix of this PR; rerun once more after the wait change |
| Pi | 1.10.0 | pass | pass | not run: the session did not launch the agent | pass | yes, live, rerun by the wave assistant after the owner renewed the Pi login |
| Codex | 0.180.0 | fail | pass | pass | not run: the Codex sandbox cannot start on this host | yes, live, on the trusted scratch folder (the owner trusted it); Codex moved from 0.174.0 to 0.180.0 |

The Pi row is the rerun recorded in `/tmp/opencode/t021/project/.gabo/engines.probe.json`, attributed to the wave assistant. The earlier Pi run (before the login was renewed) failed with `OAuth refresh failed for openai`.

## OpenCode: the first run failed on the driver, not on OpenCode

The first live run (before the fix in this PR) reported every OpenCode check as `not run`, with the reasons "the agent returned no text" and "the engine did not report the model". The real output of OpenCode 2.6.6 showed the driver read the wrong places:

- The child session ID of a subagent is at `state.metadata.metadata.sessionID`; the driver read `state.metadata.sessionID`, so no child was ever read.
- `session.get` carries no `model`. The model is on each assistant message as `model: {id, providerID}`.
- A background subagent can still be running when `opencode run` exits. The driver now waits for it once with OpenCode's blocking wait, `experimental.session.wait` (`POST /api/experimental/session/{sessionID}/wait`, which returns at once when the session is idle), bounded by a 3-minute timeout, and then reads the child's messages once. A failed or timed-out wait is `not run` with its reason. **The endpoint is experimental** in OpenCode 2.6.6; it may change in a later OpenCode version, and the probe must then be updated.
- `session.message.list` returns newest first, in pages (`limit`, `cursor`, `cursor.next`); the driver follows the cursor.

The OpenCode probe then ran live against the same scratch project and passed all four checks, first before and then after the switch to the single wait call.

## Pi: the launch check (c) cause

Pi's (c) check reads `not run: the session did not launch the agent`. The wave assistant investigated it with one bounded live diagnostic run: the second session of the probe's shape, with the per-launch model asked for.

- The session ran on the Pi profile's default model. Its answer, verbatim in substance: the `subagent_run` tool "does not expose a `model` parameter", so it did not launch the agent.
- The installed gentle-pi package confirms it: the `subagent_run` schema (`extensions/gentle-agents.ts`, around line 3467) declares `agent`, `task`, `label`, `context`, `work`, `workspace_root`, `repository_root` and `mode`, and no `model`.

Cause: **verified**, and it is not a driver defect. Pi's `subagent_run` has no per-launch model parameter in the installed gentle-pi package, so the per-launch model channel (c) does not exist for Pi's subagents. The driver correctly reports that no launch happened; the reason text is generic. The driver was not changed for this.

Consequence for the spec: S8 says that where a probe shows no per-launch channel for subagents, the renderer writes the resolved team model into the engine's native key. On Pi that applies, according to this evidence. I did not decide it here; this is a finding for the owner and for T10.

## Consequences for the spec

- S8 (per-launch channel for OpenCode inside the Task tool): (c) is `pass` on OpenCode 2.6.6, so the per-launch model channel exists for subagents. T10 can take that branch for OpenCode. This is a finding, not an edit of the spec.
- S8 for Pi: (c) has no channel (see above); the native-key fallback is the candidate, not decided here.
- D12 / S3 (pointer or inline): (d) is `pass` on Claude Code, OpenCode and Pi, so the pointer applies there. Codex (d) is `not run` on this host (the sandbox cannot start), so Codex's pointer or inline mode is undecided by this probe.

## Codex 0.180.0: the probe's own result

The owner trusted the scratch folder; the wave assistant ran the probe once, live, with the rebuilt binary. Codex moved from 0.174.0 (the earlier run, which could not run until trusted) to 0.180.0.

- symlinked_agent: fail. Codex answered `agent type is currently not available` for the symlinked agent file only; the three plain files loaded (no_model_inherits and launch_model_channel passed on the same run). Code check: gabo writes Codex agent files as regular files (the Codex renderer in `agentsbuild/adapters/codex.go`, and the links step: agent files are rendered, never linked). This check is read only by `gabo status` (`status/usecase.go`); it does not change any rendered file. A real fail, recorded as such.
- pointer_canary: not run, `the Codex sandbox cannot start on this host`. The pointer child ran its read in the read-only sandbox; the sandbox could not start on this host (bwrap: no permissions to create a new namespace), and the escalation was rejected. The probe no longer counts that as a failed read: the rule matches only that bwrap output, only when the child's answer and its tool output hold no canary. A child that read the canary and answered wrong is still `fail` (a test covers it). The probe keeps its read-only sandbox; it does not switch to a full-access sandbox.

Consequence: `agents build` renders the pointer, not the inline form, only when pointer_canary is `fail`; `not run` keeps the pointer. Codex's pointer is therefore not yet confirmed by the probe on this host.

## Codex: assistant's manual run (not the probe)

Separate from the probe result above, the wave assistant ran one agent in the same scratch folder with the sandbox set to full access (`--sandbox danger-full-access`). That child read `.gabo/agents/gabo-probe-pointer.md` and returned the exact canary phrase. This shows the pointer works on this host when the sandbox is not used. It is a manual run; it is not a probe check and does not change the pointer_canary result.

## Wave-task-per-role evidence (S17)

- Not run. T21 ran no wave task on any engine in this record, so no wave evidence is cited.

## Owner steps

1. Codex: decide the symlinked_agent fail (a real finding: Codex refuses the symlinked agent file only) and how the host's sandbox limit affects pointer_canary. The probe's read-only sandbox stays.
2. Pi (c): decide whether Pi's subagents get the native-key model fallback (S8), since gentle-pi's `subagent_run` takes no `model`.
3. Decide whether `.gabo/engines.probe.json` is committed team data (intent question 1). It was not committed by this task.

## Part B: upgrade record per engine and version (S27, question 20)

Live record, run from a main session of each engine by the owner, or by the assistant at the owner's request (spec 1.3). A row the assistant ran holds `pass` only after the owner confirmed it. The release workflow reads this table: a release of version V is published only when each of the four engines has a row with V and `pass` in its result column (question 20: this blocks a release).

### Steps (per engine)

Use a scratch copy of the previous release's fixture, so no real project is touched. Use the candidate release binary built from the commit being released, with its version set to V.

1. Build the candidate binary into a scratch directory: `go -C apps/cli build -ldflags "-X main.buildVersion=V" -o <scratch>/gabo ./cmd/gabo`.
2. Copy the fixture into a scratch project and make it a git repository: `cp -a apps/cli/testdata/upgrade/v0.22.2 <scratch>/project`, then `git -C <scratch>/project init`. Three files of the fixture carry a `.fixture` suffix; remove it before the next step: `find <scratch>/project -name '*.fixture' -exec sh -c 'mv "$1" "${1%.fixture}"' _ {} \;`. Use a fresh copy for each engine.
3. Open a main session of the engine in that scratch project, with the engine's gabo guard on (the hook installed and trusted, not a coder session).
4. Run `<scratch>/gabo init` from that session. Expected: exit 1, and every agent file named as built before agents.lock and left unchanged. The catalog, the engine settings and the version stamp are updated in this run.
5. Run `<scratch>/gabo init --replace-prelock` from the same session. Expected: exit 0.
6. Run `<scratch>/gabo status`. Expected: exit 0 and no line with ✗.
7. Check that the guard let the step 4 and step 5 commands run from the main session. Record `fail` if the guard blocked either one. The guard may be a local copy of the unpublished package, byte-identical to it; the row says so (spec 1.3).
8. Fill the row for the engine: the version V, the date, who ran it and who confirmed it, the result of each step, and `pass` or `fail` in the result column. Record only what you saw; a step you did not run is `not run` with its reason.

### Record

| engine | version | date | run by | confirmed by | guard let the commands run (step 7) | first init: pre-lock named, exit 1 (step 4) | replace run: exit 0 (step 5) | status: exit 0 (step 6) | result |
|---|---|---|---|---|---|---|---|---|---|
| Claude Code | 0.30.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; Claude Code 2.1.354, plugin 0.30.0 from the repository | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| OpenCode | 0.30.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; OpenCode 2.6.6, local copy of the 0.30.0 plugin | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Pi | 0.30.0 | 2026-12-24 | owner | owner | yes; Pi 1.10.0, `@gabo-ai/pi@0.22.2` | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Codex | 0.30.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; Codex 0.180.0, plugin 0.22.2, session without the Codex sandbox | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Claude Code | 0.32.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; Claude Code 2.1.354, plugin 0.32.0 from the repository | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| OpenCode | 0.32.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; OpenCode 2.6.6, local copy of the 0.32.0 plugin | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Pi | 0.32.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; Pi 1.10.0, `@gabo-ai/pi@0.22.2` | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Codex | 0.32.0 | 2026-12-24 | assistant, at the owner's request | owner | yes; Codex 0.180.0, plugin 0.30.0, session without the Codex sandbox | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Claude Code | 0.32.2 | 2026-12-24 | assistant, at the owner's request | owner | yes; Claude Code 2.1.354, plugin 0.32.2 from the repository | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| OpenCode | 0.32.2 | 2026-12-24 | assistant, at the owner's request | owner | yes; OpenCode 2.6.6, local copy of the 0.32.2 plugin | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Pi | 0.32.2 | 2026-12-24 | assistant, at the owner's request | owner | yes; Pi 1.10.0, `@gabo-ai/pi@0.22.2` | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Codex | 0.32.2 | 2026-12-24 | assistant, at the owner's request | owner | yes; Codex 0.180.0, plugin 0.30.0, session without the Codex sandbox | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |

### Notes on the 0.30.0 record

- **Candidate.** Built from `948e5e20` with `-X main.buildVersion=0.30.0`; `gabo version` prints 0.30.0.
- **Guard.** The hook of every session called the candidate itself, through a recording `gabo` first on PATH. Each session has at least three `gabo check --pre-command` calls of 0.30.0, all with exit 0. The hook's own version is in the row.
- **OpenCode copy.** Byte-identical to `packages/opencode/gabo-stage-gate.js` of the release. `gabo init` writes `@gabo-ai/opencode@0.30.0` into the project, so OpenCode has no gabo guard until that package is on npm. Step 3a of the release script (now `scripts/release/publish-0.32.2.sh`) publishes it and checks the published package before the CLI tag.
- **Codex sandbox.** Codex ran with `--sandbox danger-full-access` in the scratch project, because its sandbox cannot start on this host.
- **Earlier runs, not counted.** On 2026-12-23 the owner ran the steps on the four engines, also with exits 1, 0, 0. Those guards called gabo 0.22.99 instead of the candidate, and in the first Pi and OpenCode runs the guard was not loaded for every command. On 2026-12-24 the first Codex and OpenCode sessions stopped before any command ran: the Codex sandbox did not start, and OpenCode sent the message before its project agent was loaded.

### Notes on the 0.32.0 record

- **Candidate.** Built from `16bf25a3` with `-X main.buildVersion=0.32.0`; `gabo version` prints 0.32.0. As for 0.30.0, a recording `gabo` first on PATH was the candidate, and each session has at least three `gabo check --pre-command` calls of 0.32.0, all with exit 0.
- **Confirmation.** The owner saw the result of the four engines in one table and confirmed them on 2026-12-24.
- **OpenCode copy.** `gabo-stage-gate.js` is byte-identical to `packages/opencode/gabo-stage-gate.js` of the release. The `package.json` beside it is a short one with `exports`, because OpenCode 2.6.6 did not load the folder with the package's own file, which has `main`. The published package is checked after the npm publish and before the CLI tag.
- **Codex hooks.** Codex asked for trust in the three hooks of the gabo plugin 0.30.0 before it ran them. The owner approved it, and the assistant selected "Trust all and continue". Without that trust, no guard call is recorded.
- **Earlier runs, not counted.** Two OpenCode runs did not load the local copy, and one Codex run had its hooks not trusted. Their exits were also 1, 0, 0.
- **From 0.30.0.** The steps above start from the 0.22.2 fixture. The assistant also upgraded a scratch project from 0.30.0 by hand, outside an engine: `gabo init` exit 0, `gabo status` exit 0 and no ✗.

### Notes on the 0.32.2 record

- **Candidate.** Built from `6f4ad57d` with `-X main.buildVersion=0.32.2`; `gabo version` prints 0.32.2. As before, a recording `gabo` first on PATH was the candidate, and each session has at least three `gabo check --pre-command` calls of 0.32.2, all with exit 0.
- **Confirmation.** The assistant showed the owner the result of the four engines in one table and asked for confirmation. The owner answered on 2026-12-24 with the order to open the release PR ("abre el pr para esta versioon a main"; English: "open the PR for this version to main"). The assistant records that order as the confirmation.
- **Guards.** The plugin and package files are those of 0.32.0 except their version numbers and the README of the OpenCode package. The OpenCode copy is byte-identical to `packages/opencode/gabo-stage-gate.js`, with the short `package.json` of the 0.32.0 record.
- **Not run.** The upgrade from a 0.32.0 project was not run before the release.

### Channel of the session-start notice (S31)

| engine | channel | seen on 2026-12-24 |
|---|---|---|
| Claude Code | `SessionStart` hook of the gabo plugin | yes, in a headless session: the hook gave the line to the session |
| Pi | gabo extension, through the `session_start` facts | the 0.32.0 binary gives the line for those facts; the line on the Pi screen was not checked |
| OpenCode | first step of `gabo-assistant` | yes, the session ran `gabo check --session-start` by itself; the versions were already equal, so it printed nothing |
| Codex | `SessionStart` hook of the gabo plugin | not run: the installed plugin is 0.30.0, which has no such hook. The hook script passes its tests |
