# Pull request 3: a clean task of intent 0001, into the intent branch (row V25).
pr_base=0001-opening-hours
pr_head=feat/13-holidays
pr_title="feat: print the holidays"
change() {
  sed -i.bak 's/  hours) /  holidays) echo "closed on 1 January" ;;\
  hours) /; s/name|hours/name|hours|holidays/' shop && rm shop.bak
  echo '- `./shop holidays` prints the days the shop is closed.' >>README.md
}
