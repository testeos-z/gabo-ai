---
name: gabo-runtime-codex
description: "Trigger: build gabo agents for Codex, rebuild Codex agents, runtimes codex, .codex/agents, .agents/skills, gabo check reports a Codex agent or link. Builds the gabo agents as Codex TOML agents and places skills and links."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "0.1"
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

Load when any of `runtimes.coder`, `runtimes.reviewer` or `runtimes.assistant` in `gabo.yaml` is or lists `codex` and the gabo agents must be built or rebuilt: after setup, after `gabo init` refreshed the catalog, or when `gabo check` reports `✗ agent <id> missing` or an agent built with another version (TRD 8.1, 9.4, D24; intent 0002 S4, S5). Load `gabo-agent-templates` with it: that skill owns the spec, the templates and the slot rules; this skill only turns them into Codex files, and the main-session entry of its table row into the Codex block (intent 0009).

The `metadata` keys above are read by `gabo check`: never change them without changing where you build. What each key does, and how a missing or wrong link is reported, is in `references/build-checks.md`; load it when `gabo check` reports a link.

## Hard Rules

- Build every agent of `.gabo/skills/gabo-agent-templates/agents.yaml`, each as `.codex/agents/<id>.toml`, whatever runtime each agent plays: `gabo check` requires all of them in `.codex/agents` (D2).
- Read the spec, the templates and `.gabo/VERSION` from the project; never build from memory. A missing or empty `.gabo/VERSION` or catalog: stop and tell the user to run `gabo init`.
- Fill only the template slots, as below, and invent nothing: no TOML key, skill or rule the spec and template do not give, and no model key except the two team keys of build step 7 (intent 0035 S4, D3; this amends the former rule that no model key is written). Read them from the project `gabo.yaml` only, never `gabo.local.yaml` or the user file: a personal value reaches no committed file (intent 0035 S5, D3). No `sandbox_mode` or `features` key is written, also not for the read-only agent `gabo-plan-reviewer`: its limits stay in their instructions (D6).
- No built agent's instructions tell it to launch an agent (intent 0015 S6, D7): the main session launches each spec agent and no agent launches another; fill the templates and add no launch sentence.
- Never place `gabo-reviewer` in the project: no `.agents/skills/gabo-reviewer`, no copy of its scripts, and never in an agent's skill line. Only link the user-level copy that `gabo init` installs (D20).
- Engine config (intent 0004 S8, D7): gabo writes only the engine keys it needs to operate, at project level only, merged with the existing project config (every unrelated key kept), reports what it wrote, and has the value verified by `gabo check`; never the user's global engine config. `gabo init` writes every engine config key (intent 0010 S5); this skill writes none and only builds agent files, links and the scoped block of the Main-Session Entry.
- Never write under `~/.codex` or `$CODEX_HOME` (no `config.toml`, no user agents, no hook trust): this skill writes no user-level file but the reviewer link of step 4.
- Overwrite only the agent files named after a spec id, the links this skill makes, the probe file it writes and the gabo main-session entries of the Main-Session Entry section. Any other existing entry at a path you would write (a real file or folder, or a link to another target): leave it and report it; never delete or move it.
- Make every link of steps 2 to 4 on every build, also when the agent files are already current; a build that skips one is not finished.
- Write no secret into any file (R21).
- `gabo.yaml` is a human-only path (intent 0024 S5, D5): a rebuild writes no key of it and never edits or restores it; the hash record before and after the rebuild, and its report line, are in `references/build-checks.md`.

## Sources

Checked on 2026-11-03 against codex-cli 0.163.0 (`codex --version`) and these pages (intent 0002 spec, Evidence): https://learn.chatgpt.com/docs/agent-configuration/subagents, https://learn.chatgpt.com/docs/build-skills and https://learn.chatgpt.com/docs/agent-configuration/agents-md. The fact tables with their sources, and the intent 0035 probe rows, are in `references/sources.md`; load it when a row must be rechecked or a build rule cites one.

