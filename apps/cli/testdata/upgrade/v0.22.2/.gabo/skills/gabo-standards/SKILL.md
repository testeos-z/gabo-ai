---
name: gabo-standards
description: "Trigger: project standards, mandatory convention, convention check, lint rule, standards to checks, rule baseline. Turns mandatory project conventions into deterministic checks for every artifact kind."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---

## Activation Contract

Load in the main session when the owner asks to turn project standards into checks, or when a mandatory convention in `docs/product/CONVENTIONS.md` has no check yet. Reference files load on demand: read only the file of the artifact kind you check.

Credit: this skill is inspired by the `deterministify` skill of CodelyTV/agent-harness (MIT, per its metadata). Its text is written here; no sentence of the source is copied.

## Input

- A convention is checked only when it is mandatory in `docs/product/CONVENTIONS.md`. A report-only convention gets no rule.
- Written standards first, mined patterns second. A written standard is a decision the team already made: enforce it without asking. A mined pattern is evidence that the code does one job in two ways. Agents ask the owner to confirm a mined pattern when its evidence is weak.

## Steps

1. Survey the tooling: the one command that checks code, each deterministic tool it runs, the file where each takes a new rule, and whether a hook lints changed files before a commit.
2. Collect the standards: the mandatory written entries first, then the mined patterns.
3. Choose the mechanism. Give each standard the first rung that covers it, and check that the installed version of the tool has the rule before you choose it:
   1. `type checker or formatter`
   2. `built-in rule`
   3. `configurable rule`
   4. `community plugin`
   5. `local custom rule`
   6. `new tool`
   A standard that stops above rung 1 names the reason it did not fit the rung before it.
4. Ask. One question at a time. One offer at a time. Ask only what the repository cannot answer.
5. A new dependency or tool needs the owner's approval. Nothing is installed until the owner approves. A rung that needs nothing new is taken without asking.
6. Write the rule as an error for the whole scope of its standard. Its message names the convention file. Record existing violations as a baseline, with the smallest unit the tool can name. Existing violations go into a baseline that only shrinks. The baseline never grows without the owner's approval.
7. Prove it. Each rule is proved red, then green, and that proof is kept as a rule test. A rule must match exactly, or the standard is skipped with a reason. A skip records the rung the standard reached.
8. A standard that no deterministic rule can check becomes a rubric item of the S12 review. Never drop it silently.
9. Report one line per standard: its kind, its rung or its skip reason, and the size of its baseline. Then make one offer. Push nothing and open no pull request unless the owner asks.

## References

Read the reference of each artifact kind you check, on demand:

- [`references/code.md`](references/code.md): source code, such as Go or TypeScript.
- [`references/docs-and-prose.md`](references/docs-and-prose.md): markdown, guides and written text.
- [`references/design.md`](references/design.md): design tokens, styles, contrast and components.
- [`references/data-and-config.md`](references/data-and-config.md): JSON, YAML and their schemas.
- [`references/process.md`](references/process.md): check commands, hooks, branches, commits and review gates.
- [`references/product-rules.md`](references/product-rules.md): organization rules on wording, claims and what the product shows.

## Output

The report lists, per standard: the convention in a few words, the rung or the skip reason, the rule test names, and the baseline size. A check that raises a flag for a person to read never approves or blocks a claim by itself.
