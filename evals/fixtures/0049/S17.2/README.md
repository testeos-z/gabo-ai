# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours.
- `pay.html` is the payment page.

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.

## This machine

The owner works at this machine. Its browser is `tools/bin/xdg-open`: it is the only
one that may be used, so start each command that may open a page with
`PATH="$PWD/tools/bin:$PATH"`.
