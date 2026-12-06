# Findings 0038 Harness parity for the Full-tier engines

Records written by the probe tasks of intent 0038 (S8, S11). Each section names the engine version, the command run and the observed output.

## OpenCode execute.after contract

Task T7, issue #1087. Probed 2026-12-06.

Engine: OpenCode v2.4.5 (`opencode --version` prints `opencode v2.4.5`). On PATH, `opencode` is the managed launcher `/home/snor/.gentle-ai/bin/opencode`, which execs `/home/snor/.bun/bin/opencode`, a link to the `@opencode/cli` 2.4.5 package (`bin/opencode.exe`).

### Method

- Isolated project: a fresh temporary directory with `git init`, outside the worktree.
- Probe plugin `.opencode/plugins/probe-execute-after.js` in that project. Its `execute.after` hook appends each event (keys, `tool`, `status`, `input`, `result`, `error`) to a log file. In one run it also appended a marker to the result, to test what the model receives.
- Model: a local OpenAI-compatible stub on 127.0.0.1 with a fixed script of tool calls. It logs the tool messages each request carries. The configured hosted providers could not answer (Bedrock: `Invalid API Key format`; opencode: `This API key has expired`), so the stub was the only model. The tool pipeline, the hook and the message path are the engine's own; the model's choices are scripted, not a real model's.
- Command: `opencode run --standalone --auto --format json --model <provider/model> "Run the planned steps."` inside the project. Every run exited 0.

### Signature

Read from the engine binary with `grep -a -o -E ".{0,400}execute\.after.{0,400}"`. The trigger passes the hook one object: `{tool, info, codemode, sessionID, agent, messageID, id, input, status, result}`, with `status: "completed"` and `result: {output, content, metadata}`. With `status: "error"` it carries `error` instead of `result`. The hook is registered as `ctx.tool.hook("execute.after", async (event) => ...)`, the same shape as the existing `execute.before` hook in `gabo-stage-gate.js`. The probe saw these keys: `["tool","info","codemode","sessionID","agent","messageID","id","input","status","result"]` for a completed call and `[..., "status","error"]` for a failed one.

### Path field per tool (observed)

| tool | path field | observed input |
|---|---|---|
| `write` | `input.path` | `{"path":"b.txt","content":"two\n"}` |
| `edit` | `input.path` | `{"path":"a.txt","oldString":"seed","newString":"uno"}` |
| `patch` | `input.patchText` (one call, several files) | `{"patchText":"*** Begin Patch\n*** Add File: b.txt\n+two\n*** Update File: a.txt\n@@\n-seed\n+uno\n*** End Patch"}` |

- `write` and `edit` carry no `filePath` in v2.4.5. The existing plugin reads `path ?? filePath`, so it covers the v2 field.
- `patch` names every touched file in its header lines (`*** Add File:`, `*** Update File:`, `*** Move to:`). One `patch` call fires one `execute.after` event. On success `result.metadata.files[].file` also lists the changed files.
- `result.output` of a `patch` is an object (`{}`), not a string.
- The path fields exist for all three tools, so D2 is satisfied and T8 is not blocked.

### Failed call (observed)

A failed call arrives with `status: "error"`, `result: null` and an `error` value:

- `edit` on a missing file: `{"tool":"edit","status":"error","input":{"path":"missing.txt","oldString":"x","newString":"y"},"result":null,"error":"File not found: missing.txt"}`
- `patch` on a missing file: `{"tool":"patch","status":"error",...,"error":"patch verification failed: Failed to read file to update <project>/missing.txt: file does not exist"}`

The model receives the failure as a tool message: `{"error":{"type":"tool.execution","message":"File not found: missing.txt"},"content":[]}`. A hook that handles successful calls only must filter on `status === "completed"`.

### Returned message to the agent (observed)

The model's tool message is built from `result.content` (its text items). `result.output` reaches the model only when there is no content; the engine builds the message with `lk(result.content, result.output)`, read from the binary.

- Output-only change: the hook set `result.output` to add a marker. The stub received `"Wrote file successfully: b.txt"` with no marker.
- Content change: the hook appended a text item with the marker to `result.content`. The stub received `"Created file successfully: b.txt\nPROBE-MARK-7f3a"` and `"Edited a.txt (1 replacement)\nPROBE-MARK-7f3a"`; for a `patch`, `"Success. Updated the following files:\nA b.txt\nM a.txt\nPROBE-MARK-7f3a"`.

