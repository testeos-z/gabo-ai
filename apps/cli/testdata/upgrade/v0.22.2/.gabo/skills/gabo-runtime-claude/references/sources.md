## Sources

Checked on 2026-10-28 against Claude Code 2.1.302 (`claude --version`), its `claude --help` and `claude plugin validate --help`, and these pages (former TRD 9.6 rows):

| fact | used for | source |
|---|---|---|
| Project agents are Markdown files with YAML frontmatter in `.claude/agents/<id>.md`; the directory is scanned recursively and identity comes only from `name`. | agent files | https://code.claude.com/docs/en/sub-agents |
| `name` and `description` are required; a file without them, or whose YAML does not parse, is skipped silently. | frontmatter | https://code.claude.com/docs/en/sub-agents |
| `tools` is a comma-separated allowlist of tool names; `mcp__<server>__*` gives one MCP server's tools; `Agent` spawns subagents. | tool list | https://code.claude.com/docs/en/sub-agents |
| `skills` preloads each listed skill's full content at startup; a missing skill is skipped with a debug-log warning. | skill list | https://code.claude.com/docs/en/sub-agents |
| Project skills live in `.claude/skills/<name>/SKILL.md`; a `.claude/skills/<name>` entry may be a symlink to a folder, and the folder name also invokes the skill. | catalog skills, fixed-name links | https://code.claude.com/docs/en/skills |
| A subagent's `skills` entry naming a `.claude/skills/<link>` symlink preloads the target folder's skill even when its frontmatter `name` differs. Verified by probe on Claude Code 2.1.302 (four links `gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory` to folders named `sample-*`); the probe in step 8 rechecks it on every build. | fixed-name preload | https://code.claude.com/docs/en/skills, probe |
| Personal skills live in `~/.claude/skills/<name>/SKILL.md` and win over a project skill of the same name. | reviewer link | https://code.claude.com/docs/en/skills |
| `CLAUDE_CONFIG_DIR`, when set in the environment Claude Code starts from, replaces `~/.claude` as the user configuration directory. | reviewer link | https://code.claude.com/docs/en/env-vars |
| `claude --agent <name>` runs the main thread as that agent; `agent` in the project `.claude/settings.json`, which `gabo init` writes and this skill only reads, makes it the default for every session in the project; the CLI flag overrides the setting. A non-empty agent body replaces the default system prompt and reaches the main session, but the agent's `skills` do not preload in this mode (probe of spec 0009 T2 on Claude Code 2.1.302, #321). | main-session entry | https://code.claude.com/docs/en/sub-agents, probe |
| Edits under `.claude/agents/` load without restart, unless the folder did not exist when the session started. | rebuild | https://code.claude.com/docs/en/sub-agents |
| `claude plugin validate <dir>` reports agent files whose frontmatter does not parse (2.1.233 or later); `--strict` turns the unknown `gabo-version` key into an error, so never pass it. | verify | https://code.claude.com/docs/en/sub-agents |

Intent 0035 probe (T1, `docs/product/intents/0035-per-engine-role-models/probes.md`, section Claude), run 2026-12-04 on Claude Code 2.1.336; the same rows are the Claude row of the native-key table in `apps/cli/internal/config/nativekeys.go`, which Codex, OpenCode and Pi rows reuse:

| fact | used for | source |
|---|---|---|
| The model of a `.claude/agents` file is the frontmatter key `model`: an alias (`sonnet`, `opus`, `haiku`, `fable`), a full model ID or `inherit`; omitted, the subagent model order applies. | team model of build step 6 | https://code.claude.com/docs/en/sub-agents, probes.md Claude row a |
| The Agent tool takes a per-invocation `model` parameter (alias only) and `effort`; they beat the file's `model`. No CLI flag sets them. | per-launch channel (intent 0035 S5) | https://code.claude.com/docs/en/sub-agents, probes.md Claude row b |
| The effort key is `effort` (`low`, `medium`, `high`, `xhigh`, `max`); an out-of-list value is accepted silently, so gabo validates the vocabulary. | effort key of the table | https://code.claude.com/docs/en/sub-agents, probes.md Claude row c |
| An unknown model name is an error at launch (`model_not_found`), never a fallback. | free-text model value | probes.md Claude row d |

Compatibility before you build: run `claude --version`. A version with the same major as 2.1.302 and not older than it is compatible: build without a recheck. An older version or another major: read both pages and `claude --help` again and confirm each row. A row that no longer holds, or a build step the installed engine refuses: stop, build nothing and report the row with what you found.

