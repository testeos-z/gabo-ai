# Upgrade fixture: gabo 0.22.2 project

`v0.22.2/` is a project as gabo 0.22.2 left it, used by the upgrade tests of
intent 0047 (S27 Part A, S21). Agent files built by an agent cannot be produced
by any binary again, so the fixture is kept as data.

## Provenance

- Source: the git tree of tag `apps/cli/v0.22.2` (commit
  `7f28a5d4f2769bc7407118cc47ca65dc813c0dea`).
- Copied: the gabo project files of that tree: `gabo.yaml`, `AGENTS.md`, `.gabo/`,
  `.claude/`, `.codex/`, `.opencode/`, `.pi/` and `.agents/`, with their links.
- Not copied: the product code and docs, `.github/`, and the plugin marketplace
  files (`.claude-plugin/`, `.agents/plugins/`). Those are the repository's own
  distribution files; no gabo command writes them into a project.
- Stamps: `.gabo/VERSION` reads `0.20.0` and the agent files carry
  `gabo-version: 0.20.0`, as the tree holds them. The repository's own agents were
  last rebuilt on gabo 0.20.0 (0.22.2 release notes); no 0.22.2-stamped project
  exists in that history. The stamps are kept as they are.
- No `.gabo/agents.lock`: release 0.22.2 predates it, so every agent file is pre-lock.

## Changes from the tree

- The project config's `developers` block held the owner's two addresses. The copy
  keeps the key with one placeholder address (`owner@example.invalid`).
- Three files are stored with a `.fixture` suffix: `gabo.yaml.fixture`,
  `AGENTS.md.fixture` and `.opencode/opencode.json.fixture`. The reviewer treats a
  file with those names as human-only. The tests drop the suffix when they copy
  the fixture, so the project gets the real names and the same bytes. The owner
  approved keeping these three names with the suffix on 2026-12-23, after the
  review flagged that the suffix takes them out of the human-only check.
- Nothing else is edited. One catalog file, `.gabo/skills/gabo-agent-host-railway-orca`,
  names a server home path (`/data/home`); it is copied as it is.

## Not in this fixture

No client data, no credentials, no recordings and no survey data.
