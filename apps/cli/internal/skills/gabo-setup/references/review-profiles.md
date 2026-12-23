## Review profiles

Load this when the project config has no `review.profiles`: `gabo check` then prints `! review.profiles is not set`. A profile matches changed paths and names the checks the reviewer runs for them (intent 0046 S1). Nothing is selected or activated for the owner: you propose, the owner accepts, and only an accepted profile is written.

## Read

1. Read the project config: `review.checks` and whether `review.profiles` is set. An empty list counts as not set.
2. Read the project's paths with `git ls-files` (read-only). Group them by top-level folder into areas, and keep each profile's paths as the glob patterns the project already uses.

## Propose

Show one table and write nothing:

| profile | paths | check | status |
|---|---|---|---|
| docs | `docs/**` | `markdownlint docs` | new |
| go | `apps/cli/**` | `go -C apps/cli test ./...` | configured |

- `configured`: the check is already one of `review.checks`. `new`: it is not, and the owner sees that before accepting.
- A profile that runs every check of `review.checks` is `full: true`; its row reads `full` and its status is `configured`.
- Each profile names a rubric from `code`, `design`, `e2e` or `docs`.
- Ask about any path you are unsure of, one question at a time.

## Accept

Ask the owner once: accept all, drop some profiles or checks, or decline. Wait for the answer. A dropped profile or check is not written. A declined proposal writes nothing: `gabo.yaml` stays byte-identical, and the warning stays until a later run. Report `review profiles: declined`.

## Write

Only after the owner accepts, write each accepted profile in turn with `gabo reviewer profiles add <name> --paths <glob> --rubric <rubric> --check <command>` (one `--check` per command), or with `--full` for a full profile. This is the one gabo command this step may run. Read the config back: a profile that does not show up is reported as unverified. Then rerun `gabo check` once for all the writes.
