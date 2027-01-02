#!/usr/bin/env bash
# Shared settings and helpers for the gabo-reviewer scripts. Source it; do not
# run it. Follows the vulcam pr-reviewer pattern in single-user mode (TRD D20).
# External binaries are injectable so tests run offline with stubs:
#   REVIEWER_GH (default gh), REVIEWER_CLAUDE (default claude),
#   REVIEWER_PI (default pi), REVIEWER_CODEX (default codex),
#   REVIEWER_OPENCODE (default opencode), REVIEWER_GABO_BIN (default gabo).
#
# Settings, highest first: the environment, the private env file, the
# skill's config.env, gabo.yaml on the integration branch (read from the
# reviewer's own clean checkout of it, never from a PR head), built-in
# defaults. reviewer.sh exports the resolved values to its child scripts.

reviewer_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"

# load_kv_file <file> [secret]: reads KEY=value lines (never executed as
# shell) and exports each REVIEWER_*/token key that is not already set in the
# environment, so the environment always wins. With `secret` (the private env
# file only) it also reads OPENCODE_API_KEY, the OpenCode reviewer's key.
load_kv_file() {
  local line key value keys='REVIEWER_[A-Z0-9_]+|CLAUDE_CODE_OAUTH_TOKEN'
  [[ "${2:-}" != secret ]] || keys+='|OPENCODE_API_KEY'
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ "$line" =~ ^[[:space:]]*(#|$) ]] && continue
    [[ "$line" =~ ^([A-Z][A-Z0-9_]*)=(.*)$ ]] || continue
    key="${BASH_REMATCH[1]}"
    value="${BASH_REMATCH[2]}"
    [[ "$key" =~ ^($keys)$ ]] || continue
    [[ -n "${!key+set}" ]] && continue
    printf -v "$key" '%s' "$value"
    export "${key?}"
  done <"$1"
}

# yaml_get <file> <dotted.key>: prints a scalar, or one line per list item
# (block "- x" or flow "[x, y]"), from the small YAML subset gabo.yaml uses.
# Comments and surrounding quotes are dropped; a missing key prints nothing.
read -r -d '' _yaml_awk <<'AWK'
function trim(s) { gsub(/^[ \t]+|[ \t]+$/, "", s); return s }
function unq(s) {
  if (s ~ /^".*"$/ || s ~ /^\047.*\047$/) s = substr(s, 2, length(s) - 2)
  return s
}
function nocomment(s,   q, i) {
  q = substr(s, 1, 1)
  if (q == "\"" || q == "\047") {
    i = index(substr(s, 2), q)
    if (i) return substr(s, 1, i + 1)
    return s
  }
  sub(/[ \t]+#.*$/, "", s)
  return s
}
/^[ \t]*(#|$)/ { next }
{
  match($0, /^ */); ind = RLENGTH; line = substr($0, ind + 1)
  if (inlist) {
    if (line ~ /^-([ \t]|$)/ && ind >= listind) {
      v = unq(trim(nocomment(trim(substr(line, 2)))))
      if (v != "") print v
      next
    }
    inlist = 0
  }
  if (line ~ /^-/) next
  if (!match(line, /^("[^"]*"|[^ \t:#"][^:#]*):([ \t]|$)/)) next
  k = substr(line, 1, RLENGTH); sub(/:[ \t]*$/, "", k); k = unq(trim(k))
  rest = trim(nocomment(trim(substr(line, RLENGTH + 1))))
  while (n > 0 && inds[n] >= ind) n--
  n++; keys[n] = k; inds[n] = ind
  p = keys[1]; for (i = 2; i <= n; i++) p = p "." keys[i]
  if (p != want) next
  if (rest == "") { inlist = 1; listind = ind; next }
  if (rest ~ /^\[.*\]$/) {
    m = split(substr(rest, 2, length(rest) - 2), a, ",")
    for (i = 1; i <= m; i++) { v = unq(trim(a[i])); if (v != "") print v }
    next
  }
  print unq(rest)
}
AWK
yaml_get() {
  [[ -r "$1" ]] || return 0
  awk -v want="$2" "$_yaml_awk" "$1"
}

# frontmatter_get <file> <dotted.key>: yaml_get on the "---" frontmatter.
frontmatter_get() {
  [[ -r "$1" ]] || return 0
  yaml_get <(awk 'NR == 1 && $0 != "---" { exit } NR > 1 && $0 == "---" { exit } NR > 1 { print }' "$1") "$2"
}

# caller_yaml <key>: a key of gabo.yaml at the top of the caller's checkout.
# Used only to find the repository and its integration branch; every other
# repository setting comes from the reviewer's own checkout of that branch.
caller_yaml() {
  local top
  top="$(git rev-parse --show-toplevel 2>/dev/null)" || return 0
  yaml_get "$top/gabo.yaml" "$1"
}

# Secrets (CLAUDE_CODE_OAUTH_TOKEN, REVIEWER_GH_TOKEN, OPENCODE_API_KEY) live
# only in a private env file outside the skill; refused unless it is mode 600
# and ours. An empty OPENCODE_API_KEY in the environment counts as unset, so
# the env file still provides it.
REVIEWER_ENV_FILE="${REVIEWER_ENV_FILE:-${XDG_CONFIG_HOME:-$HOME/.config}/gabo/reviewer.env}"
[[ -n "${OPENCODE_API_KEY:-}" ]] || unset OPENCODE_API_KEY
if [[ -f "$REVIEWER_ENV_FILE" ]]; then
  if [[ "$(stat -c '%a %u' "$REVIEWER_ENV_FILE")" != "600 $(id -u)" ]]; then
    echo "PREFLIGHT-FAILED $REVIEWER_ENV_FILE must be mode 600 and owned by $(id -un)" >&2
    exit 2
  fi
  load_kv_file "$REVIEWER_ENV_FILE" secret
fi
# Non-secret defaults shipped with the skill.
[[ -f "$reviewer_dir/config.env" ]] && load_kv_file "$reviewer_dir/config.env"

GH="${REVIEWER_GH:-gh}"
CLAUDE="${REVIEWER_CLAUDE:-claude}"
PI="${REVIEWER_PI:-pi}"
CODEX="${REVIEWER_CODEX:-codex}"
OPENCODE="${REVIEWER_OPENCODE:-opencode}"
GABO_BIN="${REVIEWER_GABO_BIN:-gabo}"
ISOLATION_TEST="${REVIEWER_ISOLATION_TEST:-$reviewer_dir/isolation-test.sh}"
GABO_INSTALL="${REVIEWER_GABO_INSTALL:-github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo}"
REPO="${REVIEWER_REPO:-$(caller_yaml repo.name | head -n 1)}"
BASE_BRANCH="${REVIEWER_BASE_BRANCH:-$(caller_yaml repo.integration_branch | head -n 1)}"
BASE_BRANCH="${BASE_BRANCH:-dev}"
INTEGRATION_BRANCH="$(caller_yaml repo.integration_branch | head -n 1)"
INTEGRATION_BRANCH="${INTEGRATION_BRANCH:-dev}"

# intent_dir_exists <branch>: 0 when docs/product/intents/<branch> exists on
# the integration branch, 1 when the API confirms it is missing (HTTP 404),
# 2 when the check itself failed (auth, network). Callers refuse in both
# non-zero cases but report them differently, so a transient error is never
# misdiagnosed as a missing folder.
intent_dir_exists() {
  local err
  err="$("$GH" api "repos/$REPO/contents/docs/product/intents/$1?ref=$INTEGRATION_BRANCH" 2>&1 >/dev/null)" && return 0
  [[ "$err" == *"Not Found"* ]] && return 1
  return 2
}

# validate_base_branch: the caller's base must be the integration branch or an
# intent folder existing under docs/product/intents/ on it (intent 0032 S6).
# Prints nothing and returns 0 when accepted; prints the skip reason and
# returns 1 otherwise, so callers skip without verdict or merge.
validate_base_branch() {
  [[ "$BASE_BRANCH" == "$INTEGRATION_BRANCH" ]] && return 0
  [[ "$BASE_BRANCH" =~ ^[0-9]{4}-[A-Za-z0-9._-]+$ ]] || {
    echo "base $BASE_BRANCH is not the integration branch nor an <NNNN-slug> intent branch; refusing without verdict or merge"
    return 1
  }
  intent_dir_exists "$BASE_BRANCH"
  local rc=$?
  [[ $rc == 0 ]] && return 0
  if [[ $rc == 2 ]]; then
    echo "base $BASE_BRANCH could not be verified (the intent-folder check failed); refusing without verdict or merge"
  else
    echo "base $BASE_BRANCH is not the integration branch and docs/product/intents/$BASE_BRANCH does not exist on $INTEGRATION_BRANCH; refusing without verdict or merge"
  fi
  return 1
}
MODE="${REVIEWER_MODE:-single-user}"
BOT_LOGIN="${REVIEWER_BOT_LOGIN:-}"
WORKDIR="${GABO_REVIEWER_STATE_DIR:-${XDG_STATE_HOME:-$HOME/.local/state}/gabo/reviewer}"
STATE="$WORKDIR/state"
# The reviewer's repository state carries the repository as <owner>__<repo>, the
# qualifier pr_worktree_name gives the worktrees, so two repositories that share
# one state dir share no mirror, PR ref or base checkout (intent 0026 S11). A
# mirror, refs and base checkout from before (repo.git, refs/remotes/pr/<n>,
# base) are left in place and read only by the legacy worktree removal.
REPO_KEY="${REPO/\//__}"
MIRROR_DIR="$WORKDIR/$REPO_KEY.git"
BASE_DIR="$WORKDIR/base-$REPO_KEY"
PR_REF_PREFIX="refs/remotes/pr/$REPO_KEY"
MAX_ATTEMPTS="${REVIEWER_MAX_ATTEMPTS:-2}"
CHECK_TIMEOUT="${REVIEWER_CHECK_TIMEOUT:-1800}"
REVIEW_TIMEOUT="${REVIEWER_REVIEW_TIMEOUT:-900}"
HEAD_TIMEOUT="${REVIEWER_HEAD_TIMEOUT:-7200}"
CLAUDE_MODEL="${REVIEWER_CLAUDE_MODEL:-}"
CLAUDE_MAX_TURNS="${REVIEWER_CLAUDE_MAX_TURNS:-40}"
# Empty: the owner's default Pi model (settings.json in the Pi agent dir).
PI_MODEL="${REVIEWER_PI_MODEL:-}"
# Empty: the owner's default Codex model.
CODEX_MODEL="${REVIEWER_CODEX_MODEL:-}"
# Empty: the owner's default OpenCode model (provider/model[#variant]).
OPENCODE_MODEL="${REVIEWER_OPENCODE_MODEL:-}"
DIFF_MAX_BYTES="${REVIEWER_DIFF_MAX_BYTES:-200000}"
MERGE_TRIES="${REVIEWER_MERGE_TRIES:-5}"
# Days an open PR's worktree may stay unused before prune removes it.
KEEP_DAYS="${REVIEWER_KEEP_DAYS:-7}"
# Size the Go caches and check-home may reach together before prune trims them.
CACHE_MAX="${REVIEWER_CACHE_MAX:-1G}"
MERGE_DELAY="${REVIEWER_MERGE_DELAY:-3}"
REMOTE_URL="${REVIEWER_REMOTE_URL:-https://github.com/$REPO.git}"
# The trusted install locations: the engine-neutral user-level copy (TRD 9.4)
# and the runtime's skills dir, which links or holds it.
TRUSTED_DIRS=("${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer/scripts"
  "$HOME/.claude/skills/gabo-reviewer/scripts")
# Paths a human always merges, whatever review.human_only_paths says: the
# catalog version stamp and the catalog copy (TRD 9.4, issue #79).
BUILTIN_STAMP=".gabo/VERSION"
BUILTIN_CATALOG=".gabo/skills/"
# The review checks and profiles of the project (intent 0046 S13): a change
# to them counts for review only after a human merges it, whatever
# review.human_only_paths lists.
BUILTIN_REVIEW=".gabo/review/"
# The reviewer's own source (any skills/gabo-reviewer/ dir, like the embedded
# copy in gabo-ai) is human-only too: a PR may not weaken its own gate.
BUILTIN_REVIEWER="skills/gabo-reviewer/"
# The Claude Code token is kept in a shell variable, out of the environment:
# only the review step gets it, inside its scrubbed `env -i`.
CLAUDE_TOKEN="${CLAUDE_CODE_OAUTH_TOKEN:-}"
unset CLAUDE_CODE_OAUTH_TOKEN
# The OpenCode key likewise: OpenCode v2 keeps logins in its database and
# never writes auth.json, so OPENCODE_API_KEY is the OpenCode reviewer's only
# credential; only the OpenCode review step gets it, inside its `env -i`.
OPENCODE_KEY="${OPENCODE_API_KEY:-}"
unset OPENCODE_API_KEY
# The owner's OpenCode login database, resolved from the owner's own environment
# before the scrubbed engine env (issue #1442): the engine reads it in place
# through OPENCODE_DB; it is never copied, read or opened by the reviewer.
OPENCODE_OWNER_DB="${OPENCODE_DB:-${XDG_DATA_HOME:-$HOME/.local/share}/opencode/opencode.db}"
# Prefer the reviewer-specific token so a generic GH_TOKEN of another account
# is never used by accident.
[[ -z "${REVIEWER_GH_TOKEN:-}" ]] || export GH_TOKEN="$REVIEWER_GH_TOKEN"

TESTS_CONTEXT="reviewer/tests"
REVIEW_CONTEXT="reviewer/review"
VERDICT_CLEAN="No blocking issues found."
VERDICT_BLOCKING="Blocking issues found."
FOOTER="🤖 gabo reviewer"
UPGRADE_REPORT="upgrade PR: only config validated, human merge required"

# apply_repo_settings: the repository-level settings from REVIEWER_* (set by
# the environment or by load_base_config).
apply_repo_settings() {
  CHECKS_SPEC="${REVIEWER_CHECKS:-}"
  AUTO_MERGE="${REVIEWER_AUTO_MERGE:-false}"
  HUMAN_ONLY_PATHS="${REVIEWER_HUMAN_ONLY_PATHS-.claude/ .github/ gabo.yaml AGENTS.md CLAUDE.md}"
  PLACEMENT="${REVIEWER_PLACEMENT:-local}"
  AGENT_DIRS="${REVIEWER_AGENT_DIRS:-}"
  # Names (never values) of the variables passed from the reviewer's own
  # environment into the checks (review.check_env).
  CHECK_ENV="${REVIEWER_CHECK_ENV:-}"
  MINIMUM="${REVIEWER_MINIMUM:-none}"
  # The reviewer posts with the owner's own login, which the owner and the
  # coders also use, so a verdict comment counts only with this marker on a
  # line of its own AND from BOT_LOGIN. Trust-based in single-user mode.
  MARKER="${REVIEWER_MARKER:-gbai-reviewer-bot}"
  MARKER_PREFIX="<!-- $MARKER"
  NEEDS_HUMAN_MARKER="<!-- $MARKER:needs-human-merge -->"
  # The review engine (runtimes.reviewer) and, for pi only, the name of the
  # env var whose value reaches the review step instead of the owner's login.
  ENGINE="${REVIEWER_ENGINE:-claude}"
  # true once reviewer.sh resolved runtimes.reviewer session to its argument.
  SESSION_ENGINE=false
  PI_CREDENTIAL_ENV="${REVIEWER_PI_CREDENTIAL_ENV:-}"
}
apply_repo_settings

# verdict_marker <sha>: the hidden marker that signs one reviewed head.
verdict_marker() { printf '%s sha=%s -->' "$MARKER_PREFIX" "$1"; }

# bot_footer <sha>: the block that ends every verdict comment; the visible
# footer is the last line.
bot_footer() { printf '\n%s\n%s\n' "$(verdict_marker "$1")" "$FOOTER"; }

# The jq definition of the head a comment signs: the sha of its last line
# that is exactly a verdict marker, or null.
_marker_sha_jq='def marker_sha: [.body | split("\n")[] | sub("\r$"; "")
  | select(startswith($p) and endswith(" -->")) | ltrimstr($p) | rtrimstr(" -->")
  | select(test("^[0-9a-f]{40}$"))] | last;'

# latest_bot_verdict <comments json> <head commit date>: from a REST list of
# issue comments, the newest one by BOT_LOGIN that carries a verdict marker
# on a line of its own and was created after the head commit. Prints
# "<clean|blocking|other> <sha from its marker>", or nothing.
latest_bot_verdict() {
  jq -r --arg l "$BOT_LOGIN" --arg d "$2" --arg clean "$VERDICT_CLEAN" --arg blocking "$VERDICT_BLOCKING" \
    --arg p "$MARKER_PREFIX sha=" "$_marker_sha_jq"'
    [.[] | select(.user.login == $l and .created_at > $d) | select(marker_sha != null)]
    | sort_by(.created_at) | last // empty
    | (.body | split("\n") | map(gsub("^\\s+|\\s+$"; "")) | map(select(. != "")) | first // "") as $first
    | "\(if $first == $clean then "clean" elif $first == $blocking then "blocking" else "other" end) \(marker_sha)"' <<<"$1"
}

# has_verdict_comment <comments json> <sha>: true when a comment by BOT_LOGIN
# already signs <sha> with the marker (one verdict per head, R26).
has_verdict_comment() {
  [[ "$(jq -r --arg l "$BOT_LOGIN" --arg s "$2" --arg p "$MARKER_PREFIX sha=" "$_marker_sha_jq"'
    [.[] | select(.user.login == $l) | select(marker_sha == $s)] | length' <<<"$1" 2>/dev/null)" =~ ^[1-9] ]]
}

now_utc() { echo "${REVIEWER_NOW:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"; }
is_number() { [[ "$1" =~ ^[1-9][0-9]*$ ]]; }

# log_event <event> <detail>: one line to stdout and to the state log.
log_event() {
  mkdir -p "$STATE"
  local line
  line="$(now_utc) $1 $(tr '\r\n\t' '   ' <<<"$2" | sed -E 's/[[:space:]]+/ /g; s/ $//')"
  echo "$line"
  echo "$line" >>"$STATE/reviewer.log"
}

# parse_checks: one check per line on stdout, from CHECKS_SPEC (';'-separated).
parse_checks() {
  local item
  IFS=';' read -ra _items <<<"$CHECKS_SPEC"
  for item in "${_items[@]}"; do
    item="$(sed -E 's/^[[:space:]]+|[[:space:]]+$//g' <<<"$item")"
    [[ -n "$item" ]] && printf '%s\n' "$item"
  done
}

# is_gabo_check <argv0> <argv1>: true for a "gabo check" entry of
# review.checks, which runs with GABO_BIN.
is_gabo_check() { [[ "$1" == gabo && "$2" == check ]]; }

# is_builtin_human_only <path>: true for the reviewer's own paths, which
# always need a human merge, even on a proven intent pour (intent 0032 A1).
# is_human_only <path>: true when a human must merge a change to <path>.
is_builtin_human_only() {
  local p="$1"
  [[ "$p" == "$BUILTIN_STAMP" || "$p" == "$BUILTIN_CATALOG"* || "$p" == "$BUILTIN_REVIEW"* ]] && return 0
  [[ "$p" == "$BUILTIN_REVIEWER"* || "$p" == */"$BUILTIN_REVIEWER"* ]] && return 0
  return 1
}

# is_proof_doc <path>: true for an intent's proof.md, docs/product/intents/<intent>/proof.md.
# A person merges a change to it whatever review.human_only_paths says, and also
# on a proven intent pour (intent 0048 S7, D5); the merge gate holds it apart
# from the built-in paths, so a pour's own approval never covers it.
is_proof_doc() {
  local rest="${1#docs/product/intents/}"
  [[ "$1" == docs/product/intents/* && "$rest" == */proof.md && -n "${rest%/proof.md}" && "${rest%/proof.md}" != */* ]]
}

# proof_close_state <proof.md text>: prints "close" when the proof table (the ten
# columns of the template, intent 0048 S1) has a row whose when is close, "none"
# when every row is pr, and "unreadable" for anything else. The rule is fail
# closed and structural (intent 0048 S12): HTML comments are removed first (a
# close cell inside one still holds), CRLF is read as LF, and a pipe line must
# belong to a table, a header followed by a separator and the rows after it, up
# to a blank line. The one proof table needs outer pipes, the exact header, at
# least one row, and a when of exactly pr or close in every row. Any other table
# with a cell that starts with when, any other table that says close, and any
# pipe line outside a table make the document unreadable, whatever its id. A pipe
# written \| splits no cell.
proof_close_state() {
  printf '%s\n' "$1" | awk '
    function norm(v) { gsub(/[*_`]/, "", v); gsub(/^[ \t]+|[ \t]+$/, "", v); return tolower(v) }
    function cells(line, arr,   q, n, i, v, parts, k, lead, trail) {
      q = line
      sub(/^[ \t>]+/, "", q); sub(/[ \t]+$/, "", q)
      gsub(/\\\|/, "@PIPE@", q)
      lead = (substr(q, 1, 1) == "|"); trail = (substr(q, length(q), 1) == "|")
      n = split(q, parts, "|"); k = 0
      for (i = (lead ? 2 : 1); i <= (trail ? n - 1 : n); i++) {
        v = parts[i]; gsub(/@PIPE@/, "|", v); gsub(/^[ \t]+|[ \t]+$/, "", v); arr[++k] = v
      }
      return k
    }
    function issep(arr, k,   i) {
      if (k == 0) return 0
      for (i = 1; i <= k; i++) if (arr[i] !~ /^:?-+:?$/) return 0
      return 1
    }
    function outer(line,   q) {
      q = line; sub(/^[ \t>]+/, "", q); sub(/[ \t]+$/, "", q)
      return substr(q, 1, 1) == "|" && substr(q, length(q), 1) == "|"
    }
    function close_block() {
      if (mode == "block" && inproof && rows == 0) bad = 1
      mode = ""; inproof = 0; rows = 0
    }
    { all = all $0 "\n" }
    END {
      gsub(/\r/, "", all)
      s = all; out = ""
      while ((i = index(s, "<!--")) > 0) {
        out = out substr(s, 1, i - 1)
        rest = substr(s, i + 4)
        j = index(rest, "-->")
        if (j == 0) { bad = 1; s = ""; break }
        if (substr(rest, 1, j - 1) ~ /\|/ && tolower(substr(rest, 1, j - 1)) ~ /close/) bad = 1
        s = substr(rest, j + 3)
      }
      out = out s
      n = split(out, L, "\n")
      want = "id|requirement|kind|tool|services|steps|should see|who|when|check"
      mode = ""; inproof = 0; rows = 0; found = 0; ncols = 0; closerows = 0
      for (i = 1; i <= n; i++) {
        line = L[i]
        if (line ~ /^[ \t>]*$/ || index(line, "|") == 0) { close_block(); continue }
        k = cells(line, c)
        if (mode == "block") {
          if (issep(c, k)) continue
          if (inproof) {
            if (!outer(line) || k != ncols) { bad = 1; close_block(); continue }
            rows++
            w = c[9]; gsub(/`/, "", w)
            if (w == "close") closerows++
            else if (w != "pr") bad = 1
            continue
          }
          if (tolower(line) ~ /close/) bad = 1
          continue
        }
        nk = 0
        if (i < n && index(L[i + 1], "|") > 0) nk = cells(L[i + 1], d)
        if (nk > 0 && issep(d, nk)) {
          close_block()
          hdr = ""
          for (h = 1; h <= k; h++) hdr = hdr (h > 1 ? "|" : "") c[h]
          if (outer(line) && hdr == want) {
            if (found) bad = 1
            found = 1; inproof = 1; ncols = k
          } else {
            for (h = 1; h <= k; h++) if (norm(c[h]) ~ /^when/) bad = 1
            if (tolower(line) ~ /close/) bad = 1
          }
          mode = "block"
          continue
        }
        bad = 1
      }
      close_block()
      if (!found || bad) print "unreadable"
      else if (closerows > 0) print "close"
      else print "none"
    }
  '
}

is_human_only() {
  local p="$1" entry
  is_builtin_human_only "$p" && return 0
  for entry in $HUMAN_ONLY_PATHS; do
    if [[ "$entry" == */ ]]; then
      [[ "$p" == "$entry"* ]] && return 0
    else
      [[ "$p" == "$entry" || "$p" == */"$entry" ]] && return 0
    fi
  done
  return 1
}

# version_at_least <have> <minimum>: true when the binary version <have>
# (x.y.z, optional leading v; a pre-release is older than its release) is at
# least <minimum> (x.y.z). Anything else, like "dev", is not.
version_at_least() {
  local min="$2" core pre
  [[ "$min" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || return 1
  [[ "$1" =~ ^v?([0-9]+\.[0-9]+\.[0-9]+)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$ ]] || return 1
  core="${BASH_REMATCH[1]}"
  pre="${BASH_REMATCH[2]}"
  if [[ "$core" == "$min" ]]; then
    [[ -z "$pre" ]]
    return
  fi
  [[ "$(printf '%s\n%s\n' "$core" "$min" | sort -V | tail -n 1)" == "$core" ]]
}

# repo_copy_problem: prints why these scripts are a copy inside the
# repository under review (a PR could have written them), or nothing.
repo_copy_problem() {
  local top caller_top
  top="$(git -C "$reviewer_dir" rev-parse --show-toplevel 2>/dev/null)" || return 0
  caller_top="$(git rev-parse --show-toplevel 2>/dev/null)"
  if [[ -f "$top/gabo.yaml" || "$top" == "$caller_top" ]] ||
    git -C "$top" remote -v 2>/dev/null | grep -qiF "/$REPO"; then
    echo "the reviewer scripts at $reviewer_dir are inside the repository under review ($top); run the user-level copy"
  fi
}

# trust_problem: prints why the scripts may not be trusted, or nothing. A PR
# cannot change files under the user-level skill dirs, so the code that
# reviews stays out of reach of the code under review, as long as it runs from
# there and nobody else can write it.
trust_problem() {
  local d real ok=false f
  for d in "${TRUSTED_DIRS[@]}"; do
    real="$(realpath -e -- "$d" 2>/dev/null)" || continue
    [[ "$reviewer_dir" == "$real" ]] && ok=true
  done
  [[ "$ok" == true ]] ||
    { echo "the reviewer scripts run from $reviewer_dir, not from the user-level skill ${TRUSTED_DIRS[0]}"; return; }
  for f in "$reviewer_dir/.." "$reviewer_dir" "$reviewer_dir"/*.sh "$reviewer_dir/config.env"; do
    [[ -e "$f" ]] || continue
    [[ "$(stat -c '%u' "$f")" == "$(id -u)" ]] || { echo "$f is not owned by $(id -un)"; return; }
    [[ -z "$(find "$f" -maxdepth 0 -perm /022 2>/dev/null)" ]] || { echo "$f is writable by group or others"; return; }
  done
}

# is_engine <word>: true for one of the four review engines.
is_engine() { [[ "$1" =~ ^(claude|codex|pi|opencode)$ ]]; }

# engine_arg_shape_problem <value>: prints why the value of the reviewer.sh
# `engine` argument is not one of the four engines, or nothing. A value that
# is not a bare lowercase word is never echoed back.
engine_arg_shape_problem() {
  [[ "$1" =~ ^[a-z]+$ ]] || { echo "the engine argument must be a bare lowercase word"; return; }
  is_engine "$1" || echo "the engine argument must be claude, codex, pi or opencode, got '$1'"
}

# engine_arg_problem <true|false: argument given> <engine>: after
# load_base_config, prints why the engine argument does not fit the
# configured reviewer, or nothing (intent 0013 S11, D5). The argument is
# accepted only when runtimes.reviewer on the integration branch (or
# REVIEWER_ENGINE, which stands in for it) is session, and only for an engine
# listed in runtimes.assistant on the integration branch; session without it
# is refused. The PR head's gabo.yaml never counts.
engine_arg_problem() {
  local source listed
  if [[ "$ENGINE" != session ]]; then
    [[ "$1" == true ]] || return 0
    source="runtimes.reviewer on $BASE_BRANCH"
    [[ "${ENGINE_FROM_ENV:-false}" != true ]] || source="REVIEWER_ENGINE"
    echo "the engine argument is accepted only when runtimes.reviewer is session; $source is $ENGINE"
    return
  fi
  [[ "$1" == true ]] ||
    { echo "runtimes.reviewer on $BASE_BRANCH is session: pass the engine of the requesting wave as engine <claude|codex|pi|opencode>"; return; }
  listed="$(yaml_get "$BASE_DIR/gabo.yaml" runtimes.assistant | awk '$0 != "" && !seen[$0]++' | paste -sd' ' -)"
  [[ " $listed " == *" $2 "* ]] ||
    echo "engine $2 is not listed in runtimes.assistant on $BASE_BRANCH ($listed)"
}

# engine_role: how the preflight names the review engine.
engine_role() {
  if [[ "${SESSION_ENGINE:-false}" == true ]]; then
    echo "runtimes.reviewer session (engine $ENGINE)"
  else
    echo "runtimes.reviewer $ENGINE"
  fi
}

# validate_static [unresolved]: the settings that do not depend on the
# repository.
validate_static() {
  local n
  [[ "$REPO" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] ||
    { echo "no repository: set REVIEWER_REPO or run from a checkout whose gabo.yaml sets repo.name (got '${REPO}')"; return; }
  [[ "$BASE_BRANCH" =~ ^[A-Za-z0-9._/-]+$ ]] || { echo "REVIEWER_BASE_BRANCH has unexpected characters"; return; }
  [[ "$BASE_BRANCH" != main && "$BASE_BRANCH" != master ]] ||
    { echo "REVIEWER_BASE_BRANCH must be the integration branch, never $BASE_BRANCH"; return; }
  [[ "$MODE" != isolated ]] ||
    { echo "REVIEWER_MODE=isolated belongs to the reviewer_placement adapter; these scripts run single-user mode only"; return; }
  [[ "$MODE" == single-user ]] || { echo "REVIEWER_MODE must be single-user"; return; }
  # session is a valid runtimes.reviewer only before reviewer.sh resolves it
  # to the engine argument (validate_static unresolved); the child scripts
  # always get the resolved engine.
  is_engine "$ENGINE" || [[ "$ENGINE" == session && "${1:-}" == unresolved ]] ||
    { echo "REVIEWER_ENGINE must be claude, codex, pi or opencode (runtimes.reviewer), got '$ENGINE'"; return; }
  [[ "$PI_CREDENTIAL_ENV" =~ ^([A-Z_][A-Z0-9_]*)?$ ]] ||
    { echo "review.pi_credential_env must be an environment variable name (got '$PI_CREDENTIAL_ENV')"; return; }
  [[ ! "$PI_CREDENTIAL_ENV" =~ ^(PATH|HOME|TERM|NO_COLOR|PI_CODING_AGENT_DIR)$ ]] ||
    { echo "review.pi_credential_env may not name $PI_CREDENTIAL_ENV, which the review step sets itself"; return; }
  [[ -z "$BOT_LOGIN" || "$BOT_LOGIN" =~ ^[A-Za-z0-9-]+(\[bot\])?$ ]] || { echo "REVIEWER_BOT_LOGIN must be a GitHub login"; return; }
  [[ "$GABO_BIN" =~ ^[A-Za-z0-9._/-]+$ ]] || { echo "REVIEWER_GABO_BIN has unexpected characters"; return; }
  [[ "$GABO_INSTALL" =~ ^[A-Za-z0-9._/-]+$ ]] || { echo "REVIEWER_GABO_INSTALL has unexpected characters"; return; }
  for n in MAX_ATTEMPTS CHECK_TIMEOUT REVIEW_TIMEOUT HEAD_TIMEOUT CLAUDE_MAX_TURNS MERGE_TRIES DIFF_MAX_BYTES; do
    is_number "${!n}" || { echo "REVIEWER_$n must be a positive integer (got '${!n}')"; return; }
  done
  [[ "$MERGE_DELAY" =~ ^[0-9]+$ ]] || { echo "REVIEWER_MERGE_DELAY must be a whole number of seconds"; return; }
  [[ "$CLAUDE_MODEL" =~ ^[][A-Za-z0-9._:@-]*$ ]] || { echo "REVIEWER_CLAUDE_MODEL has unexpected characters"; return; }
  [[ "$PI_MODEL" =~ ^[A-Za-z0-9._:@/-]*$ ]] || { echo "REVIEWER_PI_MODEL has unexpected characters"; return; }
  [[ "$CODEX_MODEL" =~ ^[A-Za-z0-9._:@/-]*$ ]] || { echo "REVIEWER_CODEX_MODEL has unexpected characters"; return; }
  [[ "$OPENCODE_MODEL" =~ ^[A-Za-z0-9._:@/#-]*$ ]] || echo "REVIEWER_OPENCODE_MODEL has unexpected characters"
}

# check_env_reserved <name>: true for a name review.check_env may not list:
# the variables the reviewer sets for the checks itself and its credentials.
check_env_reserved() {
  case "$1" in
    PATH | HOME | CI | GOCACHE | GOMODCACHE | GOPATH | GABO_UPGRADE_PR | GH_* | GITHUB_* | CLAUDE_* | REVIEWER_*) return 0 ;;
  esac
  return 1
}

# validate_config: prints the first problem, or nothing.
validate_config() {
  local problem entry
  problem="$(validate_static)"
  [[ -z "$problem" ]] || { echo "$problem"; return; }
  [[ "$PLACEMENT" == local ]] ||
    { echo "reviewer.placement $PLACEMENT is planned for a later release; only local runs here"; return; }
  [[ "$MARKER" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]] || { echo "reviewer.signing.marker must be one word (got '$MARKER')"; return; }
  [[ "$AUTO_MERGE" =~ ^(true|false)$ ]] || { echo "review.auto_merge must be true or false"; return; }
  [[ -n "$(parse_checks)" ]] || { echo "review.checks is empty"; return; }
  for entry in $CHECK_ENV; do
    [[ "$entry" =~ ^[A-Z_][A-Z0-9_]*$ ]] ||
      { echo "review.check_env entry $entry must be an environment variable name"; return; }
    ! check_env_reserved "$entry" || { echo "review.check_env entry $entry is reserved for the reviewer"; return; }
    [[ "$entry" != "$PI_CREDENTIAL_ENV" ]] ||
      { echo "review.check_env entry $entry is review.pi_credential_env, the review engine's credential"; return; }
  done
  for entry in $AGENT_DIRS; do
    [[ "$entry" =~ ^[A-Za-z0-9._-][A-Za-z0-9._/-]*/$ && ! "$entry" =~ (^|/)\.\.(/|$) ]] ||
      { echo "agent directory $entry must stay inside the repository"; return; }
  done
}

# sync_base: fetches the integration branch into the reviewer's own mirror and
# moves its own checkout ($BASE_DIR) to the tip. Prints the problem and fails
# when that checkout is not a clean checkout of the integration branch.
sync_base() {
  local mirror="$MIRROR_DIR" base_ref="refs/remotes/origin/$BASE_BRANCH"
  mkdir -p "$STATE/locks" || { echo "cannot create $STATE"; return 1; }
  (
    flock 7
    if [[ ! -d "$mirror" ]]; then
      git init -q --bare "$mirror" && git -C "$mirror" remote add origin "$REMOTE_URL" ||
        { echo "cannot create the reviewer's mirror $mirror"; exit 1; }
    fi
    git -C "$mirror" remote set-url origin "$REMOTE_URL" 2>/dev/null
    git -C "$mirror" fetch -q --no-tags origin "+refs/heads/$BASE_BRANCH:$base_ref" >/dev/null 2>&1 ||
      { echo "could not fetch $BASE_BRANCH from $REMOTE_URL"; exit 1; }
    tip="$(git -C "$mirror" rev-parse "$base_ref")"
    if [[ -e "$BASE_DIR" ]]; then
      [[ "$(realpath -e -- "$(git -C "$BASE_DIR" rev-parse --git-common-dir 2>/dev/null)" 2>/dev/null)" == "$(realpath -e -- "$mirror")" ]] ||
        { echo "$BASE_DIR is not the reviewer's checkout of $BASE_BRANCH"; exit 1; }
      dirty="$(git -C "$BASE_DIR" status --porcelain --untracked-files=all 2>&1)" ||
        { echo "cannot read the reviewer's checkout of $BASE_BRANCH at $BASE_DIR"; exit 1; }
      [[ -z "$dirty" ]] ||
        { echo "the reviewer's checkout of $BASE_BRANCH at $BASE_DIR is not clean: $(head -n 3 <<<"$dirty" | paste -sd, -)"; exit 1; }
      git -C "$BASE_DIR" checkout -q --detach "$tip" >/dev/null 2>&1 ||
        { echo "could not move the reviewer's checkout of $BASE_BRANCH to $tip"; exit 1; }
    else
      git -C "$mirror" worktree prune >/dev/null 2>&1
      git -C "$mirror" worktree add -q --detach "$BASE_DIR" "$tip" >/dev/null 2>&1 ||
        { echo "could not check out $BASE_BRANCH at $BASE_DIR"; exit 1; }
    fi
    [[ "$(git -C "$BASE_DIR" rev-parse HEAD 2>/dev/null)" == "$tip" ]] ||
      { echo "the reviewer's checkout at $BASE_DIR is not at the $BASE_BRANCH tip"; exit 1; }
  ) 7>"$STATE/locks/mirror.lock"
}

# declared_agent_dirs: the agent directories that the runtime skills of the
# engine set declare (metadata.agent_dir), from the catalog copy on the
# integration branch, one per line with a final "/". The engine set mirrors
# engineconfig.Engines (intent 0013 S2, D2): runtimes.coder, runtimes.reviewer
# and every engine listed in runtimes.assistant, each once; session adds no
# engine.
declared_agent_dirs() {
  local y="$BASE_DIR/gabo.yaml" rt f d
  for rt in $({ yaml_get "$y" runtimes.coder; yaml_get "$y" runtimes.reviewer; yaml_get "$y" runtimes.assistant; } |
    awk '$0 != "" && $0 != "session" && !seen[$0]++'); do
    for f in "$BASE_DIR"/.gabo/{skills,runtimes}/gabo-runtime-"$rt"/SKILL.md; do
      d="$(frontmatter_get "$f" metadata.agent_dir | head -n 1)"
      [[ -n "$d" ]] && printf '%s/\n' "${d%/}"
    done
  done | sort -u
}

# load_base_config: the repository settings from gabo.yaml in the reviewer's
# checkout of the integration branch, for every REVIEWER_* key the
# environment does not set; exported so the child scripts see the same.
load_base_config() {
  local y="$BASE_DIR/gabo.yaml" stamp
  if [[ -z "${REVIEWER_CHECKS+set}" ]]; then
    REVIEWER_CHECKS="$(yaml_get "$y" review.checks | paste -sd';' -)"
  fi
  [[ -n "${REVIEWER_AUTO_MERGE+set}" ]] || REVIEWER_AUTO_MERGE="$(yaml_get "$y" review.auto_merge | head -n 1)"
  if [[ -z "${REVIEWER_HUMAN_ONLY_PATHS+set}" ]] && grep -qE '^[[:space:]]+human_only_paths:' "$y" 2>/dev/null; then
    REVIEWER_HUMAN_ONLY_PATHS="$(yaml_get "$y" review.human_only_paths | paste -sd' ' -)"
  fi
  [[ -n "${REVIEWER_MARKER+set}" ]] || REVIEWER_MARKER="$(yaml_get "$y" reviewer.signing.marker | head -n 1)"
  [[ -n "${REVIEWER_PLACEMENT+set}" ]] || REVIEWER_PLACEMENT="$(yaml_get "$y" reviewer.placement | head -n 1)"
  [[ -n "${REVIEWER_AGENT_DIRS+set}" ]] || REVIEWER_AGENT_DIRS="$(declared_agent_dirs | paste -sd' ' -)"
  [[ -n "${REVIEWER_CHECK_ENV+set}" ]] || REVIEWER_CHECK_ENV="$(yaml_get "$y" review.check_env | paste -sd' ' -)"
  ENGINE_FROM_ENV=true
  if [[ -z "${REVIEWER_ENGINE+set}" ]]; then
    ENGINE_FROM_ENV=false
    REVIEWER_ENGINE="$(yaml_get "$y" runtimes.reviewer | head -n 1)"
  fi
  [[ -n "${REVIEWER_PI_CREDENTIAL_ENV+set}" ]] || REVIEWER_PI_CREDENTIAL_ENV="$(yaml_get "$y" review.pi_credential_env | head -n 1)"
  export REVIEWER_ENGINE REVIEWER_PI_CREDENTIAL_ENV
  # The base stamp is a minimum; the PR head's stamp never counts.
  REVIEWER_MINIMUM=none
  if [[ -f "$BASE_DIR/$BUILTIN_STAMP" ]]; then
    stamp="$(cat "$BASE_DIR/$BUILTIN_STAMP")"
    REVIEWER_MINIMUM="${stamp:-invalid}"
  fi
  export REVIEWER_CHECKS REVIEWER_AUTO_MERGE REVIEWER_MARKER REVIEWER_PLACEMENT REVIEWER_AGENT_DIRS REVIEWER_MINIMUM \
    REVIEWER_CHECK_ENV
  [[ -z "${REVIEWER_HUMAN_ONLY_PATHS+set}" ]] || export REVIEWER_HUMAN_ONLY_PATHS
  [[ -n "$REVIEWER_AUTO_MERGE" ]] || unset REVIEWER_AUTO_MERGE
  [[ -n "$REVIEWER_MARKER" ]] || unset REVIEWER_MARKER
  [[ -n "$REVIEWER_PLACEMENT" ]] || unset REVIEWER_PLACEMENT
  apply_repo_settings
}

# gabo_version: the version the gabo binary reports ("gabo 1.2.3" -> 1.2.3).
gabo_version() { timeout 60 "$GABO_BIN" version 2>/dev/null | awk 'NR == 1 { print $NF }'; }

# minimum_problem: prints why the gabo binary does not meet the integration
# branch's stamp, with the upgrade command, or nothing. The scripts never
# update the binary themselves.
minimum_problem() {
  local name have
  [[ "$MINIMUM" == none ]] && return 0
  [[ "$MINIMUM" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] ||
    { echo "$BASE_BRANCH:$BUILTIN_STAMP is not a version (x.y.z)"; return; }
  name="$(basename "$GABO_BIN")"
  if ! command -v "$GABO_BIN" >/dev/null 2>&1; then
    echo "no $name binary (REVIEWER_GABO_BIN=$GABO_BIN) but $BASE_BRANCH:$BUILTIN_STAMP needs at least $MINIMUM; install it with: go install $GABO_INSTALL@v$MINIMUM"
    return
  fi
  have="$(gabo_version)"
  version_at_least "$have" "$MINIMUM" ||
    echo "$name ${have:-unknown} is older than the minimum $MINIMUM in $BASE_BRANCH:$BUILTIN_STAMP; upgrade it with: go install $GABO_INSTALL@v$MINIMUM"
}

# engine_bin: "<binary> <variable that sets it>" for the review engine.
engine_bin() {
  case "$ENGINE" in
    pi) echo "$PI REVIEWER_PI" ;;
    codex) echo "$CODEX REVIEWER_CODEX" ;;
    opencode) echo "$OPENCODE REVIEWER_OPENCODE" ;;
    *) echo "$CLAUDE REVIEWER_CLAUDE" ;;
  esac
}

# The reviewer-owned homes of an engine run: HOME (also the Claude and Pi
# homes with a credential of their own) and the Codex CODEX_HOME; the
# OpenCode run directory, outside every checkout.
REVIEW_HOME="$WORKDIR/review-home"
CODEX_REVIEW_HOME="$WORKDIR/codex-home"
OPENCODE_RUN_DIR="$WORKDIR/opencode-run"

# engine_env: the scrubbed `env -i` prefix of a codex or opencode run: PATH,
# the reviewer-owned HOME, XDG dirs and CODEX_HOME, and for opencode
# OPENCODE_API_KEY, and nothing else, so no GitHub token and none of the
# owner's config reach the engine.
engine_env() {
  mkdir -p "$REVIEW_HOME/.config" "$REVIEW_HOME/.local/share" "$REVIEW_HOME/.local/state" "$REVIEW_HOME/.cache" \
    "$CODEX_REVIEW_HOME" || return 1
  ENGINE_ENV=(env -i "PATH=$PATH" "HOME=$REVIEW_HOME" NO_COLOR=1 TERM=dumb)
  if [[ "$ENGINE" == codex ]]; then
    ENGINE_ENV+=("CODEX_HOME=$CODEX_REVIEW_HOME")
  else
    ENGINE_ENV+=("XDG_CONFIG_HOME=$REVIEW_HOME/.config" "XDG_DATA_HOME=$REVIEW_HOME/.local/share"
      "XDG_STATE_HOME=$REVIEW_HOME/.local/state" "XDG_CACHE_HOME=$REVIEW_HOME/.cache")
    [[ -z "$OPENCODE_KEY" ]] || ENGINE_ENV+=("OPENCODE_API_KEY=$OPENCODE_KEY")
    [[ ! -f "$OPENCODE_OWNER_DB" ]] || ENGINE_ENV+=("OPENCODE_DB=$OPENCODE_OWNER_DB")
  fi
}

# engine_problem: prints why the review engine cannot run, or nothing: its
# binary is missing, review.pi_credential_env names an empty env var, an
# opencode engine has no OPENCODE_API_KEY, or a codex or opencode engine has
# no isolation test pass for its version. Names the variable, never its value.
engine_problem() {
  local bin var
  read -r bin var <<<"$(engine_bin)"
  command -v "$bin" >/dev/null 2>&1 ||
    { echo "no $ENGINE binary ($var=$bin) for $(engine_role)"; return; }
  [[ "$ENGINE" != pi || -z "$PI_CREDENTIAL_ENV" || -n "${!PI_CREDENTIAL_ENV:-}" ]] ||
    { echo "review.pi_credential_env names $PI_CREDENTIAL_ENV, which is empty: set it for the reviewer, or remove the key to reuse the owner's Pi login"; return; }
  [[ "$ENGINE" != opencode || -n "$OPENCODE_KEY" || -f "$OPENCODE_OWNER_DB" ]] ||
    { echo "$(engine_role): OPENCODE_API_KEY is empty and no OpenCode login database exists at $OPENCODE_OWNER_DB: set OPENCODE_API_KEY in $REVIEWER_ENV_FILE (mode 600) or log in to OpenCode as the owner"; return; }
  isolation_problem "$bin"
}

# isolation_marker_ok <marker> <version>: true when the pass marker holds <version>.
isolation_marker_ok() { [[ -f "$1" && "$(head -n 1 "$1")" == "$2" ]]; }

# isolation_problem <bin>: for codex and opencode, prints why the engine has
# no isolation test pass for its version, or nothing. The marker
# ${XDG_CONFIG_HOME:-$HOME/.config}/gabo/reviewer-isolation/<engine> holds the
# `<engine> --version` line the isolation test tested (intent 0001 S10). A
# missing marker or another version reruns the isolation test once, for the
# installed version (issue #1442): under a lock shared by every review, so
# parallel reviews run it at most once per version, and only its own pass
# writes the marker. A failed rerun refuses the engine and prints the test's
# failure reason verbatim. claude and pi need no marker. The version runs in
# the engine's own scrubbed home, as the isolation test runs it.
isolation_problem() {
  local marker have want out rc failed var
  [[ "$ENGINE" == codex || "$ENGINE" == opencode ]] || return 0
  marker="${XDG_CONFIG_HOME:-$HOME/.config}/gabo/reviewer-isolation/$ENGINE"
  engine_env || { echo "cannot create the reviewer-owned home $REVIEW_HOME"; return; }
  have="$(cd "$REVIEW_HOME" && timeout 60 "${ENGINE_ENV[@]}" "$(command -v "$1")" --version 2>/dev/null </dev/null | head -n 1)"
  [[ -n "$have" ]] || { echo "could not read the $ENGINE version ($1 --version)"; return; }
  isolation_marker_ok "$marker" "$have" && return 0
  if [[ -f "$marker" ]]; then want="$marker records $(head -n 1 "$marker")"; else want="no marker $marker"; fi
  mkdir -p "$STATE/locks" || { echo "$(engine_role) has no isolation test pass for $have: $want; cannot create $STATE/locks"; return; }
  out="$(
    exec 8>"$STATE/locks/isolation-$ENGINE.lock" || exit 3
    flock -w 1200 8 || exit 3
    # Another review may have run the test while this one waited for the lock.
    isolation_marker_ok "$marker" "$have" && exit 4
    OPENCODE_API_KEY="$OPENCODE_KEY" bash "$ISOLATION_TEST" "$ENGINE" 8>&- 2>&1 </dev/null
  )"
  rc=$?
  if isolation_marker_ok "$marker" "$have"; then
    if ((rc == 4)); then
      log_event "ISOLATION" "$ENGINE $have: another review already passed the isolation test for this version" >&2
    else
      log_event "ISOLATION" "$ENGINE $have: isolation test rerun for the new version passed" >&2
    fi
    return 0
  fi
  failed="$(grep -m 1 'isolation test failed: ' <<<"$out" | sed 's/^.*isolation test failed: //')"
  ((rc != 3)) || failed="the isolation test lock stayed held"
  [[ -n "$failed" ]] || failed="the isolation test exited $rc"
  if [[ "$failed" =~ [Mm]odel ]]; then
    failed+="; run \`gabo reviewer model\` to pick another reviewer model"
  fi
  echo "$(engine_role) has no isolation test pass for $have: $want; the reviewer reran the isolation test and it failed: $failed"
}

# owner_opencode_model <config file>: prints the top-level "model" of an OpenCode
# config file, or nothing. JSONC is accepted (// and /* */ comments, trailing
# commas): a string-aware pass strips them before jq reads the one key. Only that
# key is read; the file is never loaded into the reviewer (issue #1442).
owner_opencode_model() {
  [[ -r "$1" ]] || return 0
  awk '
    {
      line = $0 "\n"; i = 1
      while (i <= length(line)) {
        c = substr(line, i, 1); nx = substr(line, i + 1, 1)
        if (inblock) {
          if (c == "*" && nx == "/") { inblock = 0; i += 2 } else i++
          continue
        }
        if (str) {
          out = out c
          if (esc) esc = 0
          else if (c == "\\") esc = 1
          else if (c == "\"") str = 0
        } else if (c == "\"") { str = 1; out = out c }
        else if (c == "/" && nx == "/") { break }
        else if (c == "/" && nx == "*") { inblock = 1; i += 2; continue }
        else if (c == "}" || c == "]") { sub(/[ \t\r\n]*,?[ \t\r\n]*$/, "", out); out = out c }
        else out = out c
        i++
      }
    }
    END { printf "%s", out }
  ' "$1" | jq -r 'if type == "object" then (.model // empty) else empty end' 2>/dev/null
}

# resolve_opencode_model: when REVIEWER_OPENCODE_MODEL is unset, the owner's OpenCode
# default model (issue #1442, owner scope): the top-level "model" of the first of
# opencode.jsonc, opencode.json that sets one, under XDG_CONFIG_HOME/opencode. Only
# that key is read. Nothing set anywhere: the OpenCode default, as before.
resolve_opencode_model() {
  [[ "${ENGINE:-}" == opencode && -z "${REVIEWER_OPENCODE_MODEL:-}" ]] || return 0
  local dir="${XDG_CONFIG_HOME:-${HOME}/.config}/opencode" cfg m=""
  for cfg in "$dir/opencode.jsonc" "$dir/opencode.json"; do
    m="$(owner_opencode_model "$cfg")"
    [[ -z "$m" ]] || break
  done
  if [[ "$m" =~ ^[A-Za-z0-9._:@/#-]+$ ]]; then
    export REVIEWER_OPENCODE_MODEL="$m"
    OPENCODE_MODEL="$m"
  fi
  return 0
}

# resolve_bot_login: sets BOT_LOGIN to the active gh login when it is empty.
# Fails when gh cannot authenticate.
resolve_bot_login() {
  local login
  login="$("$GH" api user --jq .login 2>/dev/null)" || return 1
  [[ -n "$login" ]] || return 1
  if [[ -z "$BOT_LOGIN" ]]; then
    BOT_LOGIN="$login"
  fi
  GH_LOGIN="$login"
}

# latest_review_state <sha>: the newest reviewer/review state set by the bot
# login (statuses from any other account are ignored), or empty.
latest_review_state() {
  "$GH" api --paginate "repos/$REPO/commits/$1/statuses" 2>/dev/null |
    jq -rs --arg c "$REVIEW_CONTEXT" --arg l "$BOT_LOGIN" \
      '[add // [] | .[] | select(.context == $c and .creator.login == $l)] | first | .state // ""'
}

# post_status <sha> <context> <state> <description> (cut to 140 chars).
post_status() {
  jq -n --arg s "$3" --arg c "$2" --arg d "${4:0:140}" '{state:$s, context:$c, description:$d}' |
    "$GH" api -X POST "repos/$REPO/statuses/$1" --input - >/dev/null
}

# run_bounded <seconds> <log> <cmd...>: runs the command in its own session
# (process group), output to <log>, stdin from RUN_STDIN or /dev/null; on
# timeout the group gets TERM then KILL. Returns the exit code, 124 on timeout.
run_bounded() {
  local limit="$1" log="$2" pid code=0 waited=0
  shift 2
  setsid "$@" >"$log" 2>&1 <"${RUN_STDIN:-/dev/null}" &
  pid=$!
  while kill -0 "$pid" 2>/dev/null; do
    if ((waited >= limit * 10)); then
      kill -TERM -- "-$pid" 2>/dev/null
      sleep 5
      kill -KILL -- "-$pid" 2>/dev/null
      wait "$pid" 2>/dev/null
      echo "gabo-reviewer: timed out after ${limit}s" >>"$log"
      return 124
    fi
    sleep 0.1
    waited=$((waited + 1))
  done
  wait "$pid" || code=$?
  kill -TERM -- "-$pid" 2>/dev/null || true
  return "$code"
}

# pr_worktree_name <pr>: the name of PR <pr>'s head worktree in $REPO, and of
# its lock, opencode home and run dir: <owner>__<repo>__pr-<n>. A GitHub owner
# cannot contain "_", so the first "__" ends the owner and two repositories
# never give one name (intent 0025 S7, D5).
pr_worktree_name() { echo "${REPO/\//__}__pr-$1"; }

# remove_run_worktree <path>: removes one worktree the reviewer created: the
# merge-result worktree of a run (merge-pr-*), the head worktree of a PR of a
# repository (<owner>__<repo>__pr-<n>) or an unqualified one from before the
# names were qualified (pr-<n>). Refuses anything that is not a direct child of
# $WORKDIR/worktrees with one of those names, a symlink, or not registered in
# the reviewer's own mirror. The mirror is picked per worktree: the repository's
# own <owner>__<repo>.git for <owner>__<repo>__pr-<n>, the run's repository
# for merge-pr-*, and the unqualified repo.git for the legacy pr-<n> and for a
# qualified worktree that only repo.git lists (made before this change). The
# caller holds the mirror lock.
remove_run_worktree() {
  local p="${1:-}" base="$WORKDIR/worktrees" mirror_dir="$MIRROR_DIR" real_p line listed=false name m
  local qualified_re='^[^/]+__[^/]+__pr-[0-9]+$'
  [[ -n "$p" ]] || return 0
  name="${p#"$base"/}"
  if [[ ( "$p" != "$base"/merge-pr-* && "$p" != "$base"/pr-* && ! "$name" =~ $qualified_re ) || "$name" == */* || -L "$p" ]]; then
    log_event "WARN" "refusing to remove $p: not a merge-pr-*, pr-* or <owner>__<repo>__pr-* worktree directly under $base" >/dev/null
    return 1
  fi
  if [[ "$name" =~ $qualified_re ]]; then
    mirror_dir="$WORKDIR/${name%__pr-*}.git"
  elif [[ "$name" == pr-* ]]; then
    mirror_dir="$WORKDIR/repo.git"
  fi
  if [[ -e "$p" ]]; then
    real_p="$(realpath -e -- "$p" 2>/dev/null)" || real_p=""
    # A qualified worktree made before the mirrors were qualified is still
    # registered in the unqualified repo.git: look there when its own mirror
    # does not list it.
    for m in "$mirror_dir" "$WORKDIR/repo.git"; do
      [[ "$m" == "$mirror_dir" || "$name" =~ $qualified_re ]] || continue
      while IFS= read -r line; do
        [[ "$line" == "worktree "* ]] || continue
        if [[ -n "$real_p" && "$(realpath -e -- "${line#worktree }" 2>/dev/null)" == "$real_p" ]]; then
          listed=true
          break
        fi
      done < <(git -C "$m" worktree list --porcelain 2>/dev/null)
      if [[ "$listed" == true ]]; then
        mirror_dir="$m"
        break
      fi
    done
    if [[ "$listed" != true ]]; then
      log_event "WARN" "refusing to remove $p: not a worktree of the mirror $mirror_dir" >/dev/null
      return 1
    fi
    git -C "$mirror_dir" worktree remove --force "$p" >/dev/null 2>&1 ||
      { log_event "WARN" "could not remove $p (remove it by hand)" >/dev/null; return 1; }
  fi
  git -C "$mirror_dir" worktree prune >/dev/null 2>&1 || true
}

# remove_named_worktree <name>: removes worktrees/<name> under the mirror lock.
remove_named_worktree() {
  local rc=0
  (
    exec 7>"$STATE/locks/mirror.lock"
    flock -w 120 7 || exit 1
    remove_run_worktree "$WORKDIR/worktrees/$1"
  ) || rc=$?
  return "$rc"
}

# remove_pr_worktree <pr>: removes the head worktree of PR <pr> of $REPO.
remove_pr_worktree() { remove_named_worktree "$(pr_worktree_name "$1")"; }

# prune_one <pr> <current pr> <days>: decides and removes the worktree of PR
# <pr> of $REPO while holding its lock (<owner>__<repo>__pr-<n>.lock), so a
# review that starts meanwhile waits for the lock (review-head.sh takes it
# first) instead of losing its checkout. Returns 0 when removed, 1 when kept or
# when the removal failed. The lock is taken before the mirror lock, the order
# review-head.sh uses.
prune_one() {
  local n="$1" current="$2" days="$3" name state p
  name="$(pr_worktree_name "$n")"
  p="$WORKDIR/worktrees/$name"
  (
    exec 6>"$STATE/locks/$name.lock"
    flock -n 6 || exit 1
    state="$("$GH" pr view "$n" --repo "$REPO" --json state 2>/dev/null | jq -r '.state // empty' 2>/dev/null)" || state=""
    [[ -n "$state" ]] || log_event "WARN" "prune: could not read the state of PR #$n; only the age rule applies" >/dev/null
    if [[ -z "$state" || "$state" == OPEN ]]; then
      # Open or unknown: only the age rule, never for the current PR.
      [[ "$n" != "$current" ]] || exit 1
      [[ -n "$(find "$p" -maxdepth 0 -mmin "+$((days * 1440))" 2>/dev/null)" ]] || exit 1
    fi
    remove_named_worktree "$name"
  )
}

# prune_legacy <name> <days>: removes an unqualified worktree pr-<n> (made before
# the names were qualified) by the age rule only: it has no known repository,
# so its PR state is never asked and it is never judged by the caller's
# repository. Returns 0 when removed, 1 when kept or refused (intent 0025 S7).
prune_legacy() {
  local name="$1" days="$2"
  [[ -n "$(find "$WORKDIR/worktrees/$name" -maxdepth 0 -mmin "+$((days * 1440))" 2>/dev/null)" ]] || return 1
  remove_named_worktree "$name" || return 1
  log_event "PRUNED" "legacy worktree $name (unused more than $days days)" >/dev/null
}

# prune_worktrees [current pr]: removes every worktree of $REPO whose PR is not
# open, and every one that is not the current PR's and has not been used for
# more than KEEP_DAYS days (its directory mtime; review-head.sh touches it on
# every run). Worktrees of another repository are never touched. Unqualified
# worktrees pr-<n> have no known repository and go by the age rule only (logged
# as legacy worktree). Skips the worktree of a run in progress (its lock is
# held) and a PR whose state cannot be read (only the age rule applies). Best
# effort: every problem is logged and never changes the exit code.
prune_worktrees() {
  local current="${1:-}" base="$WORKDIR/worktrees" p name n days="$KEEP_DAYS" removed=0 own
  [[ "$days" =~ ^[0-9]+$ ]] || days=7
  [[ -d "$base" ]] || return 0
  mkdir -p "$STATE/locks"
  own="${REPO/\//__}__pr-"
  for p in "$base"/pr-* "$base/$own"*; do
    { [[ -e "$p" || -L "$p" ]] || continue; }
    name="${p##*/}"
    if [[ "$name" == pr-* ]]; then
      n="${name#pr-}"
      is_number "$n" || continue
      ! prune_legacy "$name" "$days" || removed=$((removed + 1))
    else
      n="${name#"$own"}"
      is_number "$n" || continue
      ! prune_one "$n" "$current" "$days" || removed=$((removed + 1))
    fi
  done
  ((removed == 0)) || log_event "PRUNED" "$removed worktree(s)" >/dev/null
  return 0
}

# size_bytes <K|M|G number>: "2G", "512M", "100K" or plain bytes to bytes; empty
# when it is not a size.
size_bytes() {
  local v="${1:-}" n u
  [[ "$v" =~ ^([0-9]+)([KkMmGg]?)$ ]] || return 1
  n="${BASH_REMATCH[1]}"
  u="${BASH_REMATCH[2]}"
  case "$u" in
    K | k) echo $((n * 1024)) ;;
    M | m) echo $((n * 1048576)) ;;
    G | g) echo $((n * 1073741824)) ;;
    *) echo "$n" ;;
  esac
}

# human_bytes <bytes>: 1.5G, 12M, 340K.
human_bytes() {
  awk -v b="${1:-0}" 'BEGIN { if (b >= 1073741824) printf "%.1fG", b / 1073741824; else if (b >= 1048576) printf "%.1fM", b / 1048576; else printf "%dK", b / 1024 }'
}

# dir_bytes <dir>: apparent size in bytes of one cache folder; 0 when it is
# missing or a symlink.
dir_bytes() {
  local b
  [[ -d "$1" && ! -L "$1" ]] || { echo 0; return 0; }
  b="$(du -sb "$1" 2>/dev/null | cut -f1)"
  echo "${b:-0}"
}

# cache_bytes: size in bytes of cache/go-build, cache/go-mod and check-home
# together.
cache_bytes() {
  echo $(($(dir_bytes "$WORKDIR/cache/go-build") + $(dir_bytes "$WORKDIR/cache/go-mod") + $(dir_bytes "$WORKDIR/check-home")))
}

# trim_check_home <days>: removes the check-home files not modified for more
# than <days> days, then the directories left empty. A symlink is never
# followed. Called under the cache.lock of prune_caches.
trim_check_home() {
  local d="$WORKDIR/check-home"
  [[ -d "$d" && ! -L "$d" ]] || return 0
  { find "$d" -type f -mmin "+$(($1 * 1440))" -delete &&
    find "$d" -mindepth 1 -type d -empty -delete; } >/dev/null 2>&1 ||
    log_event "WARN" "prune: could not trim check-home" >/dev/null
}

# prune_caches: when cache/go-build, cache/go-mod and check-home together
# exceed CACHE_MAX, prunes step by step, each step only while the total is
# still over the limit: `go clean -cache` with the reviewer's own GOCACHE, the
# check-home files older than KEEP_DAYS, and the check-home files older than one
# day (each trim also removes the directories it leaves empty). It never runs
# `go clean -modcache`: a module cache rebuilt on every review costs more than
# the disk it frees, so the owner clears it by hand. It prints one line
# `pruned: <what> (<size freed>)` per step that freed something; when the total
# is still over the limit after every step it logs one WARN with the size of
# each folder. Under the limit it does nothing and prints nothing. The checks of
# a review run under a shared cache.lock (reviewer.sh, review_head); prune takes
# it exclusive without waiting and skips when it is held, so it never trims
# while a review runs and a review that starts meanwhile waits for it. Only
# paths under $WORKDIR are touched. Best effort: every problem is logged and
# never changes the exit code.
prune_caches() {
  local max days="$KEEP_DAYS" before lines line
  max="$(size_bytes "$CACHE_MAX")" || { log_event "WARN" "prune: REVIEWER_CACHE_MAX '$CACHE_MAX' is not a size; caches not pruned" >/dev/null; return 0; }
  [[ "$days" =~ ^[0-9]+$ ]] || days=7
  before="$(cache_bytes)"
  ((before > max)) || return 0
  mkdir -p "$STATE/locks"
  lines="$(
    exec 5>"$STATE/locks/cache.lock"
    if ! flock -n -x 5; then
      log_event "WARN" "prune: a review is in progress (cache.lock held); caches not pruned" >/dev/null
      exit 0
    fi
    cur="$before"
    # step <what>: prints `pruned: <what> (<size freed>)` when the step freed bytes.
    step() {
      local now
      now="$(cache_bytes)"
      ((cur > now)) && echo "pruned: $1 ($(human_bytes $((cur - now))) freed)"
      cur="$now"
    }
    # go_clean <flag> <cache assignment>: a failure is logged, never fatal.
    go_clean() {
      if ! command -v go >/dev/null 2>&1; then
        log_event "WARN" "prune: go clean $1 failed (go not found)" >/dev/null
      elif ! env "$2" go clean "$1" >/dev/null 2>&1; then
        log_event "WARN" "prune: go clean $1 failed" >/dev/null
      fi
    }
    go_clean -cache "GOCACHE=$WORKDIR/cache/go-build"
    step "go-build cache"
    if ((cur > max)); then
      trim_check_home "$days"
      step "check-home files older than $days days"
    fi
    if ((cur > max)); then
      trim_check_home 1
      step "check-home files older than 1 day"
    fi
    if ((cur > max)); then
      log_event "WARN" "prune: caches still over REVIEWER_CACHE_MAX ($CACHE_MAX): go-build $(human_bytes "$(dir_bytes "$WORKDIR/cache/go-build")"), go-mod $(human_bytes "$(dir_bytes "$WORKDIR/cache/go-mod")"), check-home $(human_bytes "$(dir_bytes "$WORKDIR/check-home")")" >/dev/null
    fi
  )" || true
  while IFS= read -r line; do
    [[ -n "$line" ]] || continue
    log_event "PRUNED" "${line#pruned: }" >/dev/null
    echo "$line"
  done <<<"$lines"
  return 0
}

strip_ansi() { sed -E $'s/\e\\[[0-9;]*[A-Za-z]//g; s/\r$//'; }
fence_safe() { sed "s/\`\`\`/'''/g"; }

# tail_chars <max chars> <file>: the last lines of <file> that fit in <max>.
tail_chars() {
  local max="$1" file="$2" out
  out="$(tail -n 200 "$file" 2>/dev/null | strip_ansi | fence_safe)"
  if ((${#out} > max)); then
    out="[... truncated ...]
${out: -$max}"
  fi
  printf '%s\n' "$out"
}
