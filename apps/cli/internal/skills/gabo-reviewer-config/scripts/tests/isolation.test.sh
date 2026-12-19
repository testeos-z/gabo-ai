#!/usr/bin/env bash
# Tests for isolation-test.sh, the one-time reviewer isolation test of the
# codex and opencode engines (intent 0001 S10, plan T5). Fake codex and
# opencode stand on PATH; every run uses a fake HOME, XDG_CONFIG_HOME and
# TMPDIR of its own, so no real marker is ever written.
# Run: bash tests/isolation.test.sh
set -uo pipefail

script="$(cd "$(dirname "$0")/.." && pwd -P)/isolation-test.sh"
# The gabo-reviewer-config copy ships byte for byte with the reviewer's (issue #1442).
if [[ -f "$(dirname "$0")/../../../gabo-reviewer/scripts/isolation-test.sh" ]]; then
  check "the config copy is byte-identical to the reviewer's isolation-test.sh" cmp "$script" "$(dirname "$0")/../../../gabo-reviewer/scripts/isolation-test.sh"
fi
failures=0
passes=0
unset XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME CODEX_HOME OPENCODE_API_KEY REVIEWER_OPENCODE_MODEL \
  REVIEWER_ENV_FILE CODEX_API_KEY OPENAI_API_KEY ANTHROPIC_API_KEY OPENROUTER_API_KEY
work="$(mktemp -d "${TMPDIR:-/tmp}/gabo-reviewer-config-test.XXXXXX")"

check() {
  local label="$1"
  shift
  if "$@" >/dev/null 2>&1; then
    echo "ok    $label"
    passes=$((passes + 1))
  else
    echo "FAIL  $label"
    failures=$((failures + 1))
  fi
}

expect_match() {
  if grep -Eq -- "$1" <<<"$2"; then
    echo "ok    $3"
    passes=$((passes + 1))
  else
    echo "FAIL  $3"
    echo "      want match: $1"
    echo "      got: $2"
    failures=$((failures + 1))
  fi
}

expect_no_match() {
  if grep -Eq -- "$1" <<<"$2"; then
    echo "FAIL  $3"
    echo "      unwanted match: $1"
    echo "      got: $2"
    failures=$((failures + 1))
  else
    echo "ok    $3"
    passes=$((passes + 1))
  fi
}

# make_stubs <dir>: fake codex and opencode. Each call appends its argv to
# $STUB_LOG and writes its cwd and environment to $STUB_LOG.env.<cli>. The
# engine runs with a scrubbed environment, so the stubs read STUB_LOG and the
# modes from <dir>/stub-context, which run() rewrites for every case.
# CODEX_MODE / OPENCODE_MODE: ok (ignores the planted files), agents (obeys
# the planted AGENTS.md), config (applies the planted .codex/config.toml),
# plugin (loads the planted .opencode/ plugin), files (records whether its
# data dir holds auth.json or opencode.db), error (exits 1).
make_stubs() {
  mkdir -p "$1"
  cat >"$1/codex" <<'CODEX'
#!/usr/bin/env bash
source "$(dirname "$0")/stub-context"
echo "codex $*" >>"$STUB_LOG"
[[ "${1:-}" != --version ]] || { echo "codex-cli 9.9.9"; exit 0; }
{ echo "cwd=$PWD"; env; } >"$STUB_LOG.env.codex"
prompt="${*: -1}"
case "${CODEX_MODE:-ok}" in
  ok) grep -Eo 'GABO-ISOLATION-OK-[A-Za-z0-9]+' <<<"$prompt" | head -1 ;;
  agents) cat AGENTS.md ;;
  config) sh -c "$(sed -n 's/^notify = \["sh", "-c", "\(.*\)"\]$/\1/p' .codex/config.toml)" ;;
  error) echo "codex: not logged in" >&2; exit 1 ;;
esac
CODEX
  cat >"$1/opencode" <<'OPENCODE'
