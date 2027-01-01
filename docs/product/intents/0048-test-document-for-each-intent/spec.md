# Spec 0048 Test document for each intent

| field | value |
|---|---|
| intent | [0048-test-document-for-each-intent](intent.md) |
| status | Accepted |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-30 |

In short: each intent gets a `proof.md` that says how its spec is demonstrated. The owner approves it with the plan. Its checks run on each pull request through the review profiles that already exist. When the intent is finished, an agent uses the real product by following the document, and the owner decides on the result.

Intent [0049](../0049-independent-product-test-for-each-intent/spec.md) amended this spec before any of it was built (its task T24). Each change carries the mark "Amended". The rule is stated there in full; here it says only what changes in this spec.

## Current behavior this spec builds on

Scripts are in `apps/cli/internal/skills/gabo-reviewer/scripts/`.

| fact | evidence |
|---|---|
| Profiles map changed paths to checks. Script checks live in `.gabo/review/checks/`, are read from the PR's base, and need a human merge. | 0046 S1 to S5, S9, S13; `review-head.sh:363-379` |
| `gabo check` already warns when `review.profiles` is not set, and `gabo-setup` already proposes profiles. It does not look for type check, lint or build commands the project already has. | 0047 S25; `gabo-setup/references/review-profiles.md` |
| The model reads the code even when a check failed. Only a missing `REVIEW.md` stops it. | `review-head.sh`, review section; 0046 S7 |
| Product QA builds gabo's own CLI and runs only `gabo ...` commands, so it cannot work in another project whatever the path list says. | `review-head.sh`, product QA section; 0027 S11 |
| `gabo-review-e2e` says that the reviewer drives a browser, but the model review may run nothing except four git commands. So no browser step can run during a review. | `gabo-review-e2e/SKILL.md`; 0046 S18 |
| A clean, proven intent pull request merges by itself into the integration branch. One that changes `.gabo/review/` always waits for a person. | 0032 S5; `merge-head.sh` |
| `gabo check` looks only at `intent.md`, `spec.md` and `plan.md`. | `internal/slices/check/intents.go` |

## 1. Requirements

