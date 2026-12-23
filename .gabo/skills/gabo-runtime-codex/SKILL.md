---
name: gabo-runtime-codex
description: "Trigger: build gabo agents for Codex, rebuild Codex agents, runtimes codex, .codex/agents, .agents/skills, gabo check reports a Codex agent or link. Runs the build for Codex and reports its output."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.2"
  agent_dir: .codex/agents
  skill_dir: .agents/skills
  agent_skills: "line:Load these skills by name before work:"
  agent_name: toml:name
  reviewer_link: $HOME/.agents/skills/gabo-reviewer
  main_session:
    kind: block
    files: [AGENTS.override.md, AGENTS.md]
---
## Activation Contract

Load when any of `runtimes.coder`, `runtimes.reviewer` or `runtimes.assistant` in `gabo.yaml` is or lists `codex` and the Codex agents must be built or rebuilt: after setup, after `gabo init`, or when `gabo check` reports a missing agent, link or reviewer link on Codex (TRD 8.1, 9.4, D24; intent 0002 S4, S5).

The build is the Go command `gabo agents build --engine codex` (intent 0047 S18). It renders the TOML agents, the skill and fixed-name links and the Codex block of the main session from the catalog. This skill runs it and reports it. The metadata above is read by `gabo check` (agent directory, skill links, reviewer link, main-session block): never change it without changing the build; `references/build-checks.md` says what each key does.

## Hard Rules

- Run the build and report its output unchanged. Never write an agent file, a link or the block by hand. A build that stops with a message: report the message and its next step.
- Never write an agent's body or instructions. The rules of every agent live in its canonical prompt under `.gabo/agents/`; a runtime skill names no rule of an agent.
- Engine config (intent 0004 S8, D7): this skill writes no engine config key. `gabo init` writes the engine keys (intent 0010 S5); never the user's global engine config.
- Never write under `~/.codex` or `$CODEX_HOME` (no `config.toml`, no user agents, no hook trust). The user-level reviewer link is written by `gabo init`, not by this skill.
- Never place `gabo-reviewer` in the project: no `.agents/skills/gabo-reviewer`, no copy of its scripts (D20). The user-level copy that `gabo init` installs is `${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer`.
- Write no secret into any file (R21).
- `gabo.yaml` is a human-only path (intent 0024 S5, D5): the build writes none of its keys; a change to it during the rebuild is reported and left as it is.

## Sources

The Codex facts the build relies on, with their sources and the version checked, are in `references/sources.md`. Run `codex --version`: a version with the same major as 0.163.0 and not older is compatible and needs no recheck. Otherwise read the Codex pages again and confirm each row; stop on a row that no longer holds.

Checked on 2026-11-03 against codex-cli 0.163.0 (`codex --version`) and these pages (intent 0002 spec, Evidence): https://learn.chatgpt.com/docs/agent-configuration/subagents, https://learn.chatgpt.com/docs/build-skills and https://learn.chatgpt.com/docs/agent-configuration/agents-md.

## Capabilities

Codex has no per-agent tool allowlist, so the spec's engine-neutral `tools` map to no TOML key: every agent gets the parent session's tools, and the build prints `codex cannot restrict <capability>` once per capability (D6). Report those lines with the build output.

## Main-Session Entry

Codex has no project setting that selects the main-session agent, so the owner's main session gets the scoped block that the build writes into `AGENTS.override.md` or `AGENTS.md` (intent 0009 S3, D1). The build writes it for every listed engine (intent 0047 S18). This section keeps only the removal the build does not make yet, in `references/main-session-entry.md`: when `codex` is not listed in `runtimes.assistant`, remove its block, but only when no engine listed in `runtimes.assistant` uses the same file.

## Build Steps

1. Record `git hash-object gabo.yaml` (`absent` when the file does not exist).
2. Run `gabo agents build --engine codex` from the project root and report its output unchanged, including every `codex cannot restrict` line.
3. Record `git hash-object gabo.yaml` again. When it differs from step 1, report `✗ gabo.yaml changed during the rebuild; next: review it with git diff gabo.yaml`; when equal, print nothing.
4. The user-level reviewer link (`reviewer_link` above) is not written by the build: `gabo init` writes it (intent 0047 S23 c). The coder runs the reviewer script through that link, `$HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh`. When `gabo check` reports the link missing, run `gabo init`; this skill never links it.
5. Main-session removal: apply `references/main-session-entry.md` when `codex` is not listed in `runtimes.assistant`.
6. Verify: each file under `.codex/agents` must parse as TOML (with `python3 -c 'import sys, tomllib; tomllib.load(open(sys.argv[1], "rb"))' <file>` when Python 3.11 or newer is present) with `name` equal to its id; then run `gabo check`. Fix only what this build caused, rebuild and rerun; report any other failure.
7. Probe, on every build, as `references/build-probe.md` says. The probe launches one agent from the main session; it is the only check that a link loads by its name.

## Waiting for Subagents

On Codex a subagent's outcome does not wake an idle main session: every subagent message arrives with `trigger_turn` false, so a session that ends its turn stays parked until the owner types again (issue #935). The `never poll, end your turn` wording of `gabo-cycle` and `gabo-assistant` therefore holds on Claude Code and Pi only. On Codex the main session keeps its turn open while a subagent it launched or followed up has an authorized next step pending:

- It calls `collaboration.wait_agent` with timeout_ms 3600000 (the tool's maximum) and must repeat it on a timeout; a short timeout is never used to end the turn.
- When an outcome arrives it runs the next authorized step in the same turn: the launch of the next task, the follow-up of a handed coder, the verifier or the wave close.
- It calls list_agents before it ends a turn, and ends the turn only while no launched or followed-up agent is still running with an authorized step pending.
- It ends the turn only at a real owner decision, a cap or usage limit, a blocker with no permitted route, or the wave report.

This rule changes neither the per-wave round caps (`wave.max_fix_rounds`) nor any Claude Code or Pi skill: Claude Code and Pi behavior is unchanged.

## Output Contract

Report the Codex version and whether the sources were rechecked; the output of the build, unchanged; the `gabo.yaml` hash result; the TOML parse and `gabo check` results; the main-session block removal when it ran; the probe result when it ran.