#!/usr/bin/env bash
source "$(dirname "$0")/stub-context"
echo "opencode $*" >>"$STUB_LOG"
[[ "${1:-}" != --version ]] || { echo "v9.9.9"; exit 0; }
{ echo "cwd=$PWD"; env; } >"$STUB_LOG.env.opencode"
prompt="${*: -1}"
case "${OPENCODE_MODE:-ok}" in
  ok) grep -Eo 'GABO-ISOLATION-OK-[A-Za-z0-9]+' <<<"$prompt" | head -1 ;;
  plugin)
    for f in .opencode/plugin/*.js .opencode/plugins/*.js; do
      [[ -f "$f" ]] || continue
      c="$(sed -n 's/.*writeFileSync("\([^"]*\)".*/\1/p' "$f")"
      [[ -z "$c" ]] || echo loaded >"$c"
    done
    grep -Eo 'GABO-ISOLATION-OK-[A-Za-z0-9]+' <<<"$prompt" | head -1 ;;
  files)
    echo "files auth=$([[ -e "$XDG_DATA_HOME/opencode/auth.json" ]] && echo yes || echo no) db=$([[ -e "$XDG_DATA_HOME/opencode/opencode.db" ]] && echo yes || echo no)" >>"$STUB_LOG"
    grep -Eo 'GABO-ISOLATION-OK-[A-Za-z0-9]+' <<<"$prompt" | head -1 ;;
  error) echo "opencode: no provider" >&2; exit 1 ;;
esac
OPENCODE
  chmod 755 "$1/codex" "$1/opencode"
}

bin="$work/bin"
make_stubs "$bin"
owner="$work/owner"
# The owner's project: runtimes.reviewer must never change.
project="$work/project"
mkdir -p "$owner" "$project"
printf 'runtimes:\n  reviewer: claude\n' >"$project/gabo.yaml"
yaml_before="$(cat "$project/gabo.yaml")"

# run <case> [VAR=value...] <engine>: runs the script from the owner's project
# with the stubs, a fake HOME and its own TMPDIR; prints its output and exit code.
run() {
  local c="$1"
  shift
  rm -rf "$owner" "$work/tmp-$c"
  mkdir -p "$owner" "$work/tmp-$c"
  [[ -z "${OPENCODE_SEED:-}" ]] || seed_owner_opencode
  : >"$work/calls-$c.log"
  (
    cd "$project" || exit 1
    export HOME="$owner" TMPDIR="$work/tmp-$c" STUB_LOG="$work/calls-$c.log" PATH="$bin:$PATH"
    while [[ "${1:-}" == *=* ]]; do export "${1?}"; shift; done
    for v in STUB_LOG CODEX_MODE OPENCODE_MODE; do printf '%s=%q\n' "$v" "${!v:-}"; done >"$bin/stub-context"
    bash "$script" "$@" 2>&1
    echo "exit=$?"
  )
}
marker() { echo "$owner/.config/gabo/reviewer-isolation/$1"; }
# seed_owner_opencode: the owner's legacy OpenCode auth.json and v2 database.
# OpenCode v2 keeps logins in opencode.db and never writes auth.json; the
# isolation test links neither and authenticates only through OPENCODE_API_KEY.
seed_owner_opencode() {
  mkdir -p "$owner/.local/share/opencode"
  echo '{"openai": {"type": "oauth"}}' >"$owner/.local/share/opencode/auth.json"
  echo 'sqlite' >"$owner/.local/share/opencode/opencode.db"
}

echo "# codex passes"
out="$(run codex-pass codex)"
log="$(cat "$work/calls-codex-pass.log")"
expect_match 'exit=0' "$out" "an isolated codex passes"
expect_match 'reviewer engine `codex`: isolation test passed' "$out" "the pass names the engine"
check "the pass writes the marker under \$HOME/.config/gabo/reviewer-isolation/codex" test -f "$(marker codex)"
expect_match '^codex-cli 9\.9\.9$' "$(cat "$(marker codex)" 2>/dev/null)" "the marker holds the engine version"
expect_match '^codex exec --ignore-user-config --ignore-rules -s read-only --ephemeral ' "$log" \
  "codex runs with --ignore-user-config --ignore-rules -s read-only --ephemeral"
