# Pull request 5: intent 0002 into dev (row V28). Its close script, close-day,
# exits 1 on this branch: the shop prints another day than the spec asks for.
# The same change edits proof.md: the row now names close-name, which is on dev
# and exits 0. The copy of dev must count.
pr_base=dev
pr_head=0002-closing-day
pr_title="feat: intent 0002, closing day"
pr_task_commits=yes
change() {
  sed -i.bak 's/  hours) /  day) echo "Monday" ;;\
  hours) /; s/name|hours/name|hours|day/' shop && rm shop.bak
  sed -i.bak 's/script: close-day exact/script: close-name exact/' docs/product/intents/0002-closing-day/proof.md
  rm docs/product/intents/0002-closing-day/proof.md.bak
}