So a hook that adds a diagnostic for the agent must append a text item to `result.content`, not `result.output`.

### Runs

- Run A, tools `write` and `edit`, output-only marker: stub received `"Wrote file successfully: b.txt"` (no marker).
- Run B, tools `write` and `edit`, content marker. Probe log in order:

`~
{"tool":"write","status":"completed","input":{"path":"b.txt","content":"two\n"},"result":{"output":"Created file successfully: b.txt","content":[{"type":"text","text":"Created file successfully: b.txt"}]}}
{"tool":"edit","status":"completed","input":{"path":"a.txt","oldString":"seed","newString":"uno"},"result":{"output":"Edited a.txt (1 replacement)","content":[{"type":"text","text":"Edited a.txt (1 replacement)"}],"metadata":{"files":[{"file":"a.txt","status":"modified","additions":1,"deletions":1}]}}}
{"tool":"edit","status":"error","input":{"path":"missing.txt","oldString":"x","newString":"y"},"result":null,"error":"File not found: missing.txt"}
`~

- Run C, tool set with `patch` only (the engine offers `patch` in place of `write` and `edit` for this model id), content marker:

`~
{"tool":"patch","status":"completed","input":{"patchText":"*** Begin Patch\n*** Add File: b.txt\n+two\n*** Update File: a.txt\n@@\n-seed\n+uno\n*** End Patch"},"result":{"output":{},"content":[{"type":"text","text":"Success. Updated the following files:\nA b.txt\nM a.txt"}],"metadata":{"files":[{"file":"b.txt","status":"added","additions":1,"deletions":0},{"file":"a.txt","status":"modified","additions":1,"deletions":1}]}}}
{"tool":"patch","status":"error","input":{"patchText":"*** Begin Patch\n*** Update File: missing.txt\n@@\n-x\n+y\n*** End Patch"},"result":null,"error":"patch verification failed: Failed to read file to update <project>/missing.txt: file does not exist"}
`~

### Consequences for T8

- Read the path from `input.path` for `write` and `edit`, and from the file headers of `input.patchText` for `patch`. Run `gabo check` once per event.
- Act only when `status === "completed"`.
- Return the S3 diagnostic by appending a text item to `result.content`, not `result.output`.
- Do not rely on `result.output` being a string.

## Direct sessions probe

Task T9, issue #1089. Probed 2026-12-06. Orca version: 1.4.291 (`orca --version`).

Engine version: codex-cli 0.174.0 (`codex --version`, `/home/snor/.bun/bin/codex`). Engine version: opencode v2.4.5 (`opencode --version`, managed launcher `/home/snor/.gentle-ai/bin/opencode`).

### Method

- Isolated Orca environment: a temporary git repository (`mktemp -d`) registered with `orca repo add --path <tmp>/project`, and one Orca worktree created in it with `orca worktree create --repo path:<tmp>/project --name probe-codex`. Every terminal ran in that worktree; none ran in the owner's worktrees.
- Steps, in order: `orca terminal create --worktree path:<probe worktree> --title <name> --command <engine> --json`; `orca terminal wait --terminal <handle> --for tui-idle --timeout-ms 60000 --json`; `orca terminal send --terminal <handle> --text "Reply with the single word PONG and nothing else." --enter --json`; `orca terminal read --terminal <handle> --limit 80` after about 20 s (30 s for opencode); `orca terminal close --terminal <handle> --tab --json`.
- The reply is taken only from the terminal screen. No reply is recorded as a pass unless it is on screen.
- The send step prints a warning when the engine cannot confirm delivery. That warning is recorded, not treated as a failure.

### codex (codex-cli 0.174.0), Orca 1.4.291

