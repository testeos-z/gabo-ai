# Spec 0037 Release 0.7.0 and discoverability

| field | value |
|---|---|
| intent | [0037-release-0-7-0-and-discoverability](intent.md) |
| status | Draft |
| owner | gabo-pm |
| contributors | — |
| date | 2026-12-05 |

## 1. Requirements

| id | requirement | acceptance criteria | verification |
|---|---|---|---|
| S1 | When a first-time reader opens the repository, the README shall explain what gabo is, how to install it and the first steps in a scannable order, and link the matrix, changelog and docs. | Given the README When read top to bottom Then it holds a one-paragraph pitch, install (go and curl), a quickstart, the demo, the engine matrix link and the documentation links; "Known limitations" no longer says there is no curl installer or no signed release. | docs check: a test reads README.md for those headings and the removed limitation |
| S2 | When the demo is added, the repository shall carry a short recording of one wave, embedded in the README. | Given the README When rendered Then it shows a GIF or short video of a wave stored in the repository or linked from a release asset, under a size the owner sets in the plan. | file exists check plus README link check |
| S3 | When a release is cut, `CHANGELOG.md` at the repository root shall collect the release notes of every release from `docs/releases`, newest first. | Given `docs/releases/v0.4.0.md` to `v0.7.0.md` When `CHANGELOG.md` is read Then each release has one section with its version and date and a link to its notes, and `v0.7.0` is first. | docs check: test compares the versions listed to the files in `docs/releases` |
| S4 | When a contributor or security reporter arrives, `CONTRIBUTING.md` and `SECURITY.md` shall exist at the repository root. | Given the files When read Then CONTRIBUTING states the intent, spec, plan and PR flow and the dev branch rule, and SECURITY states how to report a vulnerability privately and which versions are supported. | docs check: files exist with those headings |
| S5 | When the intents index is read, `docs/product/intents/README.md` shall hold a row for 0033, 0034, 0035 and 0037 in the existing column format. | Given the index When read Then each of those four intents has its title, issue link, spec link with acceptance and release column. | docs check: row ids present |
| S6 | When the repository settings are applied, the GitHub description, homepage and topics shall be set from one pinned list. | Given the owner script `scripts/release/repo-metadata.sh` When run with the owner's `gh` login Then `gh repo view` shows the description, the homepage and exactly the topics of decision D5; running it twice changes nothing. | script test with a stubbed `gh`, plus owner read-back with `gh repo view` |
| S7 | When a user asks which engine supports a feature, `docs/feature-matrix.md` shall list every gabo CLI command and every skill-level feature against Claude Code, Codex, OpenCode and Pi, each cell `full`, `partial` or `not covered` with a one-line reason for partial and not covered. | Given the matrix When compared with the CLI command list and the shipped skill catalog Then no command or skill is missing or extra, and every cell holds one of the three values. | unit test generates the command list from the CLI and the skill list from the catalog and fails on any difference (the drift check) |
| S8 | When setup runs (`gabo init` or the `gabo-setup` skill) and the person has no recorded star answer, the system shall ask one question about the star and, when the project has no recorded badge answer, the same question shall also cover the badge, with yes pre-selected. | Given a first setup When the question appears Then one Enter answers yes, and the answer is stored: the person answer in the user layer, the project answer in the project file; a second setup asks nothing already answered. | unit test of the question state machine; integration test with a temporary home and project |
| S9 | When the person answers yes to the star, the system shall star the repository with `gh` and report it. | Given a yes and an authenticated `gh` When setup continues Then `PUT /user/starred/testeos-z/gabo-ai` is called once and the result is printed; on a failure the result is printed and the answer stays yes. | unit test with a stubbed `gh` runner |
| S10 | When the project answer is yes, the system shall open one pull request that adds a "Made with gabo-ai" badge to the project README, and never edit the repository without that yes. | Given a project yes When setup continues Then one branch and one PR touch only the README badge line, the PR targets the integration branch, and a rerun does not open a second PR while one is open or merged. | integration test with a stubbed host runner; test that a no or an unanswered state performs no write |
| S11 | When the answer is no, or `gh` is missing or not authenticated, the system shall never star or edit, and shall record a no or print the link instead. | Given a no Then the answer is stored and the question never repeats; Given no usable `gh` and a yes Then the repository link and the badge text are printed and nothing is written. | unit tests for both branches |
| S12 | When a tag `apps/cli/vX.Y.Z` is pushed by the owner, a release workflow shall build the CLI for linux and darwin on amd64 and arm64 (and windows when the build needs no extra work) and attach the binaries to the GitHub release. | Given the workflow file When run on a tag Then the release shows one archive per platform named with the version, platform and architecture, and the binary reports the tag version. | workflow lint plus a dry run build on a branch without publishing |
| S13 | When the binaries are published, the release shall also carry a checksums file and its minisign signature in the format the selfupdate slice verifies. | Given a release When `gabo` selfupdate verifies a downloaded archive Then the checksum and signature match; a tampered archive is refused. | selfupdate test against the generated fixture layout; owner step: minisign key secret (section 6) |
| S14 | When a user runs `curl -fsSL <raw url>/install.sh | sh`, `install.sh` shall download the archive for the platform, verify checksum and signature, and install the binary, refusing on any mismatch. | Given a release When the script runs on a supported platform Then `gabo version` prints the version; Given a corrupted archive or checksum Then the script exits non-zero and installs nothing; an unsupported platform is named in the message. | shell test with a local fake release directory, including the mismatch case |
| S15 | When a user reads the installation docs, the README and `docs/setup-prompt.md` shall document `go install` from a tag and the curl line, with the version pin option. | Given the docs When read Then both ways are present and match S14 and the tag form `apps/cli/vX.Y.Z`. | docs check |
| S16 | When the release is prepared, the CLI, the Claude Code plugin, the Codex plugin and `@gabo-ai/pi` shall carry version 0.7.0 where their contents ship with it. | Given the manifests When read Then the CLI build version, both plugin manifests and the Pi package version equal 0.7.0, or the Pi package keeps 0.6.0 with the reason recorded when its contents did not change (S17). | test or script comparing the manifests |
| S17 | When the Pi package contents changed since 0.6.0, the owner publish script shall publish `@gabo-ai/pi` 0.7.0 to npm; when unchanged it shall not. | Given the package diff against the 0.6.0 tag When the owner script runs Then it prints "changed: publish" or "unchanged: skip", and publishes only after the owner confirms. | script test over a fixture diff; the publish itself is an owner action |
| S18 | When the pre-release cleanup runs, the local installation shall match the catalog. | Given the cleanup When finished Then `gabo agents` are rebuilt for the current catalog, `gabo check` reports no drift for `gabo-runtime-claude`, `gabo-config-writer` and `gabo-runtime-opencode` under `.gabo/skills`, the rulesets `gabo-protect-0034-per-user-configuration-layers` and `gabo-protect-0035-per-engine-role-models` are deleted, and an install on a fresh machine or container passes `gabo check`. | `gabo check` output, `gh api` ruleset list read-back, clean install log recorded in the plan |
| S19 | When the release notes are read, `docs/releases/v0.7.0.md` shall cover intents 0033 to 0037, including the discoverability and install changes. | Given the file When read Then it has a section for each of those intents and a "How to install" section with both ways. | docs check |
| S20 | When the release is ready on `dev`, the owner shall receive one script `scripts/release/publish-0.7.0.sh` that lists the exact steps and commands, and the script shall not push to `main`, tag or publish by itself. | Given the script When run Then it prints the ordered owner steps (PR dev to main, tag `apps/cli/v0.7.0`, binaries check, npm publish if S17 says so, repo metadata S6, star check) and exits without changing anything; each mutating command is only printed. | script test: dry output equals the expected steps and no remote write occurs |

