#!/bin/sh
# The project check.
set -eu
grep -q "9 to 5" shop
sh -n shop
