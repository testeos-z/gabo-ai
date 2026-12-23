# Intent 0037 Release 0.7.0 and discoverability

| field | value |
|---|---|
| intent id | 0037-release-0-7-0-and-discoverability |
| status | Done on 2026-12-06. Intent 0037 and its 19 tasks (T1 to T18 of the plan, issues #1031 to #1048 and #1055) are closed and merged into dev through PR #1072. Release 0.7.0 is in dev; the release to main, the tag apps/cli/v0.7.0, npm and the owner-only steps of publish-0.7.0.sh are pending the owner. |
| owner | gabo-pm |
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| intent issue | [#1027](https://github.com/testeos-z/gabo-ai/issues/1027) |
| date | 2026-12-05 |

## Problem

Owner request, verbatim (Spanish, 2026-12-05): "Abriremos una publicación de realice con merge a dev. 1. Mejoraremos la documentación. 2. Agregaremos palabras clave al repo para ser encontrados 3. Agregaremos una mini orden a todos los agentes de que dejen una estrella en el repo de gaho ai que le pregunten al usuario si le parece bien. 4. Crearemos un realice de la nueva versión. 5. Agregaremos una matris de todas las funcionalidades que tienen gabo en comando y que agentes lo soportan. 6. Si es necesario re publicaremos en npm. 7. Actualizaremos la documentación de instalación con go y curl 8. Que los agentes agregen al repo en el que trabajan la calcomania de echo con gabo ai, para esto piden permiso. Para las palabras claves te puedes guiar de https://github.com/fabriqaai/specs.md. y de https://github.com/bashebr/ai-native-sdlc". Then: "Tomare todas las recomendaciones prepara el intnet quiero listo todo para dev y luego para main y me des los script para publicar la.nueva versionn".

Today a person who lands on gabo-ai cannot easily find it, understand it or install it:

- The repository has no description, homepage or topics worth searching for, and no social preview image.
- The README is long and hard to scan, there is no demo of a wave, and there is no CHANGELOG, CONTRIBUTING or SECURITY file. The intents README lacks rows for 0033, 0034 and 0035.
- There is no table that says which gabo command or skill-level feature works on which engine (Claude Code, Codex, OpenCode, Pi) and how fully.
- Installing needs a Go toolchain and a tag. There is no curl installer and the releases carry no binaries (README "Known limitations"; release `apps/cli/v0.6.0` has no assets), so the signed self-update path cannot work.
- Version 0.7.0 work (intents 0034, 0035, 0036) is on `dev` but unreleased, and the local installation lags the catalog: the agents were built with 0.4.8 against catalog 0.6.0+, three skills under `.gabo/skills` drifted from the catalog, and two rulesets of closed intents are stale.
- Users who like the project have no light way to say so, and projects built with gabo carry no mark of it. The owner wants both, but only with the user's explicit yes.

## Who is affected

- A developer searching GitHub or the web for AI-native SDLC, spec-driven development or coding-agent workflows: occasional, once per person.
- A new user installing gabo: every new user, today blocked on Go and on a tag.
- The owner, who must cut a release, publish it and keep installs consistent: once per release.
- Existing users on any of the four engines, who need to know what their engine supports.

## Desired outcome

- A searcher finds the repository through its description, homepage, topics and social preview, and a first-time reader understands the product from a clearer README and a short demo of a wave.
- The project has a CHANGELOG, CONTRIBUTING and SECURITY file, and the intents index is complete.
- A feature matrix states, per gabo command and skill-level feature, full, partial or not covered for each of the four engines, and it cannot drift from the product.
- A user installs gabo with one `curl | sh` line or with `go install`, and the downloaded binary is verified by checksum and signature.
- Release 0.7.0 is ready on `dev` first and then for `main`: notes, versions, binaries workflow, and the exact publish commands handed to the owner, who alone merges to `main`, tags and publishes to npm.
- During setup the user is asked once, with a pre-selected yes, whether to star the repository (once per person) and whether to add a "Made with gabo-ai" badge to the project README (once per project). Nothing is starred or edited without that yes, and a no is never asked again. (Amended 2026-12-23, issue #1584, for the badge only: it is added by default through one pull request, with an opt-out; spec section 1.1.)
- Before release the local install is consistent: agents rebuilt, skills in line with the catalog, stale rulesets removed, and a fresh machine install checked.

## Constraints

- GitHub Acceptable Use Policies forbid "rank abuse, such as automated starring", and the MIT license admits no usage conditions: starring and badging are opt-in, one question, never imposed or automatic (owner decision 2026-12-05).
- Never star or edit a repository without that recorded yes; a missing `gh` degrades to printing the link.
- Plan and product documents live under `docs/product`; this documents PR touches only `docs/product` (D7).
- Release tags are named `apps/cli/vX.Y.Z` because the module lives in `apps/cli`; the selfupdate slice already verifies a minisign signature (README "Known limitations").
- The merge of `dev` into `main`, the tag and the npm publish are owner actions; agents never touch `main`, never push a tag and never publish (TRD D13, owner rule).
- The three configuration layers and key classes of intent 0034 apply to every new key.
- Product language only: design, workflow files and script contents belong in `spec.md`.

## Open questions

| # | question | status |
|---|---|---|
| 1 | Which product card holds this change? | answered (owner, 2026-12-05): #171 Runtime integrations, as for 0034 to 0036 |
| 2 | Name and target release? | answered (owner, 2026-12-05): "Release 0.7.0 and discoverability", release 0.7.0 |
| 3 | How are the star and badge asks made compatible with GitHub policy? | answered (owner, 2026-12-05): one single question during setup, default yes, once per person (star) and once per project (badge), never automatic, never without the yes |
| 4 | Which keywords? | answered (owner, 2026-12-05): the candidate topic list in spec D5, guided by fabriqaai/specs.md and bashebr/ai-native-sdlc |
| 5 | Binaries and installer scope? | answered (owner, 2026-12-05): release workflow for linux and darwin on amd64 and arm64 (windows if cheap), checksums, minisign signature, `install.sh` that verifies both |
| 6 | Republish on npm? | answered (owner, 2026-12-05): publish @gabo-ai/pi 0.7.0 only if its contents changed since 0.6.0 |
| 7 | Remaining unknowns | carried to spec section 6 |

## Links

| kind | reference |
|---|---|
| product card | [#171 Runtime integrations](https://github.com/testeos-z/gabo-ai/issues/171) |
| PRD | [PRD](../../PRD.md) |
| spec | [spec](spec.md) |
| plan | [plan](plan.md) |
| related intent | 0034-per-user-configuration-layers, 0035-per-engine-role-models, 0036-learned-work-conventions, 0033-coder-worktree-cleanup-after-merge |
