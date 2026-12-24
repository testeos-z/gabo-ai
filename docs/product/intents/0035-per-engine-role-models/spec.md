# Spec 0035 Per-engine role models

| field | value |
|---|---|
| intent | [0035-per-engine-role-models](intent.md) |
| status | Accepted |
| owner | gabo-pm |
| contributors | — (no screen and no stored data: sections 3 and 4 are not applicable) |
| date | 2026-12-03 |

Mode is `auto`. Every decision carries a **Proposed (auto)** mark with a one-line reason unless it restates an owner statement. No agent accepts a spec: section 7 is the owner's. This spec builds on intent 0034 (not yet in `dev` when written) and amends its key shape.

## 0. Terms

- **Engine**: `claude`, `codex`, `opencode` or `pi`. **Role**: an agent of `agents.yaml` (`assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend`, `plan-reviewer`) plus `reviewer` (0034). `default` is a pseudo-role used as fallback.
- **Team value**: the value resolved from `gabo.yaml` alone. **Effective value**: the value after 0034 layering and limits.
- **Applied**: the model the engine really runs the agent on, as written by the runtime (team value, in the agent file) or passed at launch (user value).

Key map delta over 0034 section 0 (**Proposed (auto)**):

| class | keys |
|---|---|
| A team-locked | `models.<engine>.reviewer`, `models.<engine>.plan-reviewer` (same for `effort`, `provider`), `limits.allowed_models.<engine>` |
| B team-default, user-overridable | `models.<engine>.<role>`, `effort.<engine>.<role>`, `provider.<engine>.<role>` for roles `assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend` and `default` |

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The config schemas shall accept `models`, `effort` and `provider` as maps `<engine>.<role>` (engines `claude`, `codex`, `opencode`, `pi`; roles as in section 0), values free text, replacing the scalar per-role maps of 0034. An unknown engine or role key is a `gabo check` error naming the file and key. | Given `models.claude.coder: m1` and `models.codex.coder: m2`, When the config loads, Then both are kept independently. Given `models.gemini.coder: x`, Then `gabo check` fails naming the key. | JSON schema and Go unit tests |
| S2 | The loader shall classify the keys per the section 0 delta (one class per key, in the class table of 0034 S1). | Given `models.claude.reviewer` in `gabo.local.yaml`, Then it is ignored with the 0034 "team-locked" warning. Given `models.claude.pm` in `gabo.local.yaml`, Then it applies. | Go unit test over the class table |
| S3 | For each (engine, role) the loader shall resolve the model, effort and provider independently by the 0034 S5 precedence, trying `<engine>.<role>` and then `<engine>.default` in each layer before moving to the next layer; when nothing is set the value is unset. | Given `models.claude.default: light` in `gabo.yaml` and `models.claude.coder: heavy` in `gabo.local.yaml`, Then coder resolves `heavy` from local and pm resolves `light` from project. Given nothing set for codex, Then unset. | Go table test per precedence step |
| S4 | **Superseded by intent 0047 (S6, S8).** When a runtime builds an agent file for engine E, it shall write E's native model setting from the team value of (E, role) and nothing else: Claude `model` in the `.claude/agents/<id>.md` frontmatter; Codex `model` and `model_reasoning_effort` in the `.codex/agents/<id>.toml`; OpenCode `model` in the `.opencode/agents/<id>.md` frontmatter (provider-qualified as the engine requires). It shall write no key when the team value is unset, and a value of another engine is never written. | Given `models.claude.coder: m` in `gabo.yaml`, When the Claude runtime builds, Then `gabo-coder.md` frontmatter carries `model: m` and no other frontmatter key changes. Given unset, Then the file is byte-identical to today's. Given `models.codex.coder` only, Then the Claude file has no model key. | Runtime build tests per engine; golden agent files |
| S5 | A user-layer value (`gabo.local.yaml` or the global user file) shall never change a committed agent file. gabo shall apply it at launch instead, through the engine's per-launch model channel, when one exists. When the engine has no per-launch channel (see A1 for the probed channels: Claude, Codex and OpenCode have one, only Pi lacks it), gabo shall ignore the user value for that engine, apply the team value and warn naming the key, the engine and "no per-launch model channel". | Given a team value `m1` and a local value `m2` for (claude, coder), When the cycle launches the coder, Then it asks Claude for `m2` and `gabo-coder.md` still carries `m1`. Given an engine without a channel, Then the launch uses `m1` and one warning is printed. | Cycle launch unit test; per-engine probe (S12) |
| S6 | **Superseded by intent 0047 (S9, D6).** gabo shall not write a model for Pi: it writes neither `subagents.json` nor any Pi or subagent-package file. A value set under `models.pi` shall be recorded, bounded by limits and shown by `gabo config show` as "not applied: set it in your Pi profile", and `gabo setup` shall tell the owner where to set it (see A1.1: Pi stays report-only). | Given `models.pi.coder: m`, When the Pi runtime builds, Then no model key appears in any written file and `gabo config show` reports "not applied". | Pi runtime build test; `gabo config show` test |
| S7 | The project shall be able to declare `limits.allowed_models.<engine>`, a list of exact model names (class A). When a user-layer value for that engine is not in the list, the loader shall ignore it, fall to the next compliant layer and warn naming the key, the value and the limit; no list means no restriction. | Given `limits.allowed_models.claude: [a, b]` and `models.claude.coder: c` in `gabo.local.yaml`, Then the effective model is the next compliant layer and one warning names `models.claude.coder`, `c` and the limit. | Go unit test; `gabo check` warning test |
| S8 | `gabo check` shall fail when the `gabo.yaml` own value violates `limits.allowed_models`, and shall report each user-layer violation as a warning (0034 S8). | Given `gabo.yaml` with `models.claude.coder: c` and `limits.allowed_models.claude: [a]`, Then exit is non-zero. Given the same only in `gabo.local.yaml`, Then exit is zero with a warning. | `gabo check` test |
| S9 | `gabo check` shall report `✗ agent <id> model differs from gabo.yaml; next: rebuild the agents` when a built agent file's model setting differs from the team value of its (engine, role), and shall not compare user-layer values. | Given a built `gabo-coder.md` with `model: m1` and `gabo.yaml` changed to `m2`, Then `gabo check` reports the line. Given only `gabo.local.yaml` changed, Then it reports nothing. | `gabo check` test |
| S10 | The ledger entry and the task PR body shall record the model applied (S4, S5), the engine and the provider, with `default` for unset and for a value not applied (S5 fallback, S6); never a credential name or value. This restates 0034 S10 over the applied value. | Given a coder run with user value `m2` launched on Claude, Then both carry `engine: claude`, `model: m2`. Given a Pi coder with `models.pi.coder: m`, Then `model: default`. | Unit test of ledger writer and PR body builder |
| S11 | `gabo config show` (0034 S11) shall list, for every (engine, role) with a value, the effective value, its source layer and how it is applied (`agent file`, `launch`, `not applied: <reason>`). | Given values in three layers, Then each row shows source `local`, `user` or `project` and the apply channel. | CLI output test |
| S12 | The plan shall include one probe per engine that records, with the engine version and a source, (a) the native model key of the agent file and (b) whether a per-launch model channel exists, and the runtime skills shall cite the probe in their Sources tables; a fact without a probe or primary source is not used. | Given the runtime skills after the change, Then each engine's model key and launch channel rows cite a probe or documentation page, and a missing row fails the plan task. | Probe notes in the plan; runtime skill diff |
| S13 | `gabo setup` shall ask, for each engine in use, which model each role should run on (suggesting a light model for `coder`), explain that availability depends on the user's subscription, and write the answer to `gabo.local.yaml` (or the global file on request). Team values in `gabo.yaml` stay a human edit. | Given a setup run choosing `claude` and a light coder model, Then `gabo.local.yaml` holds `models.claude.coder`, `gabo.yaml` is unchanged and unset roles stay unset. | Setup skill review; config-writer test |
| S14 | The loader shall keep accepting the 0034 scalar form `models.<role>`, `effort.<role>`, `provider.<role>` as shorthand for the role's configured engine (`runtimes.<role>`) and shall warn "deprecated: use models.<engine>.<role>". When both forms are set, the engine form wins. | Given `models.coder: m` and `runtimes.coder: codex`, Then the effective value of (codex, coder) is `m` with one deprecation warning. | Go unit test |