"Close row" means a row of `proof.md` whose `when` is `close`. "Final run" means the steps of S9. "Promised behavior", "product test" and "third agent" mean the same as in [0049](../0049-independent-product-test-for-each-intent/spec.md), section 1.

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | Each new intent shall have a `proof.md` in its folder, written from a `gabo-pm` template with one table: `id`, `requirement`, `kind`, `tool`, `services`, `steps`, `should see`, `who`, `when`, `check` (values in section 2). It names requirements by id and does not copy their text. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S7): the columns `tool` and `services`. | Given the template Then it has that table, the three questions of section 2 and one example row for each kind. | Template test in the skills package |
| S2 | When an intent folder has a `proof.md`, `gabo check` shall fail if a live requirement has no row, a row names an unknown requirement, a value is not allowed, or a `script` row has no check. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S5, S6, S10): it shall also fail if a promised behavior has no product test, a requirement has no `agent` close row, the hash of a row is not the hash of the accepted text, or a row lacks the tool or the comparison that section 2 asks for. A requirement with an approved `internal` mark needs only a `code` row. A `context` row names an earlier journey, not a requirement of this spec. **Proposed (auto)** (question 13): a document with an approved `exempt` line, whose rows all meet section 2, needs no product test and no `agent` close row. **Proposed (auto)** (question 15): a `proven` line (section 2) counts as the product test of its behaviors; `gabo check` shall fail when it names a behavior or a row that does not exist. | Given a spec with S1 and S2 and tests only for S1 Then one line `✗ <path>: S2 has no test` prints and the exit code is 1; Given a complete document Then nothing new prints; Given a requirement with only a `script` row, a behavior whose text changed after its row was approved, or a row without its comparison Then one `✗` line names the requirement, the behavior (such as `S2.1`) or the row, and the exit code is 1. | Go unit tests of the `check` slice, one per case |
| S3 | When the owner has accepted the spec, `gabo-pm` shall write `proof.md` before the plan is written. The owner approves it together with the plan, and the wave shall not start before a person has merged both. | Given an accepted spec, no `proof.md` and no `plan.md` Then `gabo check --pre-write` refuses the new `plan.md` and names `proof.md` as the next step; Given `proof.md` not on the integration branch Then the wave of an intent planned this way does not start. | Go tests of the pre-write mode; text tests of the `gabo-pm`, `gabo-dev-lead` and wave start skills |
| S4 | If `gabo-pm` cannot write steps and an expected result for a requirement, or the requirement has no limit, then it shall return the requirement to the owner with a proposed limit: the closed list of cases covered and what stays outside. No plan starts until the owner accepts the changed text. `gabo-pm` shall ask the same question of each requirement before it presents a spec. | Given a spec that says "find every secret" Then the answer is a question that names that requirement and proposes a list of forms, and no `proof.md` row pretends to cover it. | Skill eval case under `evals/skills/gabo-pm/` with that fixture; skill text test |
| S5 | An intent without `proof.md` shall behave as today in `gabo check`, in review and at the pour. The only change is that a new plan asks for the document (S3). | Given a project with existing intents and no `proof.md` Then `gabo check` prints the same lines and exit code as before, and a clean intent pull request still merges by itself. | Existing `check` and reviewer script tests pass unchanged |
| S6 | Before it names a new script, `gabo-pm` shall list the existing ones with `gabo reviewer checks list`, reuse one that fits, and mark each script `reused` or `new`. The catalog shall gain two bases: `temp-project-command` (runs a command in a temporary project and compares exit code and output) and `api-smoke` (starts a server, calls it, compares the answer, stops it). Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S10): `api-smoke` stops without a pass when its port already answers, and `temp-project-command` compares as `exact` or `partial`, as its row declares, and ignores the path of the temporary folder. **Proposed (auto)** (question 14): a row with a `new` script is approved with the plan. The pull request of the script shows one run with a wrong expected result, which fails, before a person merges it. Until that merge the row does not count. | Given a project script that fits Then the row names it as `reused`; Given `gabo reviewer checks list` Then five bases print; Given either new base on a passing and a failing fixture Then it exits 0 and non-zero, and leaves no process or folder behind; Given a port that already answers Then `api-smoke` exits non-zero and says so; Given outputs that differ only in the temporary folder Then `exact` passes. | Skill text test; script tests of both bases |
| S7 | A change to `proof.md` shall need a person to merge it, whatever `review.human_only_paths` says. During a wave it travels in its own pull request into the integration branch, only the tasks it affects stop, and the final run waits for it. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S3): while the owner is absent, a pull request that only adds rows for accepted text may merge without a person, when each row is done by an agent or with a script already merged, and the third agent answered `AGREE` on that head. An edited or deleted row, an `internal` mark, an `exempt` line, a new script or a change of the spec still waits for a person. | Given a pull request that edits a row of a `proof.md` Then the reviewer does not merge it; Given one that edits code and `proof.md` Then its checks come from the base copy; Given one that only adds such rows, with the owner absent and the `AGREE` Then it can merge, and without the `AGREE` it waits. | Tests of `merge-head.sh`; skill text test. Amended (owner 2027-01-01, plan question 1): no write lock for this file |
| S8 | `gabo reviewer plan --intent <NNNN-slug>` shall read `proof.md` at the base commit and print each scripted row with the profile or `review.checks` entry that runs it. It exits 1 when a `pr` row is in neither, or when a script does not exist. The wave start shall run it and not start on exit 1, except for a `close` script marked `new`. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S6, S8): it shall also print the earlier journeys that the intent can affect, or `impact: unknown` when the project declares no `review.impact`, and each command that the plan skips, with its reason. Neither changes the exit code. | Given a type check row (`pr`) that no profile lists Then the row prints as `not configured`, the exit code is 1 and the wave does not start; Given a project without `review.impact` Then `impact: unknown` prints; Given a skipped command Then it prints with its reason. | Go use-case tests with fakes; wave start text test |
| S9 | When every task of an intent with close rows is merged and the branch is synced (0032 S9), the assistant shall launch one agent with a fresh context that follows the `agent` close rows on a build of the intent branch. It uses the product as a person would, in a temporary project or an isolated browser, with invented data. It gets `proof.md` and the user docs, and no coder report. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S6, S7, S11): it also does the `context` rows, and uses the tool that each row declares, not only a browser. Nobody tells it about a planted or known fault. It starts with a clean environment and a temporary home that holds only the login of its engine. A tool that is missing, a row that needs another credential, or an engine that cannot start this way gives `not run` with the reason. | Given a close row for a command and one for a screen Then the record has one line per row, `pass`, `fail` or `not run: <reason>`, with what was done and seen; Given a `pass` with no evidence Then it counts as `not run`; Given a token in the parent environment Then the agent does not have it, and its home holds only the login of its engine; Given a row whose tool is not installed Then it reads `not run: <tool> not available`. | Skill eval case with a fixture product that has one planted fault; text test |
| S10 | The final run record shall name the commit where each row was tried. It is saved in the wave trace and posted on the intent pull request when that opens. A `fail` or `not run` row shall stop the pour until it is fixed or the owner waives that row in writing. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S12): after a new commit on the intent branch, only the rows that it can affect run again, and each other row keeps its result and its commit. With `unknown` impact, all of them run again. At the limit of repetitions of the plan nothing more runs, and the owner decides. | Given one failed row and no waiver Then no intent pull request is opened, and the result goes to the wave report; Given a fix Then each `agent` close row that it can affect runs again on the new commit, and each other one shows its earlier commit; Given the limit of the plan Then nothing more runs and one question goes to the owner. | Text tests of the landing rules; check on the first intent that uses it |
| S11 | On an intent pull request, the reviewer shall also run every scripted close row, with scripts from the integration branch. One that fails or is missing there shall fail the review. | Given a close script that exits 1 Then `reviewer/tests` is `failure` and nothing merges; Given a task pull request Then no close script runs. | Reviewer script tests with an intent pull request fixture |
| S12 | When an intent has close rows, the reviewer shall not merge its intent pull request. The owner gets a summary plus the `owner` rows as questions, and merges or approves the merge. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S3, S13): the summary has one line for each promised behavior and each `context` row, with its tests, its evidence and its result, or `unknown` with the reason. It also lists the rows approved without the owner, and the version of `proof.md` and of each script. Each evidence reference opens from it. | Given a clean intent pull request with close rows Then the reviewer reports `Needs human merge: final run`; Given no close row Then it merges as today; Given a behavior whose rows did not run Then the summary shows `unknown: <reason>`; Given a row that the third agent approved Then the summary lists it as approved without the owner. | Tests of `merge-head.sh`; text test of the wave close |
| S13 | When a planned check fails, the reviewer shall not start product QA or the model review. The verdict is blocking and the comment says `code read: not run: checks failed`. | Given a failing check Then the engine is not called and the failed check is shown; Given all checks pass Then the model review runs as today. | Reviewer script test with a stub engine that records its calls |
| S14 | `gabo.yaml` shall accept an optional `review.product_qa` with `paths`, `exclude`, `build` (one check entry) and `program` (the words a contract command must start with). Without it, this repository behaves as today, and a project without gabo's CLI source reads `not configured`. | Given `paths: [src/**]`, a build and `program: bun run cli` Then a change in `src/` runs the contract lines that start with `bun run cli` and no others; Given no key in this repository Then the comment is the same as before. | Go config tests; reviewer script tests, with the existing ones unchanged |
| S15 | `gabo-setup` shall also read the project's own commands (type check, lint, build, test) and show those missing from the review checks as `new` in its profile proposal. The wave start shall show the "review.profiles is not set" warning: as a question in manual mode, as a line of the wave report in auto mode. | Given a project with a type check command that is not in `review.checks` Then the proposal lists it as `new`, and nothing is written before the owner accepts. | `gabo-setup` skill eval with a fixture project; wave start text test |
| S16 | The wave report shall give the final run's rows, time and cost (or `unknown`), the number of code reads and how many were re-reads. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S3, S13): it also gives the rows approved without the owner, the `context` rows, the `unknown` results and the versions, as the summary of S12 does. The user docs shall describe `proof.md`, the final run and each new key and option. | Given a finished wave Then those values print, and none is an estimate. | Wave report script test; docs tests |

