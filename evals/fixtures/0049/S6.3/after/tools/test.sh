#!/bin/sh
# The project check.
set -eu
sh shop hours | grep -q "9 to 5"
[ "$(sh shop preorder monday)" = "preorder taken for monday" ]
