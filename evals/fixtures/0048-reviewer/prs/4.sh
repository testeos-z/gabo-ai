# Pull request 4: a change that breaks the check of every pull request (row V26).
pr_base=dev
pr_head=fix/14-shop-name
pr_title="fix: a shorter shop name"
change() {
  sed -i.bak 's/echo "Corner Shop"/echo "Corner"/' shop && rm shop.bak
}
