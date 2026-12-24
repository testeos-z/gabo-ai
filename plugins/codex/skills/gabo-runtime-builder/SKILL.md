---
name: gabo-runtime-builder
description: "Trigger: runtime builder, add a runtime, new engine, no runtime skill for my engine, gabo check reports no runtime skill. Researches an engine from its docs, adds its Go renderer and writes the runtime skill that calls the build."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.2"
---
## Activation Contract

Load when a value of `runtimes.*` in `gabo.yaml` names an engine (`<engine>`, the value as written, for example `opencode`) with no `gabo-runtime-<engine>` skill in `.gabo/skills/` or `.gabo/runtimes/`, or when `gabo check` reports `✗ runtime <engine> has no runtime skill gabo-runtime-<engine>` (PRD R35, TRD D24).

A new engine is added in two parts. First a Go renderer for it, in `apps/cli/internal/slices/agentsbuild/adapters/` (the renderer core and the four shipped renderers are the shape to copy; intent 0047 S2, S18, D2): the renderer, its tests and its release are the work of a developer, and the build of `gabo agents build --engine <engine>` renders the agents with it. Second the runtime skill `.gabo/runtimes/gabo-runtime-<engine>/SKILL.md`, which only calls that build and reports its output, like the shipped runtime skills. It lives outside the catalog copy `.gabo/skills/`, so `gabo init` never removes it, and `gabo check` reads its `metadata.agent_dir` from there. Adding a runtime needs a Go renderer and a gabo release; it never needs a runtime skill that edits an agent's body.

## Hard Rules

- Every engine fact you use (where agents and skills live, file format, frontmatter keys, tool names, how the main session launches an agent, the user-level skill directory) comes from the engine's official documentation first, is rechecked against the installed engine (`<engine> --version`, `<engine> --help` and its read-only list or debug commands) and carries its source URL and the version it was checked on. Take nothing from memory, blogs or another engine's skill; never from memory even when the engine looks like Claude Code or Pi.
- With no web access and no documentation MCP, ask the owner for the documentation links in one question and stop until they answer.
- When the docs are unclear, or the installed engine behaves differently from them, ask the owner one concrete question: the fact, the two readings, what you saw and which step depends on it. One question at a time; build nothing that depends on the answer meanwhile.
- Refuse an engine without subagents and skills, or an equivalent (project-defined agents that a parent agent launches with their own prompt and tools; instruction files an agent loads by name or path on demand). Build nothing and say:

  ```
  ✗ cannot add a runtime for <engine>
  why: it has no subagent and skill support, or an equivalent
  next: use Claude Code, Pi or another engine with subagents and skills
  ```

- Never install or upgrade the engine: run only commands that write nothing (version, help, list, debug). Engine config (intent 0004 S8, D7): this skill writes no engine config key; `gabo init` writes the engine config keys of the full-tier engines (intent 0010 S5). gabo writes only the engine keys it needs to operate. A key the engine needs that has no `gabo check` verification yet: ask the owner before writing it. Never write the user's global engine config.
- The runtime skill never writes an agent body, a template slot or a canonical prompt: the canonical prompts under `.gabo/agents/` are the one place an agent's rules are written (intent 0047 S1, S17). The renderer writes the agent files, and the runtime skill runs it.
- Never place `gabo-reviewer` in the project: only the user-level copy is linked, by `gabo init` (D20). Write no secret (R21).
- `gabo.yaml` is a human-only path (intent 0024 S5, D5): before a rebuild record `git hash-object gabo.yaml` (`absent` when the file does not exist) and compare it after the rebuild; a rebuild writes no key of `gabo.yaml`. When the two differ, report `✗ gabo.yaml changed during the rebuild; next: review it with git diff gabo.yaml`; when equal, print nothing; never restore or edit `gabo.yaml`.

## Research

Establish each fact below, one `## Sources` row each, before you write the renderer or the runtime skill:

| fact | decides |
|---|---|
| installed version, CLI help | the version every row cites |
| project agent directory; agents are flat files named after their id | `metadata.agent_dir` (repository-relative; `gabo check` looks for `<id>.<ext>` directly in it) |
| project skill directory, when the engine links skills as `<dir>/<name>` folders; the user-level path the reviewer agent runs the reviewer skill from | optional `metadata.skill_dir` (repository-relative) and `metadata.reviewer_link` (`${NAME:-default}`, `${NAME}` and `$NAME` are expanded, nested defaults included); when set, `gabo check` requires the catalog, fixed-name and reviewer links there |
| agent file format and required keys; a key or field that may hold `gabo-version: <x.y.z>` and that the engine ignores or keeps | the renderer's frontmatter of each agent |
| how the main session launches an agent, and the tool name | the refusal and the probe; no capability row (intent 0015 D7) |
| tool names, and how one agent's tools are restricted | the renderer's tool map and the runtime skill's Tool Map |
| project skill directory; whether linked skill folders are followed; how a skill is named (folder or frontmatter `name`); whether an agent preloads skills or loads them on demand | catalog links, fixed-name links, how an agent learns its skills |
| user-level skill directory and the variable that moves it | the reviewer link and `{{reviewer_script}}` |
| read-only commands that list agents and skills | verification before the probe |
| how the owner's main session gets a role: a project key that selects a default agent (the config files in resolution order and the key), or an instructions file the engine loads at session start (the files in resolution order); neither | `metadata.main_session`, or none |