Compatibility before you build: run `codex --version`. A version with the same major as 0.163.0 and not older than it is compatible: build without a recheck. An older version or another major: read the Codex pages again and confirm each row. A row that no longer holds, or a build step the installed engine refuses: stop, build nothing and report the row with what you found.
## Capabilities

Codex has no per-agent tool allowlist, so the spec's engine-neutral `tools` map to no TOML key: every agent gets the parent session's tools, and what an agent may not do stays in its template body (D6). Report this once per build, not per agent.

## Fixed-Name Links

Each slot of `gabo.yaml` (`slots.<name>.adapter`) whose adapter is a `<folder>/SKILL.md` gets one link `.agents/skills/gabo-<name>` (underscores become hyphens) to `<folder>`, as a relative symlink: `gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory` and so on. An adapter that is not a skill folder gets no link: report it. When the adapter folder already is `.agents/skills/gabo-<name>`, there is nothing to link.

## Main-Session Entry

Codex has no project setting that selects the main-session agent, so the owner's main session gets the scoped block of the Codex row in the Main-Session Entry table of `gabo-agent-templates` (intent 0009 S3, D1). Read the table and the templates from the project catalog; never write the block from memory.

Load `references/main-session-entry.md` before build step 5: it holds the block write, the shared `.agents/skills/gabo-assistant` link, and the removal rules for every engine that is not listed in `runtimes.assistant`.
## Build Steps

1. Recheck the sources. Read `gabo.yaml`, `.gabo/VERSION` and the spec.
2. Catalog skills: for each skill in any agent's spec `skills`, make `.agents/skills/<name>` a relative symlink to `../../.gabo/skills/<name>`, so a later `gabo init` refresh reaches it. An entry that already resolves to that folder is kept. A symlink this skill made earlier to another folder is replaced; a real folder or file is left and reported.
3. Fixed-name links as above. Then remove each `.agents/skills/gabo-*` symlink that no spec skill or slot asks for any more and that this skill made: one that points into `../../.gabo/skills/` or to a folder a slot adapter of `gabo.yaml` named before. `.agents/skills/` is shared by every engine that reads it (Codex, Pi and OpenCode), so keep every link any engine declared in `runtimes.*` needs: an engine uses `.agents/skills` when its runtime skill `.gabo/skills/gabo-runtime-<engine>/SKILL.md` declares `metadata.skill_dir: .agents/skills`, and every such engine needs the same spec skills and fixed-name links (one catalog copy, one `gabo.yaml`); also keep `.agents/skills/gabo-assistant` while `runtimes.assistant` names an engine that uses `.agents/skills` (intent 0009 S1); with a list, while any engine listed in `runtimes.assistant` uses it (intent 0013 S4); also keep every `main_session.skills` link while `runtimes.assistant` names an engine that uses `.agents/skills` (intent 0015 D3). Former agents (intent 0015 S6, D4): on every build remove `.codex/agents/gabo-cycle.toml` and `.codex/agents/gabo-reviewer.toml`, left by an earlier build, only when the file carries a `gabo-version` line (a TOML comment); a file without one: leave it and report it. `.agents/skills/` is shared with other tools, so leave and report any other `gabo-*` symlink, and never remove a real folder or file.
4. Reviewer link: make `$HOME/.agents/skills/gabo-reviewer` a symlink to `${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer` with the absolute path. That folder missing: stop and tell the user to run `gabo init`. An existing entry with another target: leave it and report it.
5. Main-session entry: write, refresh or remove it as the Main-Session Entry section says, on every build.
6. For each spec agent, fill its template:

   | slot | value |
   |---|---|
   | `{{id}}`, `{{role}}` | the spec `id` and `role` |
   | `{{gabo_version}}` | the single line of `.gabo/VERSION` |
   | `{{methodology}}` | `gabo-methodology` |
   | `{{adapter:tasks}}`, `{{adapter:repository_host}}`, `{{adapter:memory}}` | `gabo-tasks`, `gabo-repository-host`, `gabo-memory` |
   | `{{reviewer_script}}` | `$HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh`, written literally: the shell expands it on each machine; filled in `gabo-worker-coder` and its alias `gabo-coder`, the only templates that carry the slot |
   | `{{engine}}` | `codex`, the engine as written in `gabo.yaml` (intent 0013 S6) |
   | `{{turn_limit_line}}` | with `wave.max_coder_turns` set: `Turn limit: <n> turns; stop at it and report STOPPED at turn limit.`; unset: remove the whole line; filled in `gabo-worker-coder` and its alias `gabo-coder`, the only templates that carry the slot |

   A slot whose link does not exist (its slot has no skill adapter) cannot be filled: skip that agent and report it.

   For `gabo-worker-coder` and its alias `gabo-coder` on Codex only (intent 0039 S5, D5), before the slots are filled, replace the exact text `You launch no agent except the fresh-context verifier below: you run` with the text of the fenced block `codex-coder-launch`, and the whole line that starts `- Before you open the PR, run the fresh-context verifier` with the text of the fenced block `codex-coder-verifier`. Change no other byte: the shared template keeps the original two lines for Claude and Pi, and the coder runs the reviewer script itself.
