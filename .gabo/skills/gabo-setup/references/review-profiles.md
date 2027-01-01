## Review profiles

Load this when the project config has no `review.profiles`: `gabo check` then prints `! review.profiles is not set`. A profile matches changed paths and names the checks the reviewer runs for them (intent 0046 S1). Nothing is selected or activated for the owner: you propose, the owner accepts, and only an accepted profile is written.

## Read

1. Read the project config: `review.checks` and whether `review.profiles` is set. An empty list counts as not set.
2. Read the project's paths with `git ls-files` (read-only). Group them by top-level folder into areas, and keep each profile's paths as the glob patterns the project already uses.
3. Read the project's own commands: its type check, lint, build and test commands. Take each one from the file that states it (a `scripts` entry of `package.json`, a `Makefile` target, or a command the project's docs give). Read only, and run none. Never guess a command; ask about one you are unsure of.

## Propose

Show the tables and write nothing:

| profile | paths | check | status |
|---|---|---|---|
| docs | `docs/**` | `markdownlint docs` | new |
| go | `apps/cli/**` | `go -C apps/cli test ./...` | configured |

- `configured`: the check is already one of `review.checks`. `new`: it is not, and the owner sees that before accepting.
- A profile that runs every check of `review.checks` is `full: true`; its row reads `full` and its status is `configured`.
- Each profile names a rubric from `code`, `design`, `e2e` or `docs`.
- Ask about any path you are unsure of, one question at a time.

Show the project's own commands in a second table, one row per command, and write nothing either:

| command | kind | status |
|---|---|---|
| `bun run lint` | lint | new |
| `go -C apps/cli test ./...` | test | configured |

- `kind`: `type check`, `lint`, `build` or `test`.
- `configured` or `new` follows the profile table: a command that is not in `review.checks` is `new`, and the owner sees it before accepting.

## Accept

Ask the owner once: accept all, drop some profiles or checks, or decline. Wait for the answer. A dropped profile or check is not written. An accepted `new` command is written in the Write step, as a `--check` of the profile whose paths it runs on. A declined proposal writes nothing: `gabo.yaml` stays byte-identical, and the warning stays until a later run. Report `review profiles: declined`.

## Write

Only after the owner accepts, write each accepted profile in turn with `gabo reviewer profiles add <name> --paths <glob> --rubric <rubric> --check <command>` (one `--check` per command), or with `--full` for a full profile. This is the one gabo command this step may run. Read the config back: a profile that does not show up is reported as unverified. Then rerun `gabo check` once for all the writes.

A profile that gets a new command lists its checks; it is never `full: true`, because `gabo reviewer profiles add` refuses both. Such a profile also carries the project's install check, first.