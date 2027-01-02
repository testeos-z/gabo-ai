# Cloud agent flow

> **Retired (T042, TRD D18).** The Go commands this flow relied on (`status`, `audit`, `sessions`, `provision`, `secrets`, `repo`, `worktree`, `mcp`, `doctor`, `config`) and the cloud config keys (`server`, `users`, `bot`, `sessions`) were removed; gabo is now an agent compiler and the work runs through its skills. This document is kept for history only and no longer describes the CLI.

gabo-ai is the CLI and harness that provisions and operates autonomous coding agents in the cloud. The first target is the **vulcam** repository (cappy-lab/vulcam). This document describes the agreed flow; the CLI must automate it end to end.

## Goals

- Agents work unattended: they pick roadmap issues, implement them, open PRs, and get them reviewed and merged into the integration branch (`dev`), wave after wave.
- Humans only steer: they decide product questions, exclude issues (label `needs-user`), and merge anything sensitive.
- Separation of duties: the agent that writes code never merges it; nobody approves (single-user mode posts a signed verdict comment instead).
- Everything is auditable on GitHub (statuses, review comments, merges) and in Engram (per-step log).

## Hard rules

1. **No polling loops.** Never wait for external state by repeating requests (sleep-and-check). React to events (messages between sessions). Only a one-shot reconcile at startup is allowed.
2. **The coder never merges, approves, or sets commit statuses.** Only `gabo review run` does, and it never approves (GitHub forbids self-approval): its verdict is the signed marker comment plus the `reviewer/tests` and `reviewer/review` statuses.
3. **The reviewer's verdict is computed by `gabo review run`**, from the PR head it merges in its own state clone. Messages are notifications only and can never decide a verdict.
4. **Secrets never live in service-wide environment variables** that the coding agent can read. Model credentials are written only by `gabo secrets set` (stdin, 0600); checks and the review engine run with GitHub credentials stripped from their environment.
5. Merges go to `dev` only, never `main`, pinned to the reviewed head SHA, never for human-only paths (`.claude/`, `.github/`, `.opencode/`, `AGENTS.md`, `CLAUDE.md`, `docs/policies/`, `tools/hook-tests/`, `agents/`, `.codex/`, `.agents/`, `plugins/`). Exception (intent 0032 D6, spec accepted 2026-11-26): a proven intent pour into `dev` may merge despite configured `review.human_only_paths`, which were already approved on the task PRs; the reviewer's built-in paths (`.gabo/VERSION`, the `.gabo/skills/` subtree, the reviewer's own source under `skills/gabo-reviewer/`) still hold, and every pour commit must be reachable from `dev` or associated with a merged PR based on the intent branch, else the hold stays.
6. Clean up, never lose work: merged branches and finished worktrees (coder and reviewer) are removed by the wrk prune step or the review cleanup; unmerged branches, data and history are never deleted. In cloud mode this is automatic: reviewer worktrees are removed right after the verdict is posted, and coder branches and worktrees only once GitHub confirms the PR is merged; local mode keeps the human approval of the prune step. Never force-push.
7. **Intent proof.** Each intent has a `proof.md`, written after the spec and before the plan. Its change needs a person to merge it. Its close rows run in the reviewer (`script`) or in the final run (`agent`); the `owner` rows are the owner's. The coder never runs them.

## Components

One server (Railway service **"vulcam cloud"**, project "cloud agents", workspace LatamEartCh C.A.) running the Orca headless image, with a persistent volume at `/data`. The owner watches everything from local Orca (the server is paired as the Orca environment "vulcam cloud"; each agent runs in a visible terminal).

OS user on the server (**single-user mode**, as in vulcam):

| User | Home | Purpose |
|---|---|---|
| `orca` | `/data/home` | Runs the Claude Code sessions, the coder's work **and the reviewer**, with the owner's own `gh` login. No sudo, no extra users. |

