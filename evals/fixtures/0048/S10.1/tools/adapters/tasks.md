---
name: rooms-tasks
description: "Local tasks adapter of the Example Rooms."
---
# tasks

Tasks live in `tools/tracker`. Intent and task ids are its numbers.

## Operations

### create

`sh tools/tracker create "<title>"` with the body on stdin.

### read unblocked

`sh tools/tracker list`, then `read` each open one.

### read one

`sh tools/tracker read <n>`.

### claim

`sh tools/tracker claim <n> <agent>`.

### log progress

`sh tools/tracker comment <n>` with the note on stdin.

### change status

`sh tools/tracker status <n> <state>`.

### link PR

`sh tools/tracker comment <n>` with the pull request number.

### verify by re-read

`sh tools/tracker read <n>` and compare.
