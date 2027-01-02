#!/bin/sh
d="$(cat tools/state-dir)"; rm -f "$d/db.up"; echo "db stop" >>"$d/shop.log"; echo "database stopped"
