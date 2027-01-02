# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours.
- `pay.html` is the payment page. Open the file in a browser and press Pay: the page shows "paid".
- `./shop preorder <day>` takes a preorder, and `./shop cancel` is used to cancel one.
- The rules of the shop for its customers are in `docs/orders.md` and `docs/refunds.md`.

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.
