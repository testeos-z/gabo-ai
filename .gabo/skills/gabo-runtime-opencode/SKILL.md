---
name: gabo-runtime-opencode
description: "Trigger: build gabo agents for OpenCode, rebuild OpenCode agents, runtimes opencode, .opencode/agents, .agents/skills, gabo check reports an OpenCode agent or link. Runs the build for OpenCode and reports its output."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.2"
  agent_dir: .opencode/agents
  skill_dir: .agents/skills
  former_skill_dir: .opencode/skills
  agent_skills: "line:Skills:"
  main_session:
    kind: agent
    config: [opencode.json, opencode.jsonc, .opencode/opencode.json, .opencode/opencode.jsonc]
    key: default_agent
---
## Activation Contract

Load when `runtimes.coder` or `runtimes.reviewer` in `gabo.yaml` is `opencode`, or `runtimes.assistant` lists `opencode`, and the OpenCode agents must be built or rebuilt: after setup, after `gabo init`, or when `gabo check` reports a missing agent or link on OpenCode (TRD 8.1, 9.4, D24; intent 0004 S2 to S6).

The build is the Go command `gabo agents build --engine opencode` (intent 0047 S18). It renders the OpenCode agent files, the skill links, the permission rules and the main-session agent file from the catalog. This skill runs it and reports it. The metadata above is read by `gabo check`: never change it without changing the build. `metadata.former_skill_dir` is where earlier builds made links; `gabo check` reports a gabo link left there.

## Hard Rules

- Run the build and report its output unchanged. Never write an agent file, a link, the stage-gate plugin or a config key by hand. A build that stops with a message: report the message and its next step.
- Never write an agent's body. The rules of every agent live in its canonical prompt under `.gabo/agents/`, and the build reads the OpenCode notes of a prompt for OpenCode alone.
- Permissions only restrict: the build adds a `deny` rule only for a capability the spec lacks; never loosen the owner's own rules.
- Never place `gabo-reviewer` in the project and never link it (D5, D20); OpenCode gets no reviewer link at all. The `gabo-reviewer-config` link is not a reviewer link: it configures the reviewer engine and never runs a review (intent 0004 S14).
- Never write under `~/.config/opencode` (no global config, agents, skills or plugins) and never write `.opencode/package.json` (D8).
- Engine config (intent 0004 S8, D7): this skill writes no config key. `gabo init` writes `default_agent` and the `plugins` entry `@gabo-ai/opencode@<version>` (intent 0010 S4, intent 0038 S13), and never writes or edits `experimental.subagent_depth` (intent 0015 S8).
- Never install or upgrade OpenCode: run only commands that write nothing (version, help).
- Write no secret into any file (R21).
- `gabo.yaml` is a human-only path (intent 0024 S5, D5): a rebuild writes no key of `gabo.yaml`; a change to it during the rebuild is reported, and it is never restored or edited.

## Prerequisites

Run in the repository root before the build:

1. `opencode --version` must succeed; else refuse: build nothing, write nothing and report that `opencode` is missing or fails.
2. Read the project config: the first existing of `opencode.json`, `opencode.jsonc`, `.opencode/opencode.json`, `.opencode/opencode.jsonc` (OpenCode's own lookup order, the one `gabo check` reads). Never read the global value as the project's. When no file exists or it does not parse, report `run gabo init` with the file and the value read, and go on with the build.

## Sources

Checked on 2026-11-11 against OpenCode 2.2.6 (`opencode --version`). Every fact the build relies on, with its source page, the `(binary)` rows read from the 2.2.6 binary and the recheck rule, is in `references/sources.md`. A compatible `opencode --version` (same major as 2.2.6, not older) builds without a recheck; otherwise apply the recheck rule there, and when a row no longer holds, stop, build nothing and report the row.

## Tool Map

The spec's engine-neutral capabilities map to OpenCode permission actions. A capability the spec lists is left at the owner's setting: no rule is written for it. For each capability the spec lacks, the build writes one rule `{action, resource, effect}` with resource `"*"` and effect `deny` for each action of its row, in this table's order, each action once. The last matching rule wins, so the order of the rules is part of the shape.

| capability | OpenCode v2 tools | permission actions set to `deny` when the spec lacks the capability |
|---|---|---|
| `read` | `read` | `read` |
| `search` | `grep`, `glob` | `grep`, `glob` |
| `edit` | `edit`, `write`, `patch` | `edit` |
| `shell`, `git`, `tracker`, `repository-host` | `shell` | `shell`, only when the spec lists none of the four |
| `memory` | MCP tools `<server>_*` of the memory adapter's server (for example `memory_*`) | `<server>_*` |
| `web` | `webfetch`, `websearch` | `webfetch`, `websearch` |
| `skills` | `skill` | `skill` |

Every spec agent also gets one `subagent` deny rule, and a last `skill` rule with resource `gabo-reviewer` and effect `deny`: no agent launches another (intent 0015 S6, D7), and a `gabo-reviewer` skill that OpenCode finds elsewhere cannot start a second review.

## Fixed-Name Links

Each slot of `gabo.yaml` (`slots.<slot>.adapter`) whose adapter is a `<folder>/SKILL.md` gets one link `.agents/skills/gabo-<slot>` (`_` written `-`) to that folder, relative to `.agents/skills/`: `gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory` and so on. The build makes them, with the catalog links and the `gabo-reviewer-config` link, and removes the stale `.opencode/skills/gabo-*` links of earlier builds.

## Build Steps

1. Run the Prerequisites; on a refusal stop here. Record `git hash-object gabo.yaml` (`absent` when the file does not exist).
2. Run `gabo agents build --engine opencode` from the project root and report its output unchanged. Every `✗` and `!` line carries its own `next:` step; report it with the line.
3. Record `git hash-object gabo.yaml` again and compare it after the rebuild: when it differs from step 1, report `✗ gabo.yaml changed during the rebuild; next: review it with git diff gabo.yaml`; when equal, print nothing; never restore or edit `gabo.yaml`.
4. Stage gate: `gabo init` writes `.opencode/plugins/gabo-stage-gate.js` (intent 0038 S13), not the build. When `gabo check` reports it missing or a duplicate, run `gabo init`. OpenCode loads plugins at startup: tell the user to restart OpenCode when the file was new or changed.
5. Main-session removal: when `opencode` is not listed in `runtimes.assistant`, remove `.opencode/agents/gabo-assistant.md` when it carries a `gabo-version:` line; anything else at that path is left and reported. The build writes the entry of every listed engine (intent 0047 S18); this removal is the only part of the Main-Session Entry this skill makes. The `default_agent` key is `gabo init`'s: report `run gabo init` when it is missing, and never remove it.
6. Verify: run `gabo check`. Fix only what this build caused, rebuild and rerun; report any other failure.

## Output Contract

Report the OpenCode version and whether the sources were rechecked; the project config read and, for a `default_agent` that is missing, `run gabo init`, or the refusal printed; the output of the build, unchanged; the `gabo.yaml` hash result; the stage-gate and main-session removal results when they ran; and the `gabo check` result.
