# Docs and prose standards

Artifact kind: markdown, guides, specifications and other written text.

Typical standards: heading order, links that resolve, required front matter, banned or required terms, file naming.

Rungs for this kind:

- Type checker or formatter: a markdown formatter in check mode.
- Built-in rule: a markdown linter rule, such as heading order or trailing spaces.
- Configurable rule: a term rule with a list of banned or required terms, matched on whole words so that it never flags part of another word.
- Community plugin: a prose style package for an installed linter.
- Local custom rule: a check written for the repository's own front matter or file layout.
- New tool: only with the owner's approval.

Done when: each docs standard names its rung or its skip reason, and each term rule has a red case that uses a whole word and a green case that uses a longer word containing it.
