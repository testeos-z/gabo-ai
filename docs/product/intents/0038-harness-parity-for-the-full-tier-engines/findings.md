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


## Track 2 findings

Task T11, issue #1091. Probed 2026-12-06. Records only: no Track 2 code, hook or skill changes (S11, D6). Each item gives the engine version, the event or field observed, the result and one verdict: feasible, not feasible or not verified.

Engine versions: Claude Code 2.1.337, codex-cli 0.174.0, OpenCode v2.4.5, Pi 1.8.0 (`@earendil-works/pi-coding-agent`). Scratch: `/tmp/tmp.Cs4pRjqhDc` (a `mktemp -d` directory outside the worktree; its probe projects and logs stay there).

### 1. OpenCode main-session and subagent identity (OpenCode v2.4.5)

Method: an isolated project in the scratch directory, with a probe plugin `.opencode/plugins/probe-identity.js` that uses the same `ctx.tool.hook("execute.after", ...)` shape as `gabo-stage-gate.js` and logs each event. A local OpenAI-compatible stub (the T7 method) scripts the model: the main session calls `write main.txt`, then the `subagent` tool (arguments `description`, `prompt`, `agent`), then the subagent calls `write sub.txt`. Command: `opencode run --standalone --auto --agent build --format json --model stub/m`. The model's choices are scripted; the tool pipeline, the hook and the identity fields are the engine's own.

| call | `agent` | `sessionID` | `agent_id` |
| --- | --- | --- | --- |
| main session, `write` main.txt | `build` | `ses_db453e714ffeJN2dGZIh0b20o6` | absent (null) |
| main session, `subagent` call | `build` | same as above | absent (null) |
| subagent, `write` sub.txt | `general` | `ses_db453d875ffebGY2TdOpD1BGwk` | absent (null) |

Event keys: `tool, info, codemode, sessionID, agent, messageID, id, input, status, result` (or `error`). `info` holds `name, options, description, input, output, execute, id`; it has no parent link.

Result: the `agent` field tells the coder from the main session only when the two agents have different names, and this probe did not test a coder that runs under the main session's own agent name. `sessionID` differs for the subagent, but the event does not say which session is the parent, and `agent_id` is absent on every call. Also observed: with the default `gentle-orchestrator` agent, the `subagent` call was refused with `Permission denied: subagent`, with and without a `permission` allow in the project config; with `--agent build` it ran.

Verdict: not feasible. No single field on `execute.after` tells the main session from a coder for both kinds of call; the existing gate's rule of judging every OpenCode session with the coder rules stays the only option until a parent-session signal is designed.

### 2. Codex per-role tool restrictions and turn limits (codex-cli 0.174.0)

Evidence, no role run: `codex features list` shows `multi_agent_v2` stable and `hooks` stable, and `multi_agent` deprecated. The `spawn_agent` tool takes an `agent_type` argument (strings in the native binary). The role configuration key `config_file` exists (its error text is in the binary). The native binary holds no `max_turns`, `agent_max_turns`, `allowed_tools`, `tools.allow` or turn-limit key. `codex app-server generate-json-schema` wrote 39 schema files, and none of them has a turn-limit or per-role tool field.

Verdict: not verified. The keys are absent from the binary strings and the protocol schema, but no role-restricted run was made, so the runtime behavior is not proven either way.

### 3. Pi `--print` detection and subagent attribution (Pi 1.8.0)

Detection, observed: a probe extension (loaded with `pi -e`) logged `ctx.mode` and `ctx.hasUI` on `session_start`.
- `pi -p "..." --no-session`: `mode: "print"`, `hasUI: false`; argv contains `-p`.
- `pi` in an interactive tmux session: `mode: "tui"`, `hasUI: true`.
The type `ExtensionMode = "tui" | "rpc" | "json" | "print"` is in `dist/core/extensions/types.d.ts`. The `rpc` and `json` modes were not run.

Attribution, observed: the session header holds `type, version, id, timestamp, cwd, parentSession`. Both main sessions had `parentSession: null`. No subagent was launched in this probe, so whether a subagent sets `parentSession` is not shown.

Verdict: feasible for detection (`ctx.mode === "print"`, no argv parsing), and not verified for subagent attribution (the `parentSession` field is the candidate, untested).

### 4. Native `ask` (exit 3) confirmation (Claude Code 2.1.337, Codex 0.174.0)

