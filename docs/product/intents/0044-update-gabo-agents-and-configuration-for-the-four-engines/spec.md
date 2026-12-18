# Spec 0044 Update gabo agents and configuration for the four engines

| field | value |
|---|---|
| intent | [0044-update-gabo-agents-and-configuration-for-the-four-engines](intent.md) |
| status | Accepted 2026-12-17 by the owner (section 7) |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-17 |

Fixed questions (auto mode, **Proposed (auto)** answers): Q1 and Q2 in section 1, Q3 in section 2, Q4 and Q5 in sections 3 and 4 (not applicable), Q6 in section 5, Q7 in section 6, Q8 in section 7. The engines are already installed and logged in (L3): no requirement installs or logs in to one. "The four" are `claude`, `codex`, `opencode`, `pi` (`apps/cli/internal/engineconfig/engines.go:12-20`).

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The gabo configuration shall name the four engines. The owner shall apply, in `gabo.yaml` (a human-only path): `runtimes.assistant: [claude, codex, opencode, pi]`; `runtimes.coder` and `runtimes.reviewer` unchanged at `session` (a single engine name or `session`, `apps/cli/internal/config/config.go:300`, so a per-engine value is not expressible; the engine of an eval is chosen with `--engine`); `models.<engine>.<role>` for `codex`, `opencode` and `pi` as the owner names them, or unset (engine default, no key written); the slot adapters kept as they are (D1). | Given the edited `gabo.yaml`, When `gabo check` runs, Then it prints no `✗` for `runtimes`, `models` or `slots` and lists the four engines. Given a role with no `models.<engine>.<role>` and no `models.<engine>.default`, Then the built agent file carries no model key. The PR of this intent edits no human-only path. | `gabo check` on the owner's `gabo.yaml`; skill text check of `gabo-runtime-<engine>` model rules |
| S2 | Each engine's agents shall be built at the 0.16.0 catalog from `apps/cli/internal/skills/gabo-agent-templates/agents.yaml` by its `gabo-runtime-<engine>` skill (build steps, probe, checks, grants for Pi, main-session entry), one file per `agents` entry and no other: 11 per engine (`gabo-assistant`, `gabo-pm`, `gabo-dev-lead`, `gabo-db-master`, `gabo-frontend`, `gabo-plan-reviewer`, `gabo-worker-coder`, `gabo-worker-design`, `gabo-worker-math`, `gabo-worker-docs` and the alias `gabo-coder`), in `.claude/agents` (rebuilt: today 0.10.0), `.codex/agents`, `.opencode/agents` and `.pi/agents`, each with its `gabo-version` and `gabo-engine` lines. The alias `gabo-coder` is built like `gabo-worker-coder` and the build report carries the alias warning (one minor release as an alias, then a former agent: `apps/cli/internal/slices/check/formeragent.go:16`). The credential deny list is written per engine by `gabo init` in the engine's own format, and Pi reports `not run: credential deny list: Pi has no native deny format` (`apps/cli/internal/engineconfig/credentials.go:155`). | Given the build of each engine, Then the agent directory holds exactly the 11 files, every `gabo-version` reads the release version, and each main-session entry exists only for the engines in `runtimes.assistant`. Given Pi, Then the report states the deny list as not run, never as written. | `gabo check` per engine; directory listing; build report of each runtime skill |
| S3 | `gabo init` and `gabo check` shall pass with all four engines listed. | Given `runtimes.assistant: [claude, codex, opencode, pi]` and the built agents, When `gabo init` runs and then `gabo check`, Then the project-level engine keys (`.claude/settings.json`, `.codex/config.toml`, `.pi/settings.json`, the OpenCode config) are written or kept with the report, the credential deny list is present for Claude, Codex and OpenCode, and `gabo check` exits 0 with no `✗` line. A line that cannot be checked reads `not run: <reason>`, never `✓`. | `go -C apps/cli build ./...`, `go -C apps/cli vet ./...`, `go -C apps/cli test ./...`; `gabo init` and `gabo check` in a disposable copy first, then on the owner's repository |
| S4 | Every step that starts an engine session shall need the owner's explicit authorization naming the engine and the step, each time, and shall use only that engine's existing user-level login. | Given the table in section 2 (D3), Then each step marked "owner authorizes" runs only after a message of the owner that names the engine and the step; an earlier general instruction (for example "configure the four") authorizes none of them. No step reads, copies, prints or pastes a credential, token or auth file, or reuses an ambient session of another tool. A step without that authorization reads `not run: not authorized`. | Run report of each step names the authorization (the owner's message or `not run`) |
| S5 | The 0.16.0 release notes shall state, per engine, one of `verified` or `not verified`, and `verified` only after the observed run listed here. | Given an engine, Then its line reads `verified` only when all of: build done; `gabo check` ok; build probe passed (not `probe not run`); the eval case reached `eval.pass_threshold` (`gabo.yaml:58`, 1.0) in a saved report `gabo/eval/<head sha>/<run id>` with the head sha; each missing item is listed as `not run: <reason>`. Codex, OpenCode and Pi stay `not verified` until then. Never `verified` from a build, a check or the research alone, and never `verified` for the stop check on an engine without a stop hook (`not run: <engine> has no stop hook`, [0041/S7](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/spec.md)). A failed engine reads `not verified: <case> failed` and does not block the release, except Claude Code (D4). | Notes draft checked line by line against the run reports; owner publishes |

Non-goals: no install, upgrade or login of an engine; no change to `gabo.yaml` or any human-only path by this PR; no Go code; no change to the eval runner, the reviewer or the stop hooks; no claim of AI Act conformity or any statement about the product outside this repository.

## 2. Design

The change is configuration and generated files, built by the existing runtime skills (flexible tier, [intent 0010](../0010-gabo-init-writes-the-main-session-key/intent.md) pattern); `gabo init` writes the engine keys (intents 0013 and 0035 are Done). Readiness proof per engine (S5 bar), in order:

| step | claude | codex | opencode | pi |
|---|---|---|---|---|
| a. build of 11 agents (S2) | `.claude/agents` | `.codex/agents` | `.opencode/agents` | `.pi/agents` (grants of `gabo-runtime-pi`) |
| b. `gabo init` and `gabo check` (S3) | yes | yes | yes | yes |
| c. build probe (`gabo-runtime-<engine>` step 9 or builder step 4) | in a Claude session | only inside a Codex session, else `probe not run: run gabo-runtime-codex inside Codex` (`references/build-probe.md:7`) | inside an OpenCode session | inside a Pi session |
| d. one eval case, `eval.runs_per_task` runs (3, `gabo.yaml`) | `eval-run.sh run --engine claude` | `--engine codex` | `--engine opencode` | `--engine pi` |
| e. stop check | hook fixture test (`gabo-outcome-stop.test.sh`) | `not run: codex has no stop hook` unless 0041 T42 ships one | same, `not run` | same, `not run` |

The pass bar is `eval.pass_threshold` 1.0: a case passes only when all its runs pass (report line `case <id> on <e>: pass rate <rate> (<k> of <n> runs)`). The accepted baseline `evals/baseline/baseline.json` is Claude only (2 tasks, 2026-11-15); the first complete run on another engine is offered to the owner as its baseline and becomes one only when the owner accepts it. Claude's reference run (14 of 15 runs) is below the bar, so Claude is not `verified` either until a run on the release head reaches 1.0.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Slot adapters per engine | (a) keep the single `slots.<slot>.adapter` paths under `.claude/skills` and let each build make the fixed-name links in the engine's skill directory; (b) move the adapters to `.gabo/skills` | (a). **Proposed (auto):** a slot has one adapter path, the runtime skills already link it per engine (`gabo-runtime-builder` step 3), and (b) edits human-only paths for no gain | An engine that cannot follow the link makes its probe fail, then the owner is asked (builder rule) |
| D2 | When the agents are built | (a) now at catalog 0.10.0; (b) on the release candidate head once the owner sets 0.16.0 | (b). **Proposed (auto):** the agent files carry `gabo-version`; a build at 0.10.0 would be rebuilt and prove nothing for 0.16.0 | Builds, checks and proofs run on one head; the 0041 PRs change no version (0041/S11) |
| D3 | Authorization per step | (a) one blanket authorization; (b) per engine and step | (b) (S4). Table below | The run report names each authorization |
| D4 | What a failed engine proof means for the release | (a) any engine failure blocks 0.16.0; (b) Claude Code failure blocks, others become `not verified` | (b). **Proposed (auto):** [0041/S10](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/spec.md) keeps the change only when the cases reach the threshold on the engines that run; the other three have never run | The notes carry the failing case; a follow-up issue is opened per failed engine |
| D5 | Pi credential deny list | (a) block the release; (b) state `not run` | (b). **Proposed (auto):** Pi has no native deny format (`credentials.go:8`) | Notes say Pi has no credential deny list |

Steps and who authorizes them (S4):

| step | claude | codex | opencode | pi | authorization |
|---|---|---|---|---|---|
| Edit `gabo.yaml` (S1) | owner | | | | owner edits and merges (human-only path) |
| Build agents and write `.claude/`, `.codex/`, `.agents/`, `.pi/`, `.opencode/` (S2) | agent proposes | agent proposes | agent proposes | agent proposes | owner merges; no model request |
| `gabo init`, `gabo check`, read-only `<engine> --version` and `--help` | yes | yes | yes | yes | none beyond the task; no model request |
| Build probe (one model request each) | owner authorizes | owner authorizes | owner authorizes | owner authorizes | per engine; runs inside that engine's session |
| Eval case (`eval.runs_per_task` runs each, owner's HOME and login, head hooks run with the owner's privileges: `gabo-eval-runner/SKILL.md:50`) | owner authorizes | owner authorizes | owner authorizes | owner authorizes | per engine, naming the case, `eval.cap` (15 task runs per eval run, 300 turns per run) and the head sha |
| Save the eval report to memory | yes | yes | yes | yes | none; internal bookkeeping |
| Release notes, tag, publish | owner | owner | owner | owner | the owner's decision (0041 question 5) |

## 3. UX and app flow (optional)

Not applicable: no user-facing surface; the change is configuration, generated agent files and release-note wording.

## 4. DB migration steps (optional)

Not applicable: the change alters no stored data.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| `review.human_only_paths` (`gabo.yaml:53`) | The change edits `gabo.yaml` and the engine directories | The agent proposes and builds; the owner edits `gabo.yaml` and merges the generated files (S1, S2) |
| Organization rule: nothing is verified without the observed run | The owner's goal "ready" could be read as verified | S5: `verified` only with the run; otherwise `not verified` |
| 0041/S11 (no version number changes in the 0041 PRs) | Agent files carry `gabo-version` | D2: the builds follow the owner's version decision |
| TRD D8 role separation | none: this spec was written by gabo-pm alone | none |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Which model (and effort) per role for Codex, OpenCode and Pi? | answered: answered by the owner, 2026-12-17: the Proposed (auto) answer, accepted as proposed (section 7): none set, so the engine default applies and no model key is written |
| 2 | Which one eval case runs on the four engines? | answered: answered by the owner, 2026-12-17: the Proposed (auto) answer, accepted as proposed (section 7): `eval-001`, the case already in the accepted baseline |
| 3 | Is D4 right: only a Claude Code failure blocks 0.16.0? | answered: answered by the owner, 2026-12-17: the Proposed (auto) answer, accepted as proposed (section 7): yes (D4) |
| 4 | Is D2 right: agents are built on the release candidate head after the owner sets 0.16.0? | answered: answered by the owner, 2026-12-17: the Proposed (auto) answer, accepted as proposed (section 7): yes (D2) |

Carried elsewhere: whether gabo ships a Codex stop check stays [0041 question 13](../0041-profile-workers-human-like-review-and-measured-skills-follow-up/spec.md); here it reads `not run`.

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas (owner) | 2026-12-17 | Acceptance of this spec and answers to section 6 questions 1 to 4 (the four Proposed (auto) answers, accepted as proposed). Asked by the assistant: "¿Aceptas las respuestas propuestas, o quieres cambiar alguna?" (English: "Do you accept the proposed answers, or do you want to change any?"). Owner's literal reply (Spanish, typos kept): "as apruebio inicia" (English reading: "he approved, start"). Resolver: owner, mode: manual. Recorded by gabo-pm at the owner's instruction, relayed by the assistant; the owner confirms or corrects it in the review of this PR. |
