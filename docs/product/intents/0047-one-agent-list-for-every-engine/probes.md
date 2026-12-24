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

Owner record, run by the owner from a main session of each engine. No agent fills this table; the 0.30.0 rows have one exception, approved by the owner and described in the notes below. The release workflow reads this table: a release of version V is published only when each of the four engines has a row with V and `pass` in its result column (question 20: this blocks a release).

### Steps (per engine)

Use a scratch copy of the previous release's fixture, so no real project is touched. Use the candidate release binary built from the commit being released, with its version set to V.

1. Build the candidate binary into a scratch directory: `go -C apps/cli build -ldflags "-X main.buildVersion=V" -o <scratch>/gabo ./cmd/gabo`.
2. Copy the fixture into a scratch project and make it a git repository: `cp -a apps/cli/testdata/upgrade/v0.22.2 <scratch>/project`, then `git -C <scratch>/project init`. Three files of the fixture carry a `.fixture` suffix; remove it before the next step: `find <scratch>/project -name '*.fixture' -exec sh -c 'mv "$1" "${1%.fixture}"' _ {} \;`. Use a fresh copy for each engine.
3. Open a main session of the engine in that scratch project, with the engine's gabo guard on (the hook installed and trusted, not a coder session).
4. Run `<scratch>/gabo init` from that session. Expected: exit 1, and every agent file named as built before agents.lock and left unchanged. The catalog, the engine settings and the version stamp are updated in this run.
5. Run `<scratch>/gabo init --replace-prelock` from the same session. Expected: exit 0.
6. Run `<scratch>/gabo status`. Expected: exit 0 and no line with ✗.
7. Check that the guard let the step 4 and step 5 commands run from the main session. Record `fail` if the guard blocked either one.
8. Fill the row for the engine: the version V, the date, your name in the recorder column, the result of each step, and `pass` or `fail` in the result column. Record only what you saw; a step you did not run is `not run` with its reason.

### Record

| engine | version | date | recorder | guard let the commands run (step 7) | first init: pre-lock named, exit 1 (step 4) | replace run: exit 0 (step 5) | status: exit 0 (step 6) | result |
|---|---|---|---|---|---|---|---|---|
| Claude Code | 0.30.0 | 2026-12-24 | owner | yes (Claude Code 2.1.354) | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| OpenCode | 0.30.0 | 2026-12-24 | owner | yes (OpenCode 2.6.6) | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Pi | 0.30.0 | 2026-12-24 | owner | yes (Pi 1.10.0) | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |
| Codex | 0.30.0 | 2026-12-24 | owner | yes (Codex 0.180.0) | yes, 42 files named, exit 1 | yes, exit 0 | yes, exit 0, no ✗ | pass |

### Notes on the 0.30.0 record

- **Who ran it.** The owner ran Pi and gave its result. For Codex, OpenCode and Claude Code, the owner asked the wave assistant to operate the owner's terminal. The assistant opened a main session of each engine there, sent the three commands, showed the results to the owner, and wrote the rows after the owner confirmed `pass` for the three. This exception is for 0.30.0 only; S27 and T33 do not change.
- **Candidate.** Built from `948e5e20` with `-X main.buildVersion=0.30.0`; `gabo version` prints 0.30.0.
- **Guard on.** The guard of each session called the candidate itself, through a recording `gabo` first on PATH. Each session has at least three `gabo check --pre-command` calls of 0.30.0, all with exit 0.
- **Guard hook.** Claude Code: the 0.30.0 plugin, loaded with `--plugin-dir`. OpenCode: a local copy of the 0.30.0 plugin, loaded for the session, because the package was not on npm yet. Pi: `@gabo-ai/pi@0.22.2`. Codex: the installed 0.22.2 plugin.
- **Codex sandbox.** Codex ran with `--sandbox danger-full-access` in the scratch project, because its sandbox cannot start on this host.
- **Earlier runs, not counted.** On 2026-12-23 the owner ran the steps on the four engines, also with exits 1, 0, 0. Those guards called gabo 0.22.99 instead of the candidate, and in the first Pi and OpenCode runs the guard was not loaded for every command. On 2026-12-24 the first Codex and OpenCode sessions stopped before any command ran: the Codex sandbox did not start, and OpenCode sent the message before its project agent was loaded.
- **Finding.** `gabo init` writes `@gabo-ai/opencode@0.30.0` into the project, so OpenCode has no gabo guard until that package is on npm. Step 3a of `scripts/release/publish-0.30.0.sh` already publishes the package before the CLI tag.