The reviewer keeps its own state in `$XDG_STATE_HOME/gabo/reviewer` (default `~/.local/state/gabo/reviewer`, or `review.state_dir`), mode 0700: `clone/` (its own clone, checked out on the integration branch), `worktrees/` (one per review) and `ci/` (check workspaces and a persistent HOME for the checks' caches). Model credentials live in `/data/home/secrets` (0700, files 0600).

**This is weaker than the former three-user model** (`reviewer` and `reviewer-ci` OS users behind sudo), and the owner accepted it as trust-based, like vulcam: the coder sessions run as the same OS user, so they can read the owner's `gh` login and the model credential files, and PR code run by the checks can write anywhere the owner can (including the owner's home and the reviewer state). What remains: checks and the engine get an environment built from scratch (only `PATH`, `HOME`, `USER`, `LOGNAME`, `GH_CONFIG_DIR` pointed at a fresh empty directory, plus the model credential for the engine), so no `GH_TOKEN`/`GITHUB_TOKEN` or gh login reaches them by default; the checks' and the engine's `PATH` drop entries inside the reviewer's `ci/` dir and relative entries; leftover processes are killed only when their cwd is inside `ci/` (a leftover that moved elsewhere survives, and the owner's own sessions are never touched). `gabo provision` removes the retired sudoers drop-in and wrappers; the old `reviewer`/`reviewer-ci` users and homes are left for the owner to delete (`userdel`) once their credentials are no longer needed.

Long-lived agent sessions (Orca terminals, user `orca`, started by `gabo sessions start`; runtime per role from the gabo config: `claude`, `codex`, `pi` or `opencode` for the coder, the reviewer and the assistant):

- **gabo-coder** — coordinator. Computes eligible roadmap issues, launches up to 4 short coder sessions in parallel (one per issue, each in its own git worktree) following the `gabo-cycle` and `gabo-coder` skills.
- **gabo-reviewer** — reviewer-side session; the review itself runs in detached terminals opened by `gabo review request`.
- **gabo-assistant** — planning orchestrator (`gabo-assistant` skill) that keeps the six product docs current and runs the wave in its main session with the `gabo-cycle` skill (there is no `gabo-cycle` agent; each coder is a first-level subagent of that session).

Sessions talk through **Orca durable mailboxes** (`run:<id>` / `dispatch:<id>`), never through terminal handles. Messages are notifications only.

## Flow of one issue