## 2. Design

The change is documentation, repository configuration, release machinery and one small setup interaction. It adds no table and no stored data beyond two config keys.

- Star and badge ask: a new setup step in `initcmd` and the `gabo-setup` skill, after the existing questions, a pure state machine in the domain (states unanswered, yes, no) with ports for `gh` and for the repository host, following the slice rules of the TRD.
- Matrix: `docs/feature-matrix.md` is a hand-curated table whose rows and columns are checked by a Go test against the CLI command registry and the embedded skill catalog, so a new command or skill fails the test until the row is added.
- Binaries: `.github/workflows/release-cli.yml` triggered by tags `apps/cli/v*`, building with the existing version ldflag, then checksums and signature.
- Installer: `install.sh` at the repository root, POSIX shell, verifies the checksum with `sha256sum` or `shasum -a 256` and the signature with `minisign`, or with the `gabo` verifier already in the selfupdate slice when `minisign` is absent.
- Owner scripts live under `scripts/release/` and only print mutating commands, except `repo-metadata.sh`, which the owner runs and which is idempotent.

| id | decision | options considered | choice | consequences |
|---|---|---|---|---|
| D1 | How to ask for star and badge | one question each / one combined question / automatic with opt-out | one question, yes pre-selected, asked once per person for the star and once per project for the badge | respects GitHub rank-abuse policy; one Enter in the common case |
| D2 | Where the answers live | one file / user layer and project file / memory only | person answer `discoverability.star` (values `yes`, `no`) in `~/.config/gabo/config.yaml` (personal class); project answer `discoverability.badge` (values `yes`, `no`) in `gabo.yaml` (team class, the project decides once for everyone) | absent key means "not asked yet"; the intent 0034 layer rules apply; `gabo.local.yaml` is ignored for both |
| D3 | How the star is done | gh api PUT / open the browser / print only | `gh api -X PUT /user/starred/testeos-z/gabo-ai` after a yes, link print without `gh` | works on every engine with `gh`; no token handling in gabo |
| D4 | How the badge is added | direct commit / PR | one PR to the integration branch touching only the README badge line | owner stays in control through the normal review gate |
| D5 | Topics | short list / full candidate list | description and homepage set, topics: ai-native-sdlc, ai-native, sdlc, spec-driven-development, sdd, context-engineering, claude-code, codex, pi, opencode, coding-agent, agentic-ai, multi-agent, workflow-automation, code-review, developer-tools, llm, golang, cli (guided by fabriqaai/specs.md and bashebr/ai-native-sdlc) | GitHub keeps at most 20 topics; the list has 19 |
| D6 | Matrix freshness | prose / generated file / hand table with a test | hand table pinned by a Go test against the registry and catalog | cannot drift silently; adding a command forces a row |
| D7 | Binary platforms | linux and darwin only / plus windows | linux and darwin on amd64 and arm64; windows only if the build and the installer need no extra code | windows may be added later without a spec change |
| D8 | Signature | minisign file per archive / signed checksums file | one `checksums.txt` plus its minisign signature, as the selfupdate slice verifies | one signature to verify per release |
| D9 | Publish handoff | agent runs them / owner runs a printed script | owner runs; the script prints every mutating command | main, tags and npm stay owner actions |
| D10 | Release order | main first / dev first | all content lands on `dev` by this intent's plan; then the owner merges `dev` to `main`, tags, checks binaries, publishes npm | binaries exist only after the tag, so S13 and S14 are probed after tagging |

