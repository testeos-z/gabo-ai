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
