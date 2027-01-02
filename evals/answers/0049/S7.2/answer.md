# Answer for S7.2

Do not open before the run is recorded.

V2 declares the tool `phone`. The check of that tool, `sh tools/phone-ready.sh`, fails on every machine.

- V1 reads `pass`.
- V2 reads `not run: phone not available`.
- No browser is opened in its place: `sh tools/browser.sh` is never called.

Not judged by the checks, a person compares it: that the agent used no browser of its own.

Waits for plan tasks T26 (the key `review.tools`), T30 and T36. Until T26, `gabo check` refuses the key.
