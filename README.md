<h1 align="center">
  <img src="docs/assets/gabo-ai-logo.png" alt="gabo-ai, made by Gobern.AI" width="640">
</h1>

**A team of coding agents for your project that follows the AI-Native SDLC: every change goes from intent to spec to plan to reviewed PRs, and you only decide.**

- **You** state what you want, accept each spec, and merge releases into `main`.
- **The agents** write the intent, spec and plan, open the tasks, implement them in parallel, review every PR and merge into your integration branch.
- **gabo** is the CLI that installs and checks that team in your repository. It works with your tracker, your methodology and your coding engine: Claude Code, Codex, Pi or OpenCode.

## Install

gabo needs Go (the version in [`apps/cli/go.mod`](apps/cli/go.mod)), git, and one coding engine: Claude Code, Codex, Pi or OpenCode. Install the `gabo` CLI in either of two ways:

**With Go**, the newest release:

```sh
go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@latest
```

Pin a release by its tag `apps/cli/vX.Y.Z`, for example `apps/cli/v0.32.2`:

```sh
go install github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo@v0.32.2
```

**With the signed release script**, which needs `curl`, `tar`, `minisign` and `sha256sum` or `shasum`:

```sh
curl -fsSL https://raw.githubusercontent.com/testeos-z/gabo-ai/main/install.sh | sh
```

Pin a version with `--version` (or `GABO_VERSION=0.32.2`):

```sh
curl -fsSL https://raw.githubusercontent.com/testeos-z/gabo-ai/main/install.sh | sh -s -- --version 0.32.2
```

The script downloads the archive for your platform, checks its SHA-256 and the minisign signature of `checksums.txt`, and installs `gabo` into `$HOME/.local/bin` (`GABO_INSTALL_DIR` changes it). Any mismatch exits non-zero and installs nothing. Check the install with `gabo version`.

## Quickstart

1. **Run `gabo init`** in your project root. It copies the skill catalog to `.gabo/` and prints a setup prompt.
2. **Paste the prompt into your coding agent** and answer its questions, one at a time. It writes `gabo.yaml` and builds the agents for your engine.
3. **Run `gabo init` again.** Now that `gabo.yaml` exists, it configures your engine's integration (plugin or package) at project level and tells you what is left, such as trusting the project folder.
4. **Run `gabo check`**, then commit the changed files.

