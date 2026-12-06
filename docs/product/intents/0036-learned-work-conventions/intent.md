# Intent 0036 Learned work conventions

| field | value |
|---|---|
| intent id | 0036-learned-work-conventions |
| status | Done on 2026-12-05. All 14 tasks of #970 are closed (T1 to T14, #991 to #1004). The intent branch was poured into `dev` by PR #1024 (merge 48e69b2) after the sync PR #1023. S11 was probed live at wave close: `/gabo-status` in Claude Code and `/skill:gabo-status` in Pi both wrote `docs/product/intents/STATUS.md` (PR #1025). Codex and OpenCode are not covered in v1. |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| intent issue | [#970](https://github.com/testeos-z/gabo-ai/issues/970) |
| date | 2026-12-04 |

## Problem

Owner request, verbatim (Spanish): "quiero que gabo aprenda como trabaja la persona en su perfil o como trabaja la emrpesa para crear reglas de convenciones is ven seguido que se trabaja igual lo documente, por ejemplo tenemos reglas de que al terminar un intent se limpien las ramas y worktree y no lo an echo asi que e tenido que ir a mano limpiandolos porque ocupan mucho espacio".

Today gabo learns only part of this. The personalization learning layer (D22) keeps observations in the memory topic `user/preferences` and promotes them to the stable layer after about three repeats, but it covers personal preferences (tone, short answers), not how a person or a company works. Incidents and repeated mistakes (intent 0030, S17 and S18) turn a second occurrence of a mistake into a proposal for the instruction file's "## Repeated mistakes", but they cover mistakes, not habits that are simply the way the team works. Nothing observes that a person or the project keeps working the same way, and nothing writes such a habit down as a convention in the repository.

Two separate concerns sit inside the owner's request:

1. Learning conventions: a pattern that repeats, for one person or for the whole company or project, has no path from observation to a documented convention.
2. Compliance with a convention that already exists: the rule that worktrees and branches of a closed intent are cleaned up exists (gabo-cycle wave-close fallback sweep, intent 0033), yet the owner still cleaned worktrees and branches by hand after several intents (for example the session of 2026-12-03, "limpia todos los worktree locales"), because they take a lot of disk space. Nothing detects that a documented convention was not followed, or reports it.

## Who is affected

- The owner, who repeats the same corrections and manual cleanups across intents and wants gabo to remember how the team works.
- Each developer using gabo, whose own working habits are not captured beyond tone and language preferences.
- The company or project, whose conventions live only in the owner's head or in scattered notes instead of one durable, reviewable place.
- The assistant and the wave runner, which cannot tell whether a documented convention (such as cleanup at intent close) was actually followed.

How often: the pattern repeats every intent; the cleanup case was hit across several intents.

## Desired outcome

- Gabo observes repeated work patterns at two levels: the person's profile and the company or project.
- When a pattern repeats, gabo proposes it as a convention instead of staying silent.
- An accepted convention is documented in a durable, reviewable place that gabo and the team read from then on.
- No convention becomes a rule without the owner's approval.
- Gabo checks compliance with documented conventions and reports a deviation, for example worktrees or branches left after an intent closes, instead of the owner discovering it by hand.
- The owner can see every intent, its status, product card, agent, session and machine in one status table that the assistant keeps current (owner request of 2026-12-04, spec S10).
- The owner can invoke `gabo-status` in the Claude Code or Pi session to refresh that table on demand and see it, while the assistant still keeps it current by itself (owner request of 2026-12-04, spec S11).
- The cleanup case is visible as its own concern: a documented convention that exists but was not followed is detected and reported (or enforced, per the spec), separately from learning new conventions.

## Constraints

