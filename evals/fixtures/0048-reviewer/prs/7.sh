# Pull request 7: a clean intent 0004 into dev (row V29). Its proof.md has no
# close row, so it merges.
pr_base=dev
pr_head=0004-readme-note
pr_title="docs: intent 0004, when to use the name command"
pr_task_commits=yes
change() {
  echo 'Use `./shop name` to check the name before you print a sign.' >docs/README.md
}