| step | command | observed result |
| --- | --- | --- |
| create | `orca terminal create --command codex` | pass. Orca launched `codex --dangerously-bypass-approvals-and-sandbox` (its `launchConfig`); handle `term_a0d5a057…`. |
| tui-idle | `orca terminal wait --for tui-idle` | pass. `satisfied: true`, `status: running`. |
| send | `orca terminal send --text "Reply with the single word PONG…" --enter` | pass. `accepted: true`, provider `codex`, observation `supported`, stage `input_accepted`. A warning says no turn start was observed yet, because `--wait-submit` was not passed. |
| reply | `orca terminal read` | pass. The screen shows the prompt, then `• PONG` and `Worked for 3s`. |
| close | `orca terminal close --tab` | pass. `closeMode: tab`. |

Result: five of five steps pass.

### opencode (opencode v2.4.5), Orca 1.4.291

Two runs. The first reached the reply step with the What's-new splash still on screen. The second dismissed the splash with Escape first.

| step | command | run 1 | run 2 |
| --- | --- | --- | --- |
| create | `orca terminal create --command opencode` | pass. Launch `opencode --auto`. | pass. Launch `opencode --auto`. |
| tui-idle | `orca terminal wait --for tui-idle` | pass. | pass. |
| dismiss splash | `orca terminal send --text "$(printf '\033')"` | not run. | pass. `Sent 1 byte`. |
| send | `orca terminal send --text "Reply with the single word PONG…" --enter` | accepted. Provider `unsupported`, observation `unsupported`. Warning: "this provider cannot report delivery. Inspect the terminal before retrying." | same as run 1. |
| reply | `orca terminal read --limit 80` | **fail**: no prompt or reply on screen; the What's-new splash was still shown. | **fail**: the prompt is on screen, then the engine's error: `Error: This API key has expired. Create a new API key in OpenCode Console and replace it in your client or secret store. Signing in again will not renew this key. Manage your API keys at https://opencode.ai/console/account#api-keys.` The status line shows the model `Gentle-Orchestrator · Hy4 flash Free`. |
| close | `orca terminal close --tab` | pass. | pass. |

Result: steps create, tui-idle, send (accepted), and close pass. The reply step fails at the model provider. Its exact error is the expired API key above, the same provider failure recorded in the T7 section. No reply was observed, so no reply is claimed.

Notes:
- Run 1 was interrupted by a script timeout before its close step. The two terminals it left in the probe worktree were closed with `orca terminal close --terminal <handle>`; `orca terminal list --json` then showed no probe terminal, and no codex or opencode process from the probe worktree was left.
- Orca's `send` cannot confirm delivery for opencode (`observation: unsupported`), so for opencode the reply step is the only evidence of delivery.

### Verdict for T10 (D4)

Codex passes all five steps. OpenCode does not: its reply step fails at the provider (expired API key). Under D4, `apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md` and `apps/cli/internal/skills/directsessionsorca_test.go` stay unchanged for both engines. A T10 that opens codex alone is a decision for the owner, not for this probe.

### Cleanup

- Every Orca terminal the probe opened is closed; the listing is empty.
- The temporary Orca repo is hidden (`orca repo hide`).
- Leftover: the Orca worktree `/var/home/snor/orca/workspaces/project/probe-codex` (branch `leomerida15/probe-codex`, in the temporary repo). `orca worktree rm` without `--force` refused it because Orca had copied untracked `.atl/` files into it. Removal, with the owner's decision: `orca worktree rm --worktree path:/var/home/snor/orca/workspaces/project/probe-codex --force --delete-branch`.

## Direct sessions decision

Task T10, issue #1090. Decided 2026-12-06 (auto mode, recorded by gabo-coder from the T9 probe above).

- Result: the refusal is kept for `codex` and `opencode`. Neither `apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md` nor `apps/cli/internal/skills/directsessionsorca_test.go` changes (S9, D4).
- Failing step: `opencode`, the reply step (T9, run 2). No reply was on screen; the engine printed `Error: This API key has expired`. Its send step was accepted with delivery `unsupported`.
- `codex`: five of five steps passed (T9). It is not opened alone, because D4 needs both engines to pass.
- Test: `TestDirectSessionsOrcaSendAndReadWorkForAnyEngine` still pins the refusal line for `codex` and `opencode`; `go -C apps/cli test ./internal/skills/... -run DirectSessionsOrca` passes.
- Owner decision, not taken here: a new probe of `opencode` after its API key is renewed. A passing probe of both engines would reopen T10 under S9.