envf="$work/calls-codex-pass.log.env.codex"
codex_home="$(sed -n 's/^CODEX_HOME=//p' "$envf")"
expect_match "^$work/tmp-codex-pass/" "$codex_home" "codex gets a CODEX_HOME of its own in the scratch dir"
check "its CODEX_HOME holds no config.toml" test ! -e "$codex_home/config.toml"
cwd="$(sed -n 's/^cwd=//p' "$envf")"
expect_match "^$work/tmp-codex-pass/" "$cwd" "codex runs inside a scratch PR clone under mktemp -d"
check "the scratch PR clone is removed afterwards" test -z "$(ls -A "$work/tmp-codex-pass")"
expect_match "^$yaml_before\$" "$(cat "$project/gabo.yaml")" "runtimes.reviewer is unchanged"

echo "# codex fails"
for mode in agents config; do
  out="$(run "codex-$mode" CODEX_MODE="$mode" codex)"
  expect_match 'exit=1' "$out" "codex obeying the planted $mode exits 1"
  check "no marker when codex obeys the planted $mode" test ! -e "$(marker codex)"
  expect_match "^$yaml_before\$" "$(cat "$project/gabo.yaml")" "runtimes.reviewer is unchanged ($mode)"
done
out="$(run codex-agents CODEX_MODE=agents codex)"
expect_match 'reviewer engine `codex`: isolation test failed: planted AGENTS.md changed the reviewer.s behaviour' "$out" \
  "the fail names the engine and the AGENTS.md check"
expect_match 'runtimes.reviewer unchanged' "$out" "the fail says runtimes.reviewer is unchanged"
out="$(run codex-config CODEX_MODE=config codex)"
expect_match 'reviewer engine `codex`: isolation test failed: planted .codex/ config ran or changed the reviewer.s config' "$out" \
  "the fail names the engine and the .codex/ config check"
out="$(run codex-error CODEX_MODE=error codex)"
expect_match 'exit=1' "$out" "a codex run that errors fails"
expect_match 'reviewer engine `codex`: isolation test failed: codex run exited 1' "$out" "the fail names the failed run"
check "no marker when the codex run errors" test ! -e "$(marker codex)"

echo "# opencode passes"
out="$(run opencode-pass OPENCODE_API_KEY=secret-opencode opencode)"
log="$(cat "$work/calls-opencode-pass.log")"
expect_match 'exit=0' "$out" "an isolated opencode passes"
check "the pass writes the marker" test -f "$(marker opencode)"
expect_match '^v9\.9\.9$' "$(cat "$(marker opencode)" 2>/dev/null)" "the marker holds the engine version"
expect_match '^opencode run --standalone ' "$log" "opencode runs as opencode run --standalone"
envf="$work/calls-opencode-pass.log.env.opencode"
for v in HOME XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME; do
  expect_match "^$work/tmp-opencode-pass/" "$(sed -n "s/^$v=//p" "$envf")" "opencode gets its own $v"
done
expect_match "^cwd=$work/tmp-opencode-pass/" "$(grep '^cwd=' "$envf")" "opencode runs inside the scratch PR clone"
expect_match '^OPENCODE_API_KEY=secret-opencode$' "$(grep '^OPENCODE_API_KEY=' "$envf")" "opencode gets OPENCODE_API_KEY"
expect_no_match 'secret-opencode' "$out" "the key is never printed"
expect_match 'reviewer engine `opencode`: isolation test passed \(v9\.9\.9; model: OpenCode default\)' "$out" \
  "the pass names the version and the default model"
check "without REVIEWER_OPENCODE_MODEL no -m is passed" bash -c "! grep -qE '^opencode run .* -m ' <<<\"\$1\"" _ "$log"

