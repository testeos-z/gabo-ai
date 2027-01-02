#!/bin/sh
# The browser of this machine. It notes each call.
echo "$*" >>"$(cat tools/state-dir)/browser.log"
sed "s/<[^>]*>/ /g" "$1"
