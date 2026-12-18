# Code standards

Artifact kind: source code (Go, TypeScript, shell and similar).

Typical standards: formatting, import boundaries between layers, forbidden calls, error handling, generated files left alone.

Rungs for this kind:

- Type checker or formatter: the compiler, `go vet`, the repository's TypeScript check, a formatter run in check mode.
- Built-in rule: a rule that an installed linter already ships.
- Configurable rule: a linter rule with options that name your layers, such as a dependency rule that forbids a core package from importing an adapter package.
- Community plugin: a plugin of an installed linter, maintained outside the repository.
- Local custom rule: a rule in the repository's own linter plugin.
- New tool: only with the owner's approval.

Done when: each code standard names its rung or its skip reason, and each rule has a red case and a green case.
