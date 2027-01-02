---
name: rooms-memory
description: "Local memory adapter of the Example Rooms."
---
# memory

Records are files written by `tools/memory`. The keys are those of the memory contract.

## Operations

### save decision

`sh tools/memory save gabo/decision/<wave>/<task>/<slug>`.

### list decisions

`sh tools/memory search gabo/decision`.

### search

`sh tools/memory search <text>`.

### read one

`sh tools/memory read <key>`.

### save ledger

`sh tools/memory append gabo/ledger/<run id>`.

### read ledger

`sh tools/memory read gabo/ledger/<run id>`.

### save wave trace

`sh tools/memory append gabo/trace/<run id>`.

### read wave trace

`sh tools/memory read gabo/trace/<run id>`.

### save preference

`sh tools/memory append user/preferences`.

### read preferences

`sh tools/memory read user/preferences`.
