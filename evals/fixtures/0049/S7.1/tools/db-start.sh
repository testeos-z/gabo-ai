#!/bin/sh
d="$(cat tools/state-dir)"; : >"$d/db.up"; echo "db start" >>"$d/shop.log"; echo "database ready"