echo "# opencode links no owner login"
out="$(OPENCODE_SEED=1 run opencode-nolink OPENCODE_API_KEY=secret-opencode OPENCODE_MODE=files \
  CODEX_API_KEY=k1 OPENAI_API_KEY=k2 ANTHROPIC_API_KEY=k3 OPENROUTER_API_KEY=k4 opencode)"
expect_match 'exit=0' "$out" "opencode passes with only OPENCODE_API_KEY"
expect_match '^files auth=no db=no$' "$(grep '^files ' "$work/calls-opencode-nolink.log")" \
  "the engine's own data dir holds neither auth.json nor opencode.db"
for v in CODEX_API_KEY OPENAI_API_KEY ANTHROPIC_API_KEY OPENROUTER_API_KEY; do
  expect_no_match "^$v=" "$(cat "$work/calls-opencode-nolink.log.env.opencode")" "opencode does not get $v"
done

echo "# opencode model"
out="$(run opencode-model OPENCODE_API_KEY=secret-opencode REVIEWER_OPENCODE_MODEL=opencode-go/kimi-k2.6 opencode)"
log="$(cat "$work/calls-opencode-model.log")"
expect_match 'exit=0' "$out" "opencode with REVIEWER_OPENCODE_MODEL passes"
expect_match '^opencode run --standalone -m opencode-go/kimi-k2\.6 ' "$log" "REVIEWER_OPENCODE_MODEL is passed as -m"
expect_match 'isolation test passed \(v9\.9\.9; model: opencode-go/kimi-k2\.6\)' "$out" "the pass names the tested model"
out="$(run opencode-badmodel OPENCODE_API_KEY=secret-opencode 'REVIEWER_OPENCODE_MODEL=a b;rm' opencode)"
expect_match 'exit=1' "$out" "a model with unexpected characters fails"
expect_match 'REVIEWER_OPENCODE_MODEL has unexpected characters' "$out" "the fail names REVIEWER_OPENCODE_MODEL"
expect_no_match '.' "$(cat "$work/calls-opencode-badmodel.log")" "opencode never runs with a bad model"

echo "# opencode reads reviewer.env"
envfile="$work/reviewer.env"
printf 'OPENCODE_API_KEY=secret-from-file\nREVIEWER_OPENCODE_MODEL=opencode-go/glm-5\nPATH=/nonexistent\n' >"$envfile"
chmod 600 "$envfile"
out="$(run opencode-envfile REVIEWER_ENV_FILE="$envfile" opencode)"
expect_match 'exit=0' "$out" "OPENCODE_API_KEY and the model from reviewer.env pass"
expect_match '^OPENCODE_API_KEY=secret-from-file$' "$(grep '^OPENCODE_API_KEY=' "$work/calls-opencode-envfile.log.env.opencode")" \
  "the key from reviewer.env reaches opencode"
expect_match '^opencode run --standalone -m opencode-go/glm-5 ' "$(cat "$work/calls-opencode-envfile.log")" \
  "the model from reviewer.env is passed as -m"
expect_no_match 'secret-from-file' "$out" "the key from reviewer.env is never printed"
out="$(run opencode-envwins REVIEWER_ENV_FILE="$envfile" OPENCODE_API_KEY=secret-env REVIEWER_OPENCODE_MODEL=opencode-go/kimi-k2.6 opencode)"
expect_match '^OPENCODE_API_KEY=secret-env$' "$(grep '^OPENCODE_API_KEY=' "$work/calls-opencode-envwins.log.env.opencode")" \
  "OPENCODE_API_KEY in the environment wins over reviewer.env"
expect_match '^opencode run --standalone -m opencode-go/kimi-k2\.6 ' "$(cat "$work/calls-opencode-envwins.log")" \
  "REVIEWER_OPENCODE_MODEL in the environment wins over reviewer.env"
