# Probes 0036 T12: how Claude Code and Pi expose an invocable skill

| field | value |
|---|---|
| intent | [0036-learned-work-conventions](intent.md) |
| spec | [spec](spec.md), S11 (`gabo-status`) |
| plan | [plan](plan.md), row T12 |
| task | #1002 |
| probed | 2026-12-04 |

This is a read-only probe. It changes no skill, no runtime entry and no Go code. T13 writes the runtime entries from these findings.

## Engines probed

| engine | version | primary source |
|---|---|---|
| Claude Code | 2.1.336 (`claude --version` on the probing machine); docs page dated 2026-12-03 | https://code.claude.com/docs/en/skills |
| Pi | 1.8.0 (managed install, `~/.pi/agent/install/current-version`) | `~/.pi/agent/install/releases/1.8.0/node_modules/@earendil-works/pi-coding-agent/docs/skills.md`, with `settings.md` and `configuration.md` of the same release; the 1.7.0 npm copy has the same lines |

No live session was run. Every finding below cites the documentation above, not a run.

## Findings

| # | question | Claude Code 2.1.336 | Pi 1.8.0 |
|---|---|---|---|
| a | How does the owner invoke a skill folder in the session? | `/gabo-status`. The folder name becomes the command, or the frontmatter `name` when it is set. Claude may also load the skill by itself when the request matches its `description`. Source: the "Extend Claude with skills" page, section "Where you write the skill's name". | `/skill:gabo-status`. Skill commands are on by default (`enableSkillCommands`, default `true`). The docs say the model may fail to load a relevant skill, so `/skill:name` forces it. No bare `/gabo-status` form is documented for skills. Source: `skills.md` ("Understand how skills load") and `settings.md`. |
| b | Which directory or manifest entry makes the skill discoverable? | Project: `.claude/skills/gabo-status/SKILL.md`, loaded from the start directory up to the repository root. A `.claude/skills/` folder below the start directory loads only when a file there is first read or edited. Personal: `~/.claude/skills/<name>/SKILL.md`. Plugin: `<plugin>/skills/<name>/SKILL.md`, invoked as `/<plugin>:<name>`. `.agents/skills` is not a Claude Code location in these docs. | Project: `.agents/skills/gabo-status/SKILL.md`, discovered from the working directory up to the repository root, and also `~/.agents/skills/`. Project: `.pi/skills/gabo-status/SKILL.md`. User: `<agent-dir>/skills/`. Pi package: a `skills/` directory at the package root, or the `pi.skills` list in `package.json`. Source: `skills.md` ("Add it to Pi"), `packages.md`, `configuration.md`. |
| c | Is any key beyond a skill link needed? | No. `description` is recommended; without it Claude uses the first non-empty line of the content. `name` is optional. A plugin form needs `.claude-plugin/plugin.json`, which the project form also accepts but only after the workspace trust dialog. | No extra key. `SKILL.md` needs frontmatter `name` (lowercase letters, digits and hyphens, at most 64 characters) and `description` (at most 1024 characters). A skill without a description is not loaded. A project `.agents/skills` folder needs a project-trust decision the first time Pi finds it. Source: `skills.md` ("Write portable frontmatter") and `security.md` ("Pi requires a project-trust decision..."). |

## Check against S11

No row contradicts S11. S11 needs `gabo-status` to be a skill the owner invokes in a Claude Code session and in a Pi session. Both engines support that.

Three points the plan and the entries must carry. None opens a plan change.

1. **Syntax differs by engine.** The owner types `/gabo-status` in Claude Code and `/skill:gabo-status` in Pi. S11 gives no syntax, so T14 docs and the T13 entries name both forms.
2. **Discovery directories differ.** Claude Code does not read `.agents/skills`, and Pi does read it. So T13 writes `.claude/skills/gabo-status` for Claude Code and `.agents/skills/gabo-status` for Pi, as the plan row says.
3. **Pi asks for project trust.** A project `.agents/skills` folder needs the owner's trust decision in Pi, the first time it is found. That is an owner decision that the probe reports and does not decide.

## Open items

- A live run in a `mktemp -d` scratch project was not done. The findings rest on the documentation sources above. T13's verification at wave close (a probe in a Claude Code session and a Pi session) covers the live check.
- Codex and OpenCode are not probed (spec question 11, out of scope).
