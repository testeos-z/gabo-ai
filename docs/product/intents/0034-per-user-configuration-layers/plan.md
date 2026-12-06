# Plan 0034 Per-user configuration layers

| field | value |
|---|---|
| intent | [0034-per-user-configuration-layers](intent.md) |
| spec | [spec](spec.md) |
| status | Draft |
| owner | gabo-dev-lead |
| date | 2026-12-02 |

Mode is `auto`. The spec is Accepted (owner "aprobado", 2026-12-02). Fixed-question answers below are **Proposed (auto)**.

## Steps

1. Build the class map first (T1, S1), then the new local layer file with its schema and the new keys (T2, S4, S9). Reason: **Proposed (auto)**, every later step reads the class of a key and the third layer.
2. Change the loader precedence on its own (T3, S2, S3, S5; D2, D3, D5, D6, D9). Reason: **Proposed (auto)**, it is the one behavior flip (TRD D31, MIGRATIONS 10) and must be reviewable and revertable alone.
3. Add team limits on top of the resolved layers (T4, S7; D4, D7).
4. Update `gabo check` (T5, S4, S6, S8): it reads `gabo.local.yaml`, fails on a tracked file and applies the two limit severities (TRD 8.5). `gabo init` writes the gitignore line independently (T6, S6).
5. Decision for the spec's open item 3: `gabo config show [key]` is a new read-only command, not a flag of `gabo check` (T7, S11; TRD D31). Output: one line per key `<key>\t<value>\t<source>`, source `local`, `user`, `project` or `default`, after limits. Reason: **Proposed (auto)**, `check` answers pass or fail and writes nothing, `show` answers what is in effect, and a stable line format lets skills read it without parsing files.
6. Trace engine, model and provider per task in the ledger and PR body (T8, S10), then the user docs and release note (T9). The TRD, MIGRATIONS and this plan are written with the plan PR; T9 covers the public docs and help text.

## Tasks

Task ids are local to the intent. A dependency in another intent is written `<NNNN>/T<n>`. `depends_on` and `unblocks` mirror each other; `—` means none. A removed task keeps its row, marked "(removed <YYYY-MM-DD>)", and the traceability check ignores it.

| id | title | spec refs | depends_on | unblocks | acceptance | size |
|---|---|---|---|---|---|---|
| T1 | Key-class table and classifier for every config key | S1 | — | T2, T3 | Test first: a Go test iterates every key the project schema accepts and fails on a key missing from the class table, then passes once the single table (A, B, C, per the spec key map) exists in code and is mirrored in the schemas; each key resolves to exactly one class. | S |
| T2 | Project-local layer file `gabo.local.yaml`, user-layer schema and the new keys | S4, S9, D1, D5, D6 | T1 | T3, T5 | Test first: loader and schema tests fail until `gabo.local.yaml` at the project root loads as the top layer (no file: loading unchanged) and one user-layer schema validates the global and local files; the project schema gains `models.<role>`, `effort.<role>`, `provider.<role>` (roles `assistant`, `coder`) and `limits.*`; unknown keys fail naming file and key; a credential entry that is not an environment variable name is rejected (R21); the embedded schema copies stay in sync. | M |
| T3 | Class-aware precedence in the config loader | S2, S3, S5, D2, D3, D5, D6, D9 | T1, T2 | T4, T7, T9 | Test first: a table test, one case per precedence step and per class, fails on today's project-wins merge: class A in a user layer is ignored with one warning naming key, file and "team-locked" (`review.auto_merge`, `memory`, `mode`, `reviewer.*`, `runtimes.reviewer`); class B resolves local, else global, else project, per key and per role (`models.coder` in three layers, `runtimes.coder`, `runtimes.assistant`, `parallelism`); class C resolves local then global, never the project, and a project value keeps the existing warning (regression). Existing loader tests pass unchanged except the three flipped keys. | M |
| T4 | Team limits: `allowed_engines`, `allowed_providers`, `max_parallelism` | S7, D4, D7 | T3 | T5, T7 | Test first: tests fail until a user value beyond a limit is ignored with a warning naming key, value and limit and the next compliant layer applies (`runtimes.coder: pi` against `allowed_engines: [claude, codex]`), `parallelism: 8` clamps to `max_parallelism: 3` with a warning, and no limits means no restriction. | M |
| T5 | `gabo check`: local layer, tracked-file failure and limit severities | S4, S6, S8, D4 | T2, T4 | — | Test first: `gabo check` fixture tests fail until an invalid `gabo.local.yaml` fails naming file and key, a tracked `gabo.local.yaml` exits non-zero naming the file, `gabo.yaml` with `parallelism: 5` and `limits.max_parallelism: 3` exits non-zero, the same violation only in `gabo.local.yaml` exits zero with a warning, and the command still writes nothing. | M |
| T6 | `gabo init` adds `gabo.local.yaml` to `.gitignore` | S6 | — | — | Test first: an init test fails until a fresh `gabo init` leaves `gabo.local.yaml` in `.gitignore`; running init again adds no duplicate line and an existing `.gitignore` content is preserved. | S |
| T7 | `gabo config show`: effective value and source layer per key | S11, D8 | T3, T4 | T8, T9 | Test first: CLI output tests fail until `gabo config show [key]` prints one line per class B and C key `<key>\t<value>\t<source>` with source `local`, `user`, `project` or `default`, in the effective values after limits; it is read-only, never prints a secret, and the root help test lists the new command alongside `init`, `check`, `version` and `prompt`. | M |
| T8 | Ledger and task PR body record engine, model and provider | S10, D8 | T7 | — | Test first: skill text and fixture tests (coder and cycle skills, as the existing skills tests do) fail until the wave ledger entry and the task PR body each carry `engine:`, `model:` and `provider:` read from `gabo config show`, an unset key reads `default`, and no credential name or value is recorded. | S |
| T9 | User docs, help text and release note for the layers | S5, S11, D2 | T3, T7 | — | Check: structural readback and a docs test confirm the public docs describe the three layers, the key classes, `gabo.local.yaml` and `gabo config show`, and a release note states the precedence flip for `runtimes.assistant`, `runtimes.coder` and `parallelism`; the command help text matches. | S |

## Risks to the plan

| risk | impact | mitigation |
|---|---|---|
| The class A/B/C table drifts from the schemas | T1, T2, T3 | One table in code, a test over every schema key (T1); schemas generated or tested against it |
| The precedence flip surprises users whose user file already sets `runtimes.coder`, `runtimes.assistant` or `parallelism` | T3, T9 | T3 is its own PR; TRD D31, MIGRATIONS 10 and a release note (T9) |
| A local file holds a credential or is committed | T2, T5, T6 | Names-only schema (R21), tracked-file failure in `gabo check`, gitignore line at init |
| Skill text for ledger and PR body (T8) sits under human-only paths | T8 | Task PR is reviewed by the owner under `review.human_only_paths`; no code path depends on it |
| Reviewer keys weakened through a user layer | T3 | Class A test cases for `runtimes.reviewer` and `reviewer.*` (D3) |

## Open questions

1. None. Spec open items 1 and 2 were answered by the owner; item 3 is decided in Steps (Proposed (auto)) and TRD D31, awaiting owner confirmation at merge (owner).
