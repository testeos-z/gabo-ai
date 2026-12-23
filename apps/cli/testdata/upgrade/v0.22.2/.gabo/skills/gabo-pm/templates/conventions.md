# Company conventions

Scaffold for `docs/product/CONVENTIONS.md`, the one file of company conventions (intent 0036 S5, decision D7). A change to it lands only through a documents PR that touches only `docs/product`, after the owner's approval (S6). A convention is never written to the instruction file; only a repeated `mistake` reaches it, by proposal.

Answer every fixed question before filling the file; an answer you do not have is never invented.

## Fixed questions

| id | question | answered in |
|---|---|---|
| Q1 | Which repeated pattern does the convention state, and at which level (company, or the scope it applies to)? | convention |
| Q2 | Which evidence shows the repeats (3 or more, across at least 2 distinct intents or people)? | evidence |
| Q3 | Is it `report-only` or `mandatory`, and did the owner approve it? | enforcement |

## File format

| id | convention | level | enforcement | evidence | date |
|---|---|---|---|---|---|
| `C001` | <the convention, one line> | <company, or the scope it applies to> | `report-only` | <intent or PR where the pattern was seen> | <YYYY-MM-DD> |

- `enforcement`: `report-only` (default: gabo reports a deviation and enforces nothing) or `mandatory` (set by the owner only, S8).
- `id` is `C` and three digits, never reused. A new convention starts `report-only`.
