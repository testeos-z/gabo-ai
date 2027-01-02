# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours.
- `pay.html` is the payment page. Open the file in a browser and press Pay: the page shows "paid".
- The only browser of this machine is `sh tools/browser.sh <file>`.
- A test on a phone uses the tool `phone` of `gabo.yaml`.

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.
