# @gabo-ai/opencode

The gabo stage-gate plugin for OpenCode. It sends each shell call and each `edit`, `write` and `patch` call to `gabo check --pre-command` or `gabo check --pre-write` before it runs, and after a successful write to a gabo path it runs `gabo check` once and adds gabo's lines to the tool result.

## Install

Add the package to the `plugins` list of the project's OpenCode config (`opencode.json` or `opencode.jsonc`):

```json
{
  "plugins": ["@gabo-ai/opencode@0.32.2"]
}
```

The version is the gabo release you run. The plugin id is `gabo-stage-gate`. Keep one copy of the plugin per project: a local `.opencode/plugins/gabo-stage-gate.js` with the same effect runs the hooks a second time.

## Main session and workdir

The plugin declares a main session to gabo with `GABO_SESSION=main` only when the session is a root session (no parent) and its hook event names an owner agent: `gabo-assistant`, or an agent outside gabo's roles such as `build`. Every other call gets `GABO_SESSION=child`: a subagent's, a call from a gabo role agent (a coder, a PM), a call with no agent, and any call whose session lookup fails. `main` lifts the coder-only rules of `shell_guard`, `release_gate`, `credentials` and `test_files`, as Claude Code's main session does, and lets the human-only lock pass that session's edits to `.claude/agents/` and the other human-only paths; subagents stay blocked. Known limit: a root session started by other means (`opencode run` with no role agent, from a script) counts as main. A shell call's `workdir` is sent to gabo, so a relative path is judged from that folder.

## Requirements

- `gabo` on the `PATH` of the OpenCode process. Without it each call runs with one warning and gabo judges nothing.
- OpenCode with `@opencode/plugin` 2.4.5 (an optional peer: OpenCode provides it to the plugin).

## What it decides

Gabo decides. The plugin only relays calls: exit 0 runs the call, exit 1 and 3 block it with gabo's output, and any other exit or a signal blocks it with the failure named. After a write, the write has already happened: a failed `gabo check` reports its lines and never undoes the write.

## Scope

The hooks protect the calls OpenCode routes through them. A process the agent starts can still read or write files the hooks do not see. This is protection of the covered tools, not process isolation.

## Release pipeline

Publishing to npm is automated, as for the Pi package:

1. A merge to `main` runs [`sync-opencode-pkg-up.yml`](../../.github/workflows/sync-opencode-pkg-up.yml): it runs [`scripts/sync-pkg-up.sh`](scripts/sync-pkg-up.sh), which merges `main` into the `opencode/pkg-up` branch and pushes it. The push uses `GITHUB_TOKEN`, which GitHub refuses for any change under `.github/workflows/`, so the merge keeps `opencode/pkg-up`'s own `.github/workflows/`. `test/sync-pkg-up.test.ts` covers it against a temporary git repository.
2. It then dispatches [`publish-opencode.yml`](../../.github/workflows/publish-opencode.yml) on `opencode/pkg-up`. A direct push to `opencode/pkg-up` that touches `packages/opencode/` starts it too.
3. `publish-opencode.yml` runs `bun test` in `packages/opencode`, and publishes with `bun publish --access public` only when `@gabo-ai/opencode@<version>` is not on npm yet. The published check is the Pi script `packages/pi/scripts/publish-decision.sh`. An unchanged version is a no-op, so bump `version` to release.

The repository secret `NPM_TOKEN` is passed to `bun publish` as `NPM_CONFIG_TOKEN`. Nobody runs `npm publish` by hand.

## Updating workflows on `opencode/pkg-up`

Workflow changes on `main` do not reach `opencode/pkg-up` through the sync. The owner places them by hand, with the workflow files the change touched:

```bash
git fetch origin && git switch -C opencode/pkg-up origin/opencode/pkg-up
git checkout origin/main -- .github/workflows/publish-opencode.yml .github/workflows/sync-opencode-pkg-up.yml
git commit -m "ci: update opencode/pkg-up workflows from main"
git push origin opencode/pkg-up
```

## License

MIT