- Owner approval before a convention becomes a rule; gabo only proposes (D7 plan-change flow for anything that changes documents under `docs/product`; approval scale against `plan_change.*`).
- Personal observations stay in the global scope of the memory slot and company or project observations in the project scope (D22); no secrets or sensitive personal data are stored (R21).
- The instruction file (CLAUDE.md or equivalent) is a human-only path: gabo may propose a change to it through a proposal PR (intent 0030) but never edits it directly.
- Existing mechanisms are extended, not duplicated: the `user/preferences` learning layer (D22) and the repeated-mistakes path (intent 0030) already exist; the spec must say how this change relates to them.
- Clean up, never lose work: compliance checks report or enforce only what the ledger owns and what merged, as in intent 0033; they never delete unmerged or unsaved work.
- Product language only: no design, storage format or detection mechanism belongs in this intent.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Which product card holds this change? | answered (owner, 2026-12-04): the same card as intent 0034 (per-user configuration layers), #171 Runtime integrations |
| 2 | How many repeats make a pattern a convention proposal, and does the threshold differ between the person level and the company level? | answered (owner, 2026-12-04): person level 3 repeats (same as D22); company level 3 repeats across at least 2 distinct intents or people |
| 3 | Where are accepted conventions documented: `gabo.yaml`, a new `docs/product/CONVENTIONS.md`, or the instruction file (human-only path, so only by proposal PR)? Personal and company conventions may need different places. | answered (owner, 2026-12-04): personal conventions in `~/.config/gabo/config.yaml` plus memory, not the repository; company conventions in a new `docs/product/CONVENTIONS.md` through a documents PR; the instruction file stays for repeated mistakes only |
| 4 | What counts as an observed "work pattern" (what gabo watches), and how is a pattern told apart from a one-off or from a personal preference already covered by D22? | answered (owner, 2026-12-04): v1 watches observable actions only: branch naming, manual cleanups by the owner, merge order, repeated answers to the same question; tone and style stay under D22 preferences |
| 5 | How does this relate to the repeated-mistakes path (intent 0030) and to the `user/preferences` promotion: one flow with a kind, or separate flows? | answered (owner, 2026-12-04): one observation flow with a kind field (preference, convention, mistake); each kind keeps its own destination; one repeat counter |
| 6 | Who may approve a company-level convention when the owner is absent: always the owner, or does `plan_change.*` apply as for other plan changes? | answered (owner, 2026-12-04): a company convention always needs the owner; never `plan_change.*` or the plan reviewer; it stays pending while the owner is absent |
| 7 | When a documented convention was not followed (leftover worktrees and branches after an intent closes), should gabo only report it, ask the owner, or enforce it? What is the first compliance check in scope? | answered (owner, 2026-12-04): report by default; the first check at intent close lists leftover worktrees and branches; merged ones are removed (the intent 0033 rule already exists), unmerged ones are only reported; a new convention is report-only until the owner makes it mandatory |
| 8 | How is a convention retired or changed when the team stops working that way? | answered (owner, 2026-12-04): after 3 observations of the opposite pattern gabo proposes retiring or changing the convention to the owner; it is retired only with the owner's approval |

## Links

| kind | reference |
|---|---|
| intent issue | [#970](https://github.com/testeos-z/gabo-ai/issues/970) |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) (same card as intent 0034) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) (Accepted by the owner on 2026-12-04) |
| related intent | [0030-agent-evals-when-skills-change](../0030-agent-evals-when-skills-change/intent.md) (incident lessons, repeated mistakes, S17 and S18) |
| related intent | [0033-coder-worktree-cleanup-after-merge](../0033-coder-worktree-cleanup-after-merge/intent.md) (the cleanup rule whose compliance this intent checks) |
| related intent | [0034-per-user-configuration-layers](../0034-per-user-configuration-layers/intent.md) (personal and team layers) |
| status table | spec S10: intent status table (assumed `docs/product/intents/STATUS.md`), owner-approved 2026-12-04 |
| status command | spec S11: `gabo-status` skill for Claude Code and Pi (Codex and OpenCode: open question 11 of the spec), owner-approved 2026-12-04 |
| related decision | TRD D22 (personalization learning layer) |