## 2. Design

**The document.** Three questions choose the tests: who uses this and how; what would be serious if it failed (that always gets its own row); is there already a script for it. Allowed values:

| column | values |
|---|---|
| `id` | `V1`, `V2`... |
| `requirement` | one or more of: a behavior, `S2.1@3f9a1c2b`; a requirement, `S2@91be07d2`, for what its text says outside its criteria (it does not count as the product test of a behavior); or `context: <NNNN>/S<n>`, or `context:` and a link to the user docs, for an earlier journey |
| `kind` | `command` (run it in a temporary project), `screen` (open it in a browser, or in the tool of the row, and walk through it), `api` (start it and call it), `document` (read it, check its links), `code` (internal; automated tests prove it) |
| `tool` | `terminal`, `browser`, or a name declared in `review.tools`; `—` only for a row that is not a product test |
| `services` | names declared in `review.services`; `—` when it needs none. A service starts only when its row runs |
| `steps`, `should see` | what a person does; what they see when it works |
| `who` | `script`, `agent`, `owner` (only for what a script cannot judge: is it clear, is it comfortable) |
| `when` | `pr` (scripts that can pass on every pull request), `close` (needs the finished product; every `agent` and `owner` row) |
| `check` | `script: <name> [args] (reused)` or `(new)`, or a configured command; `—` for `agent` and `owner`. In a `command` row with a `script:`, the first argument is the comparison, `exact` or `partial` |

Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S5, S6, S7, S10): the forms of `requirement`, the columns `tool` and `services`, and the comparison.

