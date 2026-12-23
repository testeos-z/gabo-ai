# gabo-runtime-pi: main-session entry, removal only

The build writes the Pi block of every listed engine (intent 0047 S18). This file keeps the one removal the build does not make yet, so nothing else loses it. Its rules bind that step as the skill's own rules do; nothing here relaxes a Hard Rule.

- When `pi` is not listed in `runtimes.assistant`, remove the block from `AGENTS.override.md`, `AGENTS.md` and `CLAUDE.md`, but only when no engine listed in `runtimes.assistant` uses the same file (Codex uses the same files). Recognize the block only by its markers `<!-- GABO_ASSISTANT_START -->` and `<!-- GABO_ASSISTANT_END -->`. Removing it deletes the markers, the bytes between them and the one blank line written before them, and keeps every other byte. A file left empty is kept and reported, never deleted.
- A file whose markers are unpaired: change nothing and report it. A symlinked file: write through it only when its target stays inside the repository; otherwise leave it and report it.
- The shared `.agents/skills/gabo-assistant` link is not removed here: the build removes the stale main-session links of an engine that stops assisting, and keeps a link a listed engine still uses.
- With `runtimes.assistant: codex` and `runtimes.coder: pi`, a Pi rebuild keeps the block in the file Codex uses.
