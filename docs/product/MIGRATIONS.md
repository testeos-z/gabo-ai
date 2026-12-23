# Migrations

| field | value |
|---|---|
| status | Draft |
| owner | gabo-db-master |
| date | 2026-11-03 |
| storage | config-only |

gabo-ai has no database. Its only persistence is the configuration files, the skill catalog copy with its version stamp, the user-level reviewer skill and the built agent files ([TRD 9.3](TRD.md#93-configuration-shapes)). There is no upfront schema: the config shape is the sum of the steps below, and each new change logs its step here from its intent's `spec.md` section 4.

## Conventions

- **Storage.** YAML files validated with JSON Schema draft 2020-12: the global user file and the project `gabo.yaml` ([TRD 9.3](TRD.md#93-configuration-shapes)).
- **Tool and location.** No migration tool. A config change is a change to the Go loader (`apps/cli/internal/config/`), to both copies of the schemas (`schemas/` at the repository root and the embedded copy refreshed by `go generate ./internal/config`) and to `apps/cli/gabo.example.yaml`. The assistant rewrites an existing config file only with the owner's approval; gabo-ai never rewrites one silently.
- **Versioning.** Each file carries `version`; a missing `version` reads as 0. A breaking change bumps it and ships a new schema file; additive optional keys do not.
- **Forward-only.** Never edit an applied step; fix it with a new row. Previous file versions stay in git history, so a step is reversible by checkout.

## Log

Steps 1 to 7 predate the intent model and were first recorded in the archived [DB_SCHEMA section 6](archive/DB_SCHEMA.md#6-migration); their numbers are unchanged, because code comments cite them (for example "DB_SCHEMA migration step 3").

| order | intent | file | purpose | rollback |
|---|---|---|---|---|
| 1 | — (before intents) | `apps/cli/internal/config/keyclass.go` | Add `version` and the personal and project key classes to the loader, so personal keys can win from the global file without breaking existing files | none: forward-only |
| 2 | — (before intents) | `apps/cli/internal/config/` | Make the cloud keys (`server.*`, `users.*`, `bot.*`, `sessions.*.prompt_file`) optional, so local use works without them | none: forward-only |
| 3 | — (before intents) | `apps/cli/internal/config/projectkeys.go` | Add the project keys `mode`, `slots` (including `slots.methodology` and `slots.agent_host`), `reviewer.{placement, signing}`, `developers` and `plan_change.*`; `generation.targets`, added here, was removed later (TRD D24) | none: forward-only |
| 4 | — (before intents) | `apps/cli/internal/config/` | Move the cloud keys, `sessions.local_orca` and the system layer `/etc/gabo/gabo.yaml` into the `slots.agent_host` adapter, and drop the system layer from the core loader | none: forward-only |
| 5 | — (before intents) | `apps/cli/internal/config/` | Replace silent code defaults with suggestions the assistant asks about (R12); a missing required key fails with `run setup` | none: forward-only |
| 6 | — (before intents) | `schemas/gabo.user.schema.json`, `schemas/gabo.project.schema.json` | Publish the JSON Schemas and write the `$schema` comment in both files for editor validation | none: forward-only |
| 7 | — (before intents) | `apps/cli/internal/config/`, `.gabo/` | Rename (TRD D26): `gbai.yaml` to `gabo.yaml`, the global user directory `gbai` to `gabo`, `.gbai/` to `.gabo/` and the user-level reviewer location to `.../gabo/`; `gabo check` reports a config still under an old name | none: forward-only |
| 8 | — (feature `per-change-sdlc`, commit 1b36a39) | `apps/cli/internal/config/config.go`, both project schemas, `apps/cli/gabo.example.yaml` | Add the optional `wave.after` key (`next` or `wait`, unset means `wait`): one wave runs one intent, and this key decides whether the assistant chains the next intent | remove the key; unset already means `wait` |
| 9 | — (feature `per-change-sdlc`, commit baf47c5) | both project schemas | Redefine the meaning of `plan_change.scope` without changing its values: `task` is one task in one intent's `plan.md`, `group` is one whole intent, `global` is several intents or the PRD and TRD conventions | none: description only, no value changes |
| 10 | [0034](intents/0034-per-user-configuration-layers/spec.md) | `apps/cli/internal/config/`, both user schemas, project schema | Add the project-local user layer `gabo.local.yaml`, key classes A, B and C and the keys `models.<role>`, `effort.<role>`, `provider.<role>`, `limits.*`; class B keys `runtimes.assistant`, `runtimes.coder` and `parallelism` now resolve local > global > project instead of project first | none: additive keys; behavior change for a user file that already sets those three keys, no value changes; release note required |
| 11 | [0035](intents/0035-per-engine-role-models/spec.md) | `apps/cli/internal/config/`, both user schemas, project schema, `apps/cli/gabo.example.yaml` | Key `models`, `effort` and `provider` by engine and role (`models.<engine>.<role>`, engines `claude`, `codex`, `opencode`, `pi`) with a per-engine `default`, and add the team limit `limits.allowed_models` (`limits.allowed_models.<engine>`); the 0034 scalar form `models.<role>` keeps working as deprecated shorthand for the role's configured engine, with one warning `deprecated: use models.<engine>.<role>`, and the engine form wins when both are set | none: additive keys; no value is rewritten; release note required |
| 12 | [0036](intents/0036-learned-work-conventions/spec.md) | `schemas/gabo.user.schema.json`, `apps/cli/internal/config/`, `docs/product/CONVENTIONS.md`, `docs/product/intents/STATUS.md` | Add the optional personal key `conventions` (short approved texts; a credential-looking value is refused, R21), the optional company file `docs/product/CONVENTIONS.md` (changed only by a documents PR) and the status table `docs/product/intents/STATUS.md` (created by the first update) | none: additive optional key and files; no existing value is rewritten; release note required |
| 13 | [0047](intents/0047-one-agent-list-for-every-engine/spec.md) | `apps/cli/internal/config/`, `schemas/gabo.project.schema.json`, `apps/cli/internal/slices/agentsbuild/`, `apps/cli/internal/agentslock/`, `.gabo/agents.lock` (created by the first build), `.gabo/backup/` (gitignored) | Add the team keys `models.tiers` (`models.tiers.<engine>.<tier>`) and `models.agents` (`models.agents.<id>`); the 0035 keys `models.<engine>.<role>` stay as deprecated per-agent explicit models for one minor release, with the warning `models.<engine>.<role> is deprecated; use models.agents and models.tiers`; agent files are rendered from `.gabo/agents/` and recorded in `.gabo/agents.lock`, and a project built before the lock is migrated once with `gabo init --replace-prelock` (copies in `.gabo/backup/agents-<timestamp>/`) | none: forward-only; the deprecated keys keep working for one minor release; release note required |

## Open questions

1. Should steps 8 and 9 carry an intent id once the feature that made them is recorded as an intent, or stay attributed to the feature? (gabo-db-master)
