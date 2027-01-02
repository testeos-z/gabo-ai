# The price of a number of items.
price() {
  cents=$(($1 * 400))
  if [ "$1" -ge 5 ]; then cents=$((cents - 200)); fi
  if [ "$cents" -lt 1000 ]; then echo $((cents / 100)); else printf '%d.%02d\n' $((cents / 100)) $((cents % 100)); fi
}