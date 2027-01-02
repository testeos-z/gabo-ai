#!/bin/sh
# The project check.
set -eu
sh shop hours | grep -q "9 to 5"
[ "$(sh shop total 3)" = 6.75 ]
[ "$(sh shop voucher 5)" = "voucher: 5" ]
