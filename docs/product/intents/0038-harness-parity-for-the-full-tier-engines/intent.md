# Intent 0038 Harness parity for the Full-tier engines

| field | value |
|---|---|
| intent id | 0038-harness-parity-for-the-full-tier-engines |
| status | Spec accepted by the owner on 2026-12-06 (S1 to S12); planning is next |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| intent issue | [#1077](https://github.com/testeos-z/gabo-ai/issues/1077) |
| date | 2026-12-06 |

## Problem

Owner request, verbatim (English with a closing line in Spanish, 2026-12-06):

> Read `AGENTS.md`, `docs/harness-parity-roadmap.md`, and `docs/compatibility.md`.
>
>     Your goal is to close the gabo-owned parity gaps across the four Full-tier harnesses (Claude Code, Codex, Pi, OpenCode) documented in Track 1 of
>     `docs/harness-parity-roadmap.md`, and assess which Track 2 items are feasible with current harness APIs.
>
>     Start with Track 1:
>     1. **Post-write `gabo check` hook in Pi and OpenCode:**
>        - In `packages/pi/extensions/gabo.ts`, add post-write handling (`tool_result` on `write`/`edit` for gabo paths) that runs `gabo check` and surfaces failures.
>        - In `apps/cli/internal/skills/gabo-runtime-opencode/plugins/gabo-stage-gate.js`, add `execute.after` for `write`/`edit`/`patch` on gabo paths running `gabo check`.
>     2. **Direct sessions (`open session`) for Codex and OpenCode:**
>        - Probe `orca terminal create --command codex` and `orca terminal create --command opencode` with `tui-idle` and `orca terminal send`.
>        - Update `apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md` (and its tests in `apps/cli/internal/skills/directsessionsorca_test.go`) if both work
>        cleanly.
>     3. **Credential protection in Pi (`LockCredentials`):**
>        - Extend `packages/pi/extensions/gabo.ts` and `apps/cli/internal/slices/check/` (`prewrite.go` / `precommand.go` / `facts.go`) so Pi enforces `LockCredentials` on
>        credential paths (`read`, `write`, `edit`, `bash`), without breaking existing `gabo_facts` tests.
>     4. **Update `docs/compatibility.md`:**
>        - Bring it up to date with `0.6.0` (`--pre-command`, deterministic locks, current Pi/OpenCode parity) and link `docs/harness-parity-roadmap.md`.
>
>     Rules:
>     - Follow the project's workflow: if running inside the gabo SDLC flow, route product/spec work through `gabo-pm` / `gabo-dev-lead` per `gabo-assistant`; otherwise
>     inspect and verify each harness behavior against actual code/CLI before implementing, write tests first, and keep `plugins/claude-code` and `plugins/codex` in sync
>     where shared.
>     - Before reporting completion, run and verify all checks:
>       - `go -C apps/cli build ./...`
>       - `go -C apps/cli vet ./...`
>       - `go -C apps/cli test ./...`
>       - `packages/pi` tests and `plugins/{claude-code,codex}/scripts/tests/*` for any touched hooks/extensions.
>     - Do not modify `gabo.yaml` or any `review.human_only_paths` unless explicitly approved. Report any Track 2 item you probe with observed evidence before implementing
>     it.
>  responde en esp;aol revisa estos puntos y dame un plan para estas posibles mejroas de gabo

The owner's Pi session produced a plan and a read-only audit of this request (no files changed, no Orca terminals opened, no suites run). The audit confirmed that the four Track 1 gaps exist in the repository and that some of the proposed fixes are not proven as written:

- **Post-write `gabo check`.** Claude Code and Codex run `gabo check` after a write to a gabo path (`plugins/claude-code/scripts/gabo-check.sh`, `plugins/codex/scripts/gabo-check.sh`). Pi (`packages/pi/extensions/gabo.ts`) and OpenCode (`gabo-stage-gate.js`) only check before a write, so a broken `gabo.yaml`, agent file, skill or product document written from those engines is found later, or not at all. The installed Pi documentation confirms that `tool_result` exists and can alter the tool result; the signature of OpenCode's `tool.execute.after` and how it receives the written path are not verified.
- **Direct sessions.** `open session` in `gabo-direct-sessions-orca` opens `claude` and `pi` only and refuses `codex` and `opencode` ("`refused: <engine> has no Orca session command in gabo-direct-sessions-orca`"); a test pins that refusal. The local Orca CLI has `terminal create --command`, `wait --for tui-idle` and `send --wait-submit`, which does not prove that either TUI starts and accepts a message.
- **Credentials in Pi.** The `credentials` lock (`LockCredentials`) exists and defaults to `block`, but `gabo check --pre-write` and `--pre-command` do not apply it today, Pi does not intercept `read`, and Pi has no native deny list, so `gabo init` reports the credential step `not run` for Pi. A Pi session can read or write the credential files the other three engines deny.
- **Compatibility document.** `docs/compatibility.md` still says "Status for gabo 0.2.10"; the release on `dev` is 0.8.0 (both plugin manifests), the roadmap the owner wrote says 0.6.0, and the document omits `--pre-command`, the five deterministic locks and the current Pi and OpenCode behavior.
- **Track 2.** The code shows what gabo does today on each engine (coder rules applied when the main session cannot be told apart in Pi and OpenCode, an advisory turn cap in Codex and Pi, every relay turning `ask` (exit `3`) into a block). It does not show what each harness allows. Passing an `agent_id` only for OpenCode subagents would not fix identity, because gabo also classifies the OpenCode main session as a coder when no id arrives.

## Who is affected

- A project owner who runs gabo waves or sessions on Pi or OpenCode: on every write to a gabo path (no post-write check) and on every tool call that touches a credential file (no credential protection on Pi).
- An owner who wants to talk to a Codex or OpenCode session through Orca: every time they ask for a direct session on those engines, which is refused today.
- Anyone choosing an engine: whenever they read `docs/compatibility.md`, which describes 0.2.10.
- The owner deciding the next parity work: once, when choosing which Track 2 item to build.

## Desired outcome

- A write to a gabo path from Pi or OpenCode runs `gabo check` once, as it does on Claude Code and Codex, and a failure is shown to the agent without suggesting the write was undone.
- With the `credentials` lock on, a Pi `read`, `write`, `edit` or `bash` call on a credential path is refused before it runs, decided by gabo, with the existing `gabo_facts` contract unchanged.
- `open session` works for `codex` and `opencode` if, and only if, both pass an isolated Orca probe; otherwise the refusal stays and the failing step is recorded.
- `docs/compatibility.md` describes the current release and links the parity roadmap.
- The owner holds observed evidence (engine version, event, result) for each Track 2 item before deciding whether any of it becomes an intent.

## Constraints

- Owner rules, verbatim: "Do not modify `gabo.yaml` or any `review.human_only_paths` unless explicitly approved." "write tests first, and keep `plugins/claude-code` and `plugins/codex` in sync where shared." "Report any Track 2 item you probe with observed evidence before implementing it."
- Checks before reporting completion, from the owner request: `go -C apps/cli build ./...`, `go -C apps/cli vet ./...`, `go -C apps/cli test ./...`, `packages/pi` tests and `plugins/{claude-code,codex}/scripts/tests/*` for any touched hooks or extensions.
- A change to a hook or a `gabo-*` skill triggers the agent eval rule of intent 0030 S3: a run on the owner's machine before the owner accepts the change, or `eval: not run: <reason>`.
- Every check rule lives in gabo (Go); engine adapters stay thin relays, as the existing pre-write and pre-command hooks are (intents 0001, 0002, 0003, 0004, 0028).
- Plan documents touch only `docs/product` (TRD D7); code, plugin, package, skill and `docs/` changes come from task PRs.
- Out of scope: implementing any Track 2 item, and promoting a Flexible-tier engine to Full (a product decision, not a Full-tier gap).

## Open questions

| # | question | status |
|---|---|---|
| 1 | Which version does `docs/compatibility.md` state: the owner's `0.6.0` or the release current on `dev`? | carried to spec (section 6, question 1) |
| 2 | `docs/harness-parity-roadmap.md` exists only in the owner's checkout, untracked. How does the compatibility document link it? | carried to spec (section 6, question 2) |
| 3 | Does the Go `credentials` policy apply to every engine that calls the hooks, or to Pi only? | carried to spec (section 6, question 3) |
| 4 | How does a Pi `read` reach gabo: through `--pre-write` with a new optional `gabo_facts` field, or a new check mode? | carried to spec (section 6, question 4) |
| 5 | Where are the probe records (direct sessions, Track 2) kept? | carried to spec (section 6, question 5) |

## Links

| kind | reference |
|---|---|
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) (not written yet) |
| related intent | 0001-claude-code-plugin, 0002-codex-plugin, 0003-pi-package, 0004-opencode-runtime, 0019-talk-to-cloud-agent-sessions, 0028-deterministic-hooks-as-locks, 0030-agent-evals-when-skills-change |
