# gabo 0.26.0 release notes (draft)

This is a draft for owner review, kept in this intent folder until publication. It is not yet approved for publication and not published: no tag and no npm package exists for 0.26.0. At publication it moves to `docs/releases/v0.26.0.md`, and the CHANGELOG gets its dated section (the docs check needs one per release file). The owner's direction must review this text before it leaves the company. Publication also waits for the upgrade test of intent 0047 (T33), which this note does not cover.

This release ships intent 0046 (Incremental reviewer) and intent 0047 (One agent list for every engine) together.

## What changes

- **One agent list.** `gabo agents build` renders every engine's agent files from `agents.yaml`, the canonical prompts in `.gabo/agents/` and `gabo.yaml`. `gabo init` runs the same build. Each written file is recorded in `.gabo/agents.lock`. An edited file is kept and reported; a file built before the lock is kept until `gabo init` runs with `--replace-prelock`, which replaces it, after a copy to `.gabo/backup/agents-<timestamp>/`.
- **Models per tier and per agent.** `models.tiers` maps the tiers `fast`, `standard` and `deep` to a model per engine (`models.tiers.<engine>.<tier>`). `models.agents.<id>` picks an agent's tier, and `session`, the default, inherits the main session's model. `gabo models resolve <id> --engine <engine> [--tier <tier>]` prints the model to pass at each launch. Claude takes aliases only. The README section [Model tiers and agent models](../../../../README.md#model-tiers-and-agent-models) has the table per engine.
- **Deprecated keys.** `models.<engine>.<role>` keeps working for one minor release as the explicit model of that role's agents on that engine. It prints `! models.<engine>.<role> is deprecated; use models.agents and models.tiers`. The reviewer has no `models.agents` replacement yet; `models.<engine>.reviewer` still carries that warning, and its replacement is an open decision.
- **Status and probe.** `gabo status` shows the state of each engine and of the project pieces, read-only, with exit codes 0, 1 and 2. `gabo engines probe` checks each installed engine. Codex's live check needs a trust step first; the README describes it.
- **Update.** `gabo update` replaces the binary when you agree at a terminal, then restarts the new binary as `gabo init` in the current project. Its exit code is that of `gabo init`.
- **Review profiles.** A project without `review.profiles` gets one warning, `! review.profiles is not set`, and no error.
- **Catalog.** The skill `gabo-status-setting` shows the output of `gabo status` on each engine. Intent progress stays in `gabo-status`.
- **Intent 0046.** Its commands are listed by `gabo reviewer --help`: `plan`, `explain`, `profiles`, `checks`, `head` and `model`. Its notes are in `docs/product/intents/0046-incremental-reviewer/`.

## Upgrading a project built by an earlier release

Projects built before this release, 0.22.2 included, need one owner action in each project:

1. Install this release with `gabo update`, or with the `go install` command in the README. A `gabo update` from 0.22.2 replaces only the binary and asks you to run `gabo init` next.
2. Run `gabo init`. It keeps every agent file built before `.gabo/agents.lock` and exits 1, naming them.
3. Run `gabo init --replace-prelock` once. Each replaced file is copied to `.gabo/backup/agents-<timestamp>/`, which `.gitignore` excludes.
4. An edited agent file is kept and reported. Move the edit into `.gabo/agents/<id>.md`, delete the agent file and run `gabo init`.
5. Run `gabo status` until it exits 0, then `gabo check`.

From this release on, `gabo update` runs `gabo init` in the current project for you.

## Known limits

- The Codex per-launch model channel is not checked live yet. Until the Codex probe records a result, gabo assumes the channel exists, so `gabo models resolve` prints `launch` for Codex.
- Pi has no per-launch model channel. Its team model goes into `.pi/subagents.json` under `model_profiles`.
