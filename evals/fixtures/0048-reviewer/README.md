# Reviewer case of intent 0048

Two invented repositories, a copy of this one, a fake GitHub and a fake model.
Nothing of the two invented ones is real. No command of the case uses the
network or reads a token of yours.

It serves rows V24 to V26 and V28 to V30 of the proof document of intent 0048.

## You need

A Linux shell with bash, git 2.38 or newer, jq, flock, setsid, base64, sed, awk,
tar and Go, and a gabo binary. Go must be as new as the `go` line of
`apps/cli/go.mod` asks (now 1.27); `setup.sh` stops if it is older. The Go modules of gabo must already be in your
module cache: `go -C apps/cli mod download`. `setup.sh` checks this and stops if
one is missing.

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
  model always answers "No blocking issues found.". When the prompt has a
  product QA contract, it adds a `[qa]` line with `pass` for each command that
  the reviewer ran with exit 0.
- `$T/run <command>` runs any command in the empty environment of the case.
- `$T/shop` is the checkout, `$T/origin.git` is the repository on the fake
  GitHub (`$T/stall` and `$T/gabo` are the checkouts for pull requests 8 and 9)
  and `$T/github/calls.log` lists every call of the fake `gh`.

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
| 5 | `dev` | the intent branch of intent 0002: its close script `close-day` exits 1, and it changes the row of `proof.md` to `close-name` |
| 6 | `dev` | a clean intent 0003, whose `proof.md` has close rows |
| 7 | `dev` | a clean intent 0004, whose `proof.md` has no close row |
| 8 | `dev` | in `example/stall`, which has `review.product_qa`: a change in `src/`; its contract is on issue 21 |
| 9 | `dev` | in `example/gabo`, a copy of this repository without the key: a comment in product code; its contract is on issue 22 |

The first repository has `review.auto_merge: true`, so a clean pull request that no
rule holds is merged. `prs/<n>.sh` holds each change.

Its profile `signs` runs `sh tools/readme.sh` when `docs/README.md` changes, so
pull request 7 runs only that check. Each other pull request has a path with no
profile and runs the full list. The review plan section of the comment says so.

## Pull requests 8 and 9

Pull request 8 needs a build that knows `review.product_qa` (task T8 of intent
0048). An older build, such as gabo 0.32.2, says `not applicable` there and
runs no contract line.

For pull request 8, `$T/show 8` also prints `bun.log`. The fake `bun` knows only
`bun run cli`. Each line in that file is one command that ran.

The copy for pull request 9 has the committed files of your checkout and a
short `gabo.yaml`, because the checks of this repository are too slow here. Run
it two times, with a new copy of the case each time: one with gabo 0.32.2 and
one with the new build, and compare the product QA part of the two comments.

The case deletes nothing. Remove `$T` and `$B` yourself when you are done.
