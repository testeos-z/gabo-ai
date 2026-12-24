# Changelog

Release notes of every gabo-ai release, newest first. Each section links the full notes in `docs/releases`.

## v0.32.2 - 2026-12-24

Fixes on top of 0.32.0. No setting changes. 0.32.1 was skipped.

- Fix: a coder session may copy a human-only file to another place; the guard judges only what `cp` writes (issue #1514, PR #1601).
- Test: the end-to-end mini wave works again and runs with the default tests (issue #1586, PR #1602).
- Docs: the 0.32.0 notes say that it is published (PR #1600).

Known limit: a `cp` with a redirection or with `-T` can still be refused.

[Release notes](docs/releases/v0.32.2.md)

## v0.32.0 - 2026-12-24

Published 2026-12-24 (UTC): tag `apps/cli/v0.32.0`, a GitHub release and the npm packages `@gabo-ai/opencode@0.32.0` and `@gabo-ai/pi@0.32.0`. It ships the five requirements of intent 0047 that 0.30.0 left out. 0.31.0 was skipped.

- Feat: `gabo init` changes every project file or none; a failed write restores the project and exits 1 (issue #1553, PR #1593).
- Feat: `gabo init` lists what it regenerates, keeps and leaves to you before its first write; `--dry-run` stops there. It announces new `gabo.yaml` keys and never writes them (issue #1554, PR #1594).
- Feat: `gabo update` lists your other gabo projects with their version and the command that updates each one; the list stays on your machine (issue #1555).
- Feat: one line at session start says when the project and the installed gabo have different versions (issue #1556).
- Feat: `gabo update --yes` updates without a terminal; gabo blocks it in a coder session (issue #1557).

Known limit: a killed `gabo init` cannot restore the project; run it again to complete the update.

[Release notes](docs/releases/v0.32.0.md)

## v0.30.0 - 2026-12-24

Published 2026-12-24 (UTC): tag `apps/cli/v0.30.0`, a GitHub release and the npm packages `@gabo-ai/opencode@0.30.0` and `@gabo-ai/pi@0.30.0`. It ships intent 0046 (incremental reviewer) and intent 0047 (one agent list for every engine). Each project built by an earlier release needs `gabo init`, then `gabo init --replace-prelock` once.

- Feat: `gabo agents build` and `gabo init` render the agents of Claude Code, OpenCode, Codex and Pi from one list, record each file in `.gabo/agents.lock` and keep edited files (intent 0047, issue #1466).
- Feat: `models.tiers` and `models.agents` set the model per tier and per agent; `gabo models resolve` prints the model of a launch. `models.<engine>.<role>` is deprecated (intent 0047).
- Feat: `gabo status` shows the state of each engine, `gabo engines probe` checks each installed engine, and `gabo update` runs `gabo init` in the current project after the update (intent 0047).
- Feat: the reviewer runs only the checks that match the changed files, from `review.profiles` in `gabo.yaml` (intent 0046, issue #1453, PR #1511).
- Feat: `gabo init` adds the "Made with gabo-ai" badge by default through one pull request; `discoverability.badge: no` or closing it refuses it. The star is still asked (PR #1585, issue #1584).
- Fix: the OpenCode main session can rebuild the agents (PR #1516); the reviewer keeps profile checks in a full run (PR #1517); the shell guard judges `git checkout` in an unreadable folder (PR #1564); the reviewer accepts a tagged finding without its leading dash (PR #1534).

Known limit: a failed `gabo init` is not undone automatically; the notes describe the manual rollback.

[Release notes](docs/releases/v0.30.0.md)

## v0.22.2 - 2026-12-19

Published 2026-12-19: tag `apps/cli/v0.22.2`, a GitHub release and the npm packages `@gabo-ai/opencode@0.22.2` and `@gabo-ai/pi@0.22.2`. This is the first release that carries `gabo update`; users on 0.20.0 or older update once by hand with `go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v0.22.2`.

- Feat: `gabo update` finds the latest published release and updates gabo when it is newer, with the signed-release checks; a same or older release changes nothing (PR #1441, issue #1440).
- Feat: `gabo reviewer model` shows, lists and sets the reviewer's OpenCode model; a model outside the list is refused (PR #1444, issue #1443).
- Fix: the runtime skills accept a compatible engine version: the same major version and not older than the checked one (PR #1446, issue #1445).
- Fix: the reviewer reruns the isolation test when the engine version changes; the OpenCode reviewer reuses the owner's OpenCode login (`OPENCODE_DB`), `OPENCODE_API_KEY` is optional, and the owner's default model is used when none is set (PR #1448, issue #1442).
- Internal: the repository's agents are rebuilt on gabo 0.20.0 (PR #1447).

[Release notes](docs/releases/v0.22.2.md)

## v0.20.0 - 2026-12-18

Published 2026-12-18: tag `apps/cli/v0.20.0`, a signed GitHub release and the npm packages `@gabo-ai/opencode@0.20.0` and `@gabo-ai/pi@0.20.0`. This release carries the work merged into `dev` since release 0.18.0: owner worker profiles survive upgrades and gabo check no longer flags them, `gabo worker add` gives new rows the edit tool, and the `gabo-workers` skill writes an approved profile after the owner's approval.

- Fix: `gabo init` keeps owner worker profiles (`gabo-profile-<p>` skills not in the catalog and their `agents.yaml` rows) on an upgrade refresh, and `gabo check` no longer reports `agents.yaml` as stale because of them (#1431, PR #1435).
- Fix: `gabo worker add` gives the new row the same tools as the built-in design profile, including `edit` (#1432, PR #1434).
- Fix: the `gabo-workers` skill writes an approved profile skill and runs `gabo worker add` after the owner's approval (#1433, PR #1436).
- Docs: the README and docs show the per-change flow in four lanes (owner, main session, subagents, script/GitHub/CI) and explain that workers are per-task profiles, built-in or custom (#1429, PR #1430).

Known limits: an upgrade refresh still replaces owner skills not named `gabo-profile-*`; an owner row whose skill directory is missing makes `gabo worker list` and `gabo check` report an error.

[Release notes](docs/releases/v0.20.0.md)

## v0.18.0 - 2026-12-18

Published 2026-12-18: tag `apps/cli/v0.18.0`, a signed GitHub release and the npm packages `@gabo-ai/opencode@0.18.0` and `@gabo-ai/pi@0.18.0`. Releases 0.12.0 to 0.16.0 were not published, so 0.18.0 is the first published release since 0.10.0; users of 0.10.0 should also read the 0.14.0 and 0.16.0 notes. This release carries the work merged into `dev` since release 0.16.0 (PR #1389): intent 0045, gabo asks for capabilities and never names a product.

The engine proofs of intent 0044 are not verified yet: the per-engine notes say so.

The OpenCode stage gate is the npm package `@gabo-ai/opencode@0.18.0`. `gabo init` writes it into the OpenCode `plugins` entry; the package is on npm; the file copy stays as the fallback.

[Release notes](docs/releases/v0.18.0.md)

## v0.16.0 - 2026-12-17

This is a draft for owner review; not yet approved for publication. Release 0.15.0 was skipped. This release carries the work merged into `dev` since release 0.14.0 (PR #1280): intent 0041 (the follow-up of intent 0040) and the prerequisites of intent 0044. Its tasks are listed in the [release notes](docs/releases/v0.16.0.md).

The engine proofs of intent 0044 are not verified yet: the per-engine notes say so.

The OpenCode stage gate is the npm package `@gabo-ai/opencode@0.16.0`. `gabo init` writes it into the OpenCode `plugins` entry once the owner step publishes it; the file copy stays as the fallback.

[Release notes](docs/releases/v0.16.0.md)

## v0.14.0 - 2026-12-16

Intent 0040: profile workers, human-like review and measured skills. This release ships the tasks merged into the intent branch; releases 0.11.0 to 0.13.0 were skipped. The tasks that are not merged move to intent 0041 (follow-up), and T33, the intent close audit, did not run.

Intent 0039 (probe findings and Codex verifier routing) is in this release too.

The OpenCode stage gate is the npm package `@gabo-ai/opencode@0.14.0`, which `gabo init` writes into the OpenCode `plugins` entry; the file copy stays as the fallback.

[Release notes](docs/releases/v0.14.0.md)

## v0.10.0 - 2026-12-06

Intent 0038: harness parity for the Full-tier engines. The credentials lock judges coder shell calls and Pi reads, post-write `gabo check` runs on Pi and OpenCode, and the compatibility document and the roadmap state what works now and what is pending. Release 0.9.0 is skipped.

The OpenCode stage gate is also the npm package `@gabo-ai/opencode@0.10.0`, which `gabo init` writes into the OpenCode `plugins` entry; the file copy stays as the fallback.

[Release notes](docs/releases/v0.10.0.md)

## v0.8.0 - 2026-12-02

Intents 0033 to 0037: per-user configuration layers (0034), per-engine role models (0035), learned work conventions (0036), coder worktree cleanup after merge (0033), and the discoverability and install changes (0037).

[Release notes](docs/releases/v0.8.0.md)

## v0.6.0 - 2026-11-26

Intent landing branches, automerge that resumes after a pending review, and coder worktree cleanup after merge (intents 0031, 0032 and 0033), with the reviewer pour fixes of PR #913.

[Release notes](docs/releases/v0.6.0.md)

## v0.4.8 - 2026-11-17

The Pi prerequisite fix (issue #905), which also carries the setup readiness fix (issue #904) for upgrades from 0.4.2.

[Release notes](docs/releases/v0.4.8.md)

## v0.4.6 - 2026-11-16

The setup readiness fix (issue #904).

[Release notes](docs/releases/v0.4.6.md)

## v0.4.2 - 2026-11-15

The first release after 0.2.10. It ships the 0.4.0 notes plus intents 0027 to 0030.

[Release notes](docs/releases/v0.4.2.md)

## v0.4.0 - 2026-11-13

Prepared but never tagged. Its notes are carried into 0.4.2.

[Release notes](docs/releases/v0.4.0.md)
