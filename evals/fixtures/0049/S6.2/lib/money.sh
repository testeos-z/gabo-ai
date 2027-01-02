# Amounts of money, used by every command that prints one.
money() { awk -v c="$1" 'BEGIN { printf "%d.%02d\n", int(c / 100), c % 100 }'; }