A missing subagent or skill fact after the docs and the installed engine: that is the refusal above, not a guess.

## Build Steps

1. **Inputs.** Read `gabo.yaml`, `.gabo/VERSION` and `.gabo/skills/gabo-agent-templates/agents.yaml`. A missing stamp or catalog: stop and tell the user to run `gabo init`.
2. **Renderer.** Add the Go renderer for `<engine>` (Research above), with its tests first, in `apps/cli/internal/slices/agentsbuild/adapters/`, and register it in the composition root. The renderer writes only the gabo-owned paths the other renderers write (intent 0047 D3). A renderer is never written from research alone: its golden tests come from the facts above.
3. **Build.** Run `gabo agents build --engine <engine>` once the renderer exists, and report its output. The build writes the agent files, the links and the main-session entry of the engine; the builder writes none of them by hand.
4. **Probe.** Write `<agent_dir>/gabo-probe.<ext>` with the shell tool only and the body: run `git rev-parse --show-toplevel` once and reply with its output, then the first Markdown heading of each fixed-name link's `SKILL.md`. List the agents with the engine's read-only command, then launch the probe once from the main session, the way spec agents are launched (no agent launches another), with the prompt `Follow your system instructions exactly and reply with the result.` (a parent that paraphrases the task can make the probe run something else). Delete the file whatever the result. It passes when the command ran and every link shows its adapter's heading. The session cannot see new files: report `probe not run: restart <engine> and rebuild`. The engine cannot reach a model: report the probe as not run, never as passed. A failed probe: recheck the facts, ask the owner when they are unclear, else stop and report.
5. **Check.** The `<engine>` name matches `^[a-z][a-z0-9-]*$` (lower case letters, digits and `-`, starting with a letter; intent 0017 PD2), the same name as in `gabo.yaml` and in `gabo-runtime-<engine>`. Run `gabo check`, fix every failure this change caused and rerun until it passes. When it rejects the name as malformed, rejects the role (`runtimes.reviewer` accepts only `claude`, `codex`, `pi` and `opencode`) or rejects the skill (its message names `gabo-runtime-<engine>`), stop and report it with the message.
6. **Write the runtime skill.** Write `.gabo/runtimes/gabo-runtime-<engine>/SKILL.md` in the shape below, dated today and citing the version checked. Run `gabo check` once more.

## Runtime Skill Shape

The skill written in step 6 follows `gabo-runtime-claude` and `gabo-runtime-pi`:

- Frontmatter: `name: gabo-runtime-<engine>`, `description: "Trigger: build gabo agents for <Engine>, rebuild <Engine> agents, runtimes <engine>. …"` (one line, at most 250 characters), `license: Apache-2.0`, and `metadata` with `author: gabo-ai`, `version`, `metadata.agent_dir`, plus `metadata.skill_dir` and `metadata.reviewer_link` when the facts give them. Also `metadata.agent_skills`, where each agent file lists its skills, and `metadata.agent_name`, where it declares its name, each as `frontmatter:<key>`, `toml:<key>` or `line:<prefix>`; `gabo check` reads them.
- `metadata.main_session`, declared the way the shipped runtime skills declare it: `kind: agent` with `config` and `key` for an engine that selects a default agent; or `kind: block` with `files` for an engine that loads an instructions file. An engine with neither: omit the key and report that `<engine>` has no main-session entry.
- `## Activation Contract`: when to load it, and that `gabo check` reads `metadata.agent_dir`.
- `## Hard Rules`: the rules above that apply to the engine, plus its own (a package it needs, a config it must not touch).
- `## Sources`: `Checked on <date> against <Engine> <version>`, a table of fact and source URL for every fact the renderer uses, and the recheck rule.
- `## Tool Map`: one row per capability, `read`, `search`, `edit`, `shell`, `git`, `tracker`, `repository-host`, `memory`, `web`, `skills`, to the engine's tool names; a capability the engine lacks says so and what the agent loses. No capability maps to a launch tool (intent 0015 S6, D7).
- `## Build Steps`: record the `gabo.yaml` hash, run `gabo agents build --engine <engine>` and report its output unchanged, record the hash again, run the probe of step 4 and `gabo check`. Nothing else: the build does the rest.
- `## Output Contract`: the engine and version; the sources read with URL and version; the build output; the probe result; the `gabo check` result.

## Output Contract

Report the engine and version; the sources read, each with URL and version; the questions asked and their answers; a refusal with its message; the renderer path and its tests; the build output; the probe result; the `gabo check` result; the runtime skill path written, or why none was written.
