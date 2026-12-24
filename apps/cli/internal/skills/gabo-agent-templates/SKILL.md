---
name: gabo-agent-templates
description: "Trigger: build gabo agents, agent spec, agents.yaml, agent templates, rebuild agents, runtime skill input. Neutral agent spec and the engine-neutral canonical prompts of every gabo agent."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.3"
---
## Activation Contract

Load when the build (`gabo agents build`, run by a runtime skill) renders the gabo agents of a project, or when `gabo check` reports a missing or outdated agent (TRD 8.1, D24).

## Hard Rules

- The recipe is `agents.yaml` plus one canonical prompt per agent at `.gabo/agents/<id>.md`, and the main-session prompt at `.gabo/agents/gabo-assistant.md` (intent 0047 S1). A canonical prompt is plain Markdown with no slot and no engine-specific syntax, except its headed `Engine notes: <engine>` sections.
- The canonical prompts are the only place an agent's rules are written. No runtime skill fills a body, a template slot or a canonical prompt, and no runtime skill copies rule text of an agent: `gabo agents build --engine <engine>` renders each engine's files from the canonical prompts (intent 0047 S17, S18).
- `agents.yaml` is the single source of which agents exist. The build writes exactly one agent file per `agents` entry per engine, named after its spec `id`; never add, drop or rename an agent. An entry with `alias_of` resolves to the agent it names and reads its prompt (intent 0041 S9). The `main_session` entry is no spec agent: the build writes it only as the Main-Session Entry below.
- Read the spec and the canonical prompts from the project copy (`.gabo/skills/gabo-agent-templates/` and `.gabo/agents/`), never from memory.
- `tools` are engine-neutral capabilities; each engine's renderer maps them to the engine's tool names.
- `skills` lists catalog skills only; slot adapters are linked by the build under their fixed slot names.
- `launched_by` names the spec agent that launches the agent, or `main-session` for the assistant's main session.
- The `agents/` template folder is retired (intent 0047 S17, plan T18): no build and no runtime skill reads a template. `agents.yaml` names the canonical prompt of each row, and `gabo check` reads the fixed-name links an agent must load from that prompt.
- `gabo.yaml` is a human-only path (intent 0024 S5, D5). Before the rebuild, record `git hash-object gabo.yaml` (`absent` when the file does not exist); compare it after the rebuild. A rebuild writes no key of `gabo.yaml`. When the two differ, add `✗ gabo.yaml changed during the rebuild; next: review it with git diff gabo.yaml` to the report; when equal, print nothing. Report it and leave the file as it is: never restore or edit `gabo.yaml`.

## Canonical Prompts

Each agent's rules are one canonical prompt in `.gabo/agents/<template>` (intent 0047 S1, D11). A prompt is plain Markdown with no slot: `gabo check` fails a prompt that still holds `{{` (`slot left in canonical prompt`) and one that is missing (`canonical prompt missing`). Engine-specific text sits only under headed `## Engine notes: <engine>` sections, which the build reads for that engine alone.

The build adds only what an engine needs to load the agent:

- The version line `gabo-version: <x.y.z>` from `.gabo/VERSION` and the engine line `gabo-engine: <engine>` (intent 0013 S6), where the engine keeps agent metadata (for example the frontmatter). `gabo check` compares the version with `.gabo/VERSION` and fails an agent file whose engine is not the engine of its agent directory with `✗ <file>: built for <value>, not <engine>`; a file with no engine line passes (built before the line existed).
- The fixed-name links the prompt names. A `gabo-<slot>` name in a prompt (`gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory`) makes the agent load that slot adapter. The prompt that carries the reviewer command is `gabo-worker-coder`; it names `gabo reviewer head <n> <sha>` (intent 0047 S11) and no path.

## Spec Fields

| field | meaning |
|---|---|
| `id` | agent file base name, unique |
| `role` | one line: what the agent does |
| `skills` | catalog skills the agent loads |
| `tools` | capabilities: `read`, `search`, `edit`, `shell`, `git`, `tracker`, `repository-host`, `memory`, `web`, `skills` |
| `launched_by` | launching spec agent or `main-session` |
| `template` | the canonical prompt file name in `.gabo/agents/`, bare (for example `gabo-pm.md`) |
| `profile` | optional: the worker profile of a profile worker (intent 0041 S8). Its row lists skill `gabo-profile-<profile>`, which declares a done contract, and shares the canonical prompt `gabo-worker-profile.md` |

