---
name: gabo-runtime-opencode
description: "Trigger: build gabo agents for OpenCode, rebuild OpenCode agents, runtimes opencode, .opencode/agents, .agents/skills, gabo check reports an OpenCode agent or link. Builds the gabo agents as OpenCode subagents and places skills and links."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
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

Load when `runtimes.coder` or `runtimes.reviewer` in `gabo.yaml` is `opencode`, or `runtimes.assistant` lists `opencode`, and the gabo agents must be built or rebuilt: after setup, after `gabo init` refreshed the catalog, or when `gabo check` reports `✗ agent <id> missing` or an agent built with another version (TRD 8.1, 9.4, D24; intent 0004 S2 to S6). Load `gabo-agent-templates` with it: that skill owns the spec, the templates and the slot rules; this skill only turns them into OpenCode files.

`metadata.agent_dir` above is the directory `gabo check` searches for the agent files of this runtime (it reads `gabo-version:` anywhere in the file, so also in the body comment of build step 7); `metadata.skill_dir` is where it requires the links of build steps 2 and 3, the `.agents/skills` that Codex and Pi share (intent 0008 S3); `metadata.former_skill_dir` is where this skill made its links before the move, which `gabo check` reports when a gabo link is left there (S4). There is no `metadata.reviewer_link`: OpenCode gets no reviewer link (Hard Rules). Never change them without changing where you build. `gabo check` reports a missing or wrong link as `✗ skill link <path> …`: rebuild with this skill.

## Hard Rules

- Build every agent of `.gabo/skills/gabo-agent-templates/agents.yaml`, each as `.opencode/agents/<id>.md`, whatever runtime each agent plays: `gabo check` requires all of them in `.opencode/agents`.
- Read the spec, the templates and `.gabo/VERSION` from the project; never build from memory. A missing or empty `.gabo/VERSION` or catalog: stop and tell the user to run `gabo init`.
- Fill only the template slots, as below, and invent nothing: no frontmatter key, permission, skill or rule the spec and template do not give, and no model except the team model of build step 7 (intent 0035 S4, D3; this amends the former rule that no model is written). OpenCode passes unknown agent options to the provider as model options, so the frontmatter holds `description`, `mode`, `permissions` and no other key, except `model` when a team model is set and `steps` for `gabo-worker-coder` and its alias `gabo-coder` (build step 7) (no `permission` map and no `tools`, the deprecated V1 fields); the version goes in a body comment (D2).
- Permissions only restrict (D3): a capability the spec lists is left at the owner's setting, a capability it lacks gets a `deny` rule. Never loosen the owner's own rules.
- Never place `gabo-reviewer` in the project (D5, TRD D20): never create `.agents/skills/gabo-reviewer`, no copy of its scripts, and never in an agent's `Skills:` line. OpenCode gets no reviewer link at all, neither in the project nor under `~/.config/opencode/skills`: the `gabo-coder` agent runs the user-level script by path, and every spec agent gets a `permissions` rule `skill` with resource `gabo-reviewer` and effect `deny`, so a `gabo-reviewer` skill OpenCode finds elsewhere (for example in `~/.claude/skills`) cannot start a second review. The `gabo-reviewer-config` link of build step 4 is not a reviewer link: that skill configures the reviewer engine and never runs a review (intent 0004 S14).
- Engine config (intent 0004 S8, D7): gabo writes only the engine keys it needs to operate, at project level only, merged with the existing project config (every unrelated key kept), reports what it wrote, and has the value verified by `gabo check`; never the user's global engine config. `gabo init` writes every engine config key (intent 0010 S5), `default_agent` and the `plugins` entry `@gabo-ai/opencode@<version>` (intent 0038 S13) included, and never writes or edits `experimental.subagent_depth` (intent 0015 S8); this skill writes none and only builds agent files, links and, when the config holds no `plugins` entry for `@gabo-ai/opencode`, the stage-gate plugin (intent 0038 S13).
- Write only `.opencode/agents/<id>.md` for spec ids and `.opencode/agents/gabo-assistant.md`, `.agents/skills/` links, the stage-gate plugin `.opencode/plugins/gabo-stage-gate.js`, the probe files you delete, the former agent files of build step 3 and the removals of other engines' main-session entries of build step 9. Nothing else: never write or remove a key of a project config (intent 0004 S9, intent 0010 S5). Remove only the `.opencode/skills/gabo-*` links of build step 5, `.opencode/agents/gabo-cycle.md` and `.opencode/agents/gabo-reviewer.md` of build step 3 when the file carries a `gabo-version:` line, the `.agents/skills/gabo-*` links the shared-directory rule of build step 3 allows and the main-session entries of build step 9; leave every other entry of `.opencode/` and `.agents/` untouched.
- Never write under `~/.config/opencode` (no global config, agents, skills or plugins) and never write `.opencode/package.json` (D8). Name nothing outside the spec ids, all `gabo-*`, so no gabo agent collides with the owner's or another tool's agents. Every spec agent is `mode: subagent`; the only primary agent a build writes is `gabo-assistant`, and only when `opencode` is listed in `runtimes.assistant` (build step 9), so otherwise the owner's default agent (for example another tool's default agent) stays the default.
- Overwrite only the agent files named after a spec id, `.opencode/agents/gabo-assistant.md` when it carries a `gabo-version:` line, the links this skill makes and `.opencode/plugins/gabo-stage-gate.js`. Any other existing entry at a path you would write (a real file or folder, or a link to another target): leave it and report it; never delete or move it.
- Make every link of steps 2, 3 and 4 on every build, also when the agent files are already current; a build that skips one is not finished.
- Write no secret into any file (R21).
- `gabo.yaml` is a human-only path (intent 0024 S5, D5). Before the rebuild, record `git hash-object gabo.yaml` (`absent` when the file does not exist); compare it after the rebuild. A rebuild writes no key of `gabo.yaml`. When the two differ, add `✗ gabo.yaml changed during the rebuild; next: review it with git diff gabo.yaml` to the report; when equal, print nothing. Report it and leave the file as it is: never restore or edit `gabo.yaml`.

