# Feature matrix

Which engine supports each runnable gabo CLI command and each shipped skill, for Claude Code, Codex, OpenCode and Pi. The engine tiers and integrations are in [compatibility](compatibility.md).

Each cell is one of:

- `full`: supported as shipped.
- `partial: <reason>`: supported with a stated limit.
- `not covered: <reason>`: not supported by that engine.

Every partial or not covered reason is one line and names its source file or a TRD section. A skill is `full` for an engine when that engine loads it from its skill folder (`.claude/skills` for Claude Code, `.agents/skills` for Codex, OpenCode and Pi). The drift test `TestFeatureMatrixMatchesTheCLIAndTheCatalog` (apps/cli/cmd/gabo/featurematrix_test.go) fails when a command or skill is missing from or extra in these tables, so adding one means adding its row.

## Commands

| command | Claude Code | Codex | OpenCode | Pi |
|---|---|---|---|---|
| `gabo update` | full | full | full | full |
| `gabo agents build` | partial: the renderer is por conectar until intent 0047 T9, so no file is built (apps/cli/internal/slices/agentsbuild/adapters/adapters.go) | partial: the renderer is por conectar until intent 0047 T11, so no file is built (apps/cli/internal/slices/agentsbuild/adapters/adapters.go) | partial: the renderer is por conectar until intent 0047 T10, so no file is built (apps/cli/internal/slices/agentsbuild/adapters/adapters.go) | partial: the renderer is por conectar until intent 0047 T12, so no file is built (apps/cli/internal/slices/agentsbuild/adapters/adapters.go) |
| `gabo check` | full | full | full | full |
| `gabo config show` | full | full | full | partial: a Pi role model is not applied and is set in the Pi profile (apps/cli/internal/config/rolerows.go) |
| `gabo engines probe` | partial: the engine driver is por conectar until intent 0047 T4, so the probe records not run (apps/cli/internal/slices/enginesprobe/adapters/adapters.go) | partial: the engine driver is por conectar until intent 0047 T4, so the probe records not run (apps/cli/internal/slices/enginesprobe/adapters/adapters.go) | partial: the engine driver is por conectar until intent 0047 T4, so the probe records not run (apps/cli/internal/slices/enginesprobe/adapters/adapters.go) | partial: the engine driver is por conectar until intent 0047 T4, so the probe records not run (apps/cli/internal/slices/enginesprobe/adapters/adapters.go) |
| `gabo models resolve` | full | full | full | partial: Pi has no per-launch model channel, so --tier is not applied (apps/cli/internal/slices/modelsresolve/usecase.go) |
| `gabo init` | full | full | full | partial: Pi keys are written only when a Pi subagent package is installed, and gabo refuses without one (docs/compatibility.md, Pi row; apps/cli/internal/slices/initcmd/engines.go) |
| `gabo outcome new` | full | full | full | full |
| `gabo outcome validate` | full | full | full | full |
| `gabo outcome stop` | full | full | full | full |
| `gabo prompt` | full | full | full | full |
| `gabo read` | full | full | full | full |
| `gabo reviewer model` | full | full | full | full |
| `gabo reviewer profiles add` | full | full | full | full |
| `gabo reviewer profiles edit` | full | full | full | full |
| `gabo reviewer profiles remove` | full | full | full | full |
| `gabo reviewer profiles list` | full | full | full | full |
| `gabo reviewer profiles show` | full | full | full | full |
| `gabo reviewer explain` | full | full | full | full |
| `gabo reviewer plan` | full | full | full | full |
| `gabo reviewer plan --intent` | full | full | full | full |
| `gabo reviewer head` | full | full | full | full |
| `gabo reviewer checks new` | full | full | full | full |
| `gabo reviewer checks list` | full | full | full | full |
| `gabo reviewer record` | full | full | full | full |
| `gabo status` | full | full | full | full |
| `gabo version` | full | full | full | full |
| `gabo worker add` | full | full | full | full |
| `gabo worker list` | full | full | full | full |
| `gabo worker remove` | full | full | full | full |

## Skills

