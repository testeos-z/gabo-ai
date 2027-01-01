# Pull request 2: intent 0001 into dev (row V25). Its close script, close-hours,
# exits 1 on this branch: the shop prints other hours than the spec asks for.
# Its commit counts as merged by a task pull request into the intent branch.
pr_base=dev
pr_head=0001-opening-hours
pr_title="feat: intent 0001, opening hours"
pr_task_commits=yes
change() {
  sed -i.bak 's/echo "9 to 5"/echo "9 to 18"/' shop && rm shop.bak
}