## Prerequisites

Run in the repository root before anything is built or written (intent 0004 S8, D7):

1. `opencode --version` must succeed; else refuse: build nothing, write nothing and report that `opencode` is missing or fails.

Then read the project config: the first existing of `opencode.json`, `opencode.jsonc`, `.opencode/opencode.json`, `.opencode/opencode.jsonc` (OpenCode's own lookup order, the same one `gabo check` reads). Call it `<file>`. Never write `~/.config/opencode/` or `.opencode/package.json`, and never read the global value as the project's. `gabo init` writes `default_agent` into `<file>` (intent 0010 S4) and the `plugins` entry `@gabo-ai/opencode@<version>` (intent 0038 S13), and leaves an existing `experimental.subagent_depth` value alone (intent 0015 S8); this skill only reads `default_agent` and writes no key. When no `<file>` exists or it does not parse, report `run gabo init` with the file and the value read, and go on with the build.

## Sources
Checked on 2026-11-11 against OpenCode 2.2.6 (`opencode --version`). Before you build, load `references/sources.md`: it holds every fact the build relies on with its source page, the `(binary)` rows read from the 2.2.6 binary, and the recheck rule. A compatible `opencode --version` (same major as 2.2.6, not older) builds without a recheck; otherwise apply the recheck rule there, and when a row no longer holds, stop, build nothing and report the row.

## Tool Map

The spec's engine-neutral capabilities map to OpenCode permission actions. A capability the spec lists is left at the owner's setting: write no rule for it. For each capability the spec lacks, write one rule `{action, resource, effect}` with resource `"*"` and effect `deny` for each action of its row, in this table's order, each action once. The last matching rule wins, so the order of the rules is part of the shape.

| capability | OpenCode v2 tools | permission actions set to `deny` when the spec lacks the capability |
|---|---|---|
| `read` | `read` | `read` |
| `search` | `grep`, `glob` | `grep`, `glob` |
| `edit` | `edit`, `write`, `patch` | `edit` |
| `shell`, `git`, `tracker`, `repository-host` | `shell` | `shell`, only when the spec lists none of the four |
| `memory` | MCP tools `<server>_*` of the memory adapter's server (for example `memory_*`) | `<server>_*` |
| `web` | `webfetch`, `websearch` | `webfetch`, `websearch` |
| `skills` | `skill` | `skill` |

No capability maps to a launch tool: every spec agent gets one `subagent` deny rule, after the rules of the table and before the `skill` rule (intent 0015 S6, D7). The main session launches each spec agent and no agent launches another. `gabo-worker-coder` runs `{{reviewer_script}}` through `shell`, which its spec lists, so `shell` stays at the owner's setting and no rule is written for the run.

`skill` is also where the reviewer rule goes: every spec agent gets a last rule `skill` with resource `gabo-reviewer` and effect `deny`.

## Fixed-Name Links

Each slot of `gabo.yaml` (`slots.<slot>.adapter`) whose adapter is a `<folder>/SKILL.md` gets one link `.agents/skills/gabo-<slot>` (`_` written `-`) to `<folder>`, as a relative symlink (relative to `.agents/skills/`): `gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory` and so on. An adapter that is not a skill folder (for example the reviewer agent file) gets no link: report it. Agents read the linked skills by path (`Skills:` line of build step 7), so a link whose folder name differs from the adapter's frontmatter `name` still works (D4).

## Build Steps
Before the first write, load `references/build-steps.md`: it holds steps 1 to 10 in full, with the slot table, the agent file shape, the coder worktree paragraph and the main-session entry. The order is:

1. Run the Prerequisites; on a refusal stop here. Recheck the sources, read `gabo.yaml`, `.gabo/VERSION` and the spec.
2. Catalog skills: `.agents/skills/<name>` links to `../../.gabo/skills/<name>` for each spec skill.
3. Fixed-name links, then remove the `.agents/skills/gabo-*` links no slot asks for any more; the shared-directory rule applies.
4. Reviewer configuration: `.agents/skills/gabo-reviewer-config`, on every build; never a `gabo-reviewer` link.
5. Migration: remove the `.opencode/skills/gabo-*` links this skill made.
6. Fill each spec agent template: the slot table.
7. Write `.opencode/agents/<id>.md` in the shape given there, with the model, `steps` and the `Skills:` line.
8. Stage gate: copy the plugin, or write nothing when the `plugins` entry names `@gabo-ai/opencode`.
9. Main-session entry for `gabo-assistant` when `opencode` is listed in `runtimes.assistant`; the entry of an engine not listed in `runtimes.assistant` is removed by the same rule.
10. Verify with `gabo check`.

## Output Contract

Report the OpenCode version and whether the sources were rechecked; the project config file `<file>` read and, for a `default_agent` that is missing, the `run gabo init` reported (`gabo init` writes it), or the refusal printed; each agent file written with its id, `gabo-version`, `gabo-engine` and denied permission actions; each link made (catalog, fixed-name, each `main_session.skills` link and the `gabo-reviewer-config` link); each link removed; each former agent file removed or left with why; each `.opencode/skills/` link removed and each entry left with why; that no reviewer link was made; whether `.opencode/plugins/gabo-stage-gate.js` was copied, new, changed or unchanged, or left as a duplicate while the `plugins` entry is present; whether the `gabo-coder` worktree step was written; the main-session entry: the `gabo-assistant` link, `.opencode/agents/gabo-assistant.md` and `default_agent` in `<file>` present, missing (`run gabo init`) or left with why, and each other engine's entry removed or left with why; each entry left or slot not filled, with why; and the `gabo check` result.