Claude Code, manual mode: `claude --permission-mode default`. The first runs used the user's default settings and showed `bypass permissions on` in the status bar, so they were repeated in default mode.
- Control, no hook, `echo PROBE-EC`: no prompt; the command ran and printed its output.
- Hook exit 0 with `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask",...}}`, `echo PROBE-EB`: a real prompt, `Do you want to proceed?`, appeared. Declining (Escape) stopped the call: `Interrupted · What should Claude do instead?`, and no output was printed.
- Hook exit 3 (the gabo ask exit), `touch` a file: the pane showed `PreToolUse:Bash hook failed` and the native prompt `Do you want to proceed?`. A no-op hook (exit 0, no output) shows the same prompt for the same command, so the prompt is the native permission prompt, not the hook's. Declining (Escape) stopped the call: the file was not created. A run in bypass mode showed the same hook failure followed by the call running.

Codex 0.174.0, `codex -a on-request -s workspace-write` (`--ask-for-approval` accepts `on-request` and `never`; `untrusted` is refused):
- Control, no hook, `touch` of a file outside the workspace: no prompt; the file was created.
- Hook `permissionDecision: "ask"`: not reached. Codex reported `1 hook needs review before it can run` and the hook did not execute. The review screen could not be opened in this probe (the `/hooks` command and the `F2` warnings view did not show it), so no prompt and no decline were observed.
- Hook exit 3: not reached for the same review reason.

Verdict: feasible for `permissionDecision: "ask"` on Claude Code (a real prompt in manual mode; declining stops the call), not feasible for exit 3 on Claude Code (a non-blocking hook error; the prompt comes from the native permission flow), and not verified for Codex (the hook needs review before it runs; a real prompt and decline were not reached).

Observation for the owner: a project hook under `.codex/hooks.json` waits for a review in Codex 0.174.0 before it runs. A gabo Codex hook in a fresh project may therefore not run until it is reviewed. This probe did not test the gabo hook itself.

### Cleanup

- Every tmux session the probes opened (Claude Code, Codex and Pi) is closed; `tmux ls` shows no server. The OpenCode stub was stopped through its shutdown route.
- Scratch: `/tmp/tmp.Cs4pRjqhDc` (mktemp directory outside the worktree; probe projects, stub, logs). Nothing was added to the worktree beyond `findings.md`.
- User state touched by the probes: Claude Code trust entries for the scratch project directories, and Codex trust for its scratch project directories.

## OpenCode package plugin contract

Task T14, issue #1112 (S13). Probed 2026-12-06 on OpenCode v2.4.5 (`opencode --version` prints `opencode v2.4.5`).

### Method

- Every run is in a project under a `mktemp -d` scratch directory outside the worktree (`/tmp/tmp.5GiV0yOPI1`: `proj/` the projects, `logs/` the plugin and stub logs, `pkg/` the probe packages, `tgz/` the packed tarball, `stub/` the stub). Each run sets `HOME` and the `XDG_*` directories to scratch, so no owner config or cache is read or written. Command: `opencode run --standalone --auto --format json --model stub/m "Run the planned steps."` in the project, exit 0 in every run that loads a plugin.
- Model: a local OpenAI-compatible stub on 127.0.0.1 with a fixed script (a `write`, then a `shell` call, then a text answer). The hosted providers are expired (T7 method), so the model's choices are scripted; the tool pipeline, the hooks and the event payload are OpenCode's own.
- Probe package `@gabo-probe/opencode-stage-gate` 0.0.1: a default export `{ id, async setup(ctx) }` that calls `ctx.tool.hook("execute.before", ...)` and `ctx.tool.hook("execute.after", ...)` and appends each event to `PROBE_LOG`. Same shape as `gabo-stage-gate.js`. Built locally with `npm pack`; never published, no registry or account write.
- Also seen in every run: `WARN failed to load OpenCode provider config (OpencodeConsole.SignedOut)`, which does not affect the stub model.

### (a) Package load

| Run | `plugins` value | Exit | Plugin events | Observed |
| --- | --- | --- | --- | --- |
| local package directory | `file:///<scratch>/pkg/probe-stage-gate` | 0 | 4, src package | loaded; `loading plugin` logged |
| npm-style spec with a local file | `@gabo-probe/opencode-stage-gate@file:/<scratch>/pkg/probe-stage-gate` | 0 | 4, src package | loaded |
| packed tarball, plain path | `/<scratch>/tgz/gabo-probe-opencode-stage-gate-0.0.1.tgz` | 0 | 0 | not loaded: `WARN configured plugin path must be a directory` |
| packed tarball, file URL | `file:///<scratch>/tgz/...tgz` | 0 | 0 | not loaded, same WARN |
| `opencode plugin add file:///<scratch>/pkg/probe-stage-gate` | (global config) | error | none | `Plugin target must be an npm registry package or Git package specifier` |

Result: a local package directory, in the `plugins` key as a `file://` URL or as an `name@file:` spec, loads. A tarball is not a plugin path in this release: OpenCode treats it as a directory and skips it with a warning, and the run continues (silent for the user, so gabo init must not write one). `opencode plugin add` takes only registry or Git specifiers, so a local package cannot be added through it.
Not verified: an install from the npm registry under a real name. That needs a published package, which this probe does not publish (npm publish is out of scope); the spec's registry check runs after the publish. `npm view` in (f) returns E404 for the planned name today.