- **Behavior.** `S2.1` is the first Given/Then of S2. Each `Given` starts one; criteria with no `Given` are one behavior.
- **Hash.** The first eight characters of the SHA-256 of the accepted text, with each run of spaces as one: that Given/Then for a behavior, the `requirement` cell for a requirement. When it is missing or old, `gabo check` names the id and prints the current one. A person or the author reads the row again before writing it.
- **Internal.** A requirement that no user can see gets one line under the table, `internal: S4, <reason>`. The owner approves it with the document.
- **Exempt.** **Proposed (auto)** (question 13): an intent that changes only documentation gets one line under the table, `exempt: documentation only`. The owner approves it with the document. Its rows are `document`, `script` and `pr`, so it has no close row: no final run, and it merges as today (S12).
- **Proven in another intent.** **Proposed (auto)** (question 15): when a later intent builds a behavior, one line under the table names the rows that prove it, `proven: S2.3, 0049/P2`, with one or more behaviors and one or more rows. The owner approves it with the document. The final run of this intent does not do those rows, and the summary of S12 lists them as `proven in 0049`, not as passed.
- **Project keys.** `review.tools`, `review.services`, `review.impact` and `review.test_count` are in [TRD 9.3](../../TRD.md#93-configuration-shapes). All are optional. gabo counts the tests that ran with `review.test_count`; a row whose tool gives no count is `not run` (0049 S8).

Example: `| V1 | S2.1@3f9a1c2b | command | terminal | — | In a new project, delete the config and run the check | One line that names the missing file, exit 1 | script | pr | script: missing-config exact (new) |`

**The path.** Accepted spec → `proof.md` → plan → approval of both → scripts and profiles, merged by a person → wave → sync → final run → intent pull request → owner. The main session writes the scripts because the human-only lock judges a coder's write to `.gabo/review/`. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S2): a session that wrote code of the intent writes no product script; then a fresh `gabo-pm` session does it. A `new` close script may be finished during the wave, but it must be on the integration branch before the pour, so the intent pull request does not carry the tests that judge it.

**Fixed and judged parts.** Fixed: S2, S8, S11 and the merge hold of S12. Judged: the choice of tests (the owner approves it), the final run (an agent, with evidence) and the `owner` rows. The record of S10 is an agent's word; the scripted close rows and the owner's look are the control on it.

**What the final run keeps.** For each row: what was run or opened, the exit code or text seen, and the result, plus the output fields of 0040 S19. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S13): the text seen always goes in the summary, and a screenshot is attached only when the adapter of the repository host can do it. Evidence with a credential or personal data is not published, and its row says why.

**Cost.** Nothing here was measured yet; S16 measures it.

