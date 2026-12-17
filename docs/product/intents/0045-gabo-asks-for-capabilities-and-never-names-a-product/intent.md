# Intent 0045 gabo asks for capabilities and never names a product

| field | value |
|---|---|
| intent id | 0045-gabo-asks-for-capabilities-and-never-names-a-product |
| status | Specified: spec accepted by the owner 2026-12-17 ("aprobado", spec section 7) |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (closed, as for intents 0040 to 0043) |
| intent issue | [#1396](https://github.com/testeos-z/gabo-ai/issues/1396) |
| date | 2026-12-17 |

## Problem

When a user runs `gabo init` on Pi, gabo tells them to install a specific third-party product and the full framework around it. gabo should ask for what it needs (subagents, memory), not promote a product. The owner uses a stack that happens to provide both, but the product is not gabo's to recommend. The evidence is the owner's statement; gabo-pm re-read the repository on `origin/dev` 2026-12-17 (facts below).

| id | statement |
|---|---|
| L1 | "gabo no debe hacer mencion a gentle ai" (English: "gabo must not mention Gentle AI.") (owner, 2026-12-17) |
| L2 | "cuanod usas gabo init te pide usar gentle cuadno usas Pi" (English: "when you use gabo init it asks you to use Gentle when you use Pi.") (owner, 2026-12-17; spelling as written) |
| L3 | "eso no debe pasar el debe pedirte que tengas cosas cokmo sub agetnes y y memoria casualidad el stck de gentle los tiwene los dos y yo lo uso pero la idea eno es promovrlo directamente" (English: "that must not happen; it must ask you to have things like subagents and memory; by chance the Gentle stack has both and I use it, but the idea is not to promote it directly.") (owner, 2026-12-17; spelling as written) |

Facts on `origin/dev` (verified 2026-12-17):

1. `apps/cli/internal/engineconfig/pi.go` `SubagentRefusal` recommends one Pi package by name with install commands, and "the full" framework of the same vendor with its URL and an install command. The same text is the quoted block of the `gabo-runtime-pi` skill (Prerequisite step 4) and is printed by the Pi hook mode and the `engine integration:` report of `gabo init`.
2. Detection recognizes only that one package (`namesGentlePi`) and, once `pi list` ran, its launcher on PATH (`GentleShellOnPath` in `apps/cli/cmd/gabo/factories.go`). A different package that provides subagents is called "acceptable" in the text, but `gabo init` cannot recognize it.
3. `gabo init` in `mode: auto` with `pi` writes `.pi/gentle-ai/runtime-guardrails.json` and its report and `gabo check` line explain it with the package name.
4. The product is also named in the README (Pi row, compatibility table, "Pi needs a subagent package"), `docs/compatibility.md`, `docs/setup-prompt.md`, `packages/pi/README.md`, the skills `gabo-runtime-pi`, `gabo-setup`, `gabo-assistant`, `gabo-reviewer-notes`, `gabo-runtime-opencode`, `gabo-contract-methodology`, the methodology adapter skill `gabo-methodology-gentle-ai` and [intent 0027](../0027-coders-follow-gentle-ai-odd-and-rdd/intent.md). A case-insensitive search finds 626 matching lines in about 140 files, 43 of them under `docs/product/intents`.

## Who is affected

- Anyone who runs `gabo init` or `gabo check` on Pi, and every reader of the README and `docs/compatibility.md` (users, prospects, the company). Every first setup on Pi sees the refusal when no subagent package is found.
- Users who already run the named package on Pi: they must keep working unchanged (compatibility, spec S4).
- The company: README and compatibility text leave the company, so management reviews it before release.

## Desired outcome

- No text gabo prints, writes into a user's repository, or publishes as user-facing documentation names or promotes a third-party product; it states the capabilities gabo needs (subagents, memory) and what each is for.
- A user whose Pi already has any package that gives subagents is not told to install another one.
- Users of the package that is recognized today see no change in behavior.

## Constraints

- English artifacts; owner questions in Spanish (spec section 6).
- `README.md` and `docs/compatibility.md` leave the company: management reviews them before they ship (organization rule).
- `.github`, `AGENTS.md`, `CLAUDE.md`, `gabo.yaml` and the engine directories (`.claude`, `.opencode`, `.pi`, `.codex`) are human-only paths: this intent does not touch them; their copies are merged by the owner.
- Skills are measured: each skill change carries the eval before and after ([0040/S2](../0040-profile-workers-human-like-review-and-measured-skills/spec.md)).
- Breaking change: the package recognized today must stay recognized (spec S4).

## Open questions

| # | question | status |
|---|---|---|
| 1 | Does the methodology adapter (`gabo-methodology-gentle-ai`, `gabo.yaml` `methodology`) and intent 0027 change? | answered in spec section 6, question 1: owner accepted the recommendation ("aprobado", 2026-12-17) |
| 2 | Do historical documents (past intents, release notes, archive, evals) change? | answered in spec section 6, question 2: owner accepted the recommendation ("aprobado", 2026-12-17) |
| 3 | How does `gabo init` recognize a subagent package it does not know? | answered in spec section 6, question 3: owner accepted the recommendation ("aprobado", 2026-12-17) |
| 4 | What happens to identifiers that only exist because a third party defines them (a config path, environment variables, a launcher name, tested versions)? | answered in spec section 6, question 4: owner accepted the recommendation ("aprobado", 2026-12-17) |
| 5 | Is memory required or recommended on Pi? | answered in spec section 6, question 5: owner accepted the recommendation ("aprobado", 2026-12-17) |

## Links

| kind | reference |
|---|---|
| product card | [#171](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| related intent | [0016](../0016-gabo-init-pi-subagent-package-check-and-reviewer-content-check/intent.md) (the package check) |
| related intent | [0023](../0023-unattended-pi-waves-and-flow-hygiene/intent.md) (the guardrails file) |
| related intent | [0027](../0027-coders-follow-gentle-ai-odd-and-rdd/intent.md) (methodology adapter, open question 1) |