The top-level `main_session` entry has `id`, `role`, `skills` and `template` as above. It has no `block` key: the build writes the scoped block from text. It is never in the agent list.

The Go loader (`internal/agentspec`) validates the spec: unique ids, every `launched_by` resolves, every `template` is one bare file name, every listed skill exists in the catalog, and no cycle in `launched_by`; a `main_session` entry needs an id that is no spec agent, a role, and a `template`. `gabo check` reads each prompt in `.gabo/agents/` and reports one that is missing or still holds a slot.

## Main-Session Entry

The owner's main session runs as the gabo assistant (spec 0009 S1 to S4). `runtimes.assistant` is one engine or a list (intent 0013 S4). Build the entry for every engine listed in `runtimes.assistant`; each such engine gets the link of every `main_session.skills` entry (`gabo-assistant`, `gabo-cycle`, `gabo-wave-report`): `gabo init` writes the main-session key of each listed engine and the runtime skill of each listed engine builds the agent file and the link, or the block, on every build; `gabo init` removes the key of each full-tier engine not listed in `runtimes.assistant`, and every runtime skill removes the agent file, link and block of each other full-tier engine not listed in `runtimes.assistant` that it finds, recognized only by its gabo identity (the block markers, a key whose value is exactly `gabo-assistant`, an agent file `gabo-assistant` carrying a `gabo-version:` line, the `gabo-assistant` link). A build never removes the entry of another listed engine, so rebuilding the listed engines in any order leaves every listed entry in place. A shared link or block stays while any listed engine uses it. This table is the one place each engine's entry is defined.

| engine | skill link | main-session entry |
|---|---|---|
| Claude Code | `.claude/skills/gabo-assistant` | agent file `.claude/agents/gabo-assistant.md` from `main_session.template`, built by the runtime skill; `gabo init` writes the one key `agent: "gabo-assistant"` into `.claude/settings.json` |
| OpenCode | `.agents/skills/gabo-assistant` | agent file `.opencode/agents/gabo-assistant.md` with `mode: primary` from `main_session.template`, built by the runtime skill; `gabo init` writes the one key `default_agent: "gabo-assistant"` into the OpenCode project config file |
| Codex | `.agents/skills/gabo-assistant` | the scoped block in `AGENTS.override.md`, else `AGENTS.md` (created when neither exists) |
| Pi | `.agents/skills/gabo-assistant` | the scoped block in `AGENTS.override.md`, else `AGENTS.md`, else an existing `CLAUDE.md` (`AGENTS.md` created when none exists) |

- The `gabo-assistant` link points to the catalog folder `.gabo/skills/gabo-assistant`, and every entry names `.gabo/skills/gabo-assistant/SKILL.md`. The links of the other `main_session.skills` entries follow the same shape (`<skills dir>/<skill>` to `.gabo/skills/<skill>`); a shared `.agents/skills` link stays while any listed engine uses that directory.
- The agent file follows the agent build rules above (frontmatter from the spec, version line, body from the canonical prompt). The runtime skill writes no engine config key: when the key is missing it reports `run gabo init`, and it keeps and reports a user's own value of that key.
- The build writes the block from text (`MainSessionBlock`), verbatim, from `<!-- GABO_ASSISTANT_START -->` to `<!-- GABO_ASSISTANT_END -->`, at most 2048 bytes. Codex and Pi share the block's file when both are listed: neither build removes the other's block, and a block is removed only when no listed engine uses its file. Replace only the bytes between the markers, append it after one blank line when absent, keep every other byte, and write through a symlinked file only when its target stays inside the repository. Its first paragraph keeps role-prompt and headless sessions in their role. That paragraph also names the Codex and Pi session engine in one fixed line (`codex` when Codex loads the block, `pi` when Pi loads it; intent 0013 S16, D8); the block stays without slots and without the `gabo-engine:` form of a built agent file.

## Output Contract

Report each agent file written with its spec `id` and the version it carries, and any spec entry whose canonical prompt is missing.
