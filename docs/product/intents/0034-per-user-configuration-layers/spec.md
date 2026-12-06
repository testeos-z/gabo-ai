# Spec 0034 Per-user configuration layers

| field | value |
|---|---|
| intent | [0034-per-user-configuration-layers](intent.md) |
| status | Accepted |
| owner | gabo-pm |
| contributors | — (no screen and no stored data: sections 3 and 4 are not applicable) |
| date | 2026-12-02 |

Mode is `auto`. Every decision carries a **Proposed (auto)** mark with a one-line reason unless it restates an owner statement. No agent accepts a spec: section 7 is the owner's.

## 0. Terms and key classes

- **Layers**, lowest to highest: team `gabo.yaml` (project) < global user file `~/.config/gabo/config.yaml` < project-local user file `gabo.local.yaml` (new, project root, gitignored). The `--config` flag keeps replacing the whole lookup.
- **Unset** means the key is absent, null or empty in that layer.
- **Team-locked (class A):** the project wins; a value in either user layer is ignored with a warning.
- **Team-default, user-overridable (class B):** the project proposes; the user layers win within the team limits.
- **Personal (class C):** user layers only; a value in the project file is ignored with a warning (today's behavior).

Key map (**Proposed (auto)**, from the owner's agreed proposal):

| class | keys |
|---|---|
| A team-locked | `repo.*`, `mode`, `plan_change.*`, `review.*` (checks, auto_merge, human_only_paths, check_env), `reviewer.*`, `runtimes.reviewer`, `models.reviewer`, `effort.reviewer`, `provider.reviewer`, slots `tasks`, `repository_host`, `memory`, `methodology`, `reviewer_placement`, `eval.*`, `locks`, `wave.after`, `developers`, `coder.login`, `limits.*` |
| B team-default, user-overridable | `runtimes.assistant`, `runtimes.coder`, `models.<role>`, `effort.<role>`, `provider.<role>` (roles `assistant` and `coder`), `parallelism`, `slots.agent_host`, `slots.direct_sessions`, credential environment variable names |
| C personal | `alias`, `language`, `tone`, `interaction_level` |

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | The config loader shall classify every known key as class A, B or C, and the class map shall be one table in code and in the schemas. | Given any key accepted by the project schema, When the classifier runs, Then it returns exactly one class. Given a key missing from the table, Then the unit test fails. | Go unit test over the schema keys |
| S2 | When class A keys appear in the global user file or `gabo.local.yaml`, the loader shall ignore them and warn naming the key, the file and "team-locked". | Given `review.auto_merge: false` in `gabo.local.yaml` and `true` in `gabo.yaml`, When the config loads, Then the effective value is `true` and one warning names `review.auto_merge` and the file. Same for `memory` slot, `mode`, `reviewer.*` and `runtimes.reviewer`. | Go unit test of layer merge |
| S3 | When a class C key appears in the project file, the loader shall keep ignoring it with a warning. | Given `tone` in `gabo.yaml`, When the config loads, Then it is ignored with the existing warning, unchanged. | Go unit test (regression) |
| S4 | The loader shall read an optional project-local user layer `gabo.local.yaml` at the project root, validated by a user-layer schema. | Given a valid `gabo.local.yaml`, When the config loads, Then its class B and C keys apply. Given an unknown key or invalid value, When `gabo check` runs, Then it fails naming the file and key. Given no file, Then loading is unchanged. | Go unit test; `gabo check` test |
| S5 | For class B and C keys the loader shall resolve each key independently: `gabo.local.yaml`, else the global user file, else (class B only) the team default in `gabo.yaml`. | Given `models.coder` set in all three layers, Then the local value wins. Given it unset locally and set globally, Then the global value applies. Given unset in both user layers, Then the `gabo.yaml` value applies. Given `alias` unset in both user layers, Then no value (the project is not consulted). Map keys (`models`, `effort`, `provider`) resolve per role, not as a whole map. | Go table test, one case per precedence step and per class |
| S6 | `gabo.local.yaml` shall never be committed: init shall add it to `.gitignore`, and `gabo check` shall fail when the file is tracked by git. | Given a repository where `gabo.local.yaml` is tracked, When `gabo check` runs, Then it exits non-zero naming the file. Given a fresh `gabo init`, Then `.gitignore` contains `gabo.local.yaml`. | `gabo check` and init tests |
| S7 | The project shall be able to declare team limits (class A): `limits.allowed_engines`, `limits.allowed_providers`, `limits.max_parallelism`. When a user value exceeds a limit, the loader shall ignore that value, fall back to the next layer that complies, and warn. | Given `limits.allowed_engines: [claude, codex]` and `runtimes.coder: pi` in `gabo.local.yaml`, When the config loads, Then the effective engine is the next compliant layer and the warning names the key, the value and the limit. Given `limits.max_parallelism: 3` and `parallelism: 8` in the global file, Then the effective value is 3 and a warning is emitted. Given no limits, Then no restriction applies. | Go unit test; `gabo check` warning test |
| S8 | `gabo check` shall fail (error) when the project file's own class B default violates its limits, and shall report each user-layer limit violation as a warning, not an error. | Given `gabo.yaml` with `parallelism: 5` and `limits.max_parallelism: 3`, When `gabo check` runs, Then exit is non-zero. Given the same violation only in `gabo.local.yaml`, Then exit is zero with a warning. | `gabo check` test |
| S9 | The schemas shall describe the new keys: `models.<role>`, `effort.<role>`, `provider.<role>` and `limits.*` in the project schema, the class B and C keys in the user and local schemas. Credential entries hold environment variable names only; a value-looking entry is rejected (R21). | Given `models.coder: "x"` in any user layer, Then the schema accepts it. Given a credential entry that is not an environment variable name, Then `gabo check` rejects it. | JSON schema tests |
| S10 | When a task runs, the wave ledger and the task PR body shall record the engine, model and provider that produced it, from the effective config; credential names and values are never recorded. | Given a coder run with effective engine `claude`, model `m` and provider `p`, Then the ledger entry and the PR body each carry `engine: claude`, `model: m`, `provider: p`. Given a key unset, Then the field reads `default`. | unit test of ledger writer and PR body builder |
| S11 | The loader shall expose the effective value and its source layer for every class B and C key. | Given `gabo config show` (or the loader API), When a key resolves, Then the source is one of `local`, `user`, `project`, `default`. | Go unit test; CLI output test |

## 2. Design

The loader already merges user then project with project winning, and drops personal keys from the project file. The change makes the merge class-aware: class A reads the project layer only and drops user-layer values with a warning; class B and C resolve per key through local, global, then (class B) project; class C never reads the project. A third layer is added for `gabo.local.yaml`, loaded after the global file and validated by a schema shared with the global user schema. Limits are evaluated after layer resolution, per key, so a non-compliant user value falls through to the next layer.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Local layer file | (a) `gabo.local.yaml` at project root, gitignored; (b) per-project block inside the global file | (a). Reason: **Proposed (auto)**, sits next to the project and is the owner's stated model ("local wins") | One more file; init and check guard the gitignore |
| D2 | Precedence for class B | (a) local > global > project; (b) project always wins | (a). Reason: **Proposed (auto)**, the owner asked the global to be the default when local is unset | Flips today's behavior for `runtimes.assistant`, `runtimes.coder` and `parallelism` (see section 5) |
| D3 | Reviewer roles | (a) all reviewer keys locked; (b) overridable engine | (a). Reason: **Proposed (auto)**, the merge gate must be identical for everyone | A user cannot pick the reviewer engine or model |
| D4 | Limit violation severity | (a) warning in user layers, error in `gabo.yaml`; (b) always error | (a). Reason: **Proposed (auto)**, a personal file must not block teammates' repositories, the team file is shared code | Value is ignored, not clamped, except `max_parallelism`, which clamps |
| D5 | Provider key shape | (a) `provider.<role>` map; (b) one scalar `provider` | (a). Reason: **Proposed (auto)**, roles can run on different providers, same shape as models and effort | Same per-role resolution |
| D6 | Role scope of B keys | (a) `assistant` and `coder`; (b) include reviewer | (a). Reason: **Proposed (auto)**, follows D3 | Reviewer stays in class A |
| D7 | Limit key names | (a) `limits.allowed_engines`, `allowed_providers`, `max_parallelism`; (b) free-form | (a). Reason: **Proposed (auto)**, small closed set that gabo check can validate | More limits are a later intent |
| D8 | Traceability fields | (a) engine, model, provider in ledger and PR; (b) engine only | (a). Reason: **Proposed (auto)**, per the owner's request for model and provider differences | PR body gains three lines |
| D9 | Memory | (a) locked, one shared memory slot; (b) overridable | (a). Reason: **Proposed (auto)**, the owner states memory is unified | None |

## 3. UX and app flow (optional)

Not applicable: no screen. The user-facing effect is a configuration file and warning text on the command line; warning wording follows `DESIGN.md` section 10 (wording).

## 4. DB migration steps (optional)

Not applicable: no stored data changes. The config format change is additive; the class flip in D2 is covered in section 5.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| Key classes D11/D22 (user then project, project wins for non-personal keys) | D2 lets user layers win for class B keys, and a user file that already sets `runtimes.coder` or `parallelism` changes effective value | **Proposed (auto)**: documented as a behavior change in the TRD and TRD 9.3 "Layering and key classes" by the plan; release note required |
| R21 (no secrets in config) | A local file could hold credentials | Names only in schema, rejected otherwise (S9); file gitignored and checked (S6) |
| TRD D13 and reviewer rules | User must not weaken the merge gate | Class A (D3, S2) |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | Product card for #921 | answered (2026-12-02): #171 Runtime integrations |
| 2 | Should more limits exist (allowed models, max effort)? | answered (owner, 2026-12-02): no, only `allowed_engines`, `allowed_providers` and `max_parallelism` here; allowed models and max effort are a later intent if needed |
| 3 | Behavior of `gabo config show` as a new command or a flag of an existing one | carried to the `gabo-dev-lead` plan (owner, 2026-12-02) |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| owner | 2026-12-02 | Replied "aprobado" to "accept spec 0034 as is?"; recorded by gabo-pm at the owner's instruction. Section 6 items resolved as above. |