From then on, open your agent and talk to the assistant: describe a change, accept its spec, and ask it to run the wave. See [Running a wave](#running-a-wave). The full setup, with the other entry and the engine details, is in [docs/setup-prompt.md](docs/setup-prompt.md).

## Demo

A scripted recording of one wave (intent, plan, tasks, coders, review and merge), written by [`scripts/demo/record-wave.sh`](scripts/demo/record-wave.sh) with no manual steps:

```sh
asciinema play docs/assets/gabo-wave.cast
```

The recording is [`docs/assets/gabo-wave.cast`](docs/assets/gabo-wave.cast) (asciicast v2).

## The flow

Each change is one **intent**. There is no big upfront plan: the tracker is the global view, and each intent moves through the same lifecycle.

<a href="docs/product/diagrams/sdlc-flow.html"><img src="docs/product/diagrams/sdlc-flow.png" alt="Per-change SDLC flow: owner, directiva, main session, workers and reviewer script" width="800"></a>

The image is the per-change SDLC flow in four lanes: the owner, the main session (skills), the subagents and the script, GitHub and CI. The assistant is the single contact and runs the wave; the directiva writes the spec, plan and tasks; each worker is gabo-worker-<profile>, one per task; built-in profiles are coder, docs, design and math, and the assistant can propose a custom profile, which the owner approves before it is built (gabo-workers skill). Each worker works one task in parallel and opens a PR; the reviewer script merges clean PRs into the intent branch and the owner merges and releases. Only the workers run in parallel; everything else stays in the main session unless a named reason holds (intent 0021). Open the [interactive HTML](docs/product/diagrams/sdlc-flow.html) to explore it. The Mermaid source is in [sdlc-flow.md](docs/product/diagrams/sdlc-flow.md), and the [team flow](docs/product/diagrams/team-flow.md) shows the single subagent layer. The single subagent layer and the delegate-by-reason rule (intent 0021) follow the guidance in [Crear agentes: cuándo integrar subagentes en el ciclo principal de tu agente](https://claude.com/es/resources/articles/building-agents-when-to-fold-subagents-into-your-main-agent-loop) (Claude, 2026-10-22): one agent loop by default, with subagents only for measurable context overload, parallel tasks with disposable context, or tool-choice conflicts.

| step | who | produces | gate |
|---|---|---|---|
| 1. Intent | PM agent | `intent.md`: the problem and why it matters | — |
| 2. Spec | PM agent (with frontend and DB agents when needed) | `spec.md`: requirements, acceptance criteria, UX flow, data changes | — |
| 3. Accept | **you** | your acceptance, recorded in the spec | `gabo check` blocks a plan without it |
| 4. Plan | dev lead agent | `plan.md` and one task issue per task, with blocked-by links | — |
| 5. Wave | assistant (main session, `gabo-cycle` skill) | worktrees and coders for the intent's unblocked tasks | one intent per wave |
| 6. Build | coders | one PR per task, test-first | — |
| 7. Review | independent reviewer | checks on the merged tree and a `VERDICT` on the PR | merges only clean PRs, only into `dev` |
| 8. Release | **you** | the `dev` → `main` merge | agents never merge into `main` |
| 9. Tag | **you** authorize it | `apps/cli/vX.Y.Z` | installs come from tags |

The three documents live together in [`docs/product/intents/<NNNN-slug>/`](docs/product/intents/README.md). When a wave closes, `wave.after` decides what happens: `wait` (the default) stops until you ask, `next` starts the next accepted intent. Three optional keys cap a wave: `wave.max_coder_turns` (turns per coder), `wave.max_coders` (coders launched) and `wave.max_fix_rounds` (fix rounds per task, 1 to 4); each unset keeps today's behavior, and a capped wave pauses and asks you to continue or stop. gabo does not cap spend. Changes to scope mid-project go through a **plan change**: a proposal you debate, or that a clean-context plan reviewer debates when you are away.

## Philosophy: let questions float

You don't need to plan everything from zero before you start. Start with an idea, leave loose ends, and let the agents help you close them.

- **Doubts are welcome.** An open question is not a failure of planning; it is work the team can do. Write down what you don't know yet, and keep going.
- **Questions float up to whoever can answer them.** A coder that gets stuck asks the dev lead. A technical question stops there; a product question goes up to the PM, and only the decisions that are truly yours reach you, one at a time.
- **Agents research before they ask.** When a spec or a plan has a gap, the agents look into it (code, docs, the web) and bring a proposed answer with its reasoning, so you choose instead of starting from a blank page.
- **The plan grows with what you learn.** Each intent is small, so a surprise changes one spec or one plan, not a big upfront design. A finding that changes scope becomes a plan change you debate, or that a plan reviewer debates when you are away.
- **Nothing blocks on you by default.** In `auto` mode the agents decide what they can and record every decision with its reason, so you can review it later. In `manual` mode they ask you first.

## Compatibility

| engine | tier | how gabo integrates | note |
|---|---|---|---|
| Claude Code | full | plugin `gabo@gabo-ai`, enabled by `gabo init` in `.claude/settings.json` | trust the project folder |
| Codex | full | plugin `gabo@gabo-ai`, enabled by `gabo init` in `.codex/config.toml` | trust the project and its two hooks |
| Pi | full | package `@gabo-ai/pi`, added by `gabo init` to `.pi/settings.json` | needs a package that provides subagents |
| OpenCode | full | npm package @gabo-ai/opencode@0.32.2, added by `gabo init` to the `plugins` list of the project config (the file copy `.opencode/plugins/gabo-stage-gate.js` is the fallback for projects not initialised again) | no install step |
| any other engine | flexible | gabo skills and configuration only: no plugin, no hooks | `gabo.yaml` accepts its name in `runtimes.coder` and `runtimes.assistant` once `gabo-runtime-builder` has written its runtime skill; `runtimes.reviewer` takes only the four |

**Full** engines get hooks that run `gabo check` around every write, plus the integration `gabo init` sets up. All four can run every role, including the reviewer. `gabo init` writes only project-level config, never your global engine settings.

### Harness parity matrix

What each Full-tier engine does today, for gabo 0.32.2. 🟢 works natively, 🟡 works with a stated limit, 🔴 not supported.

| Capability | Claude Code | Codex | Pi | OpenCode |
|---|---|---|---|---|
| Plugin or package | 🟢 plugin `gabo@gabo-ai` | 🟢 plugin `gabo@gabo-ai` | 🟡 package `@gabo-ai/pi`; needs a package that provides subagents | 🟡 npm package `@gabo-ai/opencode@0.32.2`; file copy as fallback |
| Subagents | 🟢 native | 🟢 native | 🟡 needs a package that provides subagents | 🟢 native |
| Pre-write hook | 🟢 `Write`, `Edit` | 🟢 `apply_patch` | 🟢 `write`, `edit`, `read` | 🟢 `write`, `edit`, `patch` |
| Pre-command hook | 🟢 `Bash` | 🟢 `Bash` | 🟢 `bash` | 🟢 shell |
| Post-write hook | 🟢 `PostToolUse` | 🟢 `PostToolUse` | 🟢 `tool_result` | 🟢 `execute.after` |
| Credentials protection | 🟢 hooks and `permissions.deny` | 🟡 hooks and the `gabo-credentials` profile, when it applies | 🟡 hooks only, no native deny list | 🟢 hooks and V2 deny rules |
| Turn cap | 🟢 native | 🟡 advisory | 🟡 advisory | 🟢 native |
| Reviewer role | 🟢 | 🟡 after a one-time isolation test | 🟢 | 🟡 after a one-time isolation test |
| Direct sessions (Orca) | 🟢 | 🔴 refused until the owner decides | 🟢 | 🔴 refused until the owner decides |

The hooks are not process isolation: a process the agent starts can still read files the hooks do not see. The full capability list, with the reason for every 🟡 and 🔴 cell, is in [docs/harness-parity-roadmap.md](docs/harness-parity-roadmap.md); the integration details and checked versions are in [docs/compatibility.md](docs/compatibility.md).

Feature matrix, every command and skill against each engine: [docs/feature-matrix.md](docs/feature-matrix.md).

Details per engine, manual install commands and checked versions: [docs/compatibility.md](docs/compatibility.md).

## Running a wave

After setup, open your agent in the project and talk to the assistant, your single point of contact:

1. Describe a change. The PM agent writes its intent and spec.
2. Read the spec and accept it. The dev lead writes the plan and the task issues.
3. Ask for the wave. The assistant runs the `gabo-cycle` skill in your main session: it claims the intent on its issue, then its unblocked tasks, creates worktrees and launches coders, up to `parallelism`.
4. Each task PR goes through the reviewer, which merges clean ones into its intent branch. The intent PR into `dev` follows.
5. You get a wave report. When the work is ready, you merge `dev` into `main`; the npm packages and the signed CLI tag follow.

Coder questions travel straight to the assistant, which runs the cycle in the main session. In `manual` mode it asks you one question at a time; in `auto` mode it decides and records each decision with its reason. See the [app flow](docs/product/APP_FLOW.md#j3-run-a-wave-without-watching-r4-r5-r15).

**Several engines at once.** With `runtimes.assistant: [claude, pi]` you can open a main session on each listed engine and run one wave per intent in each, at the same time. A wave claims its intent before any task, and the assistant starts waves only on unclaimed intents. A second session asked for a claimed intent claims nothing and returns `intent <I####> is claimed by session <session id> (engine <engine>) since <UTC time>; it is released when that wave closes`. A claim has no timeout: it holds until that wave closes, or until you tell any assistant to release that session. Each wave keeps its own ledger and its worktrees under `<repo-parent>/<repo-name>-worktrees/<wave>/<task>`, and cleans only its own resources. Task ids repeat across waves, so to keep a worktree, list its absolute path in `worktree.keep`.

## Proof, the final run and product QA

An intent has a `proof.md` next to its `spec.md`. It is written after the spec and before the plan: one table with the ten columns `id`, `requirement`, `kind`, `tool`, `services`, `steps`, `should see`, `who`, `when` and `check`, and one row for each check the spec asks for. `gabo check` reads it and names each problem, for example a requirement that has no row, a value that is not allowed, or a `script` row with no check.

- `who` is `script`, `agent` or `owner`. `when` is `pr` (the reviewer runs it on each pull request) or `close` (it runs when the intent closes). Every `agent` and `owner` row is `close`.
- Close scripts: the reviewer runs the `script` close rows of an intent pull request on the merge result, once, with the bounds of `review.checks`. It reads the base copy of each script, so a pull request that edits the script does not change its result.
- The final run: when every task of an intent is merged, a fresh agent runs the `agent` close rows on a build of the intent branch and writes `pass`, `fail` or `not run` for each, with its evidence (the skill `gabo-final-run`). The agent wrote no code of that intent. The `owner` rows are answered by the owner; the reviewer reads neither.

A row of `proof.md` has the ten columns. This one is an `agent` close row; `gabo check` accepts it in a scratch project with one requirement, `S1`, in its `spec.md`:

```text
| V1 | S1 | command | terminal | - | Run `gabo version`. | The version line. | agent | close | - |
```

The final run writes one line per row in this form. It is the form, not a run:

```text
V1 S1: pass. Commit: 56f8c2e1. Done: ran `gabo version` in a temporary project. Seen: version line, exit 0. Evidence: <mktemp dir>/version.txt.
```

The `review.product_qa` key is optional in `gabo.yaml`. This block passes `gabo check` in a scratch project (the key sits under the existing `review:` key):

```yaml
review:
  product_qa:
    paths: ["src/**"]
    build: "bun run build"
    program: "bun run cli"
```

Print the scripted rows of an intent at a base, with the check that runs each one:

```text
$ gabo reviewer plan --intent 0048-test-document-for-each-intent --base origin/0048-test-document-for-each-intent --head HEAD
intent 0048-test-document-for-each-intent at origin/0048-test-document-for-each-intent (b1fd723f0e426a8c5de1b0f506dc03c8cfb77879)
V1 close agent —: agent
V3 close script go-row-tests I0048V3: new
...
V21 pr script markdown-links README.md docs/product/intents/0048-test-document-for-each-intent: missing script
...
scripted rows: 11, failing: 1
agent close rows: 21
gabo: 1 scripted row(s) fail the plan
exit=1
```

The output above is trimmed and was printed on this branch when it was written. A scripted row whose script is not on the base is `missing script` and fails the plan (exit 1), and so does a `pr` row that no configured check runs. A close row that no configured check runs is printed as `not configured` and does not fail it. `--json` prints the same rows as one object.

Script bases are starting points for checks that run a product, such as `temp-project-command` and `api-smoke`. `gabo reviewer checks new <name> --from <base>` copies one into `.gabo/review/checks/<name>`, and a profile then names the copy as `script: <name>`. Example, run in a scratch project:

```text
$ gabo reviewer checks new api --from api-smoke
check script api written to .gabo/review/checks/api from api-smoke; adapt it, then reference it from a review profile as script: api
```

The reviewer accepts a pull request only into the integration branch or an intent branch.

`review.product_qa` is an optional key of `gabo.yaml`. `paths` and `exclude` choose the changes that need product QA, `build` is one check entry, and `program` is the words that a contract command of the proof must start with; only those contract lines run. Without the key this repository behaves as before, and a project without gabo's CLI source reads `not configured`. A failed check skips product QA and the model read.

gabo checks and prints these rules. A person still decides: the reviewer reports what the rows say and what the checks did, a person merges, and the owner answers the `owner` rows. gabo does not replace that decision.

## Learned conventions and the status table (intent 0036)

gabo watches repeated work patterns and proposes them to you. It never applies one without your approval.

- **One observation flow.** Each observation has a kind: `preference`, `convention` or `mistake`. Equal observations share one repeat counter. Preferences and mistakes keep their destinations.
- **Thresholds.** For one person's pattern, a person convention is proposed after 3 repeats. For a company pattern, a company convention is proposed after 3 repeats across at least 2 distinct intents or people; 3 repeats inside one intent by one person make no company proposal. Fewer than 3 repeats make no proposal.
- **Watched actions (v1).** Only branch naming, manual cleanups by the owner, merge order and repeated answers to the same question are counted; tone and style stay `preference`s.
- **Person conventions** go in the `conventions` list of `~/.config/gabo/config.yaml` plus memory, and only after you approve it. An unapproved one stays pending and writes nothing; no repository file changes, and no secret or sensitive personal data is stored.
- **Company conventions** are proposed as a documents PR that touches only `docs/product` and changes `docs/product/CONVENTIONS.md`. They always need your approval: the plan reviewer does not run for them, and a pending one waits while you are absent. Repeated mistakes still reach the instruction file, by proposal only.
- **Report-only by default.** A new convention is `report-only` until you set it `mandatory` in `docs/product/CONVENTIONS.md`. A deviation of a report-only convention is reported and nothing is enforced.
- **Retiring.** Three observations of the opposite pattern send you a retire-or-change proposal. A convention is retired only with your approval.
- **Leftovers at intent close.** The compliance check lists leftover worktrees and branches. Merged ones are removed under the intent 0033 rule; unmerged or unsaved ones are only reported.

## Intent status table and `gabo-status`

`docs/product/intents/STATUS.md` holds one row per intent: Code, Name, Status, Product card, Agent, Session and Machine, with a legend and a per-status footer. The assistant updates it at each status change, and the claim comment records the machine (`local` or `cloud`); a claim written before that shows `unknown`, never a guess.

Run `/gabo-status` in a Claude Code session, or `/skill:gabo-status` in Pi, to refresh the table from the tracker and the claim comments, write it and show it to you. It is a skill, not a `gabo` command. A row that cannot be refreshed keeps its last value and is marked as not refreshed with the reason.

`gabo-status` is shipped and probed for Claude Code and Pi only. On Codex and OpenCode the shared link mechanism also creates a gabo-status link, but that path is not covered or probed in v1.

Upgrading: `gabo init` (also run by `gabo update`) adds the new skill links and rebuilds the agent files; see [Upgrading](#upgrading).

## Concepts

| concept | what it means |
|---|---|
| **Assistant** | The agent you talk to. It hands work off only for a named reason. |
| **Directiva** | The planning agents: PM (PRD, intents, specs), dev lead (TRD, plans, task issues), DB master (data changes and the [migrations log](docs/product/MIGRATIONS.md)) and frontend (UX and flow in the spec). |
| **gabo-cycle skill, coders, reviewer** | The wave runner (a skill the main session runs, not an agent), the agents that implement one task each, and the independent merge gate. The reviewer never reads the shared memory. |
| **Runtimes** | The engine each role runs in: `runtimes.coder`, `runtimes.reviewer`, `runtimes.assistant`. `runtimes.assistant` takes one engine or a list without duplicates, such as `[claude, pi]`: each listed engine gets its own main-session entry. `runtimes.coder` and `runtimes.reviewer` take one engine or `session`, the engine of the main session that starts the wave (valid only with `runtimes.assistant` set). A fixed `runtimes.reviewer`, such as `pi`, reviews the waves of every engine. |
| **Slots and adapters** | Each pluggable part (`tasks`, `repository_host`, `memory`, `methodology`, `reviewer_placement`, `agent_host`, and optional `notifications`, `direct_sessions`) has a contract. An adapter is a Markdown skill that explains how to meet it with your tool. No tool-specific behavior is compiled code. |
| **Integration branch** | `repo.integration_branch`, for example `dev`. Agents merge only there; `main` is yours. |

Deeper reading: [architecture](docs/architecture.md), the [PRD](docs/product/PRD.md) and the [TRD](docs/product/TRD.md).

## Commands

The CLI has the commands below. Everything else is done by your agent through the skills.

| command | what it does |
|---|---|
| `gabo init` | Copies the skill catalog to `.gabo/skills/`, writes `.gabo/VERSION` and `.gabo/CATALOG_HASH` (a content hash, so a changed catalog at the same version is refreshed too), installs the reviewer skill at user level, replacing a copy whose `VERSION` differs or whose content differs at the same version (`REVIEWER_HASH`), and, with a `gabo.yaml`, configures each declared engine at project level, including the main-session key (for OpenCode only `default_agent`; it never writes or edits `experimental.subagent_depth`). At a terminal, when `gabo.yaml` names `repo.name` and the host's delete-branch-on-merge setting is off, it offers once to turn it on (yes by Enter), writes it only after yes and records the answer in `repo.delete_branch_on_merge`. Without a question, when `gabo.yaml` names `repo.name` and `repo.integration_branch` and the README has no badge, it opens one pull request that adds the Made with gabo-ai badge line to the README, only on the repository this clone comes from; closing it refuses the badge, `discoverability.badge: no` in `gabo.yaml` turns it off, and with `CI` set nothing is opened. Starring the gabo-ai repository is asked once at a terminal and never done without your yes. Apart from the recorded `repo.delete_branch_on_merge` answer, it never changes `gabo.yaml`, and it never changes your global engine config. With a `gabo.yaml`, it also builds the agent files of every engine in `runtimes` and records them in `.gabo/agents.lock` (see [Agent files and the lock](#agent-files-and-the-lock)), then ends with the `gabo status` table. `--replace-prelock` replaces the agent files built before the lock. |
| `gabo update` | Finds the latest published gabo release (tag `apps/cli/vX.Y.Z`). When it is newer than this binary, it updates gabo to that release after you agree at a terminal, with the same minisign and SHA-256 checks as `gabo init`, then restarts the new binary as `gabo init` in the current project, so the project is regenerated too; its exit code is that of `gabo init`. Without a newer release it prints `gabo <version> is up to date` and runs `gabo init` in the project. `gabo update --yes` answers the terminal question, so it also runs without a terminal; every other check stays. gabo blocks it in a coder session, because it changes the gabo of all your projects, and in every Pi session that is not your main session (see `packages/pi/README.md`). Outside a gabo project it updates the binary only. It also lists your other known projects, with the gabo version of each and the command that updates it; it never writes in them. `gabo init` adds a project with a `gabo.yaml` to that list, `${XDG_STATE_HOME:-~/.local/state}/gabo/projects.json`, a file only you can read; gabo sends it nowhere, a linked git worktree is not added, and a folder that no longer exists shows as `gone`. A refused update (no terminal, CI, `GABO_NO_SELF_UPDATE` or a package manager) changes nothing and exits 1. A failed lookup or download exits 1 and changes nothing. |
| `gabo status [--json]` | Read-only. Shows the state of each engine in `runtimes` (agent files, links, settings, guard, installed version and live loading) and of the project pieces, each problem with its `next:` step. Exit 0 when nothing required is missing, 1 on a failure, 2 on a usage or read error. See [Checking each engine](#checking-each-engine). |
| `gabo agents build [--engine <e>] [--replace-prelock]` | Renders the agent files of every engine in `runtimes` from `agents.yaml`, `.gabo/agents/` and `gabo.yaml`, and records them in `.gabo/agents.lock`. See [Agent files and the lock](#agent-files-and-the-lock). |
| `gabo engines probe [--engine <e>]` | Checks each installed engine and writes `.gabo/engines.probe.json`. See [Checking each engine](#checking-each-engine), including the Codex trust step. |
| `gabo check` | Validates, read-only, the config, the agents, slot coverage and the catalog version, warns when a catalog skill copy under `.gabo/skills/` differs from the embedded catalog (`run gabo init`), and validates `docs/product/DESIGN.md` when present. Exits non-zero on any failure. |
| `gabo config show [key]` | Read-only. Prints one line per user-overridable or personal key, `<key>`, `<value>` and `<source>` separated by tabs, where the source is `local`, `user`, `project` or `default`. Values are the effective ones after the team limits; it never prints a secret and writes nothing. |
| `gabo models resolve <id> --engine <e> [--tier <t>]` | Read-only. Prints the model to pass when launching one agent on one engine and how it is applied: `<model> launch`, `<model> file` (the engine's own file carries it), `session` (inherit the main session's model) or `not applied: <reason>`. `--tier` wins over `models.agents` for that launch. |
| `gabo version` | Prints the gabo version. |
| `gabo prompt` | Prints the setup prompt again. |
| `gabo worker list` | Lists the worker profiles of `.gabo/skills/gabo-agent-templates/agents.yaml`: profile, agent id and skills, tab-separated. Writes nothing. |
| `gabo reviewer model [provider/model]` | Shows the OpenCode model the reviewer uses, lists the models it can use (`--list`, one per line, changes nothing) or sets one. With no argument on a terminal it asks for a number. Setting writes only the `REVIEWER_OPENCODE_MODEL` line of the private `reviewer.env` (mode 600), then runs the opencode isolation test and prints its result; the key is never printed. Without a model set, the owner's OpenCode default model is used. |
| `gabo reviewer plan --base <ref> --head <ref> [--pr-body <file>] [--json]` | Prints the review plan of a commit range: the matched `review.profiles`, the checks that would run, the skipped checks with their reasons, the full-list reason when the plan cannot narrow, and the rubrics. `--pr-body` reads the `worker profile: <profile>` line of a PR body and adds the review type that profile declares at the base. It runs no check; `--json` prints the same as one object with a `version` field. |
| `gabo reviewer profiles list`, `show <name>`, `add`, `edit`, `remove` | Reads or changes `review.profiles` in `gabo.yaml`. Comments and unrelated keys stay; an invalid result is not written. `gabo.yaml` is human-only, so a change reaches the reviewer after a PR merges. |
| `gabo reviewer explain <path>` | Shows which review profile matches a path and by which glob, or that none matches and the full `review.checks` list would run. |
| `gabo reviewer checks new <name> --from <base>`, `checks list` | Copies a base check script (`markdown-links`, `affected-command`, `throwaway-db`, `temp-project-command`, `api-smoke`) into `.gabo/review/checks/<name>` to adapt; the name is lower case letters, digits and dashes, starting with a letter or digit. `checks list` prints the bases and the project's scripts. The copy counts for review only after a human merges it and a profile references it as `script: <name>`. |
| `gabo worker add <profile>` | Adds the row of a profile whose skill `gabo-profile-<profile>` is in the catalog, edits `agents.yaml` only and prints the next step: `gabo-setup` rebuilds the built agents of every engine (`gabo check` fails until then). |
| `gabo worker remove <profile>` | Removes the row of a profile from `agents.yaml` only, with the same next step. Refused while a task of an open wave uses the profile; the open-wave check is not connected yet (`por conectar`), so the removal reports that and proceeds. |
| `gabo reviewer plan --intent <NNNN-slug> --base <ref> --head <ref> [--json]` | Prints the scripted rows of the intent's `proof.md` at the base, each with the `review.checks` entry or profile check that runs it, `not configured` or `missing script`. It exits 1 when a scripted row's script is missing on the base or a `pr` row has no check that runs it, and refuses a `proof.md` that `gabo check` refuses, naming each problem. Its close rows of an agent or the owner are listed with the status `agent`. It runs no check. |
| `gabo read --help` | Opens one planning document (`intent.md`, `spec.md`, `plan.md` or `proof.md`) to read it: in the browser, in the chat or as a link, as `reading.place` says. The page listens on this machine only, closes after 12 hours or with `--close`. A spec that waits, or a plan with its proof document, is approved on the page or with `--approve` in the chat, while the document is open. Nothing is committed. |
| `gabo outcome new --task <issue>` | Prints the outcome skeleton of one task as TOON (0041/S1): one spec slot per S# the issue links, the commits of `git log <base>..HEAD`, and the checks of the review plan of `base..HEAD` (the plan of `gabo reviewer plan`) with their exit code and the last 20 lines (at most 2 KiB) of their output prefilled, and each other `review.checks` command as `not run: <reason>` with exit -1; an uncommitted change, a base that cannot be read or no matched profile runs the full list, and a script check runs from its copy at the base commit; `contract` reads `not run: no task issue` when the issue cannot be read. The worker fills the empty slots, then runs `gabo outcome validate`. |
| `gabo outcome validate [--spec <S#>]... <file>` | Checks one worker outcome object, written as TOON, against the S7 schema: exit 0 when valid, exit 1 naming each failing field, or the line of a TOON syntax error; each `--spec` also requires a spec entry with that id. |

## Configuration

Three layers, lowest to highest:

| layer | file | scope | holds |
|---|---|---|---|
| project | `gabo.yaml` (project root) | team, committed | every key; the team's locked settings and its defaults for the user-overridable keys |
| global user | `~/.config/gabo/config.yaml` | one person, every project | personal keys and that person's own choices for the user-overridable keys |
| project-local user | `gabo.local.yaml` (project root) | one person, this project only, gitignored | the same keys as the global user file |

Each key belongs to one class, and the class decides who wins:

| class | keys | rule |
|---|---|---|
| team-locked | `repo.*`, `mode`, `plan_change.*`, `review.*`, `reviewer.*`, every reviewer-role key (`runtimes.reviewer`, `models.<engine>.reviewer`, `models.<engine>.plan-reviewer` and the same for `effort` and `provider`), the slots `tasks`, `repository_host`, `memory`, `methodology` and `reviewer_placement`, `eval.*`, `locks`, `wave.after`, `developers`, `coder.login`, `limits.*` (including `limits.allowed_models.<engine>`, a list of exact model names) | `gabo.yaml` only. A value in a user layer is ignored with a warning naming the key, the file and "team-locked". |
| team default, user-overridable | `runtimes.assistant`, `runtimes.coder`, `models.tiers.<engine>.<tier>`, `models.agents.<id>`, `models.<engine>.<role>` (deprecated, see [Model tiers](#model-tiers-and-agent-models)), `effort.<engine>.<role>`, `provider.<engine>.<role>` (engines `claude`, `codex`, `opencode`, `pi`; roles `assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend` and `default`; the 0034 scalar `models.<role>` form is deprecated shorthand), `parallelism`, `slots.agent_host`, `slots.direct_sessions`, the names of credential environment variables | Resolved key by key: `gabo.local.yaml`, else the global user file, else `gabo.yaml`. The `models`, `effort` and `provider` maps resolve per role, not as a whole map. |
| personal | `alias`, `language`, `tone`, `interaction_level` | `gabo.local.yaml`, else the global user file; `gabo.yaml` is never read for them, and a value there is ignored with a warning. |

The team can bound the user-overridable keys with `limits.allowed_engines`, `limits.allowed_providers` and `limits.max_parallelism` in `gabo.yaml`. A user value beyond a limit is ignored with a warning naming the key, the value and the limit, and the next layer that complies applies; `parallelism` above `limits.max_parallelism` is clamped to it. With no limits there is no restriction.

`gabo.local.yaml` is gitignored: `gabo init` adds it to `.gitignore`, and `gabo check` fails when the file is tracked by git. `gabo check` also fails on an unknown key or an invalid value in it, and reports a user-layer limit violation as a warning, but fails when `gabo.yaml` itself sets a user-overridable key beyond its own limits. To see what is in effect and where it comes from, run `gabo config show`. `--config <file>` still loads exactly that file, with no layering. Unknown keys fail. Secrets never go in any of the files, only the names of the environment variables that hold them. See the annotated [`gabo.example.yaml`](apps/cli/gabo.example.yaml) and the [JSON Schemas](schemas/).

### Model tiers and agent models

Team models are set per tier and per agent. Two keys in `gabo.yaml` do it:

- `models.tiers.<engine>.<tier>` is the model an engine reads for a tier. The tiers are: `fast`, `standard`, `deep`. Values are free text, except on Claude, which takes an alias only: `haiku`, `sonnet`, `opus` or `inherit`. A full Claude model ID fails `gabo check`.
- `models.agents.<id>` is the tier of one agent in `agents.yaml`: `fast`, `standard`, `deep` or `session`.

`session` is the default of every agent and is never mapped: the agent inherits the main session's model. A tier with no mapping on an engine resolves to `session` there with a warning, for example `tier deep unmapped on codex`. Both keys are team defaults that a user layer may override, key by key.

```yaml
models:
  tiers:
    claude:
      fast: haiku
      deep: opus
  agents:
    gabo-worker-coder: fast
    gabo-pm: deep
```

Before a launch, `gabo models resolve` prints the model to pass. Run it as `gabo models resolve <id> --engine <engine> [--tier <tier>]`; `--tier` wins over `models.agents` for that launch, and nothing is written. It prints one of four results:

- `<model> launch`: pass the model through the engine's launch channel.
- `<model> file`: the engine's own file already carries the team model; launch with no override.
- `session`: launch with no override; the agent inherits the main session's model.
- `not applied: <reason>`: the model cannot be applied; launch with no override. On Pi, `--tier` gives `not applied: pi has no per-launch model channel`.

Each engine applies the model in one of these ways:

| engine | per-launch channel | what gabo writes into the agent file |
|---|---|---|
| Claude Code | the subagent's `model`, aliases only | `model: inherit` |
| Codex | `spawn_agent` `model` and `codex exec -m` | no model key |
| OpenCode | the subagent's `model` through the Task tool (the two OpenCode channels are under Channel limits) | no model key; only when the last `gabo engines probe` recorded a failed subagent channel, and the model names a provider, the model is written |
| Pi | none: Pi's subagent tool takes no model parameter | nothing in the agent file; the team model goes into `model_profiles.<id>` of `.pi/subagents.json` (the file route); a model set locally there or in a Pi agent file's frontmatter is kept |

The Codex channel is not checked live yet (see [Known limitations](#known-limitations)).

The reviewer has no `models.agents` row. Its model stays under `models.<engine>.reviewer`, which is team-locked and still prints the deprecation warning below; its replacement is still an open decision.

### Per-engine role models

A model name belongs to one engine, so `models`, `effort` and `provider` are keyed by engine and then by role: `models.<engine>.<role>`, `effort.<engine>.<role>` and `provider.<engine>.<role>`. Engines are `claude`, `codex`, `opencode` and `pi`; roles are `assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend`, `plan-reviewer`, `reviewer` and `default`. Values are free text. An unknown engine or role fails `gabo check` naming the file and key. The reviewer roles (`reviewer`, `plan-reviewer`) are team-locked; the others are user-overridable. The `models.<engine>.<role>` form is deprecated for one minor release: it still sets the explicit model of that role's agents on that engine and prints `! models.<engine>.<role> is deprecated; use models.agents and models.tiers`. Use `models.tiers` and `models.agents` instead.

```yaml
models:
  claude:
    default: sonnet      # every Claude role without its own value
    coder: opus
  codex:
    coder: gpt-5
limits:
  allowed_models:
    claude: [sonnet, opus]
```

- **Resolution.** For each engine and role, the value resolves independently inside each layer, trying `models.<engine>.<role>` and then `models.<engine>.default` before the next layer. With `models.claude.default` in `gabo.yaml` and `models.claude.coder` in `gabo.local.yaml`, the coder gets the local value and every other Claude role gets the project value. Nothing set means unset: the engine keeps its own default.
- **Team limit.** `limits.allowed_models.<engine>` is a list of exact model names. A user-layer model outside the list is ignored with a warning naming the key, the value and the limit, and the next compliant layer applies. `gabo check` fails when `gabo.yaml` itself sets a model outside its own list, and warns for a violation in a user layer. With no list there is no restriction.
- **How a value is applied.** Team models come from `models.tiers` and `models.agents` and reach each engine as the table in [Model tiers and agent models](#model-tiers-and-agent-models) shows. A user-layer value never changes a committed agent file: it applies at launch only. `gabo check` reports an agent file whose model differs from what the team layer resolves, and never compares user-layer values.
- **Channel limits.** The Claude channel takes aliases only, so a tier value must be `haiku`, `sonnet`, `opus` or `inherit`. An engine without a per-launch channel for an agent takes the team model in its file where it can (Pi); `gabo models resolve` shows `not applied` with its reason when it cannot. OpenCode has two channels. A subagent launched through the Task tool takes the per-launch `model` (probe check (c) passed on OpenCode 2.6.6). `opencode run --agent <agent> --model` takes a model only for a primary or all-mode agent; gabo builds the coder agents in subagent-mode, so for them `gabo config show` reads `not applied at launch: subagent-mode agent` on a user-layer value.
- **Pi.** Pi has no per-launch model channel. gabo writes the team model of each agent that resolves to a model on Pi into the `model_profiles` object of `.pi/subagents.json`, keyed by agent id, as a default, and removes that default of an agent that resolves to `session`. A model that you or any Pi tool sets there is local state: gabo keeps it, never fails for it, and never overwrites or removes it. The team model fills only an agent with no entry, and gabo changes an entry only while it still holds the bytes that the lock (`.gabo/agents.lock`) recorded. Every other key and every non-gabo entry of that file is kept byte for byte. A `model` or `thinking` line in the frontmatter of a Pi agent file is local too and is not an edit; a change anywhere else in that file is. A difference from the team config prints one informational `! pi:` line and never fails `gabo check`. The Pi agent file otherwise carries no model. A value under `models.pi` (the 0035 form) is recorded, bounded by the limits and shown by `gabo config show` as `not applied: set it in your Pi profile`; set the model in your Pi profile.
- **Effort and provider.** `effort.<engine>.<role>` applies only where the engine has a verified key (Codex `model_reasoning_effort`, the Claude subagent `effort` key through the launch path, an OpenCode `#variant` appended to the model); elsewhere it shows as not applied. For OpenCode the model carries its provider as `provider/model`, joined from `provider.opencode.<role>` when the model has none.
- **`gabo config show`.** Each (engine, role) with a value prints a fourth column, how it is applied: `agent file` (the team value written by the runtime), `launch` (a user-layer value carried by the per-launch channel) or `not applied: <reason>`. The first three columns stay key, value and source (`local`, `user` or `project`). Name a key, for example `gabo config show models.claude.coder`, to see its row even when unset.
- **The 0034 scalar form is deprecated shorthand.** `models.<role>`, `effort.<role>` and `provider.<role>` still load, read as the role's configured engine (`runtimes.<role>`), with one warning `deprecated: use models.<engine>.<role>`. When both forms are set, the engine form wins. Nothing is rewritten; move the values when you are ready.
- **Record.** The wave ledger and the task PR body record the engine, the model applied and the provider, with `default` for an unset value or one not applied.

## Upgrading

When a session starts, one line says that the project and the installed gabo have different versions, and names the command: `gabo init` for an older project, `gabo update` for an older gabo. Claude Code and Codex show it through the gabo plugin, Pi through the gabo extension, and OpenCode through the first step of `gabo-assistant`. It informs only, blocks nothing and uses no network.

1. Install the newer CLI: run `gabo update`, or use the `go install` command above (or `@vX.Y.Z` to pin a release). Users on 0.20.0 or older install once with `go install`. A project built by 0.22.2 needs one more step: its `gabo update` replaces only the binary and prints that `gabo init` must follow, so run `gabo init`, then `gabo init --replace-prelock` once (step 3).
2. Run `gabo init` in the project, after every upgrade and after every change of `runtimes.*` in `gabo.yaml`. It builds the agent files of every engine in `runtimes` and records them in `.gabo/agents.lock`, refreshes the catalog and adds any missing engine key, keeping the ones you set. It is the writer of the engine config keys: the main-session key of each engine listed in `runtimes.assistant` (`agent` in `.claude/settings.json`, `default_agent` in the OpenCode project config). It never writes `experimental.subagent_depth` and leaves an existing value exactly as it is. It removes the main-session key of an engine that is not listed and reports `removed <file> <key>: "gabo-assistant" (runtimes.assistant is <engines joined with ", ">)`; a listed engine's key is never removed.
3. If `gabo init` keeps agent files built before the lock, it exits 1 and names them. Run `gabo init --replace-prelock` once: each one is copied to `.gabo/backup/agents-<timestamp>/` and replaced. You do not ask your agent to rebuild the agents; `gabo init` does it. An edited agent file is kept and reported; see [Agent files and the lock](#agent-files-and-the-lock).
4. Run `gabo status` for the state of each engine, and `gabo check` until it passes. A `next: run gabo init (it merges …)` or `(it removes …)` hint means step 2 is the fix. `✗ <file>: gabo assistant entry for <engine>, but runtimes.assistant is <engines joined with ", ">` is an entry left for an engine that is not listed, and `✗ <file>: built for <value>, not <engine>` an agent file built for another engine; each line names its fix (step 2 for a key, step 3 for an agent file).

## Agent files and the lock

One list builds every engine's agent files. `agents.yaml` lists the agents, and each agent's prompt is one canonical file in `.gabo/agents/<id>.md`. `gabo init` and `gabo agents build` render the files of every engine in `runtimes` from them, and record each written file in `.gabo/agents.lock`: one JSON line per file, with the SHA-256 of the bytes gabo wrote. `gabo agents build --engine <engine>` builds one engine and leaves the others as they are. The same inputs give the same bytes.

A file that gabo wrote is replaced again only while its bytes still match its lock row:

| state of an agent file | what happens | exit code |
|---|---|---|
| bytes match its lock row | replaced by the new build | unchanged |
| bytes differ from its lock row (edited) | kept, with `! <path> edited since the last build; left unchanged` | 1 |
| stamped gabo file with no lock row (built before the lock) | kept, with `! <path> built before agents.lock` | 1 until replaced |
| no lock row and no gabo stamp | kept, with `! <path> is not in agents.lock; left unchanged` | unchanged |

Before it writes, `gabo init` prints three lists: what it regenerates, what it keeps (for example the files you edited) and what needs your decision (files built before the lock, and new configuration keys with a proposed value and its reason). `gabo init --dry-run` prints the same lists with every path and writes nothing. gabo never writes a proposed value in `gabo.yaml`: ask your agent to run `gabo-setup`, which writes it only after you accept.

`gabo init` changes the whole project or nothing. It prepares every file and a copy of each file it will replace or remove in `.gabo/backup/init-<timestamp>/`, and only then changes the project. When a write fails, it puts every file back and exits 1. When it cannot put one back, it names that file and its copy and keeps the copy. A good run removes the folder. The reviewer in your user folder and the gabo binary are not part of this. A run that is killed cannot put anything back: its copies stay in that folder, which git ignores, and the next `gabo init` completes the update.

To keep an edit, move it into `.gabo/agents/<id>.md`, delete the agent file and run `gabo init`. To replace the files built before the lock, run `gabo init --replace-prelock` (or `gabo agents build --replace-prelock`): each one is first copied to `.gabo/backup/agents-<timestamp>/`, and `.gitignore` gets `.gabo/backup/` the first time a copy is made.

### Checking each engine

`gabo status` shows, read-only, one row per engine in `runtimes`: its agent files with the stale, edited and pre-lock counts, its links, settings and guard, the installed version and its live loading. It then shows the catalog and each problem with its `next:` step. It uses no model and no network and writes no file. Its loading column reads only `.gabo/engines.probe.json`; with no result it shows `not run`. `--json` prints the same facts with a schema number.

`gabo engines probe` checks each installed engine in a scratch project under `~/.local/share/gabo/probe/<engine>` and writes `.gabo/engines.probe.json`. For each engine it records the engine version and four checks, each `pass`, `fail` or `not run: <reason>`:

- (a) a symlinked agent file loads;
- (b) an agent with no model inherits the session model;
- (c) the per-launch model channel exists for subagents;
- (d) a thin-pointer agent reads its canonical prompt (a canary phrase).

A `fail` on (d) makes the build write that engine's canonical prompt inline into its agent files. gabo never edits your engine config. Run `gabo engines probe --engine <engine>` again after an engine upgrade.

Codex runs its live check only in a project you trust. Until you trust the scratch project, the probe prints `codex: not run: trust <path> first` and exits 0. Trust that path in your own Codex configuration, then run `gabo engines probe --engine codex` again. Codex stays `not run` until that rerun records a result.

## Known limitations

- **Codex launch channel not checked live.** The Codex probe needs the trust step above. Until it records a result, gabo assumes Codex has a per-launch model channel, so `gabo models resolve` prints `launch` for Codex without a probe record.
- **Install from a tag.** `gabo init` refuses a pseudo-version, such as the one Go installs from a branch. Release tags are named `apps/cli/vX.Y.Z` because the module lives in `apps/cli`. To build from source, pass the version yourself: `go -C apps/cli install -ldflags "-X main.buildVersion=<x.y.z>" ./cmd/gabo`.
- **Pi needs a package that provides subagents.** Pi has no subagents of its own; gabo refuses to build agents without one. gabo also recommends, but does not require, a memory tool or server that provides `mem_search`, `mem_save`, `mem_update` and `mem_get_observation`; the agent explains it and installs nothing until you accept.
- **Flexible tier.** `gabo-runtime-builder` adds an engine outside the four full ones without a Go change or a release. `gabo.yaml` accepts its name in `runtimes.coder` and `runtimes.assistant` once its runtime skill exists; `runtimes.reviewer` accepts only the four.

## Documentation

- [Changelog](CHANGELOG.md) and [release notes](docs/releases/)
- [Feature matrix](docs/feature-matrix.md) and [engine compatibility and integrations](docs/compatibility.md)
- [Contributing](CONTRIBUTING.md) and [security policy](SECURITY.md)
- [Setup prompt and install details](docs/setup-prompt.md)
- [Intents](docs/product/intents/README.md)
- [Architecture](docs/architecture.md)
- [Product requirements (PRD)](docs/product/PRD.md) and [technical design (TRD)](docs/product/TRD.md)
- [App flow](docs/product/APP_FLOW.md) and [UX and UI](docs/product/UX_UI.md)
- [Cloud agent flow](docs/cloud-agent-flow.md)
- [Archived planning documents](docs/product/archive/README.md)

## Made with gabo-ai

<img src="docs/assets/made-with-gabo-ai.png" alt="Made with GaboAI sticker" width="140" align="right">

Built something with gabo-ai? You can show it, if you want: it is optional and never required by the license. Add the "Made with GaboAI" sticker to your project's README:

```html
<a href="https://github.com/testeos-z/gabo-ai">
  <img src="https://raw.githubusercontent.com/testeos-z/gabo-ai/main/docs/assets/made-with-gabo-ai.png" alt="Made with GaboAI" width="120">
</a>
```

## License

[MIT](LICENSE)
