# Spec 0038 Harness parity for the Full-tier engines

| field | value |
|---|---|
| intent | [0038-harness-parity-for-the-full-tier-engines](intent.md) |
| status | Accepted |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-06 |

Strings, commands and paths in quotes or code are the owner's, verbatim from the request in [intent.md](intent.md). "Assumption" marks what gabo-pm added to make a criterion checkable; section 6 records the owner's answers to the five open questions (accepted 2026-12-06), folded into S4, S5, S6, S8, S10 and S11.

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | When a Pi `write` or `edit` call succeeds and its path is a gabo path, `packages/pi/extensions/gabo.ts` shall handle `tool_result`, run `gabo check` once in the project root and surface a failure in the tool result. | Given a successful `write` to a gabo path When `tool_result` fires Then `gabo check` runs exactly once; Given exit 1 Then its lines are appended to the tool result; Given exit 0 Then the result is unchanged; Given a failed `write` or `edit`, or a path that is not a gabo path, Then `gabo check` does not run. Assumption: "gabo path", the silent cases (checks option off, no `.gabo/VERSION`, `gabo` not on PATH) and the handling of any other exit follow the Claude Code and Codex post-write hook (`gabo-check.sh` with `gabo-hook-filter.sh`), so the four engines agree. | `packages/pi` unit tests (`bun test`) with a stubbed `gabo`, one per case, written before the handler |
| S2 | When an OpenCode `write`, `edit` or `patch` call succeeds and touches a gabo path, `apps/cli/internal/skills/gabo-runtime-opencode/plugins/gabo-stage-gate.js` shall run `gabo check` once from `execute.after` and return the diagnostic on a non-zero exit. | Given a successful `patch` touching several gabo files When `execute.after` fires Then `gabo check` runs exactly once; Given a failed call or only foreign paths Then it does not run; Given exit 1 Then the diagnostic reaches the agent. Before any code: the plan records the observed `execute.after` signature and how it receives the modified path(s), with the OpenCode version (see D2). | plugin unit test with a stubbed `gabo`; probe record of the hook contract |
| S3 | When a post-write `gabo check` fails on Pi or OpenCode, the message shall say that the write happened and the check failed. | Given exit 1 after a write Then the text names `gabo check` and the failing lines and never says or implies that the write was reverted or blocked; Given an exit other than 0 or 1 Then one warning line says the post-write check was skipped and why. | text assertions in the S1 and S2 tests |
| S4 | When the `credentials` lock is `block` or `warn`, `gabo check --pre-write` and `gabo check --pre-command` shall judge a call whose target is a credential path with the lock's state, as the other locks are judged. | The judgment applies to every engine whose hooks call `--pre-write` and `--pre-command` (Claude Code, Codex, OpenCode and Pi). Given the default config (`credentials` unset, so `block`) When a write targets `.env`, `a/b/.env.local`, `x.pem`, `x.key`, `secrets/y` or `~/.ssh/id_ed25519`, given relative and absolute paths, Then the call is refused before it runs; Given a target `.env.example` (relative or absolute, at any depth) Then it is not a credential path and the call is allowed, because `.env.example` is excluded from the credential pattern; Given `credentials: off` or `locks.enabled: false` Then it is allowed; Given `warn` Then the mode decides as for the other locks. A call on an unrelated path gives the same result as before the change. Given a Claude Code, Codex or OpenCode payload on a path that is neither a credential path nor `.env.example` Then the result equals the base commit's. The credential list is the base list `gabo init` already writes (`apps/cli/internal/engineconfig/credentials.go`), not a second copy. | Go table tests in `apps/cli/internal/slices/check` over fictitious files in a temporary directory, written first (RED observed), including a `.env.example` case; differential tests against the base commit that keep today's Claude Code, Codex and OpenCode outcomes |
| S5 | When Pi calls `read`, `write`, `edit` or `bash`, `packages/pi/extensions/gabo.ts` shall relay the call to gabo before it runs and apply gabo's decision for the `credentials` lock. | Given the lock on When a Pi `read` targets a credential path Then the call is blocked before it runs and the reason names the `credentials` lock; the same for `write`, `edit` and a `bash` command that reads or writes a credential path; Given an unrelated path Then the call runs as today. A Pi `read` reaches gabo through one optional `gabo_facts` field naming the operation, read only by the `credentials` judgment and added only after S6 pins the contract; a `read` never triggers the write-only locks (`human_only_paths`, `test_files`). The decision lives in Go (S4); the extension only relays. | `packages/pi` tests with a stubbed `gabo` per tool; one end-to-end test with the real binary over a fictitious `.env` |
| S6 | Before `apps/cli/internal/slices/check/facts.go` changes, the existing `gabo_facts` contract shall be pinned by tests, and after the change those tests shall pass unchanged. | Given the current `gabo_facts` payloads Pi sends (`gabo_facts: 1`, `target_paths`, the session facts) When the pinning tests run on the base commit and on the change Then both pass; the only new field is the optional operation field of S5, and its absence keeps today's result. | Go contract tests committed in their own commit before the `facts.go` change |
| S7 | When the credential protection is documented, the documents shall describe it as protection of the covered tools, not process isolation. | Given `docs/compatibility.md` and the Pi package README When read Then they name the covered tools per engine and say that a process the agent starts can still read files the hooks do not see. | docs check |
| S8 | When direct sessions for Codex and OpenCode are probed, the probe shall run in an isolated Orca environment and record, per engine, each step of `orca terminal create --command codex` / `orca terminal create --command opencode`, `tui-idle`, `orca terminal send` of a harmless message, an observable reply and the close. | Given the probe When finished Then the record holds, per engine, the engine version, the Orca version, and for each of the five steps the command run and the observed result (pass, or the failing step with its output). | probe record in `docs/product/intents/0038-harness-parity-for-the-full-tier-engines/findings.md`, reviewed with the plan |
| S9 | When both `codex` and `opencode` complete all five steps of S8, `apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md` and `apps/cli/internal/skills/directsessionsorca_test.go` shall be updated so `open session` opens them; otherwise both files shall stay unchanged and the refusal kept. | Given both engines pass Then `open session` names the launch command of each and the test that pinned the refusal now pins the opening; Given either engine fails a step Then `git diff` shows no change to those two files and the record names the failing step. | `go -C apps/cli test ./internal/skills/...`; the probe record of S8 |
| S10 | When `docs/compatibility.md` is updated, it shall describe the current release, `--pre-command`, the five deterministic locks (`shell_guard`, `release_gate`, `human_only_paths`, `credentials`, `test_files`), the current Pi and OpenCode parity, and link `docs/harness-parity-roadmap.md`. | Given the document When read Then its status line names the release current on `dev` when the task lands (0.8.0 today), each Full engine row matches the code after S1 to S9, every item states whether it works now or is pending, and the roadmap link resolves in the repository. The docs task adds `docs/harness-parity-roadmap.md` under `docs/` from the owner's text (the roadmap section of the request), with its version line and the cells this intent changes updated, so the link resolves. | docs check: a test or grep for the version, the five lock names, `--pre-command` and a resolving link |
| S11 | When a Track 2 item is investigated, the finding shall report observed evidence before any implementation is proposed: the engine and its version, the event or field observed, and the result. | Given the findings for the four items (OpenCode main-session and subagent identity; Codex per-role tool restrictions and turn limits; Pi `--print` detection and subagent attribution; native `ask` (exit `3`) confirmation) Then each has engine version, event, result and a verdict `feasible`, `not feasible` or `not verified`. The OpenCode finding states whether one field tells the main session from a coder for both kinds of call, because passing `agent_id` only for subagents does not fix identity. The `ask` finding for Claude Code and Codex states whether a real prompt appeared in manual mode and whether declining it stopped the call. No Track 2 code ships in this intent. | `docs/product/intents/0038-harness-parity-for-the-full-tier-engines/findings.md`, next to the S8 probe record; reviewed by the owner |
| S12 | Before a task of this intent reports completion, its checks shall pass and its limits shall hold. | Given a task PR Then `go -C apps/cli build ./...`, `go -C apps/cli vet ./...`, `go -C apps/cli test ./...`, the `packages/pi` tests and `plugins/{claude-code,codex}/scripts/tests/*` pass for the touched hooks or extensions; `gabo.yaml` and every `review.human_only_paths` entry are unchanged; any shared file under `plugins/claude-code` and `plugins/codex` stays byte-identical; a hook or skill change carries an eval run report or `eval: not run: <reason>` (intent 0030 S3). | the reviewer's tests check; a diff check on `gabo.yaml` and the human-only paths; the existing plugin sync test |

