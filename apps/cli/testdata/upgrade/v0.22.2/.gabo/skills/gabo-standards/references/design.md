# Design standards

Artifact kind: design tokens, styles, contrast and components.

Typical standards: colors and spacing come from named tokens and not from raw values, components use a token by name, text meets the contrast the design document states, interactive elements show a visible focus state.

Rungs for this kind:

- Type checker or formatter: a formatter or type check for the token file.
- Built-in rule: a style linter rule, such as the rule against duplicate declarations.
- Configurable rule: a style rule that forbids raw color or spacing values outside the token file.
- Community plugin: an accessibility check of an installed tool, run in the test suite.
- Local custom rule: a check for the component naming of the repository.
- New tool: only with the owner's approval.

Done when: each design standard names its rung or its skip reason, and each token rule has a red case with a raw value and a green case that uses the token.