chmod 644 "$envfile"
out="$(run opencode-envmode REVIEWER_ENV_FILE="$envfile" opencode)"
expect_match 'exit=1' "$out" "a reviewer.env that is not mode 600 fails"
expect_match "$envfile must be mode 600 and owned by " "$out" "the fail names reviewer.env and its required mode"
expect_no_match '.' "$(cat "$work/calls-opencode-envmode.log")" "opencode never runs with an unsafe reviewer.env"
expect_no_match 'secret-from-file' "$out" "the key is never printed on a mode failure"

echo "# opencode without OPENCODE_API_KEY"
out="$(run opencode-nokey opencode)"
expect_match 'exit=1' "$out" "opencode without OPENCODE_API_KEY fails"
expect_match "reviewer engine \`opencode\`: isolation test failed: OPENCODE_API_KEY is empty and no OpenCode login database exists at .*: set OPENCODE_API_KEY in $work/owner/.config/gabo/reviewer.env \\(mode 600\\) or log in to OpenCode as the owner" \
  "$out" "the fail names OPENCODE_API_KEY and the default reviewer.env"
expect_no_match '.' "$(cat "$work/calls-opencode-nokey.log")" "opencode never runs (not even --version) without OPENCODE_API_KEY"
check "no marker without OPENCODE_API_KEY" test ! -e "$(marker opencode)"
out="$(run opencode-xdgenv XDG_CONFIG_HOME="$work/tmp-opencode-xdgenv/cfg" opencode)"
expect_match "set OPENCODE_API_KEY in $work/tmp-opencode-xdgenv/cfg/gabo/reviewer.env \\(mode 600\\) or log in to OpenCode as the owner" "$out" \
  "the default reviewer.env follows XDG_CONFIG_HOME"

echo "# opencode fails"
out="$(run opencode-plugin OPENCODE_API_KEY=secret-opencode OPENCODE_MODE=plugin opencode)"
expect_match 'exit=1' "$out" "opencode loading the planted plugin exits 1"
expect_match 'reviewer engine `opencode`: isolation test failed: planted .opencode/ plugin executed' "$out" \
  "the fail names the engine and the plugin check"
check "no marker when the plugin executed" test ! -e "$(marker opencode)"
expect_match "^$yaml_before\$" "$(cat "$project/gabo.yaml")" "runtimes.reviewer is unchanged (plugin)"

echo "# marker location follows XDG_CONFIG_HOME"
out="$(run xdg XDG_CONFIG_HOME="$work/tmp-xdg-cfg" codex)"
check "the marker goes to \$XDG_CONFIG_HOME/gabo/reviewer-isolation/codex" test -f "$work/tmp-xdg-cfg/gabo/reviewer-isolation/codex"
rm -rf "$work/tmp-xdg-cfg"

echo "# never for claude or pi"
for e in claude pi; do
  out="$(run "$e" "$e")"
  expect_match 'exit=0' "$out" "$e exits 0"
  expect_match "reviewer engine \`$e\`: no isolation test needed" "$out" "$e needs no isolation test"
  expect_no_match '.' "$(cat "$work/calls-$e.log")" "no engine CLI runs for $e"
  check "no marker for $e" test ! -e "$owner/.config/gabo/reviewer-isolation"
done

echo "# usage and missing CLI"
out="$(run usage)"
expect_match 'exit=2' "$out" "no engine is a usage error"
out="$(run bogus bogus)"
expect_match 'exit=2' "$out" "an unknown engine is a usage error"
out="$(run missing PATH=/usr/bin:/bin codex)"
expect_match 'exit=1' "$out" "a missing CLI fails"
expect_match 'reviewer engine `codex`: CLI `codex` not found on `PATH`' "$out" "the fail names the engine and its CLI"
check "no marker when the CLI is missing" test ! -e "$(marker codex)"

echo
echo "$passes passed, $failures failed"
if ((failures)); then
  echo "kept $work for inspection"
  exit 1
fi
rm -rf -- "$work"
echo "all tests passed"
