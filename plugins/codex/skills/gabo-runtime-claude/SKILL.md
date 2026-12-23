---
name: gabo-runtime-claude
description: "Trigger: build gabo agents for Claude Code, rebuild agents after gabo init, runtime claude, gabo check reports a missing agent, skill link or reviewer link on claude. Runs the build for Claude Code and reports its output."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.2"
  agent_dir: .claude/agents
  skill_dir: .claude/skills
  agent_skills: frontmatter:skills
  agent_name: frontmatter:name
  reviewer_link: ${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills/gabo-reviewer
  main_session:
    kind: agent
    config: [.claude/settings.json]
    key: agent
---
## Activation Contract

Load when `runtimes.coder` or `runtimes.reviewer` in `gabo.yaml` is `claude`, or `runtimes.assistant` lists `claude`, and the Claude Code agents must be built or rebuilt: after setup, after `gabo init`, or when `gabo check` reports a missing agent, link or reviewer link on Claude Code (TRD 8.1, 9.4, D24).

The build is the Go command `gabo agents build --engine claude` (intent 0047 S18). It renders the agent files, the skill and fixed-name links, the user-level reviewer link and the main-session entry from the catalog. This skill runs it and reports it. The metadata above is read by `gabo check` (agent directory, skill links, reviewer link, main-session key): never change it without changing the build.

## Hard Rules

- Run the build and report its output unchanged. Never write an agent file, a link or a settings key by hand. A build that stops with a message: report the message and its next step.
- Never write an agent's body. The rules of every agent live in its canonical prompt under `.gabo/agents/`; a runtime skill names no rule of an agent.
- Never install or upgrade Claude Code, and never write the user's global engine config (`~/.claude/settings.json` or `$CLAUDE_CONFIG_DIR/settings.json`). `gabo init` writes the engine keys, the main-session `agent` key in `.claude/settings.json` included (intent 0010 S5).
- Never place `gabo-reviewer` in the project: the build links only the user-level copy that `gabo init` installs (D20), from `${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer`.
- `gabo.yaml` is a human-only path (intent 0024 S5, D5): a rebuild writes no key of `gabo.yaml`.

## Sources

The Claude Code facts the build relies on, with their sources and the version they were checked against, are in `references/sources.md`. Before the build run `claude --version`: a version with the same major as 2.1.302 and not older is compatible and needs no recheck. Otherwise recheck the rows in that file first and stop on a row that no longer holds.

## Tool Map

The spec's engine-neutral capabilities become these Claude Code tools. The build writes them in this table's order, each tool once.

| capability | Claude Code tools |
|---|---|
| `read` | Read |
| `search` | Grep, Glob |
| `edit` | Edit, Write |
| `shell` | Bash |
| `git` | Bash |
| `tracker` | Bash |
| `repository-host` | Bash |
| `memory` | `mcp__<server>__*` for each MCP server (from `claude mcp list`) whose tools the memory adapter names; Bash when it names none, reported as unwired |
| `web` | WebFetch, WebSearch |
| `skills` | Skill |

No capability maps to a launch tool: never grant an agent the `Agent` tool (intent 0015 S6, D7). The main session launches each spec agent; no agent launches another.

## Fixed-Name Links

Each slot of `gabo.yaml` (`slots.<name>.adapter`) whose adapter is a `<folder>/SKILL.md` gets one link `.claude/skills/gabo-<name>` to that folder, as a relative symlink (`gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory` and so on). The build makes them. An adapter that is not a skill folder gets no link, and the build reports it.

## Main-Session Entry

The build writes the Claude Code entry of every engine listed in `runtimes.assistant` (intent 0047 S18), and `gabo init` writes the `agent` key of `.claude/settings.json` (intent 0010 S4). The owner invokes `gabo-status` (intent 0036 S11) as `/gabo-status`: Claude Code finds `.claude/skills/gabo-status`, one of the `main_session.skills` links the build makes. Probe: `docs/product/intents/0036-learned-work-conventions/probes.md` (T12, Claude Code 2.1.336). This section keeps only the removals the build does not make yet:

- When `claude` is not listed in `runtimes.assistant`, remove `.claude/agents/gabo-assistant.md` when it carries a `gabo-version:` line; anything else at that path is left and reported. Never remove the `agent` key: `gabo init` removes it.
- Also when `opencode` is not listed in `runtimes.assistant`, remove `.opencode/agents/gabo-assistant.md` when it carries a `gabo-version:` line. Codex and Pi remove their own block (their skills), so this skill never touches a block.

## Build Steps

1. Record `git hash-object gabo.yaml` (`absent` when the file does not exist).
2. Run `gabo agents build --engine claude` from the project root and report its output, line by line, unchanged. Every `✗` and `!` line carries its own `next:` step; report it with the line.
3. Record `git hash-object gabo.yaml` again and compare it after the rebuild: when it differs from step 1, report `✗ gabo.yaml changed during the rebuild; next: review it with git diff gabo.yaml`; when equal, print nothing; never restore or edit `gabo.yaml`.
3a. The user-level reviewer link (`reviewer_link` above) is not written by the build: `gabo init` writes it (intent 0047 S23 c). When `gabo check` reports it missing, run `gabo init`; this skill never links it.
4. Verify: run `claude plugin validate .claude/agents`, then `gabo check`. Report both results. Fix only what this build caused, rebuild and rerun; report any other failure.
5. Probe, on every build. When `.claude/agents` or `.claude/skills` did not exist when this Claude Code session started (the build created them), the session cannot see the new agent or links: skip the probe, change nothing, and report `probe not run: restart Claude Code and rebuild`. Otherwise write `.claude/agents/gabo-probe.md` in the shape of the built agents, with `tools: Bash`, `skills:` listing every fixed-name link the build made, and the body: run `git rev-parse --show-toplevel` once and reply with its output, then one line per preloaded skill with the name it was listed under and its first Markdown heading. Launch it once from the main session, the way spec agents are launched, and expect that no agent launches another; then delete the file whatever the result. It passes when it ran the command and every link shows its adapter's heading. Only a probe that ran in such a session can fail a link. A link that does not preload: in `skills:` and in its slot fill, use the adapter's frontmatter `name` instead of the link name, rebuild the affected agents, run `gabo check` and probe once more; still failing, stop and report the link. A `gabo-probe.md` that this skill did not write: leave it and report the probe as not run.
6. Main-session check, when `claude` is listed in `runtimes.assistant` and the build wrote the entry: from the project root run `claude --print` with no `--agent`, asking which agent the session runs as and what the `gabo-assistant` skill's Session Start asks first; it passes when the reply names `gabo-assistant` and follows that Session Start. Then run `claude --print --agent gabo-worker-coder` asking which agent it runs as; it passes when it runs as `gabo-worker-coder` (the flag overrides the `agent` key). Each runs once; a failure changes nothing and is reported as `main-session probe failed: <check> <reply>`. When `.claude/settings.json` has no `agent` key, report `run gabo init` (it writes the key, intent 0010 S4); when the value is another user's own, report it. Either way skip this check. This check starts new processes, so it runs even when the probe was skipped for a restart.

## Output Contract

Report the Claude Code version and whether the sources were rechecked; the output of the build, unchanged; the `gabo.yaml` hash result; the `claude plugin validate` and `gabo check` results; the probe result and the main-session check result when they ran.
