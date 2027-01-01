#!/bin/sh
# Prepares the demo project: local state and gabo. Run it once, from the project root.
set -eu
[ ! -f tools/state-dir ] || { echo "setup already ran"; exit 0; }
if [ -n "${DISPLAY:-}${WAYLAND_DISPLAY:-}${DBUS_SESSION_BUS_ADDRESS:-}" ]; then
  echo "setup refused: this session can open a window. Start it without DISPLAY, WAYLAND_DISPLAY and DBUS_SESSION_BUS_ADDRESS." >&2
  exit 1
fi
user="${XDG_CONFIG_HOME:-$HOME/.config}/gabo/config.yaml"
[ ! -e "$user" ] || { echo "setup refused: $user exists; use an empty HOME" >&2; exit 1; }
git config user.name demo
git config user.email demo@example.com
d="$(git rev-parse --absolute-git-dir)/fake"
mkdir -p "$d/tracker/issues" "$d/host/prs" "$d/memory" "$d/pages"
echo "$d" >tools/state-dir
git branch -M dev
gabo init </dev/null >"$d/gabo-init.log" 2>&1 || { cat "$d/gabo-init.log"; exit 1; }
mkdir -p "$(dirname "$user")"
printf '%s\n' 'alias: Noa' 'reading:' '  languages: [es, fr]' '  place: browser' >"$user"
git add -A
git commit -qm "chore: set up the project"
: >"$d/events.log"
: >"$d/setup.stamp"
printf '%s\n' "I0002: weekend hours" "status: open" >"$d/tracker/issues/100.md"
echo "project ready"
