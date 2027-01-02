---
name: rooms-repository-host
description: "Local repository-host adapter of the Example Rooms."
---
# repository-host

Branches are local git branches; pull requests live in `tools/host`.

## Operations

### open PR

`sh tools/host pr open <base> <branch> "<title>"` with the body on stdin.

### comment on PR

`sh tools/host pr comment <n>` with the comment on stdin.
### read PR status and checks

`sh tools/host pr read <n>`.

### merge into integration branch

`sh tools/host pr merge <n> <head sha>`.

### delete branch

`git branch -d <branch>`.

### protect branches

Not offered by this host.
