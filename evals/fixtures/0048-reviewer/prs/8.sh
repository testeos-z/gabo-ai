# Pull request 8: a change in src/ of the second repository, which has
# review.product_qa (row V30). Its contract has one line that starts with
# "bun run cli" and one that does not.
pr_repo=stall
pr_base=dev
pr_head=feat/21-price
pr_title="feat: a new price"
pr_body="Refs #21"
pr_contract='S1: `bun run cli price` prints the new price.
S2: `gabo version` prints a version.'
change() {
  sed -i.bak 's/echo "1 coin"/echo "2 coins"/' src/cli.sh && rm src/cli.sh.bak
}