## 2. Design

Every rule stays in gabo; the Pi extension and the OpenCode plugin relay calls and print results, as the existing pre-write and pre-command hooks do.

- **Post-write (S1 to S3).** Pi: a `tool_result` handler next to the existing `tool_call` handler in `gabo.ts`, reusing its `gabo` runner (spawn, timeout, spawn-error naming). OpenCode: an `execute.after` hook next to `execute.before` in `gabo-stage-gate.js`, reusing its runner. Both apply the same path filter and silent cases as `gabo-hook-filter.sh`; the filter is not re-implemented with a different shape.
- **Credentials (S4 to S7).** The `credentials` lock is judged in the check slice through the same `Decide(cfg.Lock(lock), cfg.Mode)` path as `shell_guard` and `human_only_paths`, matching targets against the base credential list of `engineconfig`. `--pre-command` adds credential paths read or written by the shell command to the violations it already finds. Pi adds `read` to the tools it relays, through the optional `gabo_facts` field of D7.
- **Direct sessions (S8, S9).** Probe first, change second; the skill change is conditional on both engines.
- **Docs and findings (S10, S11).** Documentation follows the code that lands; findings are records, not code, kept with the S8 probe record in the intent's `findings.md`.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Where the credential rule lives | in the Pi extension / in Go | Go, judged like the other locks; owner request names `prewrite.go`, `precommand.go`, `facts.go` | one rule for every engine that relays; the extension stays a relay |
| D2 | When the OpenCode post-write hook is built | build from the roadmap's description / verify the hook contract first | verify first: the plan's first OpenCode task records the `execute.after` signature and the modified-path field on the installed OpenCode version; if no path is available, S2 is reported blocked to the owner instead of guessed | no code on an unverified signature |
| D3 | One check per operation | one per touched file / one per operation | one per successful operation, even for a patch touching several gabo files | matches Claude Code and Codex; no repeated output |
| D4 | Direct-session change condition | each engine on its own / both or none | both or none, as the owner wrote "if both work cleanly" | a single failure keeps today's refusal for both |
| D5 | Scope of the credential claim | sandbox wording / covered tools only | covered tools only (S7) | users are not told the process is isolated |
| D6 | Track 2 output | implement feasible items / findings only | findings only (S11); an implementation becomes a new intent through gabo-pm | the owner decides with evidence |
| D7 | How a Pi `read` reaches gabo | new check mode / optional `gabo_facts` field | one optional `gabo_facts` field naming the operation, read only by the `credentials` judgment, added after S6 pins the contract (owner, 2026-12-06) | no new flag; old payloads stay valid; a read never triggers write-only locks |
| D8 | `.env.example` | blocked as a credential / excluded | excluded from the credential pattern (owner, 2026-12-06) | example env files stay writable on every engine |

