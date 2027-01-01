# Pull request 9: a small change of product code in a copy of this repository,
# which has no review.product_qa (row V30).
pr_repo=gabo
pr_base=dev
pr_head=feat/22-comment
pr_title="chore: a comment in the entry point"
pr_body="Refs #22"
pr_contract='S1: `gabo version` prints a version.'
change() {
  printf '\n// The reviewer case adds this line.\n' >>apps/cli/cmd/gabo/main.go
}