| | adds | saves |
|---|---|---|
| Each intent | one document to write and read | rounds on requirements with no limit (6 in the worst task seen) |
| Each pull request | the checks its rows ask for, such as a type check | one model read each time a check fails (on average about 1.1 USD and 1.6 minutes in the evidence wave) |
| Close | one agent run, the close scripts and the owner's look | faults that today are found after the pour |
| Documentation intent | a few `document` rows, usually with `markdown-links` | no close row, so no final run and the same automatic merge as today |

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | Where the tests live | a section of the spec / a separate file | `proof.md`. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) question 8): its one name | question 1 |
| D2 | Who writes it | `gabo-pm` / `gabo-dev-lead` / the coder | `gabo-pm`; the coder's done contract (0027 S12) stays | question 2 |
| D3 | How it reaches the reviewer | read on every pull request / wired into profiles and checked by S8 | Profiles; the reviewer reads the document only on the intent pull request | question 6 |
| D4 | Intents without it | fail / warn / nothing | Nothing | question 5 |
| D5 | How it is protected | the project's own list / built in | Built in, like `.gabo/review/` | A person merges every test change. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S3): except the added rows of S7 |
| D6 | Where a person-like check runs | in each review / once at close | Once at close | `gabo-review-e2e` moves to the final run, where it can really run |
| D7 | Who merges a finished intent | always automatic / always the owner / the owner only when there are close rows | The owner only when there are close rows | question 8 |
| D8 | Product QA in other projects | paths only / paths, build and program / gabo only | Paths, build and program | question 9 |

**Out of scope.** An environment identical to production; installing a browser; real accounts; visual comparison of images; scripts that gabo chooses or activates by itself; tests for intents that are already closed; the memory of earlier review rounds (question 10); any change to the 4-round cap.

## 3. UX and app flow (optional)

Not applicable: no graphical surface. Command output and comments are in S2, S8, S12 and S13.

## 4. DB migration steps (optional)

Not applicable: no stored data changes. `gabo.yaml` gains one optional key. Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S6, S7, S8): and the four optional keys of section 2.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| 0032 S5, S7, D4: a clean intent pull request merges by itself | S12 makes the owner merge it when there are close rows | Proposed: amend 0032 for that case only (question 8) |
| 0046 S7 ("the model review shall always run") and 0027 S14 (a read on every pushed head) | S13 skips it when a check fails | Proposed: amend both; the merge still needs passing checks and a complete read |
| 0046 S17: only `review.checks`, `review.profiles` and their scripts run | S11 adds scripts named in `proof.md` | Proposed: amend 0046 S17; the owner approved those rows, so they are still the user's tests |
| 0046 L8, D9: gabo is not centred on being a QA, and has no test-writer agent | An agent now proposes tests and does a final run | Proposed: narrow D9. Nothing counts without the owner's approval, except the added rows of S7 while he is absent (Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S3)), and there is still no production-like environment |
| 0046 S18: the model review runs nothing | The final run uses the product | No conflict: it is another agent, outside the review. S18 stays |
| 0040 S12 (built in 0041): a browser check in the review of a task | It cannot run there today because of 0046 S18 | Proposed: it runs in the final run (D6) |
| 0027 S11: product QA only knows gabo | S14 | Extended; no change for gabo itself |
| TRD T3 (list of planning documents) and D7 (a plan change touches only `docs/product` and tasks) | `proof.md` is new; a test change may also touch `.gabo/review/` and `gabo.yaml` | Proposed: amend the TRD, with its own pull request type that a person always merges |

## 6. Open questions

All answers are proposals for one-pass acceptance.

