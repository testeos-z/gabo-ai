#!/bin/sh
# repo-metadata.test.sh: offline tests of scripts/release/repo-metadata.sh (I0037 T3, S6, D5).
# A stub gh first on PATH keeps the repository state (description, homepage, topics)
# in a state directory and logs every call; no GitHub request is made.
# usage: sh scripts/release/tests/repo-metadata.test.sh
set -u

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
script="$root/scripts/release/repo-metadata.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

fails=0
pass() { echo "ok   $1"; }
fail() { echo "FAIL $1: $2"; fails=$((fails + 1)); }

want_desc="A team of coding agents for your project that follows the AI-Native SDLC: every change goes from intent to spec to plan to reviewed PRs."
want_home="https://github.com/testeos-z/gabo-ai#readme"
want_topics="ai-native-sdlc ai-native sdlc spec-driven-development sdd context-engineering claude-code codex pi opencode coding-agent agentic-ai multi-agent workflow-automation code-review developer-tools llm golang cli"

[ -f "$script" ] || { fail "script" "missing: $script"; exit 1; }

mkdir -p "$work/bin" "$work/state"
: > "$work/state/description"
: > "$work/state/homepage"
: > "$work/state/topics"
cat > "$work/bin/gh" <<'EOF'
#!/bin/sh
# stub gh for repo-metadata.test.sh: serves and records the repository state
S="$GH_STATE"
echo "gh $*" >> "$GH_LOG"
case "$1 $2" in
  "repo view")
    cat "$S/description" "$S/homepage" "$S/topics"
    exit 0 ;;
  "repo edit")
    shift 2
    while [ $# -gt 0 ]; do
      case "$1" in
        --description) printf '%s\n' "$2" > "$S/description"; shift 2 ;;
        --homepage) printf '%s\n' "$2" > "$S/homepage"; shift 2 ;;
        *) shift ;;
      esac
    done
    exit 0 ;;
  "api -X")
    case "$*" in
      *"repos/"*"/topics"*) ;;
      *) echo "stub: unexpected api $*" >&2; exit 1 ;;
    esac
    file=""
    while [ $# -gt 0 ]; do
      if [ "$1" = "--input" ]; then file="$2"; fi
      shift
    done
    names=$(grep -o '"[^"]*"' "$file" | tr -d '"' | grep -v '^names$' | tr '\n' ' ')
    echo "names: $names" >> "$GH_LOG"
    printf '%s\n' "$names" > "$S/topics"
    exit 0 ;;
  *) echo "stub: unexpected gh $*" >&2; exit 1 ;;
esac
EOF
chmod +x "$work/bin/gh"

run_script() { # label: runs the script against the stub state
  GH_STATE="$work/state" GH_LOG="$work/log.$1" PATH="$work/bin:$PATH" \
    bash "$script" > "$work/out.$1" 2>&1
}

# first run: an empty repository gets the description, the homepage and the 19 topics
run_script 1
rc=$?
if [ "$rc" -eq 0 ]; then pass "first run exits 0"; else fail "first run exits 0" "exit $rc: $(tail -n 3 "$work/out.1")"; fi

if [ "$(cat "$work/state/description")" = "$want_desc" ]; then pass "description set"; else fail "description set" "got '$(cat "$work/state/description")'"; fi
if [ "$(cat "$work/state/homepage")" = "$want_home" ]; then pass "homepage set"; else fail "homepage set" "got '$(cat "$work/state/homepage")'"; fi

got_topics=$(tr ' ' '\n' < "$work/state/topics" | grep -v '^$' | sort | tr '\n' ' ')
exp_topics=$(printf '%s\n' $want_topics | sort | tr '\n' ' ')
sent=$(grep '^names:' "$work/log.1" 2>/dev/null | wc -w)
if [ "$got_topics" = "$exp_topics" ] && [ "$sent" -eq 20 ]; then
  pass "exactly the 19 D5 topics"
else
  fail "exactly the 19 D5 topics" "state '$got_topics', words sent $sent (expected 20 with the names: label)"
fi

if grep -q "$want_desc" "$work/out.1" && grep -q "$want_home" "$work/out.1" && grep -q 'read-back' "$work/out.1"; then
  pass "read-back printed"
else
  fail "read-back printed" "no read-back in output"
fi

# second run on the same state: no write at all
run_script 2
rc=$?
if [ "$rc" -ne 0 ]; then
  fail "second run exits 0" "exit $rc"
elif [ -f "$work/log.2" ] && grep -q '^gh repo view' "$work/log.2" && ! grep -qE '^(gh repo edit|gh api|names:)' "$work/log.2"; then
  pass "second run writes nothing"
else
  fail "second run writes nothing" "writes: $(grep -E '^(gh repo edit|gh api|names:)' "$work/log.2" 2>/dev/null | head -n 3)"
fi

if grep -qiE 'minisign|secret|password|credential' "$script"; then
  fail "no secret is read" "the script names a secret or a credential"
else
  pass "no secret is read"
fi

[ "$fails" -eq 0 ]