## 2. Design

Runtimes already turn `agents.yaml` and templates into engine files, and the cycle already launches the coder. This change adds a resolver (S3) and two consumers: the runtime build (team values into files, S4) and the launch (user values, S5). Agent files stay shared and reproducible from `gabo.yaml` alone, so `gabo check` can compare them (S9); personal choices never touch them.

Native model keys (to be confirmed by the S12 probes before the plan relies on them; cited pages are those already in the runtime skills): Claude subagent frontmatter `model` (https://code.claude.com/docs/en/sub-agents); `settings.json` only sets the main-session model, not a subagent's; Codex agent TOML `model` and `model_reasoning_effort` (https://learn.chatgpt.com/docs/agent-configuration/subagents); OpenCode agent `model` (https://opencode.ai/docs/agents; the runtime skill warns that unknown frontmatter keys go to the provider as model options, so only the documented `model` is added); Pi: no per-agent model key is documented for the agent frontmatter (`name`, `description`, `tools`).

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Key shape | (a) `models.<engine>.<role>`; (b) named profiles per subscription; (c) keep one scalar per role | (a). Reason: **Proposed (auto)**, a model name belongs to one engine; the user layers of 0034 already express "per subscription", so profiles add a second concept for no gain | The same shape for `effort` and `provider`; 0034 scalars become shorthand (S14) |
| D2 | Roles covered | (a) assistant, coder, reviewer only; (b) every agent plus `default` | (b). Reason: **Proposed (auto)**, closes the gap for pm, dev-lead, db-master, frontend, plan-reviewer; `default` keeps a one-line "light model for everything" | `plan-reviewer` and `reviewer` are class A (independent checks stay identical for the team) |
| D3 | How user values reach committed files | (a) rewrite the agent file locally; (b) gitignored overlay file; (c) team values in files, user values at launch | (c). Reason: **Proposed (auto)**, (a) dirties a shared file per user and breaks S9; (b) fails on Claude because project agents win over user-level ones | Needs a per-launch channel; an engine without one cannot honor user values (warning, S5) |
| D4 | Rebuild trigger | (a) rebuild on any layer change; (b) rebuild only when `gabo.yaml` model keys change | (b). Reason: **Proposed (auto)**, user layers never reach files (D3), so only the team layer needs it; `gabo check` reports drift (S9) | No rebuild after `gabo.local.yaml` edits |
| D5 | Pi route. **Superseded by intent 0047 (D5, D6).** | (a) write the model into Pi agent files or `subagents.json`; (b) report only and point to the Pi profile | (b). Reason: **Proposed (auto)**, no documented key, and gabo never edits the subagent package's `subagents.json` or the user's Pi config (0026 D4, runtime Hard Rules) | Pi stays on the owner's Pi model; revisited if a probe (S12) finds a documented key |
| D6 | Allowed models | (a) exact names per engine; (b) glob or family patterns; (c) none | (a). Reason: **Proposed (auto)**, smallest checkable form; names differ per engine so the list is per engine | Patterns are a later change if lists churn; this is the "allowed models" deferred by 0034 open question 2 |
| D7 | Effort and max effort | (a) `effort.<engine>.<role>` applied only where the engine has a key, no max-effort limit; (b) add a limit | (a). Reason: **Proposed (auto)**, effort vocabularies differ per engine and only Codex's key was verified when written (A1.2 and A1.4: the probes since verified the Claude frontmatter effort key and the OpenCode `#variant`); `max_effort` stays deferred | Effort on engines without a verified key is shown as "not applied" (S11) |
| D8 | Validation of names | (a) check names against the subscription; (b) limits only | (b). Reason: **Proposed (auto)**, gabo cannot read subscriptions; a refused launch stops the task with the engine's error on its ledger line and no other model is tried (0026 S2) | A typo fails at launch, not at `gabo check` |
| D9 | Reviewer agent | (a) apply `models.<engine>.reviewer` to a reviewer agent file; (b) record only | (b) while no reviewer agent is built (`agents.yaml` has none). Reason: **Proposed (auto)**, the reviewer is a script skill; the key stays class A for when one exists | Key accepted, shown as "not applied: no reviewer agent" |

## 3. UX and app flow (optional)

Not applicable: no screen. The user-facing effect is configuration keys, `gabo setup` questions and command-line warnings; wording follows `DESIGN.md` section 10 (wording).

## 4. DB migration steps (optional)

Not applicable: no stored data changes. The config format change is additive; the 0034 scalar form keeps working (S14).

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| Intent 0026 S2 and D4 (a Pi coder takes the owner's Pi model; no model named in the agent) | S4 stops being true for Claude, Codex and OpenCode, and S6 keeps it for Pi | **Proposed (auto)**: D4 is superseded for those three engines when a value is set; unchanged for Pi and for unset values; the plan updates the runtime skills |
| Runtime Codex Hard Rule "no `model` key is written" (intent 0002 D6) | S4 writes `model` and `model_reasoning_effort` when set | **Proposed (auto)**: superseded only for those two keys; `sandbox_mode` and `features` stay unwritten |
| Runtime OpenCode rule "frontmatter holds only `description`, `mode`, `permissions` (and `steps`)" | S4 adds `model` | **Proposed (auto)**: `model` is a documented key, not a pass-through option; the rule is amended |
| 0034 key shape (`models.<role>`) and 0034 S10, S11 | Shape changes (S1, S14); S10, S11 extended (S10, S11 here) | **Proposed (auto)**: this spec amends them; 0034 text is not edited by this PR |
| 0034 open question 2 (allowed models deferred) | S7 and S8 deliver it | answered by this spec; max effort stays deferred (D7) |
| TRD D13 and reviewer rules | Users must not weaken the merge gate | `reviewer` and `plan-reviewer` are class A (D2, S2) |
| R21 (no secrets in config) | Model strings could hide a key | Free text only for names; the schema rejects values that look like credentials, as 0034 S9 |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Product card | answered (2026-12-03): #171 Runtime integrations |
| 2 | Key shape | answered: `models.<engine>.<role>` (D1), **Proposed (auto)** |
| 3 | Which engines offer a per-launch model channel (Claude's Agent tool has a `model` parameter; Codex, OpenCode unknown)? | carried to the plan (S12 probes); an engine without one gets the S5 fallback |
| 4 | Is there a documented Pi per-agent model key or profile gabo may write? | carried to the plan (S12); until then D5 |
| 5 | Which effort values does each engine accept (Claude subagent effort key unverified)? | carried to the plan (S12); D7 |
| 6 | Should gabo list the models a subscription offers (discovery)? | answered: no, out of scope (D8); a later intent if wanted |
| 7 | Should limits support patterns or a max effort? | answered: no (D6, D7); later intent if needed |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| owner | 2026-12-03 | Replied "Aprobado" to "publish spec 0035 for review and acceptance"; recorded by gabo-pm at the owner's instruction. Open questions 1-3 carried to plan probes (S12). |
| owner | 2026-12-04 | Replied B to the #976 question (Pi stays report-only) and accepted the other three adjustments as recommended; recorded by gabo-pm at the owner's instruction. |

## A1. Amendment (recorded 2026-12-04, plan change #976)

The T1 to T4 probes (Claude, Codex, OpenCode and Pi) refined statements of this spec. The owner decided on #976 (2026-12-04, see the section 7 row). Requirement ids, acceptance criteria and verification of S1-S14 are otherwise unchanged; where a statement below differs from the text above, this amendment wins.

### A1.1 Pi stays report-only (S6 and D5 unchanged)

The T4 probe found that gentle-pi supports `model` and `thinking` in agent frontmatter. gabo deliberately does not use it: it cannot assume gentle-pi is installed (owner decision 2026-12-04). S6 and D5 hold as written; open question 4 is answered: no key gabo may write.

**Superseded by intent 0047 D6 (owner 2026-12-21).** The frontmatter rule above still holds (no Pi agent file carries a model; 0047 S6), but the file route is superseded: `gabo agents build` writes `model_profiles.<id>` in `.pi/subagents.json` for every gabo agent whose team tier resolves to a model on Pi (0047 S9, D6, merged). That file is no longer untouched by gabo; user `models.pi.*` values stay not applied.

### A1.2 Claude

- The per-launch channel is the Agent tool `model` parameter, which takes aliases only. A user-layer value that is a full model ID is "not applied at launch": gabo launches with the team value and prints the S5 warning (key, engine, reason).
- The subagent frontmatter `effort` key accepts the vocabulary `low`..`max`; gabo validates `effort.claude.<role>` against it (`gabo check` error naming the key). - A team-level Claude effort is validated (vocabulary `low`..`max`), but S4 and T9 write only `model` to the Claude agent file. Effort reaches Claude only through the user-layer launch path (T14).
- Open question 5 is answered for Claude.

### A1.3 Codex

- Codex has a per-launch channel: `codex exec -m <model>` and `-c model_reasoning_effort=<value>`. The S5 no-channel fallback therefore does not apply to Codex; user-layer values are applied at launch.
- Project agent files (`.codex/agents/<id>.toml`) load only in a trusted project; S4 team values take effect only there.

### A1.4 OpenCode

- The model value is `provider/model` with an optional `#variant`.
- `effort.opencode.<role>` is appended to the model as `#<value>`.
- `models.opencode.<role>` must carry the provider; otherwise gabo joins it from `provider.opencode.<role>`. A bare name with no provider from either source is rejected by `gabo check`.
- OpenCode has a per-launch channel (`--model`), so the S5 fallback does not apply to it, with one exception parallel to the Claude alias-only one: the per-launch `--model` works only for primary or all-mode agents. For a subagent-mode agent gabo launches with the team value, prints the S5 warning, and `gabo config show` reports "not applied at launch: subagent-mode agent" (plan T14 and T15, TRD D32).
