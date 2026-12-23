# Engine conformance probes (intent 0047, T21)

Record of `gabo engines probe` (S14, D12) run on the build host for T21 (#1487). Each line says what really ran. Nothing here is an invented result.

## Run setup

- Binary: `gabo` built from the T21 worktree (`go -C apps/cli build ./cmd/gabo`) into `/tmp/opencode/t021/gabo`. The installed `gabo` was not replaced and no update was run.
- Project: scratch project `/tmp/opencode/t021/project` (not a real checkout). The probe wrote `.gabo/engines.probe.json` there only.
- Scratch agents: the probe writes them under the user's home (`~/.local/share/gabo/probe/<engine>`), as S14 specifies. No user engine config was edited.
- Command: `gabo engines probe --engine <engine>`, one engine per run, so each engine has its own output.
- Checks: (a) symlinked_agent, (b) no_model_inherits, (c) launch_model_channel, (d) pointer_canary.

## Results per engine

| engine | version | (a) symlinked_agent | (b) no_model_inherits | (c) launch_model_channel | (d) pointer_canary | ran? |
|---|---|---|---|---|---|---|
| Claude Code | 2.1.354 | pass | pass | pass | pass | yes, live (models `haiku` session, `sonnet` alternate) |
| OpenCode | 2.6.6 | not run: the agent returned no text | not run: the engine did not report the model | not run: the engine did not report the model | not run: the agent returned no text | yes, live; every check not run |
| Pi | 1.10.0 | not run: the session did not launch the agent | not run: the session did not launch the agent | not run: the session did not launch the agent | not run: the session did not launch the agent | yes, live; every check not run |
| Codex | 0.174.0 | not run: trust /data/home/.local/share/gabo/probe/codex first | same | same | same | no. Pending the owner's trust step (see below) |

## Causes not verified

- OpenCode: the probe's own output gives only the reasons in the table. The cause is **not verified**. It was not attributed to the OpenCode Go quota or the Anthropic key without evidence. A minimal call was not made, to keep live model calls to the minimum.
- Pi: the session ran, but the probe reports that the session did not launch the probe agents. The cause is **not verified**.

## Consequences for the spec

- S8 (per-launch channel for OpenCode inside the Task tool, decided by the probe) is **undecided**: OpenCode's (c) is not run. T10 cannot take that branch from this probe.
- D12 / S3 (pointer or inline): Claude Code's (d) is `pass`, so the pointer applies there. OpenCode, Pi and Codex have no (d) result, so the inline fallback cannot be decided for them from this record.
- Pi's (a)-(d) are all not run, so the Pi file route is not confirmed by this probe.

## Codex: pending owner step

The probe prints this exact line on an untrusted scratch project (exit 0):

```
codex: not run: trust /data/home/.local/share/gabo/probe/codex first
```

The owner's step is to trust that path in the owner's Codex configuration, then rerun the probe for Codex. gabo does not edit the Codex config. Codex stays pending until that rerun records a result here.

## Wave-task-per-role evidence (S17)

- Not run. The S17 evidence needs one wave task per role per engine on the rendered files. T21 did not run any wave task in this session, so no record is cited.

## Owner steps

1. Codex: trust `/data/home/.local/share/gabo/probe/codex` in your Codex configuration (the trust step the probe printed).
2. Run `gabo engines probe --engine codex` from the scratch project again, then record the four checks here.
3. OpenCode: check the cause of the `not run` results (a minimal call, after the OpenCode quota or key issue is resolved), then rerun `gabo engines probe --engine opencode` and update this file.
4. Pi: check why the probe agents were not launched, then rerun `gabo engines probe --engine pi`.
5. Decide whether `.gabo/engines.probe.json` is committed team data (intent question 1). It was not committed by this task.