Risk notes for the plan: S4 to S6 touch security (credentials) and the shared pre-write and pre-command path other engines use (TRD high-risk items 2 and 3), so they carry differential tests against the base commit for Claude Code, Codex and OpenCode calls.

## 3. UX and app flow (optional)

Not applicable as a screen: the only user-facing surfaces are hook messages shown to the agent. Their wording follows [`DESIGN.md`](../../DESIGN.md) section 10 (wording).

| surface | entry points | primary action | empty and error states |
|---|---|---|---|
| post-write message (Pi, OpenCode) | a successful write to a gabo path | read the failing `gabo check` lines and fix the file | check passed: nothing shown; check could not run: one warning line |
| credential refusal (Pi) | a covered call on a credential path | choose another path or ask the owner | lock off: call runs |

- **Journey.** The agent writes or reads; the hook asks gabo; gabo's answer is shown; the agent continues or fixes.
- **Flow.**

```mermaid
flowchart TD
  A[Pi or OpenCode tool call] --> B{credential path and lock on?}
  B -- yes --> C[refused before it runs, reason names credentials]
  B -- no --> D[call runs]
  D --> E{succeeded and gabo path?}
  E -- no --> Z[done]
  E -- yes --> F[gabo check once]
  F -- exit 0 --> Z
  F -- exit 1 --> G[diagnostic: write kept, check failed] --> Z
  F -- other --> H[warning: check skipped] --> Z
```

