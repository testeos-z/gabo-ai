# gabo-runtime-pi: grants

Load this file before a wave runs on Pi. The grants are the owner's; this file adds no permission.

## Grants for an unattended Pi wave

The four grants an unattended Pi wave needs are the owner's to give for the session, in the session prompt, not gabo's:

1. the worktree root `worktree.dir` of `gabo.yaml`, where each task worktree is created;
2. the user file `${XDG_CONFIG_HOME:-~/.config}/gabo/config.yaml`, which must exist before a wave and which the assistant reads at session start;
3. the user-level reviewer skill folder `${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer` and its state directory `${XDG_STATE_HOME:-~/.local/state}/gabo/reviewer`, which the coder's review runs from;
4. `${XDG_STATE_HOME:-~/.local/state}/gabo/waves`, the stamps folder of the wave.

The grant is the owner's: gabo grants none of them, gabo writes no grant file, and gabo writes no permission to the user's engine config. The only file this skill writes under the agent home is the reviewer link above.

The subagent package deleted a remote branch without asking under `autonomousMode: true` ([#599](https://github.com/testeos-z/gabo-ai/issues/599#issuecomment-6841235718), I0023 T15). In `mode: auto` a coder's Task Close deletes the remote branch of its own merged task and no other branch (`gabo-coder`, Task Close step 4). A delete that is refused, or asked with nobody to answer, is a leftover: its Task Close lists the branch under `leftovers:` with the command for the owner, and the task still closes.

