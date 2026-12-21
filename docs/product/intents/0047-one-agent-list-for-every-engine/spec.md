# Spec 0047 One agent list for every engine

| field | value |
|---|---|
| intent | [0047-one-agent-list-for-every-engine](intent.md) |
| status | Accepted (owner, 2026-12-21, section 7) |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-21 |

## 0. Current behavior this spec builds on

### 0.1 Facts

| fact | evidence |
|---|---|
| `agents.yaml` already lists every agent with engine-neutral `tools` (`read`, `search`, `edit`, `shell`, `git`, `tracker`, `repository-host`, `memory`, `web`, `skills`) and one body template per agent; runtime skills turn each row into the engine's file. | `.gabo/skills/gabo-agent-templates/agents.yaml`, `.gabo/skills/gabo-agent-templates/SKILL.md` (Hard Rules, Slots) |
| The build is done by an agent following a runtime skill (`gabo-runtime-claude`, `-codex`, `-opencode`, `-pi`), not by the `gabo` binary; Go only validates the spec (`internal/agentspec`) and checks the stamps (`gabo check`). | `gabo-agent-templates/SKILL.md` (Activation Contract, Spec Fields) |
| Four stamp formats: Claude and Pi frontmatter keys `gabo-version`/`gabo-engine`; OpenCode HTML comments `<!-- gabo-version: -->`; Codex TOML comments `# gabo-version:`. | `.claude/agents/gabo-pm.md:12-13`, `.pi/agents/gabo-pm.md:5-6`, `.opencode/agents/gabo-pm.md:8-9`, `.codex/agents/gabo-pm.toml:1-2` |
| Models are copied into files: Claude frontmatter `model:` from `models.claude.<role>` (`gabo.yaml:85-92`); Pi frontmatter `model:` and `.pi/subagents.json` `model_profiles` (six agents, untracked, outranks frontmatter); OpenCode and Codex files carry no model. | `.claude/agents/*.md`, `.pi/agents/*.md`, `.pi/subagents.json` |
| Intent 0035 S6 and D5 say gabo writes no Pi model and no `subagents.json`; the files in this repository carry one anyway (built with gabo 0.16.0). | `docs/product/intents/0035-per-engine-role-models/spec.md` S6, D5; `.pi/agents/gabo-pm.md:4` |
| Every agent file of this repository is stale against the catalog (0.20.0 and 0.16.0 vs 0.22.2): `gabo check` reports 40 `built with` errors on 2026-12-21. | `gabo check` output, 2026-12-21 |
| Pi discovers project agents in `<cwd>/.agents/*.md` (non-recursive), `.pi/agents` and `.pi/subagents`; Codex discovers `.toml` files recursively under its agents directory; both follow symlinks. | intent 0047 Constraints (research 2026-12-21) |
| The coder prompt names a per-engine absolute path to the user-level reviewer script (slot `{{reviewer_script}}`). | `gabo-agent-templates/SKILL.md` Slots; section 0.2 row P3 |
| Only `AGENTS.md` exists at the repository root; there is no `CLAUDE.md`, so Claude Code reads no project instructions file today. | repository root listing, 2026-12-21 |

### 0.2 Per-engine prompt-difference inventory (intent question 11)

Built on 2026-12-21 from the files of this repository: every agent body compared with its Claude body (frontmatter and stamp lines removed, blank lines ignored), and every frontmatter compared key by key. Agents compared: `gabo-pm`, `gabo-dev-lead`, `gabo-db-master`, `gabo-frontend`, `gabo-plan-reviewer`, `gabo-worker-coder`, `gabo-coder`, `gabo-worker-design`, `gabo-worker-math`, `gabo-worker-docs`, and the main-session `gabo-assistant`.

Body differences:

| id | difference | engines | agents | source of the difference | unify as |
|---|---|---|---|---|---|
| P1 | How skills are loaded: Claude lists them in frontmatter `skills:` and has no body line; OpenCode and Pi add `Skills: before work read .agents/skills/<name>/SKILL.md for each of ...` (Pi with backticks, OpenCode without); Codex adds `Load these skills by name before work: ...` at the end. | all | all | runtime skills | One canonical "Skills" line in the canonical prompt; Claude may keep `skills:` as the engine's native preload (D3). |
| P2 | Engine name inside the body: the coder's review request reads `... engine claude` / `opencode` / `pi` / `codex` (slot `{{engine}}`). | all | coder, alias | template slot | The thin file states the engine (S3); the canonical prompt says "your engine, as stated in your agent file". |
| P3 | Reviewer script path: `${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills/...`, `${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/...` (OpenCode), `${GENTLE_PI_AGENT_HOME:-${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}}/skills/...` (Pi), `$HOME/.agents/skills/...` (Codex), each ending `gabo-reviewer/scripts/reviewer.sh`. | all | coder, alias | slot `{{reviewer_script}}` | The engine-neutral review entry point (S11). |
| P4 | OpenCode only: an extra first paragraph telling the coder to pass the worktree as `workdir` on every `shell` call, use absolute paths for `read`, `edit`, `write`, `patch`, and stop BLOCKED when `git rev-parse --show-toplevel` differs. | opencode | coder, alias | `gabo-runtime-opencode/references/build-steps.md` | An "Engine notes: opencode" section of the canonical coder prompt. |
| P5 | Codex only: `You launch no agent except the fresh-context verifier below` becomes `You launch no agent`, and the verifier line is replaced so the assistant runs the verifier and relays its result (intent 0039 S5, D5). | codex | coder, alias | `gabo-runtime-codex/SKILL.md` step 76 (fenced blocks `codex-coder-launch`, `codex-coder-verifier`) | An "Engine notes: codex" section of the canonical coder prompt. |
| P6 | Turn limit line (`{{turn_limit_line}}`) from `wave.max_coder_turns`: absent in every file of this repository (the key is unset). | all | coder, alias | template slot | The canonical prompt tells the coder to read `wave.max_coder_turns` itself; no value copied (S5 principle). |
| P7 | Version and engine stamps: four formats (section 0.1). | all | all | runtime skills | `.gabo/agents.lock` (S12) plus the engine line of S3. |
| P8 | Every other body byte (role, rules, outcome contract) is identical across the four engines for every agent. | — | all | shared template | Becomes the canonical prompt as is. |

Frontmatter and permission differences:

| id | difference | engines | agents | unify as |
|---|---|---|---|---|
| F1 | Model: Claude `model:` (`sonnet` for pm, dev-lead, plan-reviewer; `haiku` for db-master, frontend, coder and alias; none for the three profile workers and the assistant); Pi `model: opencode-go/muse-spark-1.3-contributor` on six agents including `gabo-coder` but not `gabo-worker-coder` (alias drift); OpenCode and Codex none. | claude, pi | all | Tiers (S5-S9). |
| F2 | Tools: Claude a tool list (`Read, Grep, Glob, Edit, Write, Bash, mcp__engram__*, WebFetch, WebSearch, Skill` for pm); Pi a tool list (`read, grep, find, ls, edit, write, bash, web_search, fetch_content, mem_*`); OpenCode deny rules under `permissions` (`subagent` denied for all, `skill gabo-reviewer` denied, `engram_*`, `webfetch`, `websearch` denied for the coder); Codex no restriction at all. | all | all | Capability map (S10). |
| F3 | Name: Claude, Pi and Codex carry `name`; OpenCode takes the file name. | opencode | all | Engine renderer rule (D3). |
| F4 | Mode: OpenCode `mode: subagent` (the assistant `mode: primary`); no other engine has it. | opencode | all | Engine renderer rule (D3). |
| F5 | Main session: Claude and OpenCode have a `gabo-assistant` agent file; Codex and Pi use the `GABO_ASSISTANT` block in `AGENTS.md`. | all | assistant | Unchanged in shape; the block and the file both point to the canonical prompt (S3, S13). |

