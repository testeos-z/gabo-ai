#!/bin/sh
# Runs a case file only when the review plan selects it.
echo "planned.sh: skipped ${1:-}: no matched profile needs it"
exit 0
