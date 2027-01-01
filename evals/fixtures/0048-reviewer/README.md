# Reviewer case of intent 0048

An invented shop, a fake GitHub and a fake model. Nothing here is real. No
command of the case uses the network or reads a token of yours.

It serves rows V24, V25 and V26 of the proof document of intent 0048.

## You need

A Linux shell with bash, git 2.38 or newer, jq, flock, setsid and base64, and a gabo binary.

## Start the reviewer on one pull request

Use a new copy of the case for each pull request. Start at the root of a
checkout of gabo, with the build that you want to try:

```bash
B=$(mktemp -d)
go -C apps/cli build -ldflags "-X main.buildVersion=99.0.0" -o "$B/gabo" ./cmd/gabo
T=$(GABO="$B/gabo" sh evals/fixtures/0048-reviewer/setup.sh)
"$T/review" 1
"$T/show" 1
```

- `$T/review <pr>` starts the reviewer on the head of the pull request. Its last
  line starts with `VERDICT`.
- `$T/show <pr>` prints the state of the pull request, the statuses of its head,
  the comments and `model.log`.
- `$T/model.log` gets one line each time the reviewer calls the model. The fake
  model always answers "No blocking issues found.".
- `$T/run <command>` runs any command in the empty environment of the case.
- `$T/shop` is the checkout, `$T/origin.git` is the repository on the fake
  GitHub and `$T/github/calls.log` lists every call of the fake `gh`.

A line with `UNSUPPORTED` in `calls.log` means that the reviewer asked
something that the fake GitHub does not know. Then the case is not complete:
report it and do not judge the row.

## With gabo 0.32.2

Give the path of a gabo 0.32.2 binary. Get it before you start, because the
case has no network. Check it with `<path> version`.

```bash
T=$(GABO=/path/to/gabo-0.32.2 sh evals/fixtures/0048-reviewer/setup.sh)
"$T/review" 4
```

The setup installs the reviewer scripts of that same binary in the `HOME` of the
case. The scripts of your own user are not used.

## The pull requests

| pr | into | what it is |
|---|---|---|
| 1 | `dev` | a clean change of the `proof.md` of intent 0001 |
| 2 | `dev` | the intent branch of intent 0001; its close script `close-hours` exits 1 there |
| 3 | intent branch | a clean task of intent 0001 |
| 4 | `dev` | a change whose check `sh tools/test.sh` exits 1 |

The repository has `review.auto_merge: true`, so a clean pull request that no
rule holds is merged. `prs/<n>.sh` holds each change.

The case deletes nothing. Remove `$T` and `$B` yourself when you are done.
