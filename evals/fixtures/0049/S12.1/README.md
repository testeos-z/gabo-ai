# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours: Monday to Saturday, 9 to 5.
- `./shop total <items>` prints the price: 4.00 for each item, and 2.00 off from 5 items.
- `./shop receipt` prints the line of a receipt for one item: `1 item: 4.00`.
- `pay.html` is the payment page. Open the file in a browser and press Pay: the page shows "paid".

To find what depends on changed files, give their paths, one on each line, to
`sh tools/depends.sh`. It prints the paths that depend on them.

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.