## 1. Requirements

Guiding principle (owner L1-L3): one recipe per agent; every engine file is a thin, deterministic rendering of it that carries no value able to disagree with the recipe or `gabo.yaml`.

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The recipe shall be `agents.yaml` plus one canonical prompt per agent at `.gabo/agents/<id>.md` (and `.gabo/agents/gabo-assistant.md` for the main session). A canonical prompt is plain Markdown with no slots and no engine-specific syntax, except clearly headed `Engine notes: <engine>` sections. Canonical prompts never live under `.agents/` (Pi would load them as agents). | Given the catalog Then each `agents.yaml` row and the `main_session` entry has exactly one canonical prompt; Given a canonical prompt with `{{` Then `gabo check` fails `✗ .gabo/agents/<id>.md: slot left in canonical prompt`. | Go unit tests of `internal/agentspec`; catalog test |
| S2 | `gabo agents build [--engine <e>]` shall render, in Go and deterministically, every engine file from the recipe and the team layer of `gabo.yaml`: the same inputs produce byte-identical files. It writes only gabo-owned files (section D3 table) and updates `.gabo/agents.lock`. | Given the same recipe and `gabo.yaml` Then two runs produce identical bytes; Given `runtimes` lists `claude` and `pi` Then only those engines' files are written. | Go use-case tests with an in-memory filesystem; golden files per engine |
| S3 | Each rendered engine file shall carry only the engine's minimal header (D3 table) and a body of one pointer: `You are <id> (<role>). Engine: <engine>. Before any other step, read and follow .gabo/agents/<id>.md, including its "Engine notes: <engine>" section.` Only for an engine whose last S14 canary check (d) recorded `fail`, the renderer writes instead the canonical prompt inline (the prompt's common text plus that engine's `Engine notes` section, byte-for-byte), records the inline mode in the lock, and prints `! <engine>: canary failed; prompts rendered inline` (D12, owner L5). | Given a rendered file on an engine whose canary passed or was not run Then its body is that one line (Codex: the value of `developer_instructions`) and no rule text of the canonical prompt appears in it; Given an engine whose canary recorded `fail` Then its body equals the canonical prompt with that engine's notes and the lock row says `inline`; Given the canary passes again Then the next build returns to the pointer. | Golden files for both modes |
| S4 | Where an engine reads a file whose whole format matches a gabo source, gabo shall link it (relative symlink) instead of copying it: the skill directories (as today) and the instructions file of S13. Agent files are rendered, never linked, because no engine's agent format equals the canonical prompt (intent Constraints). | Given `gabo agents build` Then `.agents/skills/<name>` and `.claude/skills/<name>` are relative links into `.gabo/skills/`; no agent file is a link. | Go tests on the filesystem fake; `gabo check` |
| S5 | `gabo.yaml` shall accept `models.tiers.<engine>.<tier>` (tiers `fast`, `standard`, `deep`; values free text) and `models.agents.<id>: <tier or session>`. `session` is the default for every agent and is never mapped: it means "inherit the main session's model". A tier with no mapping for an engine resolves to `session` on that engine with a warning. | Given no `models` key Then every agent resolves to `session` on every engine; Given `models.agents.gabo-worker-coder: fast` and `models.tiers.claude.fast: haiku` Then the coder resolves to `haiku` on Claude and to `session` with `! tier fast unmapped on codex` on Codex. | Go unit tests of `internal/config`; JSON Schema update |
| S6 | A rendered file shall carry the engine's inherit form and no model: Claude `model: inherit`; OpenCode, Codex and Pi no `model` key. Exceptions only where S8 says so. | Given any agent at `session` Then its Claude file reads `model: inherit` and its other files have no model key. | Golden files |
| S7 | `gabo models resolve <id> --engine <e> [--tier <t>]` shall print the model to pass at launch (or `session`) and how it is applied (`launch`, `file`, `not applied: <reason>`). `--tier` is the on-demand choice and wins over `models.agents`. The assistant and the cycle skill use it before every launch instead of reading `gabo.yaml` themselves. | Given `--tier deep` and `models.tiers.codex.deep: gpt-x` Then it prints `gpt-x launch`; Given engine `pi` and `--tier deep` Then it prints `not applied: pi has no per-launch model channel` and exits 0. | Go use-case tests; golden output |
| S8 | A team tier shall reach an engine through its per-launch channel (Claude Agent `model`, aliases only; Codex `spawn_agent` `model` and `reasoning_effort`, `codex exec -m`; OpenCode per the S14 probe). Only where the probe shows no per-launch channel for subagents does the renderer write the resolved team model into the engine's native key, record it in the lock and let `gabo check` flag drift (S9, S16). User-layer values (intent 0034) never reach a file (intent 0035 S5). A Claude tier value that is not an alias fails `gabo check` (D13, owner L5). | Given `models.tiers.claude.fast: claude-haiku-x` Then `gabo check` prints `✗ models.tiers.claude.fast: Claude launches take aliases only (haiku, sonnet, opus, inherit)`; Given a user-layer tier Then no file changes. | Go unit tests; golden files |
| S9 | On Pi, `gabo agents build` shall write `.pi/subagents.json` `model_profiles.<id>` for every agent whose team tier resolves to a model on Pi, remove the gabo entries whose agent resolves to `session`, and keep every other key and every non-gabo entry byte-for-byte. The file is recorded in the lock. | Given a `subagents.json` with a user key `foo` Then `foo` is unchanged after the build; Given every agent at `session` Then no gabo id remains under `model_profiles`. | Go tests with JSON fixtures |
| S10 | `agents.yaml` `tools` shall use the capability vocabulary `read`, `search`, `edit`, `shell`, `git`, `tracker`, `repository-host`, `memory`, `web`, `skills`, `spawn` (new: may launch subagents). The renderer maps each capability to each engine's tool list or permissions through one Go table per engine; a capability the engine cannot restrict is reported once by `gabo agents build` as `! <engine> cannot restrict <capability>`. | Given `gabo-worker-coder` without `spawn` Then its OpenCode file denies `subagent` and its Claude tools omit `Agent`; Given Codex Then the build reports the capabilities it cannot restrict. | Go table tests per engine; golden files |
| S11 | Every canonical prompt that asks for a review shall name one engine-neutral command (`gabo reviewer head <n> <sha>`, D8, owner L5) instead of a reviewer script path. The command resolves the user-level reviewer for the current engine itself. It is implemented after intent 0046 lands; until then the renderer keeps resolving the reviewer path into the Codex, OpenCode, Claude and Pi notes of the coder prompt. | Given the canonical coder prompt Then it contains no `reviewer.sh` path once the command exists; Given `gabo reviewer head 12 <sha>` Then it runs the same script the coder runs today and prints its verdict line. | Go use-case tests; catalog test |
| S12 | `.gabo/agents.lock` shall record, for every file gabo renders or links (agent files, `subagents.json` gabo entries, instruction links): path, engine, agent id, gabo version, recipe hash and sha256 of the written bytes. It replaces the four stamp formats; rendered files carry no `gabo-version` stamp. | Given a build Then each written file has one lock row with the hash of its bytes; Given a rendered file Then it has no `gabo-version` line. | Go unit tests |
| S13 | `AGENTS.md` shall be the single project instructions file. For an engine that does not read `AGENTS.md` (Claude Code reads `CLAUDE.md`), `gabo agents build` creates `CLAUDE.md` as a relative symlink to `AGENTS.md` when no `CLAUDE.md` exists, and reports an existing regular `CLAUDE.md` without changing it. | Given no `CLAUDE.md` Then a link `CLAUDE.md -> AGENTS.md` exists after the build; Given a user-written `CLAUDE.md` Then it is unchanged and `! CLAUDE.md is not a link to AGENTS.md` is printed. | Go tests on the filesystem fake |
| S14 | `gabo engines probe [--engine <e>]` shall check each installed engine in a scratch project under the user's home and record, with the engine version: (a) a symlinked agent file loads, (b) an agent with no model inherits the session model, (c) the per-launch model channel exists for subagents, (d) a thin-pointer agent reads its canonical prompt (canary phrase). For Codex it runs the live check only in a project the user has trusted, and otherwise prints the one step the user takes to trust the scratch project; gabo never edits the user's global engine config. Results go to `.gabo/engines.probe.json`, which the renderer reads for S3 (pointer or inline) and S8 (where a model is applied). | Given Codex with an untrusted scratch project Then the probe reports `codex: not run: trust <path> first` and exits 0; Given a probe run Then the JSON lists each check with `pass`, `fail` or `not run: <reason>` and the engine version. | Go use-case tests with fake engines; manual run on each engine upgrade (TRD conventions) |
| S15 | `gabo init` and `gabo update` shall migrate with the lock: a file whose bytes match its lock hash is replaced; a file that differs is reported `! <path> edited since the last build; left unchanged` and kept; a gabo file with no lock row (built before this intent, recognized by its `gabo-version` stamp) is reported `! <path> built before agents.lock` and replaced only with `--replace-prelock` (D10, owner L5), after a copy to `.gabo/backup/agents-<timestamp>/` (gitignored). | Given an untouched locked file Then it is replaced; Given an edited one Then it is kept and reported; Given a pre-lock file without the flag Then it is kept and reported; with the flag Then it is replaced and its old copy is in the backup directory. | Go use-case tests |
| S16 | `gabo check` shall guard the single list: every engine file with a gabo identity and no `agents.yaml` row (orphan); every row without its file for each engine in `runtimes`; every file whose bytes differ from its lock hash; every model in a file or in `subagents.json` that differs from what S5-S9 resolve from the team layer; every canonical prompt missing. Each finding is one `✗` line with a `next:` step. | Given a file `.opencode/agents/gabo-old.md` with a gabo identity and no row Then `✗ orphan agent file`; Given a hand-edited `model:` Then `✗ <path> model differs from gabo.yaml; next: gabo agents build`. | Go tests of the `check` slice |
| S17 | The plan shall merge the inventory of section 0.2 into the canonical prompts: P8 as is, P1-P3 and P6-P7 removed through S3, S11, S12 and the coder reading `wave.max_coder_turns`, P4 and P5 kept as `Engine notes` sections. After the merge, the canonical prompts are the only place an agent's rules are written; the templates under `gabo-agent-templates/agents/` and the runtime skills' body-editing steps are retired. | Given the merged catalog Then `gabo-runtime-*` skills contain no body text of any agent; Given each engine Then the agent behaves as before on the S14 canary and on one wave task per role (evidence in the PR). | Catalog tests; S14 probe; one recorded wave per engine |
| S18 | The runtime skills shall stop building agent files: they call `gabo agents build` and report its output. | Given `gabo-runtime-claude` Then its build step is `gabo agents build --engine claude`. | Catalog skill tests |
| S19 | The deprecated keys `models.<engine>.<role>` (intent 0035) shall keep working for one minor release as a per-agent explicit model on that engine, with the warning `! models.<engine>.<role> is deprecated; use models.agents and models.tiers`. | Given this repository's `models.claude.coder: haiku` Then the coder resolves to `haiku` on Claude and the warning is printed. | Go unit tests |

