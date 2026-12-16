# Product rule standards

Artifact kind: organization rules on wording, claims, data use and what the product may show.

Typical standards: a forbidden claim or term does not appear in product text, a metric label names what the metric measures, a required notice appears where the rule says it must.

Rungs for this kind:

- Type checker or formatter: not applicable to wording; name the reason and move on.
- Built-in rule: a prose linter rule for a term or pattern that an installed linter ships.
- Configurable rule: a term rule over the product copy, matched on whole words.
- Community plugin: a prose style package for an installed linter.
- Local custom rule: a check over the product copy for a rule only the organization knows.
- New tool: only with the owner's approval.

A product-rule check raises a flag for a person to read. It never approves or blocks a claim by itself.

Done when: each product rule names its rung or its skip reason, and each term rule has a red case with the forbidden term and a green case without it.
