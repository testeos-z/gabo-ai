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
| OpenCode | 2.6.6 | pass | pass | pass | pass | yes, live, on the build with the driver fix of this PR (see below) |
| Pi | 1.10.0 | not run: the session did not launch the agent | same | same | same | yes, live, failed before any launch (see Causes) |
| Codex | 0.174.0 | not run: trust /data/home/.local/share/gabo/probe/codex first | same | same | same | no. Pending the owner's trust step |

## OpenCode: first run failed on the driver, not on OpenCode

The first live run (before the fix in this PR) reported every OpenCode check as `not run`, with the reasons "the agent returned no text" and "the engine did not report the model". The real output of OpenCode 2.6.6 showed the driver read the wrong places:

- The child session ID of a subagent is at `state.metadata.metadata.sessionID`; the driver read `state.metadata.sessionID`, so no child was ever read.
- `session.get` carries no `model`. The model is on each assistant message as `model: {id, providerID}`.
- A background subagent can still be running when `opencode run` exits. Its newest message is `idle` once it has finished, so the driver now waits for that, for at most 3 minutes, before it reads the child.
- `session.message.list` returns newest first, in pages (`limit`, `cursor`, `cursor.next`); the driver now follows the cursor.

After the fix, the OpenCode probe ran live against the same scratch project and passed all four checks. The session records of that run show the expected models: the probe's session and inherit child on the session model, and the per-launch child on the other model.

## Causes of the `not run` results

- **Pi:** cause verified by the wave assistant with a real call: `OAuth refresh failed for openai`. The owner must log in to Pi again; the probe cannot launch an agent until then. Pi stays `not run` in this record until a rerun after that login.
- **OpenCode, first run:** cause verified: the driver defect described above. Not a quota or key issue in this run. (The earlier wave note about the OpenCode Go quota and an invalid Anthropic key was not needed to explain these results.)

## Consequences for the spec

- S8 (per-launch channel for OpenCode inside the Task tool): (c) is `pass` on OpenCode 2.6.6, so the per-launch model channel exists for subagents. T10 can take that branch for OpenCode. This is a finding, not an edit of the spec.
- D12 / S3 (pointer or inline): OpenCode (d) is `pass`, so the pointer applies there. Claude Code (d) is `pass`. Pi and Codex have no (d) result yet, so their pointer or inline mode is undecided.

## Codex: pending owner step

The probe prints this exact line on an untrusted scratch project (exit 0):

```
codex: not run: trust /data/home/.local/share/gabo/probe/codex first
```

The owner's step is to trust that path in the owner's Codex configuration, then rerun `gabo engines probe --engine codex`. gabo does not edit the Codex config. Codex stays pending until that rerun records a result here.

## Wave-task-per-role evidence (S17)

- Not run. T21 ran no wave task on any engine in this record, so no wave evidence is cited.

## Owner steps

1. Pi: log in to Pi again (the probe reported `OAuth refresh failed for openai`), then rerun `gabo engines probe --engine pi`.
2. Codex: trust `/data/home/.local/share/gabo/probe/codex` in your Codex configuration, then rerun `gabo engines probe --engine codex` and record the four checks here.
3. Decide whether `.gabo/engines.probe.json` is committed team data (intent question 1). It was not committed by this task.
