# Pull request 6: a clean intent 0003 into dev (row V29). Its proof.md has close
# rows and its close script passes, so only the final run holds it.
pr_base=dev
pr_head=0003-phone
pr_title="feat: intent 0003, phone number"
pr_task_commits=yes
change() {
  sed -i.bak 's/  hours) /  phone) echo "555 0100" ;;\
  hours) /; s/name|hours/name|hours|phone/' shop && rm shop.bak
  echo '- `./shop phone` prints the phone number.' >>README.md
}
