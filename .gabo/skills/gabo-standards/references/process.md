# Process standards

Artifact kind: check commands, hooks, locks, branches, commit messages and review gates.

Typical standards: the check command runs every rule, commit subjects follow the repository convention, a merged branch and its worktree are removed, a hook lints changed files, a review gate reads its required statuses.

Rungs for this kind:

- Type checker or formatter: the repository's own check command, when it can run the standard.
- Built-in rule: a commit-message lint or a hook of an installed tool.
- Configurable rule: a check in the check command with options that name the branches or paths it reads.
- Community plugin: a hook plugin for an installed tool.
- Local custom rule: a check script in the repository, run by the check command.
- New tool: only with the owner's approval.

Done when: each process standard names its rung or its skip reason, and each check has a red case that fails the process and a green case that passes it.
