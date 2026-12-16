# Data and config standards

Artifact kind: JSON, YAML and other configuration, and the schemas that describe them.

Typical standards: a config file validates against its schema, required keys are present, enum values stay in the schema, tracked files hold no secret values.

Rungs for this kind:

- Type checker or formatter: the format's own parser and formatter in check mode.
- Built-in rule: a lint of the format, such as duplicate keys.
- Configurable rule: a rule that forbids a key name or a value pattern, such as a key that names a credential.
- Schema validation: the validator the repository already runs against its schemas. Prefer it over a new rule when it can state the standard.
- Community plugin or local custom rule: only when no rung above covers the standard.
- New tool: only with the owner's approval.

Done when: each config standard names its rung or its skip reason, and each schema rule has a red case with an invalid file and a green case with a valid one.
