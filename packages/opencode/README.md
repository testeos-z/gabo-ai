# @gabo-ai/opencode

The gabo stage-gate plugin for OpenCode. It sends each shell call and each `edit`, `write` and `patch` call to `gabo check --pre-command` or `gabo check --pre-write` before it runs, and after a successful write to a gabo path it runs `gabo check` once and adds gabo's lines to the tool result.

## Install

Add the package to the `plugins` list of the project's OpenCode config (`opencode.json` or `opencode.jsonc`):

```json
{
  "plugins": ["@gabo-ai/opencode@0.10.0"]
}
```

The version is the gabo release you run. The plugin id is `gabo-stage-gate`. Keep one copy of the plugin per project: a local `.opencode/plugins/gabo-stage-gate.js` with the same effect runs the hooks a second time.

## Requirements

- `gabo` on the `PATH` of the OpenCode process. Without it each call runs with one warning and gabo judges nothing.
- OpenCode with `@opencode/plugin` 2.4.5 (an optional peer: OpenCode provides it to the plugin).

## What it decides

Gabo decides. The plugin only relays calls: exit 0 runs the call, exit 1 and 3 block it with gabo's output, and any other exit or a signal blocks it with the failure named. After a write, the write has already happened: a failed `gabo check` reports its lines and never undoes the write.

## Scope

The hooks protect the calls OpenCode routes through them. A process the agent starts can still read or write files the hooks do not see. This is protection of the covered tools, not process isolation.

## License

MIT