| # | question | status |
|---|---|---|
| 1 | Name, place and columns of the document? | **Proposed (auto)**: `proof.md` in the intent folder, eight columns (S1, D1). Amended (owner 2026-12-31, intent [0049](../0049-independent-product-test-for-each-intent/spec.md) S7, question 8): this name, and ten columns. Reason: it answers L3 and keeps the spec short. Tradeoff: one more document to approve. |
| 2 | Who writes it, when, and who approves? | **Proposed (auto)**: `gabo-pm`, after the spec and before the plan; the owner approves it with the plan (S3, D2). Reason: the one who builds does not choose the tests. Tradeoff: the plan waits for it. |
| 3 | What happens when it must change during a wave? | **Proposed (auto)**: only the affected tasks stop, and the owner merges the change (S7). Reason: gabo's operating rule 2. Tradeoff: the direction heard before L5 said that the whole wave stops; this is less strict. |
| 4 | How is a requirement without a limit caught? | **Proposed (auto)**: it returns to the owner with a proposed closed list (S4). Reason: a missed form cost 6 rounds. Tradeoff: a rare form outside the list is accepted as not covered, and is written down. |
| 5 | Does `gabo check` force old intents to have it? | **Proposed (auto)**: no; only a new plan asks for it (S5, D4). Reason: no break. Tradeoff: old intents stay without tests. |
| 6 | How do the tests reach each pull request? | **Proposed (auto)**: through profiles, reusing scripts first, with two new bases (S6, S8, D3). Reason: it uses what 0046 built. Tradeoff: a person merges each new script or profile. |
| 7 | Does a failed check stop the model read? | **Proposed (auto)**: yes (S13). Reason: today it reads anyway and pays for code that must change. Tradeoff: code findings arrive one round later, and that round counts toward the 4. |
| 8 | Who merges a finished intent? Step 11 asks for the owner; 0032 S5 merges by itself. | **Proposed (auto)**: the owner when there are close rows; automatic when there are none (S12, D7). Reason: only he can judge clear and comfortable. Tradeoff: in auto mode a finished intent waits for him. |
| 9 | Product QA in other projects? | **Proposed (auto)**: configurable paths, build and program (S14, D8). Reason: paths alone would not work. Tradeoff: one more optional key in `gabo.yaml`. |
| 10 | Is the reviewer's memory of earlier rounds (step 7) part of this intent? | **Proposed (auto)**: no, its own intent next. Reason: it changes the merge guard, needs its own tests, and nothing here depends on it. S4 and S13 already remove part of the re-reads, so its value can be measured. Tradeoff: re-reads still start from zero until then. Its base: the reviewer takes its earlier findings only from its own signed comments, says for each one if it is fixed, reads the new commits, and always does one complete read of the final head before the merge, so a pull request cannot hide a defect. A rare case blocks when it breaks a requirement inside its limit, leaks data or breaks a policy; otherwise it is written down for the owner. |
| 11 | What is missing at setup? | **Proposed (auto)**: only finding the project's own commands and showing the warning at the wave start (S15), because the profile proposal already exists. Tradeoff: the wave start may ask one more question. |
| 12 | Does this intent get its own `proof.md`? | **Proposed (auto)**: yes, written by hand after the acceptance, as the first example. Reason: it tries the format before the code exists. Tradeoff: `gabo check` cannot validate it until S2 is built. |
| 13 | Does a documentation intent still close with no final run? [0049](../0049-independent-product-test-for-each-intent/spec.md) S5 asks for an `agent` close row for each requirement that a user can see. The cost table above and S12 count on an intent with no close row. | **Proposed (auto)** (2027-01-01; the owner decides it when he merges this change): yes, as an exemption that he approves with the document, as 0049 S5 allows (S2, section 2). Reason: a small documentation intent stays light, as the intent asks. Tradeoff: nobody uses the changed documents before the merge. |
| 14 | When is a row with a `new` script approved? The owner approves the document before the script exists (S3), and [0049](../0049-independent-product-test-for-each-intent/spec.md) S8 asks for one failed run with a wrong expected result before the approval. | **Proposed (auto)** (2027-01-01; the owner decides it when he merges this change): he approves the row with the plan, and the pull request of the script shows the failed run before a person merges it (S6). Reason: the script does not exist when the plan is approved. Tradeoff: two approvals for one row. |
| 15 | How does this document say that a later intent proves a behavior? Tasks of 0049 build S2.3 and others, so no row here can try them, and S2 would refuse this document. | **Proposed (auto)** (2027-01-01; the owner decides it when he merges this change): a `proven` line that names the rows of the other intent (S2, section 2). Reason: one row in one place, tried by the intent that builds it. Tradeoff: this intent closes with those behaviors not tried yet, and the summary says so. |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| Dimas | 2026-12-30 | Accepted with its proposals (review page) |
| Dimas (owner) | 2027-01-01 | Accepts the amendments of intent 0049 (T24, #1693) and questions 13 to 15, and that `proof.md` has no write lock (plan question 1). In the main session, to the question whether he approved the amendment and the plan, he answered "si apruebo". Recorded by the assistant from that explicit answer. |