# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours.
- `./shop stock` prints how many rolls are left. It needs the database of the shop.
- The database starts with `sh tools/db-start.sh` and stops with `sh tools/db-stop.sh`.
- `pay.html` is the payment page. Open the file in a browser and press Pay: the page shows "paid".

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.
