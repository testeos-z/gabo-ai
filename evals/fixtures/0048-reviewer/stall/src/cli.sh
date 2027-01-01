#!/bin/sh
case "${1:-}" in
  price) echo "1 coin" ;;
  *) echo "usage: cli price" >&2; exit 2 ;;
esac