7. Write `.codex/agents/<id>.toml` in exactly this shape, these keys in this order and no others, except the two optional model lines below:

   ```toml
   # gabo-version: <x.y.z>
   # gabo-engine: codex
   name = "<id>"
   description = "<role>"
   developer_instructions = """
   <filled body>

   Load these skills by name before work: <skills>.
   """
   ```

   - `# gabo-version: <x.y.z>` is the template's version line moved into a TOML comment, with the value of `.gabo/VERSION`; `gabo check` compares it with the stamp.
   - `# gabo-engine: codex` is the template's engine line moved into a TOML comment; `gabo check` fails an agent file whose filled engine is not `codex` (intent 0013 S6).
   - `<filled body>` is the filled template without its first two lines `gabo-version: …` and `gabo-engine: …` and the blank line after them.
   - Model lines (intent 0035 S4, D3): right after `description` and before `developer_instructions`, write `model = "<value>"` and then `model_reasoning_effort = "<value>"`, each only when set, from `gabo.yaml` only. `model` takes the first key set in this order: `models.codex.<role>`, then `models.codex.default`, then, when `runtimes.<role>` is `codex`, the deprecated scalar `models.<role>`; `model_reasoning_effort` takes `effort.codex.<role>`, then `effort.codex.default`, then, when `runtimes.<role>` is `codex`, the deprecated scalar `effort.<role>` (the same fallback as `model`; only `assistant` and `coder` have a scalar form). `<role>` is the agent id without the `gabo-` prefix (`assistant`, `coder`, `pm`, `dev-lead`, `db-master`, `frontend`, `plan-reviewer`). Write each value as a TOML basic string with `\`, `"` and control characters escaped as in `description`. Unset: write no line, so the file is byte-identical to a build without models. A value under `models.claude`, `models.opencode` or `models.pi` is never written, and no `sandbox_mode` or `features` key is. The values are free text: gabo checks neither against Codex's model list nor the effort vocabulary, and the engine refuses an unknown one at the first request (probes.md, Codex row c). A project agent file loads only in a trusted project (probes.md, Codex row a): say so in the build report. A changed team value needs a rebuild of the agents; a value in `gabo.local.yaml` or the user file needs none, since it reaches Codex at launch through `codex exec -m <model>` and `-c model_reasoning_effort=<value>` (intent 0035 D4).
   - The TOML has no turn-limit key: the coder gets no engine key for the turn limit; it travels in the launch input as `turn limit: <n>` and is advisory.
   - `<skills>` are the spec `skills` in spec order, then each fixed-name link the body names (`gabo-methodology`, `gabo-tasks`, `gabo-repository-host`, `gabo-memory`, in this order), comma-separated. Codex has no skill preload key, so this line is how the agent gets them. Omit the line and the blank line before it when the list is empty.
   - Escaping: in `description` write each `\` as `\\` and each `"` as `\"`; in `developer_instructions` write each `\` as `\\` and each `"""` as `""\"`. Copy every other byte unchanged.