### (b) Hooks and identity

Each tool call fired both hooks, with the stable id from the package:

```
{"src":"package","hook":"execute.before","tool":"write","status":null,"keys":"agent,codemode,id,info,input,messageID,sessionID,tool"}
{"src":"package","hook":"execute.after","tool":"write","status":"completed","keys":"agent,codemode,id,info,input,messageID,result,sessionID,status,tool"}
{"src":"package","hook":"execute.before","tool":"shell","status":null,"keys":"agent,codemode,id,info,input,messageID,sessionID,tool"}
{"src":"package","hook":"execute.after","tool":"shell","status":"completed","keys":"agent,codemode,id,info,input,messageID,result,sessionID,status,tool"}
```

The same probe with the v2 shape `export default Plugin.define({ id, async setup(ctx) { ctx.tool.hook(...) } })`, importing `Plugin` from `@opencode/plugin` (2.4.5 installed as a dependency in scratch with `npm install --ignore-scripts --omit=peer --omit=optional`): loaded, and both hooks fired for `write` and `shell` (4 events, src define). The v2 migration page (https://opencode.ai/docs/build/plugins/migrate-v1) shows the same `Plugin.define` shape with `execute.before` and `execute.after` through `ctx.tool.hook`.
Result: both hooks fire for a package plugin in v2.4.5, with the id and setup of either shape.

### (c) Config file read for `plugins` (decides Q9)

Each variant held the package entry alone, in a fresh project:

| File | JSONC comments | Exit | Plugin events |
| --- | --- | --- | --- |
| `opencode.json` | none | 0 | 4 |
| `opencode.jsonc` | `//` before `$schema` and after `"plugins": [` | 0 | 4 |
| `.opencode/opencode.json` | none | 0 | 4 |
| `.opencode/opencode.jsonc` | yes | 0 | 4 |

Result: OpenCode v2.4.5 reads all four names for `plugins`, and accepts JSONC comments in the `.jsonc` files. `opencode --standalone debug config` lists the project file as a document source. Not tested: which file wins when two of them exist (both have a `plugins` key).
Decision for Q9 (this probe, not yet the owner's): gabo init writes the entry to the project's existing `opencode.jsonc` or `opencode.json` (the spec's recommendation), and a write into a `.jsonc` file must keep its comments (an edit that keeps the text, not a re-marshal of the JSON). `.opencode/` also loads but is not a write target here.

### (d) Package and project-local copy together (decides Q6)

| Variant | Entry | Local copy | Plugin events for 2 tool calls |
| --- | --- | --- | --- |
| same id | package `probe.stage-gate` | `.opencode/plugins/gabo-stage-gate.js`, id `probe.stage-gate` | 4, src local only |
| different id | package `probe.stage-gate` | same file, id `probe.local-copy` | 8, both sources (hooks fire twice per call) |

With the same id the loader logged both `loading plugin` lines, but only the local copy's hooks fired: the id does not decide which copy is active, and the package is silently shadowed. With different ids both fire.
Decision for Q6: never both. When the package entry is written, the file copy must not be active (gabo init or the skill removes it or does not create it); the id match is not a safeguard. This agrees with the spec's recommendation to keep the copy only as a fallback when no entry can be written.

### (e) `@opencode/plugin` range

- The plugins docs (https://opencode.ai/docs/plugins, read 2026-12-06) list npm names, versioned and scoped packages, local plugin directories, `file://` URLs, relative and absolute paths, and `{ package, options }` objects. They state no peer range for a plugin package.
- `npm view @opencode/plugin version peerDependencies`: version 2.4.5; its own peers are vite, electron, solid-js, @opentui/core, @opentui/solid (>= 0.8.0), @opencode/theme 2.4.5 and vite-plugin-solid.
- The package in (b) ran with `@opencode/plugin` 2.4.5 as a dependency (peer not tested).
Recommendation for T15: pin `@opencode/plugin` to the engine version it is tested with (2.4.5), since the docs give no range; recheck after each OpenCode release.

### (f) Registry read (Q7)

`npm view @gabo-ai/opencode name version` (public read, no credential): `npm error code E404 ... '@gabo-ai/opencode@*' could not be found`. A 404 shows the name is not published; it does not prove the owner can publish under the scope. Q7 stays open until the owner checks the scope in the browser session, as the spec says.

### Limits

- Scripted model: the tool calls are the stub's, not a real model's.
- `opencode debug config` without `--standalone` attached to the owner's running managed service (port 49374) and failed; the probe did not touch that service.
- No file in the repository was changed beyond this section; no package was published and no registry, account or secret was touched.