Messages:

| case | what happened | why | what to do next |
|---|---|---|---|
| post-write check failed | The file was written and `gabo check` failed. | The written file breaks a gabo rule (lines follow). | Fix the file and write it again. |
| post-write check skipped | The file was written; `gabo check` did not run. | `gabo` exited with an unexpected status or could not start. | Run `gabo check` yourself. |
| credential call refused | The call did not run. | The path is a credential path and the `credentials` lock is on. | Use another path, or ask the owner to change the lock. |

## 4. DB migration steps (optional)

Not applicable: no stored data changes; configuration keys are unchanged.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| TRD D7: plan documents only under `docs/product` | the change also touches `packages/pi`, `apps/cli`, `plugins` and `docs/compatibility.md` | this PR touches only `docs/product`; the rest comes from task PRs |
| Owner rule: `gabo.yaml` and `review.human_only_paths` unchanged | none expected: the catalog sources live under `apps/cli/internal/skills` and `packages/pi`; installed copies under `.agents/`, `.pi/`, `.opencode/` are not edited by this intent | S12 checks the diff |
| Intent 0030 S3 eval rule | S2, S5 and S9 change hooks or a skill | eval report or `eval: not run: <reason>` per task (S12) |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | The owner wrote "Bring it up to date with `0.6.0`"; the release on `dev` is now 0.8.0. Which version does `docs/compatibility.md` state? | Resolved (owner, 2026-12-06): the release current on `dev` when the docs task lands (0.8.0 today). Folded into S10. |
| 2 | `docs/harness-parity-roadmap.md` is untracked in the owner's checkout and is not in this PR. How does S10 link it? | Resolved (owner, 2026-12-06): the docs task adds `docs/harness-parity-roadmap.md` under `docs/` from the owner's text (the roadmap section of the request), with its version line and the cells this intent changes updated, so the link resolves. Folded into S10. |
| 3 | Does the Go `credentials` judgment (S4) apply to every engine whose hooks call `--pre-write` and `--pre-command`, or to Pi only? Claude Code, Codex and OpenCode already deny most of these paths natively, and `**/.env.*` also matches files such as `.env.example`. | Resolved (owner, 2026-12-06): every engine; tests keep today's Claude Code, Codex and OpenCode behaviour; `.env.example` is not blocked and is excluded from the credential pattern. Folded into S4 (D8). |
| 4 | How does a Pi `read` reach gabo: `--pre-write` with a new optional `gabo_facts` field naming the operation, or a new check mode? A read must not trigger the write-only locks (`human_only_paths`, `test_files`). | Resolved (owner, 2026-12-06): one optional `gabo_facts` field, added only after S6 pins the contract. Folded into S5 and S6 (D7). |
| 5 | Where are the probe and findings records kept? | Resolved (owner, 2026-12-06): probe and Track 2 findings go to `docs/product/intents/0038-harness-parity-for-the-full-tier-engines/findings.md`. Folded into S8 and S11. |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner) | 2026-12-06 | S1 to S12 accepted with the five Proposed answers of section 6, folded into S4, S5, S6, S8, S10 and S11. Owner's literal reply (Spanish): "Si". Recorded by gabo-pm at the owner's instruction; memory topic gabo/decision/I0038/global/spec-accepted (not reviewable in this PR). |