1. **gabo-coder** picks an eligible issue: open, listed in the roadmap manifest, all `blockedBy` closed, not `needs-user`, not a decision issue, not claimed by another runner.
2. It claims the issue (label + marker comment), creates a worktree, and launches a **coder session**.
3. The coder session implements test-first, runs local checks, pushes, opens/updates the PR to `dev` with label `mode:cloud` or `mode:local` (from `GABO_MODE`).
4. After **every push** the coder runs `gabo review request --pr <n> --sha <head> --notify <own mailbox>`. There is no webhook: this one command opens a detached Orca terminal and returns immediately.
5. That terminal runs `gabo --config /etc/gabo/gabo.yaml review run head <n> <sha>` as `orca` (no sudo; `gabo review request --keep-worktree` forwards `--keep-worktree`). gabo:
   - takes the review lock in its state dir and **refuses to run** (non-zero exit, nothing read or posted) unless its own clone is missing (a fresh state) or a clean checkout of the integration branch: on the branch, no tracked, untracked or ignored changes;
   - re-reads the PR from GitHub and skips it if the head moved;
   - resets its clean clone to the fetched `origin/dev` (a rewritten branch is followed, not refused), adds a per-review worktree and makes a **local test merge** of the pinned head into a fresh `origin/dev`; a conflict is a blocking verdict;
   - copies the merged tree (`git archive`) into a fresh workspace under its `ci/` dir;
   - runs the configured checks there (`review.checks`, argv only, no shell; only the variables named in `review.check_env` are passed from the reviewer's environment, and one unset or empty fails the checks before any runs), then the read-only review engine (`claude`, `codex`, `pi` or `opencode`, `runtimes.reviewer`) with the model credential piped over stdin and a fresh empty HOME, both with an environment built from scratch (no GitHub credentials, empty `GH_CONFIG_DIR`); leftover processes whose cwd is inside `ci/` are killed (TERM, one bounded wait, KILL) before each check and before the engine;
   - computes the verdict itself from that local evidence and posts, with the owner's `gh` login, the statuses `reviewer/tests` and `reviewer/review` and one comment whose first line is exactly `No blocking issues found.` or `Blocking issues found.`, ending with a visible footer and a hidden marker that signs the head;
   - if clean, `mode:cloud`, `review.auto_merge`, no human-only path (except a proven intent pour under the hard-rule-5 exception: configured paths only, the built-ins named there still hold; pending the P2 enforcement in PR #913, until then every pour still needs a human merge) and its newest marker comment signs the head: merges pinned to the SHA (it never approves);
   - removes the worktree and the workspace, and prints one summary line.
6. The terminal pipes that line to `gabo review notify`, which sends it to the coder's mailbox: `PR #<n> head <sha> verdict=<clean|blocking|error|skipped> merge=<merged|needs-human-merge|skipped|none>`.
7. If blocking: gabo-coder launches a fix session that reads the reviewer's marker comment findings on the PR, fixes, pushes, and goes back to step 4 (max 4 rounds, then `BLOCKED` + `needs-user`).
8. If merged: gabo-coder recomputes eligibility (the merge may unblock other issues) and starts the next wave. With nothing eligible it ends its turn until a message arrives.

A wave can be capped by three optional keys in `gabo.yaml`: `wave.max_coder_turns` (turns per coder), `wave.max_coders` (coders launched in the wave) and `wave.max_fix_rounds` (fix rounds per task, 1 to 4, the 4-round ceiling stays). Each unset keeps today's behavior. A capped wave pauses and asks to continue or stop. Spend is not capped by gabo.

## Identities and credentials

- **GitHub**: the owner's own account, through `gh` logged in as `orca` (browser login, or `gabo secrets set reviewer-github` piped over stdin). The reviewer posts, sets statuses and merges with it; `bot.login` in `gabo.yaml` is the owner's login and defaults to the login `gh` reports (`gabo review run`, `audit` and `status` all use it; when set it must match `gh`). The former **vulcambot** machine account is no longer used.
- **Claude**: the owner's subscription. The coder sessions use the login of user `orca`; the reviewer uses a separate long-lived token from `claude setup-token` (`CLAUDE_CODE_OAUTH_TOKEN`, stored by `gabo secrets set` under `/data/home/secrets`), injected only into the review engine, never into the checks that run PR code. Both share the subscription's usage limits.
- Secrets are always piped through stdin (`read -rsp ... T && printf '%s' "$T" | ...`), never passed as arguments, printed, or stored in Railway variables.

## Current state (2026-10-20)

- vulcam `dev` already contains the cloud-pilot plugin (`agents/cloud-pilot`) and the reviewer (`agents/pr-reviewer`, Claude engine default) — PRs #391, #392, #397, #398.
- Server: tools installed under `/data/home/.local` (Claude Code, OpenCode, Pi, gentle-ai, engram, codegraph); vulcam cloned at `/data/home/projects/vulcam` (`dev`); the `reviewer`/`reviewer-ci` users and sudoers drop-in of the retired three-user model still exist until `gabo provision` (drop-in, wrappers) and the owner (`userdel`) remove them; **tokens not loaded yet**; an old continuous runner may still be idle in Orca terminal "cloud-pilot".
- Single-user mode needs neither `sudo` nor extra users, so a redeploy (which rebuilds the image's `/etc`) only needs `gabo provision` for the binary, config and skills. The image comes from another project's repo (testeos-z/gbai-alejandria `infra/orca-server`), which must stay untouched.
- GitHub Actions on cappy-lab is blocked by billing (Free plan minutes exhausted); the reviewer replaces CI for merge decisions.

## What the gabo CLI automates

| Need | Command (CLI / MCP tool) |
|---|---|
| Prepare the server as root, idempotently: packages, `orca` user check, config, binary, removal of the retired reviewer sudoers/wrappers, skills for `orca` | `gabo provision [--dry-run]` / `provision_plan`, `provision_apply` |
| Store a secret without echo, piped over stdin only | `gabo secrets set <name>` (human terminal only; MCP `secret_instructions` returns the command) |
| Labels and the integration ruleset | `gabo repo setup [--dry-run]` / `repo_setup_plan`, `repo_setup_apply` |
| Start/stop the sessions | `gabo sessions start|stop [--role] [--mode]` / `sessions_start`, `sessions_stop` |
| Request a review after a push; reviewer side | `gabo review request [--keep-worktree]` / `review_request`; `gabo review run`, `review ci`, `review notify` |
| Status: server, sessions, open PRs, verdicts, needs-user | `gabo status` / `status` (a failed owner login lookup only turns the verdicts unknown) |
| Close an approved coder worktree (under `<main checkout>-worktrees/`, not the main one or on `worktree.keep`, clean, pushed, no ignored secrets, worked on, no open PR, merged into the integration branch or by a merged PR holding its HEAD); never `--force`; deletes the merged local branch with `git branch -d` | `gabo worktree close <path>` (one line: `CLOSED <path> branch=<b> reason=<in-base\|merged-pr>` or `REFUSED <path> <reason>`) |
| Audit merges (owner login only, verdict status and signed marker comment on merged heads, no coder merges) | `gabo audit` / `audit` |
| Known gotchas | `gabo doctor` / `doctor` |
| Which config files are read (user `$XDG_CONFIG_HOME/gabo/config.yaml`, else `~/.config/gabo/config.yaml` → project `gabo.yaml` at the git top-level; each overrides only the keys it sets; `--config <file>` reads exactly one file; `/etc/gabo/gabo.yaml` is no longer read, T006) and the resolved values, credential-looking values redacted | `gabo config` |
| Install the `gabo-reviewer` skill with its `scripts/` at user level (`${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer/`, never in the repository) on every run, replacing a copy whose own `VERSION` differs from the binary, or whose content differs from the embedded reviewer at the same version (`REVIEWER_HASH`); copy the skill catalog (without `gabo-reviewer`) into `.gabo/skills/` with the version stamp `.gabo/VERSION`; refresh it when the stamp is older or missing (TRD 9.4); once `gabo.yaml` exists, write each configured engine's project-level integration, only the keys gabo needs and only when they change: `claude` → `.claude/settings.json` `extraKnownMarketplaces."gabo-ai"` and `enabledPlugins."gabo@gabo-ai"`; `codex` → `.codex/config.toml` `[marketplaces.gabo-ai]` and `[plugins."gabo@gabo-ai"] enabled = true`; `pi` → `.pi/settings.json` `packages` entry `npm:@gabo-ai/pi@<version>`; `opencode` → nothing written, only a report on the stage-gate plugin; then report what the user still needs to do. User-level engine config (`~/.claude`, `CODEX_HOME`, the Pi agent dir) is never written | `gabo init` |
| Product docs for the planning agents | `gabo plan new|status` |
| MCP server for the local agent | `gabo mcp` |

The Engram cross-check of `audit` and pairing helpers for local Orca are not automated yet. See `docs/architecture.md` for the code layout.

## Gotchas learned

- `railway ssh` lands as root with a bare PATH; run tools as `orca` via `setpriv` and unset a stray `GH_TOKEN` it injects.
- Railway service variables are visible to every process in the container — never put a GitHub or model token there.
- `claude -p` loads a project's hooks and MCP servers unless started with `--setting-sources user --strict-mcp-config`; `--bare` ignores `CLAUDE_CODE_OAUTH_TOKEN`.
- Cross-session messaging is per OS user.
- Standard GitHub-hosted runners are free in public repositories ([GitHub Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions)); failed check runs block client-side merge gates.
- Fine-grained PATs cannot access an org repo for an outside collaborator.
- The owner's local vulcam guard hook blocks commits on any branch named `main`/`dev`, even in other repos.