| skill | Claude Code | Codex | OpenCode | Pi |
|---|---|---|---|---|
| `gabo-adapter-writer` | full | full | full | full |
| `gabo-agent-host-local` | full | not covered: the agent cli is claude or pi only (apps/cli/internal/skills/gabo-agent-host-local/SKILL.md) | not covered: the agent cli is claude or pi only (apps/cli/internal/skills/gabo-agent-host-local/SKILL.md) | full |
| `gabo-agent-host-railway-orca` | full | not covered: the resolved engine is claude or pi only, as in gabo-agent-host-local (apps/cli/internal/skills/gabo-agent-host-local/SKILL.md) | not covered: the resolved engine is claude or pi only, as in gabo-agent-host-local (apps/cli/internal/skills/gabo-agent-host-local/SKILL.md) | full |
| `gabo-agent-templates` | full | full | full | full |
| `gabo-assistant` | full | full | full | full |
| `gabo-coder` | full | full | full | full |
| `gabo-config-writer` | full | full | full | partial: Pi is report-only: the owner sets the Pi model in the Pi profile (apps/cli/internal/skills/gabo-config-writer/SKILL.md) |
| `gabo-contract-agent-host` | full | full | full | full |
| `gabo-contract-direct-sessions` | full | full | full | full |
| `gabo-contract-memory` | full | full | full | full |
| `gabo-contract-open-page` | full | full | full | full |
| `gabo-contract-methodology` | full | full | full | full |
| `gabo-contract-notifications` | full | full | full | full |
| `gabo-contract-repository-host` | full | full | full | full |
| `gabo-contract-reviewer-placement` | full | full | full | full |
| `gabo-contract-tasks` | full | full | full | full |
| `gabo-cycle` | full | full | full | full |
| `gabo-db-master` | full | full | full | full |
| `gabo-dev-lead` | full | full | full | full |
| `gabo-direct-sessions-orca` | full | not covered: the coder engine is claude or pi only (apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md) | not covered: the coder engine is claude or pi only (apps/cli/internal/skills/gabo-direct-sessions-orca/SKILL.md) | full |
| `gabo-doc-guide` | full | full | full | full |
| `gabo-eval-runner` | full | full | full | full |
| `gabo-final-run` | full | full | full | full |
| `gabo-frontend` | full | full | full | full |
| `gabo-plan-reviewer` | full | full | full | full |
| `gabo-pm` | full | full | full | full |
| `gabo-profile-design` | full | full | full | full |
| `gabo-profile-docs` | full | full | full | full |
| `gabo-profile-math` | full | full | full | full |
| `gabo-review-design` | full | full | full | full |
| `gabo-review-e2e` | full | full | full | full |
| `gabo-review-rubric` | full | full | full | full |
| `gabo-reviewer-config` | full | full | full | full |
| `gabo-reviewer-notes` | full | full | full | full |
| `gabo-reviewer-placement-local` | full | full | full | full |
| `gabo-runtime-builder` | full | full | full | full |
| `gabo-runtime-claude` | full | not covered: builds the agents for Claude Code only (apps/cli/internal/skills/gabo-runtime-claude/SKILL.md) | not covered: builds the agents for Claude Code only (apps/cli/internal/skills/gabo-runtime-claude/SKILL.md) | not covered: builds the agents for Claude Code only (apps/cli/internal/skills/gabo-runtime-claude/SKILL.md) |
| `gabo-runtime-codex` | not covered: builds the agents for Codex only (apps/cli/internal/skills/gabo-runtime-codex/SKILL.md) | full | not covered: builds the agents for Codex only (apps/cli/internal/skills/gabo-runtime-codex/SKILL.md) | not covered: builds the agents for Codex only (apps/cli/internal/skills/gabo-runtime-codex/SKILL.md) |
| `gabo-runtime-opencode` | not covered: builds the agents for OpenCode only (apps/cli/internal/skills/gabo-runtime-opencode/SKILL.md) | not covered: builds the agents for OpenCode only (apps/cli/internal/skills/gabo-runtime-opencode/SKILL.md) | full | not covered: builds the agents for OpenCode only (apps/cli/internal/skills/gabo-runtime-opencode/SKILL.md) |
| `gabo-runtime-pi` | not covered: builds the agents for Pi only (apps/cli/internal/skills/gabo-runtime-pi/SKILL.md) | not covered: builds the agents for Pi only (apps/cli/internal/skills/gabo-runtime-pi/SKILL.md) | not covered: builds the agents for Pi only (apps/cli/internal/skills/gabo-runtime-pi/SKILL.md) | full |
| `gabo-setup` | full | full | full | full |
| `gabo-standards` | full | full | full | full |
| `gabo-status` | full | not covered: runs in a Claude Code or Pi session only (apps/cli/internal/skills/gabo-status/SKILL.md) | not covered: runs in a Claude Code or Pi session only (apps/cli/internal/skills/gabo-status/SKILL.md) | full |
| `gabo-status-setting` | full | full | full | full |
| `gabo-status-wave` | full | not covered: runs in a Claude Code or Pi session only (apps/cli/internal/skills/gabo-status-wave/SKILL.md) | not covered: runs in a Claude Code or Pi session only (apps/cli/internal/skills/gabo-status-wave/SKILL.md) | full |
| `gabo-status-task` | full | not covered: runs in a Claude Code or Pi session only (apps/cli/internal/skills/gabo-status-task/SKILL.md) | not covered: runs in a Claude Code or Pi session only (apps/cli/internal/skills/gabo-status-task/SKILL.md) | full |
| `gabo-wave-report` | full | full | full | full |
| `gabo-workers` | full | full | full | full |