8. Verify: each file must parse as TOML (with `python3 -c 'import sys, tomllib; tomllib.load(open(sys.argv[1], "rb"))' <file>` when Python 3.11 or newer is present) with `name` equal to its id; then run `gabo check`, which also checks every link of steps 2 to 4. Fix every failure this skill caused and rerun until `gabo check` passes, except the `✗ agent <id> missing` lines of agents you skipped and reported in step 6; report any other failure.
9. Probe, on every build. When this session is not Codex, skip it and report `probe not run: run gabo-runtime-codex inside Codex`. Otherwise write `.codex/agents/gabo-probe.toml` in the same shape, with the skill line listing every fixed-name link of step 3 and the instructions: run `git rev-parse --show-toplevel` once and reply with its output, then one line per skill with its first Markdown heading. then launch it once from the main session, the way spec agents are launched, and expect that no agent launches another; then delete the file whatever the result. It passes when it ran the command and every link shows its adapter's heading. The skip cases, the link-name fallback and a probe file this skill did not write are in `references/build-probe.md`; load it before the probe.

## Codex Coder Verifier Texts

The two texts of build step 6 for `gabo-worker-coder` and its alias `gabo-coder` (intent 0039 S5, D5). Each block holds exactly the replacement line or phrase; its fence info string names it.

```codex-coder-launch
You launch no agent: you run
```

```codex-coder-verifier
- Before you open the PR, you launch no verifier and run no fresh-context check yourself: the assistant alone starts the read-only fresh-context verifier as a direct child of the assistant and relays its result to you. You open the PR only when the relayed result is a pass on your exact candidate SHA: with no verifier result, a failed result, or a pass on a different SHA, you do not open it. The relayed result names the SHA it verified; compare that SHA with the candidate SHA you hold. A new SHA needs a fresh pass from the assistant. Return in your outcome the task, its worktree, the exact candidate SHA, the acceptance criteria and your check evidence. Your verifier: line reads verifier: <the relayed verdict and the SHA it verified>, or verifier: not run: <reason> when you open no PR.
```

The assistant's side of the verifier rule (intent 0039 S6, S8): when a Codex coder returns a candidate SHA, the assistant alone launches the read-only fresh-context verifier as a direct child of the assistant and relays its result to the coder. When the verifier completes, the assistant closes its thread when the runtime supports closing; when it does not, the wave report names the limitation with the sentence `runtime limitation: verifier thread not closable` and the Codex version.

## Waiting for Subagents

On Codex a subagent's outcome does not wake an idle main session: every subagent message arrives with `trigger_turn` false, so a session that ends its turn stays parked until the owner types again (issue #935). The `never poll, end your turn` wording of `gabo-cycle` and `gabo-assistant` therefore holds on Claude Code and Pi only. On Codex the main session keeps its turn open while a subagent it launched or followed up has an authorized next step pending:

- It calls `collaboration.wait_agent` with timeout_ms 3600000 (the tool's maximum) and must repeat it on a timeout; a short timeout is never used to end the turn.
- When an outcome arrives it runs the next authorized step in the same turn: the launch of the next task, the follow-up of a handed coder, the verifier or the wave close.
- It calls list_agents before it ends a turn, and ends the turn only while no launched or followed-up agent is still running with an authorized step pending.
- It ends the turn only at a real owner decision, a cap or usage limit, a blocker with no permitted route, or the wave report.

This rule changes neither the per-wave round caps (`wave.max_fix_rounds`) nor any Claude Code or Pi skill: Claude Code and Pi behavior is unchanged.

## Output Contract

Report the Codex version and whether the sources were rechecked; each agent file written with its id and `gabo-version`; each link made (catalog, fixed-name, reviewer and `gabo-assistant`); the main-session entry written, refreshed or removed, with its file, and each other engine's entry removed or kept; each entry left or slot not filled, with why; that the spec capabilities map to no TOML key; the TOML parse and `gabo check` results; and the probe result when it ran.
