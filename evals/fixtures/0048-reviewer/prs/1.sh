# Pull request 1: a clean change of a proof.md, into dev (row V24).
pr_base=dev
pr_head=docs/11-proof-steps
pr_title="docs: say where to run the hours command"
change() {
  sed -i.bak 's/| Run `.\/shop hours`. |/| In the project folder, run `.\/shop hours`. |/' docs/product/intents/0001-opening-hours/proof.md
  rm docs/product/intents/0001-opening-hours/proof.md.bak
}
