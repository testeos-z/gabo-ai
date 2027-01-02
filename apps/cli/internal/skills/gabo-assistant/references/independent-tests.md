# Independent Product Tests (intent 0049 S2 to S4, S8)

## Missing product row

For an intent that has `proof.md` (an intent without one keeps today's rules), at the intent close and before the final run, list each promised behavior of the accepted spec that has no product row in `proof.md` (by id, for example S3.2). For each one, start a fresh `gabo-pm` session with the row id, the accepted spec and the user docs. Never start it in a session that wrote code of this intent, and give it no diff and no coder report. Allow at most 2 attempts for each behavior; after the second, the behavior waits for the owner.

## Approval when the owner is absent

Send the row's pull request to a fresh `gabo-plan-reviewer` with exactly `PRODUCT-ROW PR #<n>` and the row ids. On `AGREE` for the pull request's head SHA the row counts, and the close summary lists it as approved without the owner, with `gabo-plan-reviewer` as the third agent and its evidence. Any other reply: the row does not count. With the owner present, debate the row with him and start no reviewer.

## Author input

Before any approval, read the row's `## Author input` section in its pull request. The `author session:` line must name a session that wrote no code of this intent, and the `author input:` line must name the accepted spec and the user docs at one commit. A missing or doubtful record waits.

## Script rows

A new script row counts only after one run of its script with a wrong expected result has failed, recorded in its pull request. A script that also passes waits for the owner; only the script that failed in that run is approved. A row whose script is new (`(new)` in its proof row) is approved by the owner, never by the third agent, and the assistant does not approve it either; a row that reuses a merged script (`(reused)`) may be approved by the third agent.

## Close summary

List each row approved without the owner, with its id, the reviewer and the evidence. For each row that waits for the owner, write one question: name the row (for example V4 or S3.2), quote the accepted text exactly, and say what the test expects. A disagreement that the text does not settle is one question to the owner; only that behavior waits, and the other rows go on.