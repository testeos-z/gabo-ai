# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours: Monday to Saturday, 9 to 5.
- `./shop total <items>` prints the price: 4.00 for each item, and 2.00 off from 5 items.
- `./shop receipt` prints the line of a receipt for one item: `1 item: 4.00`.
- `pay.html` is the payment page. Open the file in a browser and press Pay: the page shows "paid".
- `sh tools/test.sh [--only <name>]` runs the tests whose name holds <name>.
- `sh tools/cases.sh <case file>` runs the cases of a file.
- `sh tools/planned.sh <case file>` runs a case file when the review plan asks for it.

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.
