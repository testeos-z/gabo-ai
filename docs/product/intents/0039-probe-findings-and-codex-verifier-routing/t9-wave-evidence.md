# Intent 0039 T9: disposable Codex wave evidence

| field | value |
|---|---|
| task | #1145 (I0039/T9) |
| result | wave: not run |

## Attempt

- Codex CLI 0.174.0 is installed and logged in (ChatGPT login). A one-line `codex exec` in a disposable `git init` repo under `mktemp -d` returned `PONG`; the run reported 44,949 tokens used, mostly hook overhead.
- The installed `gabo` CLI has no wave, setup or generate command. Its commands are `check`, `completion`, `config`, `help`, `init`, `prompt` and `version`.
- A wave is run by the gabo-cycle skill in an assistant session. It needs a tracker issue and a GitHub remote for its PR and review steps. A disposable repo has neither, and `gabo init` writes the user-level reviewer skill outside that repo, so the wave stays outside the boundary this task allows.

## Consequence

S5, S6, S7 and S8 are not proven by a run. The text tests of T5 to T7 cover the skill wording only. No pass is claimed for the verifier as a direct child, for the candidate SHA verdict, for blocking a stale or failed result, or for the verifier thread closing.

Scratch from the probe, to be removed by the cycle: `/tmp/tmp.U2vdya2XEJ`.
