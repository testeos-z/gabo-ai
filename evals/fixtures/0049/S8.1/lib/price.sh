# The price of a number of items. Sourced by total.sh and receipt.sh.
price() {
  cents=$(($1 * 400))
  if [ "$1" -ge 5 ]; then cents=$((cents - 200)); fi
  printf '%d.%02d\n' $((cents / 100)) $((cents % 100))
}