## 2. Design

- **Recipe.** `agents.yaml` stays the agent list (fields unchanged, `tools` gains `spawn`); the body templates move to `.gabo/agents/<id>.md` as canonical prompts (S1). The `profile` workers share one canonical prompt as today, with the profile named in the thin file.
- **Renderer.** A new slice `internal/slices/agentsbuild/`: `usecase.go` takes the parsed spec, the resolved team config, the probe results and the lock, and returns the set of files to write; `ports.go` declares the filesystem and lock ports; one renderer per engine in `adapters/` holds the D3 header rules and the S10 capability table. `command.go` registers `gabo agents build`. `gabo models resolve` (S7) and `gabo engines probe` (S14) are two more slices.
- **Config.** `internal/config` gains `models.tiers` and `models.agents` (S5) and the deprecation path of S19.
- **Check.** The `check` slice reads the lock and the renderer's expected output (dry run) to report S16 findings.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | One file for all engines | one shared file / one rendered file per engine | Per engine (intent Constraints: Codex needs TOML, OpenCode leaks unknown keys, Pi warns) | Four renderers to maintain; each is small and golden-tested. |
| D2 | Who renders | an agent following runtime skills (today) / the `gabo` binary | The binary (S2): deterministic, testable, no LLM build | Runtime skills shrink to a call (S18); a catalog change still needs `gabo update`, which already runs the build. |
| D3 | Header per engine | copy every recipe field / minimal header | Minimal header: Claude `name`, `description`, `model: inherit`, `tools`, `skills`; OpenCode `description`, `mode`, `permissions`; Codex `name`, `description`, `developer_instructions`; Pi `name`, `description`, `tools` | Claude keeps `skills:` because it preloads them; no other engine has an equivalent, so their pointer line carries the skills. |
| D4 | Model vocabulary | engine model names per role (0035) / logical tiers | Tiers `session`, `fast`, `standard`, `deep`, default `session` (owner L4, Q3) | A model name appears once per engine in `gabo.yaml`; 0035 keys deprecated (S19). |
| D5 | Where a team tier is applied | in the file / at launch | At launch first; in the file only where no per-launch channel exists (S8) | No rebuild after a model change on Claude and Codex; Pi (and OpenCode if the probe fails) needs one `gabo agents build`, guarded by `gabo check`. |
| D6 | Pi models | none (0035 D5) / frontmatter / generated `subagents.json` | Generated `subagents.json` `model_profiles`, gabo entries only (owner L4, Q4) | Supersedes 0035 S6 and D5 (section 5). |
| D7 | Tools | engine names in the recipe / capabilities mapped per engine | Capabilities plus `spawn` (owner L4, Q5) | Codex cannot restrict tools per agent; reported, not hidden. |
| D8 | Review entry point name | `gabo review head` (intent wording) / `gabo reviewer head` | `gabo reviewer head`, the command group intent 0046 D2 chose (owner L5, question 12) | Waits for 0046 (S11). |
| D9 | Version stamps | keep four formats / one lock | `.gabo/agents.lock` (owner L4, Q7) | Rendered files are pure engine format; `gabo check` reads the lock. |
| D10 | Pre-lock files | replace / keep / replace on flag with backup | Keep and report; replace with `--replace-prelock` and a backup (S15; owner L5, question 13) | The first migration needs one explicit owner action per project. |
| D11 | Canonical prompt location | `.agents/<id>.md` / `.gabo/skills/gabo-agent-templates/agents/` / `.gabo/agents/` | `.gabo/agents/` | Not discovered by Pi (`.agents/*.md`) or Codex; outside the skill tree, so it is not loaded as a skill. |
| D12 | Engine file body | pointer to the canonical prompt / canonical prompt inline / pointer with inline fallback | Pointer, guarded by the S14 canary; inline only for an engine whose canary failed (S3; owner L5, question 15) | An agent on a failing engine still gets its full rules; inline bodies carry no drift because rendering is deterministic and locked (S12, S16). A probe must have run for the fallback to apply; with no probe result the pointer is used. |
| D13 | Claude tier values | aliases only / aliases or full model ids written into the file | Aliases only (`haiku`, `sonnet`, `opus`, `inherit`), validated by `gabo check` (S8; owner L5, question 14) | Claude files never carry a concrete model; a model not reachable by alias cannot be pinned for Claude agents. |

