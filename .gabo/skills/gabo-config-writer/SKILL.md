---
name: gabo-config-writer
description: "Trigger: write gabo config, edit gabo.yaml, set a config key, set alias, interaction level, tone or language, reading languages or reading place, credential env var. Edits the right YAML file directly, then runs gabo check."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---
## Activation Contract

Load whenever an agent writes a gabo config value: the setup skill at J1 step 7 (write the config), the assistant at J4 step 5 (comfort answer: `interaction_level` and `tone`) and when it stores an alias, and any later slot or runtime change (J7). This skill replaces `gabo config set` (T015, withdrawn; TRD D24): there is no config command, the agent edits the YAML directly and `gabo check` validates it. It uses the `memory` slot adapter only in auto mode.

## Files

| file | holds | path |
|---|---|---|
| global user file | personal keys of one person, for every repository (D11, D22) | `$XDG_CONFIG_HOME/gabo/config.yaml` when that variable is an absolute path, else `~/.config/gabo/config.yaml` |
| project file | team keys of this project | `gabo.yaml` at the repository root |
| project-local file | the keys of one person in this project, gitignored and never committed (intent 0034 D1) | `gabo.local.yaml` at the repository root |

- **Personal keys** are exactly `alias`, `interaction_level`, `tone`, `language`, `reading.languages`, `reading.place`. Write them only to the global user file, never to `gabo.yaml` (there they are ignored with a warning).
- **Team keys** are every other key (`version`, `mode`, `repo`, `slots`, `runtimes`, `plan_change`, `review`, `worktree`, `developers`, and the rest of the project schema). Write them only to `gabo.yaml`, never to the global user file, even though that file would accept them as a fallback; the one exception is the per-engine role models below.
- The allowed keys, types and enums come from the JSON Schemas (`gabo.user.schema.json`, `gabo.project.schema.json`, draft 2020-12, `additionalProperties: false`), published at the URL on each file's first line and embedded in the CLI that `gabo check` runs.

## Per-engine role models

The models of the roles are the one team-default key family a person overrides (intent 0035 S13): `models.<engine>.<role>`, `effort.<engine>.<role>` and `provider.<engine>.<role>`, engines claude, codex, opencode, pi, roles `assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend` and `default`.

- Write them to `gabo.local.yaml` by default, or to the global user file only when the owner asks; never to `gabo.yaml` (team values there stay a human edit). If `gabo.local.yaml` does not exist, create it with the first line `# yaml-language-server: $schema=https://raw.githubusercontent.com/testeos-z/gabo-ai/main/schemas/gabo.user.schema.json`; it needs no `version`.
- Write only what the owner answered and leave an unset role unset; never copy a default into the file.
- `reviewer` and `plan-reviewer` stay team-locked (class A, with `limits.allowed_models`): never write them to a user layer.
- Pi is report-only, so never write `models.pi` (the owner sets the model in the Pi profile). For OpenCode, write the provider as `provider.opencode.<role>` or as `provider/model` in the model value, and the optional effort variant as `effort.opencode.<role>`.
- Values are model names only, never a credential (R21).

## Hard Rules

- **Edit the YAML directly, minimally.** Change only the lines of the key you write. Keep every comment, the key order, the indentation style and the first line `# yaml-language-server: $schema=<url>`. Never reformat, re-serialize or sort the whole file, and never drop a key you did not touch.
- **Owner values only (R12).** Write a value only when the owner gave it in this session, or it is already in the file. Never fill a default, a guess or an example value. In manual mode, a missing value is one question for the owner, asked through the caller (the assistant or setup skill); a subagent returns it as a question in its outcome instead of writing.
- **Auto mode.** When `mode: auto` in `gabo.yaml` and the owner is not asked, the agent may choose a value only after recording the decision through `memory` (`save decision`: what, question, choice, reason, mode, wave, task) and reading it back. A decision that does not show up after one retry means the value is not written; report it as an unverified write.
- **No secrets (R21).** Never write a token, password, API key, credential or any secret value to either file. A credential is configured by its env var name only (for example `pi_credential_env: PI_API_KEY`); the value stays in the environment or the owner's secret store. If the owner pastes a secret, do not write it, tell the owner it was not stored and ask for the env var name instead.
- **Refuse keys outside the schemas.** Before writing, confirm the key path exists in the schema of the target file and the value matches its type, enum or pattern. A key the schemas do not define (including the former cloud keys `server`, `users`, `bot`, `sessions`; agent hosts go in `slots.agent_host`) is refused and reported with the key path; never add it, rename it into something that looks valid, or put it under another key.
- **`gabo check` after each write.** Run `gabo check` once after every write, read its output, and fix what fails before the next write: a failure on a key you wrote is fixed in place (the owner's value stays, only the shape changes; a different value needs the owner or, in auto mode, a new decision record). A failure you cannot fix without a value the owner did not give, or one on a key you did not write, is reported with the check's key path, file and `next:` line, never hidden or worked around by deleting the key.

## Steps

1. Classify the key: personal ⇒ global user file; team ⇒ `gabo.yaml`. A key in neither schema ⇒ refuse (Hard Rules).
2. Get the value: from the owner, from the file, or in auto mode from a recorded decision. A secret ⇒ its env var name only.
3. Open the target file. If it does not exist, create it with exactly one first line and then the key:
   - global user file: `# yaml-language-server: $schema=https://raw.githubusercontent.com/testeos-z/gabo-ai/main/schemas/gabo.user.schema.json`
   - `gabo.yaml`: `# yaml-language-server: $schema=https://raw.githubusercontent.com/testeos-z/gabo-ai/main/schemas/gabo.project.schema.json`, then `version: 1`.
   If an existing file lacks that first line, add it as the first line; change nothing else for it.
4. Edit the key in place: replace the value on its line, or add the key under its parent mapping, keeping the surrounding comments. A personal key found in `gabo.yaml` is moved to the global user file only with the owner's consent (manual) or a recorded decision (auto).
5. Run `gabo check` and act on it (Hard Rules). Repeat steps 1 to 5 for the next key.

## Output Contract

Return, per key written: key path, file, value source (`owner`, `existing`, or `auto decision <id>`), and the `gabo check` result after that write (`pass` or the failures left with their `next:` lines). Then list the refused keys with the reason, the questions for the owner, and any unverified write.
