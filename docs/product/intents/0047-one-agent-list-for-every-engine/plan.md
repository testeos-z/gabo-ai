# Plan 0047 One agent list for every engine

| field | value |
|---|---|
| intent | [0047-one-agent-list-for-every-engine](intent.md) |
| spec | [spec](spec.md) |
| status | Approved by the owner 2026-12-21 ("plan aprobado"; open questions 1-5 resolved with the recommended answers: "si aplica las recomendaciones", mode manual). Tracker: intent #1466 under card #171; tasks T1-T23 = #1467-#1489 (T<n> = #<1466+n>) |
| owner | gabo-dev-lead |
| date | 2026-12-21 |

The spec is Accepted (owner "si acepto", 2026-12-21, spec section 7). The fixed-question answers below were proposed by the dev lead and approved by the owner with the plan on 2026-12-21 ("plan aprobado"); the five open questions are resolved decisions (section "Resolved decisions", recorded in memory under `gabo/decision/i0047/plan-q1` to `plan-q5`).

**S11 waits for intent 0046.** Only T20 (`gabo reviewer head`) depends on 0046: it wraps the reviewer runner that 0046/T7 changes. Every other task can land before 0046. As a mechanical guard, the tracker holds an extra blocked-by edge from the 0046 intent issue (#1453) onto T20; it is a tracker-only gate, not a plan dependency, and is removed when #1453 closes.

**Supersedes parts of intent 0035.** This spec supersedes 0035 S6 and D5 (gabo writes no Pi model and no `subagents.json`) and 0035 S4 (runtime skills write the Claude model from `gabo.yaml`). T22 writes the superseded notes in the 0035 spec and plan and the matching TRD amendments, as a docs-only PR.

## Fixed questions (answers approved by the owner 2026-12-21)

| # | question | proposed answer | tradeoff |
|---|---|---|---|
| Q1 | Build order | Steps below: config and probe domain first, then recipe and lock, the renderer core, four engine renderers, links and the main-session entry, migration, `gabo check`, skills, live conformance, docs. Reason: each layer consumes the one before; the renderers share one core and one lock. | Longer critical path (T8 gates ten tasks) in exchange for one renderer shape. |
| Q2 | Tasks of about 400 changed lines | 23 tasks (T1-T23), one engine renderer per task, the two `gabo check` parts split. | More PRs to review; each is small and golden-tested. |
| Q3 | Spec refs per task | Column `spec refs`. | — |
| Q4 | Dependencies | Columns `depends_on` and `unblocks`, mirrored and acyclic; one cross-intent edge, T20 on `0046/T7`. | — |
| Q5 | Test-first acceptance and size | Column `acceptance` (each ends with its `gabo check impact`) and `size`. | — |
| Q6 | Every requirement covered | Yes: S1-S19 and D1-D13 each have at least one task (coverage table below). | — |
| Q7 | Risks | Section "Risks to the plan". | — |
| Q8 | Undecided | Section "Open questions". | — |
| Q9 | `gabo check` update | Yes: T2 (deprecated keys, Claude aliases), T6 (canonical prompts), T16 (single-list guard on the lock, stamp checks retired), T17 (model drift against the resolver). | — |

## Steps

1. Configuration (T1, T2; S5, S8 alias rule, S19, D4, D13): `models.tiers` and `models.agents`, the `session` default, the deprecated 0035 keys and the Claude alias check. This is the first `gabo check` update (TRD 8.5).
2. Probe domain (T3; S14, D12): the `.gabo/engines.probe.json` shape, its reader and `gabo engines probe` with fake engines. The renderer (T8) and `gabo models resolve` (T5) read the results file, so the domain lands before them. Engine drivers follow (T4), including the Codex trusted-project check.
3. On-demand models (T5, S7, S8, D5): `gabo models resolve`, reading T1, T2 and the probe results.
4. Recipe and lock, in parallel (T6, T7; S1, S10 `spawn`, S12, S17 merge, D9, D11): the canonical prompts under `.gabo/agents/`, merged from the section 0.2 inventory, and `.gabo/agents.lock`. Canonical prompts are catalog files, embedded in the binary and installed by `gabo init` and `gabo update` through the existing catalog copy, so the catalog hash covers them.
5. Renderer core (T8; S2, S3, D1, D2, D12): slice `internal/slices/agentsbuild/`, `gabo agents build [--engine]`, pointer body, inline fallback driven by the probe results.
6. Engine renderers in parallel (T9 Claude, T10 OpenCode, T11 Codex, T12 Pi with `subagents.json`; S6, S8 file fallback, S9, S10, D3, D6, D7).
7. Links and main-session entry (T13, T14; S3, S4, S13, spec F5): skill links, `CLAUDE.md -> AGENTS.md`, the assistant file and the `GABO_ASSISTANT` block, all rendered by Go. `gabo agents build` writes the block, closing the writer question of intent 0010 D3 (resolved decision 2).
8. Migration (T15; S15, D10): `gabo init` and `gabo update` replace locked untouched files, keep edited ones, and replace pre-lock files only with `--replace-prelock` and a backup.
9. `gabo check` (T16, T17; S1, S8, S9, S12, S16): the single-list guard on the lock replaces the four stamp checks; model drift is computed from the T1 resolver and replaces the 0035 T13 check.
10. Skills (T18, T19; S7, S17, S18): runtime skills call `gabo agents build`; templates and body-editing steps are retired; cycle and assistant call `gabo models resolve` before every launch.
11. Live conformance (T21; S14, S17 evidence): the probe on each installed engine, Codex in a project the owner has trusted, and one wave task per role per engine.
12. S11 after 0046 (T20; D8): `gabo reviewer head` and the canonical coder prompt without reviewer paths.
13. 0035 and TRD amendment (T22), then user docs, MIGRATIONS and release note (T23).

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none. A removed task keeps its row, marked "(removed <YYYY-MM-DD>)", and the traceability check ignores it.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | `models.tiers` and `models.agents` config and the tier resolver | S5, D4 | — | T2, T5, T9, T10, T12, T17 | Test first: `internal/config` table tests fail until no `models` key resolves every agent to `session` on every engine; `models.agents.gabo-worker-coder: fast` with `models.tiers.claude.fast: haiku` resolves to `haiku` on Claude and to `session` on Codex with `! tier fast unmapped on codex`; an unknown tier, an unknown agent id (checked against `agents.yaml`) or a mapped `session` fails naming the key; tiers are only `fast`, `standard`, `deep`. The JSON Schema and its embedded copies accept the new keys. Edit surface: `internal/config` (new `tiers.go`, `schema.go`, schema file), key class table (both keys class B, resolved decision 4). gabo check impact: updated, through the schema validation it already runs. | M |
| T2 | Deprecated `models.<engine>.<role>` and Claude alias validation | S8, S19, D13 | T1 | T5, T17 | Test first: tests fail until this repository's `models.claude.coder: haiku` resolves the coder to `haiku` on Claude and prints `! models.<engine>.<role> is deprecated; use models.agents and models.tiers` once; `models.agents` wins when both name the same agent; `models.tiers.claude.fast: claude-haiku-x` makes `gabo check` print `✗ models.tiers.claude.fast: Claude launches take aliases only (haiku, sonnet, opus, inherit)` with exit 1. Edit surface: `internal/config` (`rolekeys.go`, `roleresolve.go`, new deprecation path), `internal/slices/check`. gabo check impact: updated (alias failure, deprecation warning). | S |
| T3 | Probe domain, `.gabo/engines.probe.json` and `gabo engines probe` with fake engines | S14, D12 | — | T4, T5, T8 | Test first: use-case tests with a fake engine port fail until the probe writes one JSON object listing, per engine, its version and checks (a) symlinked agent loads, (b) no-model agent inherits, (c) per-launch model channel for subagents, (d) thin-pointer canary, each `pass`, `fail` or `not run: <reason>`; the scratch project is created under the user's home, never `/tmp`; a Codex engine reporting an untrusted project yields `codex: not run: trust <path> first` with exit 0; no write outside the scratch project and `.gabo/engines.probe.json`. A reader returns the last result per engine for T5 and T8; a missing file reads as "no probe"; the file is committed team data (resolved decision 1). Edit surface: new slice `internal/slices/enginesprobe/` (usecase, ports, command), `cmd/gabo/main.go`. gabo check impact: none; the file is read by the renderer, and T16 reports a missing canonical source, not a missing probe. | M |
| T4 | Probe engine drivers for Claude, OpenCode, Codex and Pi | S14 | T3 | T21 | Test first: adapter tests with a recorded-command runner fail until each driver builds its scratch agents (a symlinked agent, a no-model agent, a pointer agent whose canonical prompt holds a canary phrase), runs the engine headless through the `execrunner` port, and maps output to the four checks; the Codex driver reads (never writes) the user's trust state for the scratch path and returns `not run` with the one step to trust it when untrusted; an engine not installed is `not run: not installed`. The method each driver uses (CLI flags, trust lookup) is cited from engine docs or source in the task PR. Edit surface: `internal/slices/enginesprobe/adapters/`. gabo check impact: none. | L |
| T5 | `gabo models resolve <id> --engine <e> [--tier <t>]` | S7, S8, D5 | T1, T2, T3 | T19 | Test first: golden-output use-case tests fail until `--tier deep` with `models.tiers.codex.deep: gpt-x` prints `gpt-x launch`; `--tier` wins over `models.agents`; Pi with any tier prints `not applied: pi has no per-launch model channel` and exits 0; OpenCode prints `launch` or `file` according to the probe result (c), and `file` when no probe exists only if the T10 fallback applies; Claude prints an alias or `session`; user-layer values (0034) apply here and never in a file. Edit surface: new slice `internal/slices/modelsresolve/`, `cmd/gabo/main.go`. gabo check impact: none, the command is read-only. | M |
| T6 | Canonical prompts in `.gabo/agents/` merged from the inventory, and `spawn` | S1, S10, S17, D11 | — | T8, T20 | Test first: catalog and `internal/agentspec` tests fail until each `agents.yaml` row and `main_session` has exactly one canonical prompt at `.gabo/agents/<id>.md` (profile workers share one), none holds `{{`, none lives under `.agents/`, and `tools` accepts `spawn`. The merge follows spec 0.2: P8 text as is; P1 one "Skills" line; P2 "your engine, as stated in your agent file"; P6 the coder reads `wave.max_coder_turns` itself; P4 as `Engine notes: opencode`, P5 as `Engine notes: codex`; P3 (reviewer path) stays per engine inside `Engine notes: <engine>` until T20. A byte comparison test shows each canonical prompt plus its engine notes equals today's rendered body minus P1, P2, P6, P7. Embedded under `apps/cli/internal/agents/` and installed by the catalog copy. gabo check impact: updated (`✗ .gabo/agents/<id>.md: slot left in canonical prompt`, missing prompt). | M |
| T7 | `.gabo/agents.lock` domain and port | S12, D9 | — | T8, T15, T16 | Test first: unit tests fail until a lock row records path, engine, agent id, gabo version, recipe hash, sha256 of the written bytes and the body mode (`pointer` or `inline`); rows are sorted so the same inputs give the same lock bytes; reading an absent lock is empty; a malformed lock is an error naming the line. Edit surface: new package `internal/agentslock/` with an in-memory fake in `kerneltest`. gabo check impact: none here; T16 reads the lock. | S |
| T8 | `gabo agents build`: renderer core, pointer body and inline fallback | S2, S3, D1, D2, D12 | T3, T6, T7 | T9, T10, T11, T12, T13, T14, T15, T16 | Test first: use-case tests with an in-memory filesystem and a fake engine renderer fail until two runs give byte-identical files and lock; `runtimes` listing `claude` and `pi` writes only those; `--engine` limits to one; the body is the one pointer line of S3; an engine whose probe (d) recorded `fail` gets the canonical prompt with only its own `Engine notes` inline, lock mode `inline` and `! <engine>: canary failed; prompts rendered inline`; a later `pass` returns to the pointer; no probe means pointer; files are written only at gabo-owned paths (D3 table). Edit surface: new slice `internal/slices/agentsbuild/` (usecase, ports, command), `cmd/gabo/main.go`. gabo check impact: none here; T16 checks its output. | L |
| T9 | Claude renderer | S6, S10, D3, D7 | T1, T8 | T16, T18, T22 | Test first: golden files fail until each `.claude/agents/<id>.md` has only `name`, `description`, `model: inherit` (or the alias the resolver gives where S8 writes into the file; Claude has a launch channel so `inherit` for every tier), `tools` from the Claude capability table, `skills`, and the pointer or inline body; `gabo-worker-coder` without `spawn` omits `Agent`; no `gabo-version` line. Edit surface: `internal/slices/agentsbuild/adapters/claude.go`. gabo check impact: none here (T16, T17). | M |
| T10 | OpenCode renderer with the per-probe model fallback | S6, S8, S10, D3, D7 | T1, T8 | T16, T18 | Test first: golden files fail until each `.opencode/agents/<id>.md` has only `description`, `mode` (`primary` for the assistant, else `subagent`), `permissions` from the OpenCode capability table (no `spawn`: `subagent` denied), no `name`, no `model` while probe (c) is `pass` or absent, and the resolved team model in `model` (provider-qualified) only when (c) recorded `fail`, with the lock row naming it; a user-layer value never appears. Edit surface: `agentsbuild/adapters/opencode.go`. gabo check impact: none here (T16, T17). | M |
| T11 | Codex renderer | S6, S10, D3, D7 | T8 | T16, T18 | Test first: golden TOML fails until each `.codex/agents/<id>.toml` has only `name`, `description` and `developer_instructions` holding the pointer or inline body, no `model`, no stamp comment, and the build prints `! codex cannot restrict <capability>` once per capability Codex cannot restrict. Edit surface: `agentsbuild/adapters/codex.go`. gabo check impact: none here (T16). | S |
| T12 | Pi renderer and `.pi/subagents.json` `model_profiles` | S6, S9, S10, D3, D6, D7 | T1, T8 | T16, T18, T22 | Test first: golden files and JSON fixtures fail until each `.pi/agents/<id>.md` has only `name`, `description`, `tools` from the Pi table and no `model`; `subagents.json` gains `model_profiles.<id>` for each agent whose team tier resolves to a model on Pi, loses the gabo entries resolving to `session` (the alias `gabo-coder` included, fixing the F1 drift), keeps a user key `foo` and every non-gabo entry byte-for-byte, and is recorded in the lock; no subagent-package file is written. Edit surface: `agentsbuild/adapters/pi.go`, a JSON merge helper. gabo check impact: none here (T17). | M |
| T13 | Skill links and `CLAUDE.md -> AGENTS.md` | S4, S13 | T8 | T18 | Test first: filesystem-fake tests fail until `.agents/skills/<name>` and `.claude/skills/<name>` are relative links into `.gabo/skills/` for the engines in `runtimes`, no agent file is a link, `CLAUDE.md` is created as a relative link to `AGENTS.md` when absent and recorded in the lock, and a regular `CLAUDE.md` is left unchanged with `! CLAUDE.md is not a link to AGENTS.md`; former skill dirs (`.pi/skills`, `.opencode/skills`) lose only gabo links, as today. Edit surface: `agentsbuild` (links step). gabo check impact: none here (T16 covers lock rows of links). | M |
| T14 | Main-session entry rendered by Go | S3, S13 | T8 | T18 | Test first: golden tests fail until the Claude and OpenCode `gabo-assistant` files point to `.gabo/agents/gabo-assistant.md` like any agent, and the `GABO_ASSISTANT` block for Codex and Pi is written by `gabo agents build` into the first existing instructions file of the runtime skill's `metadata.main_session` order, stays at most 2048 bytes, keeps the scope and session-engine lines (intent 0013 S16), points to the canonical prompt, and replaces only the bytes between its markers. The settings keys stay with `gabo init` (intent 0010). Edit surface: `agentsbuild` (main-session step). gabo check impact: none; `mainsession.go` already checks the entry, and its fixtures are updated. | M |
| T15 | Lock-based migration in `gabo init` and `gabo update` | S15, D10 | T7, T8 | T18, T23 | Test first: use-case tests fail until a locked file matching its hash is replaced; an edited one is kept with `! <path> edited since the last build; left unchanged`; a file with a `gabo-version` stamp and no lock row is kept with `! <path> built before agents.lock`, and with `--replace-prelock` is copied to `.gabo/backup/agents-<timestamp>/` and then replaced; `.gabo/backup/` is added to `.gitignore`. Edit surface: `internal/slices/initcmd`, `internal/slices/update`, `gitignore.go`. gabo check impact: none here; T16 reports pre-lock files. | M |
| T16 | `gabo check` single-list guard on the lock | S1, S12, S16 | T7, T8, T9, T10, T11, T12 | T17 | Test first: check-slice tests fail until `.opencode/agents/gabo-old.md` with a gabo identity and no row prints `✗ orphan agent file`; a row without its file for an engine in `runtimes` fails; a file whose bytes differ from its lock hash fails with `next: gabo agents build`; a missing canonical prompt fails; each finding is one `✗` line with a `next:` step; the `gabo-version` stamp checks (`versions.go`, the stamp part of `mainsession.go` and `formeragent.go`) apply only to pre-lock files and report them as `built before agents.lock`. Edit surface: `internal/slices/check`. gabo check impact: updated in this task. | L |
| T17 | `gabo check` model drift against the resolver | S8, S9, S16 | T1, T2, T16 | T22, T23 | Test first: check tests fail until a hand-edited `model:` prints `✗ <path> model differs from gabo.yaml; next: gabo agents build`, a Claude file reading anything but `model: inherit` fails, a `subagents.json` gabo entry differing from the T1 resolution fails, a user-layer value is never compared, and the 0035 T13 check (`agentmodel.go`, `config.TeamModelSetting`) is replaced by the resolver path. Edit surface: `internal/slices/check/agentmodel.go`, its tests and fixtures. gabo check impact: updated in this task. | M |
| T18 | Runtime skills call `gabo agents build`; templates retired | S17, S18 | T9, T10, T11, T12, T13, T14, T15 | T21, T23 | Test first: catalog skill tests fail until each `gabo-runtime-*` build step is `gabo agents build --engine <engine>` with its output reported, no runtime skill contains body text of any agent or a body-editing step, `gabo-agent-templates/agents/` is removed with its slots, `gabo-agent-templates/SKILL.md` Hard Rules describe the recipe and the canonical prompts, and `gabo-runtime-builder` tells a new engine to add a Go renderer. Edit surface: `internal/skills/gabo-runtime-*`, `gabo-agent-templates`, `gabo-runtime-builder`. gabo check impact: none; T16 guards the output. | M |
| T19 | Cycle and assistant resolve the model before every launch | S7 | T5 | T21, T23 | Test first: skill text and fixture tests fail until `gabo-cycle` and `gabo-assistant` run `gabo models resolve <id> --engine <e> [--tier <t>]` before every launch and pass its value through the engine's launch channel (Claude Agent `model`, Codex `spawn_agent` or `codex exec -m`, OpenCode per the result), launch with no override on `session`, and record `not applied` lines in the ledger; neither skill reads `gabo.yaml` models itself. Edit surface: `internal/skills/gabo-cycle`, `gabo-assistant`. gabo check impact: none. | S |
| T20 | `gabo reviewer head <n> <sha>` and reviewer paths out of the coder prompt | S11, D8 | T6, 0046/T7 | — | Test first: use-case tests with a fake runner fail until `gabo reviewer head 12 <sha>` resolves the user-level reviewer of the current engine, runs the same `review-head.sh` the coder runs today and prints its verdict line; then the catalog test fails until the canonical coder prompt contains no `reviewer.sh` path and its `Engine notes` lose the P3 lines; the S14 canary (d) is rerun on each engine and recorded in the PR. Edit surface: `internal/slices/reviewermodel` command group (new `head` subcommand), `.gabo/agents/gabo-worker-coder.md`. Tracker gate: #1453. gabo check impact: none; T6's slot check already covers the prompt. | M |
| T21 | Live conformance probe per engine, Codex in a trusted project | S14, S17, D12 | T4, T18, T19 | T23 | Check: `gabo engines probe` runs on Claude Code, OpenCode, Pi and Codex installed on the build host; for Codex the owner trusts the scratch path with the one step the probe printed, then the probe reruns live (gabo never edits the user's Codex config). `probes.md` in this intent folder records, per engine and version, checks (a)-(d), the OpenCode per-launch channel inside the Task tool (decides S8 for T10), and one wave task per role per engine on the rendered files (S17 evidence). A `fail` on (d) is shown as inline mode in a rebuild; a finding that contradicts the spec opens a plan change (J6). gabo check impact: none, docs note and probe file only. | M |
| T22 | Amend intent 0035 and the TRD | S6, S8, S9, D5, D6 | T9, T12, T17 | T23 | Check: structural readback shows 0035 spec S4, S6 and D5 and plan T9 to T13 marked "Superseded by intent 0047" with the replacing ids (S6, S8, S9, D5, D6, S16), the 0035 A1.1 note pointing to 0047 D6, TRD 8.1 "Agent building (D24)" amended (Go renders, canonical prompts, lock, no stamps), TRD D32 amended for tiers and launch-first, and TRD 9.4 listing `gabo agents build`, `gabo models resolve`, `gabo engines probe`. Docs-only PR touching `docs/product` (D7), never inside a code PR. gabo check impact: none. | S |
| T23 | User docs, help text, MIGRATIONS and release note | S5, S7, S14, S15, S19 | T15, T17, T18, T19, T21, T22 | — | Check: a docs test and structural readback confirm the public docs describe `models.tiers`, `models.agents`, `session`, the launch channel per engine and the Pi file route, `gabo agents build`, `gabo models resolve`, `gabo engines probe` and the Codex trust step, the lock and `--replace-prelock`; `MIGRATIONS.md` and the release note carry the 0035 keys as deprecated for one minor release and the one-time migration; command help matches. gabo check impact: none. | S |

### Coverage

| ref | tasks |
|---|---|
| S1 | T6, T16 |
| S2 | T8 |
| S3 | T8, T14 |
| S4 | T13 |
| S5 | T1, T23 |
| S6 | T9, T10, T11, T12, T22 |
| S7 | T5, T19, T23 |
| S8 | T2, T5, T10, T17, T22 |
| S9 | T12, T17, T22 |
| S10 | T6, T9, T10, T11, T12 |
| S11 | T20 |
| S12 | T7, T16 |
| S13 | T13, T14 |
| S14 | T3, T4, T21, T23 |
| S15 | T15, T23 |
| S16 | T16, T17 |
| S17 | T6, T18, T21 |
| S18 | T18 |
| S19 | T2, T23 |
| D1, D2 | T8 |
| D3, D7 | T9, T10, T11, T12 |
| D4 | T1 |
| D5 | T5, T22 |
| D6 | T12, T22 |
| D8 | T20 |
| D9 | T7 |
| D10 | T15 |
| D11 | T6 |
| D12 | T3, T8, T21 |
| D13 | T2 |

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| The thin pointer is not read first on some engine (D12) | T8, T21, every wave after T18 | The canary (d) falls back to inline per engine; T21 runs it live before T18's skills reach any project; T20 reruns it. |
| `.gabo/engines.probe.json` differs per machine, so a committed agent file could change with who ran the probe | T3, T8, T10, T16 | Resolved decision 1: the file is committed team data, refreshed by the owner on engine upgrades; a missing probe still means pointer and launch-first. |
| The Codex live check needs the owner to trust a scratch project; it cannot run unattended | T21 | The probe prints the one step and reports `not run` with exit 0; T21 is a human-in-the-loop task, scheduled last in its wave. |
| A probe finding contradicts the spec (no OpenCode channel inside Task, a Pi or Codex loading rule) | T10, T12, T21 | T10 implements both branches from the probe file; a contradiction opens a plan change (J6) instead of editing the spec. |
| T8 is a single gate for ten tasks | T9-T16 | T8 lands with a fake renderer and fixed interfaces; renderers then run in parallel. |
| Removing stamp checks weakens `gabo check` during the migration window | T16 | Stamp checks stay for pre-lock files only; T16 lands after all four renderers. |
| Tier values cannot express effort or provider (resolved decision 3) | T1, T5, T10, T12 | Tiers carry the model string in each engine's 0035 format; effort and provider keys keep working under S19. |
| Engine agent dirs, `gabo.yaml` and skill text are human-only paths | T9-T14 fixtures, T18, T19, this repository's own migration | Fixtures live under `testdata/`; task PRs are merged by the owner; this repository's migration is an owner step after T23 (resolved decision 5). |
| Intent 0046 slips | T20 only | Every other task is independent; the coder prompt keeps per-engine reviewer paths in `Engine notes` until T20. |

## Resolved decisions

Answered by the owner on 2026-12-21 ("si aplica las recomendaciones", mode manual; memory `gabo/decision/i0047/plan-q1` to `plan-q5`).

| # | question | decision |
|---|---|---|
| 1 | Is `.gabo/engines.probe.json` committed team data or a per-user gitignored file? | Committed team data: it decides committed file content (S3 inline mode, S8 file model), and agent files must not change per user (intent 0035). The owner refreshes it on engine upgrades (T3, T21). |
| 2 | Does `gabo agents build` write the Codex and Pi `GABO_ASSISTANT` block (intent 0010 D3 writer question)? | Yes (T14): no agent edits instruction files by hand. |
| 3 | How does a tier express Codex `reasoning_effort` and the OpenCode provider? | Tier values use each engine's 0035 format (OpenCode `provider/model#variant`); `effort.*` and `provider.*` keep working as deprecated keys under S19 (T1, T2); tier-level effort is a follow-up intent. |
| 4 | Key class of `models.tiers` and `models.agents` (intent 0034)? | Class B: a user layer may override them, applied only at launch through T5, never in a file (T1). |
| 5 | Who migrates this repository (`gabo.yaml` tiers, `gabo update --replace-prelock`, `.pi/subagents.json`), touching human-only paths? | The owner, after T23, outside this plan's tasks. |

## Open questions

None.