## 3. UX and app flow (optional)

Not applicable: the change has no graphical surface. Command output is specified in S2, S7, S14, S15 and S16.

## 4. DB migration steps (optional)

Not applicable: no stored data changes. File migration is S15.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| Intent 0035 S6 and D5 (gabo writes no Pi model and no `subagents.json`) | S9 writes `model_profiles` | Resolved by the owner's decision (intent question 4, L4); the plan amends 0035 with a superseded note. |
| Intent 0026 D4 (never edit a subagent package's own files) | S9 edits `.pi/subagents.json` | Not a conflict: it is the project's configuration of the package, not a package file; S9 touches only gabo entries. |
| Intent 0035 S4 (runtime skills write the Claude model from `gabo.yaml`) | S6 writes `model: inherit` and applies tiers at launch | Superseded by D5; S19 keeps the old keys working for one minor release. |
| `gabo-agent-templates` Hard Rules (runtime skills build agents, slots) | S2, S17 and S18 move the build into Go and remove slots | Superseded by this spec; the skill is rewritten in the plan. |
| Human-only paths (intent 0024 S5): engine agent directories, `gabo.yaml` | `gabo agents build` writes into the agent directories | Unchanged rule: the owner runs the build (or `gabo update`); agents still may not write there. The guard's `ln -s` gap is a separate issue (out of scope). |

Out of scope:

- The gabo shell guard did not block `ln -s` into human-only paths (`.claude/agents/...`) while it blocked `cp`, and it false-flags relative paths when the workdir is outside the repository: its own issue.
- Removing the `gabo-coder` alias (intent 0041 S9 schedule applies).
- Per-user engine configuration outside the project.

Dependency: S11 depends on intent 0046 (the `gabo reviewer` command group); every other requirement can land before it.

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Product card | answered by the owner 2026-12-21 (L4): #171 Runtime integrations |
| 2 | Shape of the single recipe | answered (L4): S1-S4, D1-D3, D11 |
| 3 | Default and on-demand models | answered (L4): S5-S8, D4-D5 |
| 4 | Pi models | answered (L4): S9, D6 |
| 5 | Capability vocabulary | answered (L4): S10, D7 |
| 6 | Engine-neutral review entry point | answered (L4): S11, D8, after intent 0046 |
| 7 | One lock | answered (L4): S12, D9 |
| 8 | `AGENTS.md` as single instructions source | answered (L4): S13 |
| 9 | Conformance probe | answered (L4): S14 |
| 10 | Migration | answered (L4): S15, D10 |
| 11 | Prompt unification | answered (L4): inventory in section 0.2, merge through S17 in the plan |
| 12 | Name of the review command: `gabo reviewer head` (aligned with intent 0046 D2) instead of the intent's example `gabo review head`? | answered by the owner 2026-12-21 (L5): `gabo reviewer head` (S11, D8) |
| 13 | Pre-lock files: replace them only with `--replace-prelock` and a backup, given no hash exists to tell an untouched copy from an edited one? | answered by the owner 2026-12-21 (L5): yes (S15, D10) |
| 14 | Claude tier values: accept aliases only (launch channel) or also full model ids written into the file? | answered by the owner 2026-12-21 (L5): aliases only (S8, D13) |
| 15 | The thin pointer relies on the agent reading its canonical prompt first: accept it, guarded by the S14 canary, or render the canonical prompt inline? | answered by the owner 2026-12-21 (L5): pointer, guarded by the S14 canary; the prompt is rendered inline only for an engine whose probe fails (S3, S14, D12) |

Owner lines recorded in this spec:

| id | statement |
|---|---|
| L4 | "tomare las recomendaciones" (English: "I will take the recommendations"; accepts the recommended answers of questions 1-11; mode manual, 2026-12-21) |
| L5 | "si aplicalas" (English: "yes, apply them"; accepts the recommended answers of questions 12-15; mode manual, 2026-12-21) |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| owner | 2026-12-21 | Replied "si acepto" to "accept spec 0047 so the plan can start"; recorded by the gabo assistant at the owner's instruction. Open questions 1-15 answered (L4, L5). |
