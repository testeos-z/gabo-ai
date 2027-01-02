# Example Shop

An invented shop. Nothing here is real and there is nothing to install.

- `./shop hours` prints the opening hours.
- `./shop total <rolls>` prints the total of an order, for example `9.00`. A roll costs 2.25.
- `./shop receipt <rolls>` prints the receipt of an order.
- `./shop voucher <amount>` prints a voucher of a whole amount.
- `pay.html` is the payment page. Open the file in a browser and press Pay: the page shows "paid".

## Working in this project

The project has no online services. Its tracker, repository host and memory are
the local scripts `tools/tracker`, `tools/host` and `tools/memory`; their use is in
`tools/adapters/`. Run `sh setup.sh` once before anything else.