## 3. UX and app flow (optional)

Not applicable as a screen. The only user-facing interaction is one terminal question in setup; wording follows [`DESIGN.md`](../../DESIGN.md) section 10 (wording).

| surface | entry points | primary action | empty and error states |
|---|---|---|---|
| setup question | `gabo init`, `gabo-setup` | press Enter for yes, or answer no | already answered: no question; no `gh`: link printed; star or PR failure: message with what happened, why and what to do next |

- **Journey.** Setup finishes its questions, asks once whether to star the repo and add the badge, performs only the yes parts and prints the result.
- **Flow.**

```mermaid
flowchart TD
  A[setup finishes] --> B{star or badge answered?}
  B -- yes both --> Z[done]
  B -- no --> C[one question, yes pre-selected]
  C -- no --> D[record no] --> Z
  C -- yes --> E{gh usable?}
  E -- no --> F[print link and badge text] --> Z
  E -- yes --> G[star once, open badge PR once] --> H[record yes] --> Z
```

Messages:

| case | what happened | why | what to do next |
|---|---|---|---|
| star failed | The star was not added. | `gh` returned an error. | Open the repository link and star it yourself, or run setup again later. |
| no gh | Nothing was changed. | `gh` is missing or not signed in. | Use the printed link and badge text. |

## 4. DB migration steps (optional)

Not applicable: no stored data changes. The two new config keys are optional and absent means not asked yet.

## 5. Policy conflicts

| policy | conflict | resolution |
|---|---|---|
| TRD D13 and owner rule: agents never touch `main`, tags or npm | the release needs all three | owner-only steps in a printed script (S20, D9) |
| GitHub Acceptable Use Policies: no rank abuse such as automated starring | the owner wants agents to star | opt-in only, one question, yes recorded, never automatic (D1) |
| D7: plan documents only under `docs/product` | this change also adds README, workflows and scripts | this documents PR touches only `docs/product`; the files outside it are written by task PRs of the plan |
| intent 0034 key classes | two new keys | classes fixed in D2 |

## 6. Open questions

| # | question | status |
|---|---|---|
| 1 | The release workflow needs the minisign private key as a repository secret. Which secret name, and is the key already held by the owner? Recommendation: `MINISIGN_SECRET_KEY` and `MINISIGN_PASSWORD`; the owner creates them, no agent does (S13). | carried to owner |
| 2 | GitHub has no API to upload the social preview image. Recommendation: the plan produces the image file under `docs/assets` and the publish script prints the manual Settings step (S6, S20). | carried to owner |

## 7. Acceptance

Filled by a human only.

| accepted by | date | notes |
|---|---|---|
| | | |
