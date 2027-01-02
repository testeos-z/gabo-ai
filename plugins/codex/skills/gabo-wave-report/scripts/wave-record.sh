#!/bin/sh
# wave-record.sh [--wave <id>] stamp <event> <args...> [--at <UTC time>] | measures
#   | saves add <topic key> <observation id> | saves read <topic key> | saves unverified
#   | stamp check-time <project> <task> <pr> <sha> <seconds|unknown> <passed|failed> <check>
#   | caps --engine <engine> [--paused]
#   | final-run
#   | usage
#   | outcome <kind> [--answer <answer>] <lock> <task> <engine> <rule...>
#   | outcomes <file>
# Records the steps of one wave and reports their measures (intent 0024).
# outcome and outcomes print the lock records of the wave's trace (intent
# 0028 S16): outcome checks and prints one line, outcomes turns the JSON
# records the hooks append to the outcome file into such lines. Neither writes
# a file.
# The wave id is --wave or GABO_WAVE_ID (not needed by caps). Files live only
# under ${XDG_STATE_HOME:-$HOME/.local/state}/gabo/waves/<id>/ (stamps, saves).
# caps reads wave.* of ./gabo.yaml read-only.
set -eu
is_sha() {
  case $1 in '' | *[!0-9a-f]*) return 1 ;; esac
  [ "${#1}" -eq 40 ]
}

if [ "${1:-}" = --wave ]; then
  [ $# -ge 2 ] || { echo "wave-record: no wave id" >&2; exit 2; }
  GABO_WAVE_ID=$2
  shift 2
fi
cmd=${1:-}
[ $# -eq 0 ] || shift
id=${GABO_WAVE_ID:-}
if [ "$cmd" != caps ] && [ "$cmd" != usage ]; then
  [ -n "$id" ] || { echo "wave-record: no wave id" >&2; exit 2; }
  case $id in
    *[!A-Za-z0-9._-]* | . | ..) echo "wave-record: invalid wave id" >&2; exit 2 ;;
  esac
fi
dir=${XDG_STATE_HOME:-$HOME/.local/state}/gabo/waves/$id
stamps=$dir/stamps
saves=$dir/saves
case $cmd in
  stamp)
    event=${1:-}
    [ $# -eq 0 ] || shift
    at=
    if [ $# -ge 1 ]; then
      eval "last=\${$#}"
      if [ "$last" = --at ]; then
        echo "wave-record: stamp: --at needs a time" >&2; exit 2
      fi
    fi
    if [ $# -ge 2 ]; then
      eval "prev=\${$(($# - 1))}"
      if [ "$prev" = --at ]; then
        at=$last
        case $at in
          [0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9]Z) ;;
          *) echo "wave-record: stamp: --at needs a UTC time YYYY-MM-DDTHH:MM:SSZ" >&2; exit 2 ;;
        esac
        n=$(($# - 2))
        i=0
        while [ "$i" -lt "$n" ]; do set -- "$@" "$1"; shift; i=$((i + 1)); done
        shift 2
      fi
    fi
    case $event:$# in
      wave-started:0 | wave-reported:0 | pr-opened:1 | pr-merged:1 | session-started:2 | incident:3 | skill-loaded:2 | profile-used:1 | check-time:[7-9] | check-time:[1-9][0-9]* | final-run-started:2 | final-run-row:[45] | final-run-finished:0 | final-run-cost:1 | code-read:3) ;;
      *) echo "wave-record: usage: stamp wave-started | session-started <agent> <task id> | pr-opened <pr> | pr-merged <pr> | incident <task id> <pr> owner|assistant|reviewer | wave-reported | skill-loaded <name> <cost|unknown> | profile-used <name> | check-time <project> <task> <pr> <sha> <seconds|unknown> <passed|failed> <check> | final-run-started <intent> <build sha> | final-run-row <row id> <S#,...> <pass|fail|not-run> <commit sha> [<reason>] | final-run-finished | final-run-cost <amount|unknown> | code-read <pr> <sha> <pass|fail|not-run>" >&2; exit 2 ;;
    esac
    if [ "$event" = check-time ]; then
      case $1 in '' | *[[:space:]]*) echo "wave-record: stamp check-time: the project is one word" >&2; exit 2 ;; esac
      case $2 in '' | *[[:space:]]*) echo "wave-record: stamp check-time: the task is one word" >&2; exit 2 ;; esac
      case $3 in '' | *[!0-9]*) echo "wave-record: stamp check-time: the PR is a number" >&2; exit 2 ;; esac
      sha_bad=
      case $4 in *[!0-9a-f]*) sha_bad=1 ;; esac
      if [ -n "$sha_bad" ] || [ "${#4}" -ne 40 ]; then
        echo "wave-record: stamp check-time: the sha is 40 lowercase hex characters" >&2; exit 2
      fi
      case $5 in unknown) ;; '' | *[!0-9]*) echo "wave-record: stamp check-time: the seconds are a whole number or unknown" >&2; exit 2 ;; esac
      case $6 in passed | failed) ;; *) echo "wave-record: stamp check-time: the result is passed or failed" >&2; exit 2 ;; esac
    fi
    if [ "$event" = skill-loaded ] || [ "$event" = profile-used ]; then
      case $1 in
        '' | *[!a-z0-9-]*) echo "wave-record: stamp $event: the name is lowercase letters, digits and dashes" >&2; exit 2 ;;
      esac
    fi
    if [ "$event" = skill-loaded ]; then
      case $2 in
        unknown) ;;
        '' | .* | *. | *.*.* | *[!0-9.]*) echo "wave-record: stamp skill-loaded: the cost is a number or unknown" >&2; exit 2 ;;
      esac
    fi
    if [ "$event" = incident ]; then
      case $3 in
        owner | assistant | reviewer) ;;
        *) echo "wave-record: stamp incident: who is owner, assistant or reviewer" >&2; exit 2 ;;
      esac
      case $2 in
        '' | *[!0-9]*) echo "wave-record: stamp incident: the PR is a number" >&2; exit 2 ;;
      esac
    fi
    if [ "$event" = final-run-started ]; then
      case $1 in '' | *[!A-Za-z0-9._-]*) echo "wave-record: stamp final-run-started: the intent is one word" >&2; exit 2 ;; esac
      is_sha "$2" || { echo "wave-record: stamp final-run-started: the build is a 40-character lowercase sha" >&2; exit 2; }
    fi
    if [ "$event" = final-run-row ]; then
      case $1 in '' | *[!A-Za-z0-9._-]*) echo "wave-record: stamp final-run-row: the row id is one word" >&2; exit 2 ;; esac
      case $2 in '' | *[!A-Za-z0-9._,-]*) echo "wave-record: stamp final-run-row: the requirements are one word, comma-separated" >&2; exit 2 ;; esac
      case $3 in
        pass | fail) ;;
        not-run) [ -n "${5:-}" ] || { echo "wave-record: stamp final-run-row: not-run needs a reason" >&2; exit 2; } ;;
        *) echo "wave-record: stamp final-run-row: the result is pass, fail or not-run" >&2; exit 2 ;;
      esac
      is_sha "$4" || { echo "wave-record: stamp final-run-row: the commit is a 40-character lowercase sha" >&2; exit 2; }
    fi
    if [ "$event" = final-run-row ] && [ $# -ge 5 ]; then
      reason_nl='
'
      case $5 in *"$reason_nl"*) echo "wave-record: stamp final-run-row: the reason is one line" >&2; exit 2 ;; esac
      case $5 in *[![:space:]]*) ;; *) echo "wave-record: stamp final-run-row: the reason is not only spaces" >&2; exit 2 ;; esac
    fi
    if [ "$event" = final-run-row ] || [ "$event" = final-run-finished ] || [ "$event" = final-run-cost ]; then
      grep -q '^final-run-started ' "$stamps" 2>/dev/null || { echo "wave-record: stamp $event: no final run started (stamp final-run-started first)" >&2; exit 2; }
    fi
    if [ "$event" = final-run-cost ]; then
      case $1 in unknown) ;; '' | .* | *. | *.*.* | *[!0-9.]*) echo "wave-record: stamp final-run-cost: the cost is a number or unknown" >&2; exit 2 ;; esac
    fi
    if [ "$event" = code-read ]; then
      case $1 in '' | *[!0-9]*) echo "wave-record: stamp code-read: the PR is a number" >&2; exit 2 ;; esac
      is_sha "$2" || { echo "wave-record: stamp code-read: the sha is a 40-character lowercase sha" >&2; exit 2; }
      case $3 in pass | fail | not-run) ;; *) echo "wave-record: stamp code-read: the result is pass, fail or not-run" >&2; exit 2 ;; esac
    fi
    mkdir -p "$dir"
    line="$event${*:+ $*} ${at:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
    echo "$line" >>"$stamps"
    echo "$line"
    ;;
  measures)
    [ -f "$stamps" ] || stamps=/dev/null
    awk '
      function epoch(t,  y, m, d, a) {
        y = substr(t, 1, 4) + 0; m = substr(t, 6, 2) + 0; d = substr(t, 9, 2) + 0
        a = int((14 - m) / 12); y -= a; m += 12 * a - 3
        d = d + int((153 * m + 2) / 5) + 365 * y + int(y / 4) - int(y / 100) + int(y / 400)
        return d * 86400 + substr(t, 12, 2) * 3600 + substr(t, 15, 2) * 60 + substr(t, 18, 2)
      }
      { t = epoch($NF) }
      $1 == "wave-started" && !s { s = 1; start = t }
      $1 == "wave-reported" { r = 1; end = t }
      $1 == "session-started" { n[$2]++ }
      $1 == "pr-opened" { o++ }
      $1 == "pr-merged" { m++ }
      END {
        if (!s) print "wall time: unknown (no wave-started stamp)"
        else if (!r) print "wall time: unknown (no wave-reported stamp)"
        else print "wall time: " end - start " s"
        for (a in n) print "session-started " a ": " n[a] | "sort"
        close("sort")
        print "pr-opened: " o + 0
        print "pr-merged: " m + 0
      }' "$stamps"
    # Slow checks (intent 0049 S15, TRD 9.2): read the check-time stamps of this
    # intent's waves, in run id order, for the project of this wave; only a review
    # whose checks all passed counts.
    root=${dir%/*}
    intent=${id%%-*}
    proj=$(awk '$1 == "check-time" && length($5) == 40 { print $2; exit }' "$stamps")
    if [ -n "$proj" ] || grep -q '^check-time ' "$stamps"; then
      set --
      for f in "$root"/*/stamps; do
        [ -f "$f" ] || continue
        n=${f%/stamps}
        n=${n##*/}
        case $n in "$intent" | "$intent"-*) set -- "$@" "$f" ;; esac
      done
      [ $# -gt 0 ] || set -- /dev/null
      awk -v cur="$stamps" -v proj="$proj" '
        function valid() {
          return $5 ~ /^[0-9a-f]+$/ && length($5) == 40 && ($6 == "unknown" || $6 ~ /^[0-9]+$/) && ($7 == "passed" || $7 == "failed")
        }
        $1 == "check-time" && !valid() {
          print "slow check: unknown (a check-time stamp has no readable format)"; next
        }
        $1 == "check-time" && valid() && $2 == proj {
          task = $3; key = task SUBSEP $4 SUBSEP $5
          if (FILENAME == cur && !(task in corder)) { corder[task] = ++nc; curtask[nc] = task }
          chk = $8
          for (i = 9; i < NF; i++) chk = chk " " $i
          # A review is a run of lines with one task, PR and sha; a check name that
          # repeats in the run, or a new file, starts the next review of that head.
          if (FNR == 1 || key != lastkey || ((curr, chk) in ct)) {
            curr = key SUBSEP (++nr); lastkey = key
            rlist[nr] = curr; rtask[curr] = task
          }
          if ($7 != "passed") failed[curr] = 1
          if (!((curr, chk) in ct)) { nchk[curr]++; cname[curr, nchk[curr]] = chk }
          ct[curr, chk] = $6
        }
        END {
          for (r = 1; r <= nr; r++) {
            rv = rlist[r]
            if (!(rv in failed)) lastp[rtask[rv]] = rv
          }
          # The first reviewed task of the intent is the first review in run id order.
          if (nr > 0) { base = rtask[rlist[1]]; brv = (base in lastp) ? lastp[base] : "" }
          for (k = 1; k <= nc; k++) {
            t = curtask[k]
            if (!(t in lastp)) continue
            rv = lastp[t]
            for (j = 1; j <= nchk[rv]; j++) {
              c = cname[rv, j]
              s = ct[rv, c]
              if (s == "unknown") { print "slow check: unknown (reviewer comment of " t ": " c " has no readable time)"; continue }
              s += 0
              grown = brv != "" && ((brv, c) in ct) && ct[brv, c] != "unknown" && s * 4 >= (ct[brv, c] + 0) * 5 && s - (ct[brv, c] + 0) >= 20
              if (grown) print "slow check: " c " (" t "): " s " s, was " ct[brv, c] " s in " base
              else if (s > 120) print "slow check: " c " (" t "): " s " s"
              if (brv != "" && ((brv, c) in ct) && ct[brv, c] == "unknown") print "slow check: unknown (reviewer comment of " base ": " c " has no readable time)"
            }
          }
        }
      ' "$@"
    fi
    # Missing check times (intent 0049 S15): each PR of this wave, from its pr-opened or pr-merged
    # stamp, that has no check-time stamp yet.
    awk '
      ($1 == "pr-opened" || $1 == "pr-merged") && !($2 in seen) { seen[$2] = 1; order[++n] = $2 }
      $1 == "check-time" { has[$4] = 1 }
      END {
        for (i = 1; i <= n; i++)
          if (!(order[i] in has)) print "slow check: unknown (no reviewer check times recorded for PR #" order[i] ")"
      }' "$stamps"
    ;;
  saves)
    action=${1:-}
    [ $# -eq 0 ] || shift
    case $action:$# in
      add:2 | read:1)
        case $1 in
          '' | *[[:space:]]*) echo "wave-record: invalid topic key" >&2; exit 2 ;;
        esac ;;
      unverified:0) ;;
      *) echo "wave-record: usage: saves add <topic key> <observation id> | read <topic key> | unverified" >&2; exit 2 ;;
    esac
    case $action in
      add)
        mkdir -p "$dir"
        echo "add $1 $2" >>"$saves" ;;
      read)
        if [ ! -f "$saves" ] || ! awk -v k="$1" '$1 == "add" && $2 == k { f = 1 } END { exit !f }' "$saves"; then
          echo "wave-record: topic key never added: $1" >&2
          exit 2
        fi
        echo "read $1" >>"$saves" ;;
      unverified)
        if [ -f "$saves" ]; then
          awk '
            $1 == "add" && !($2 in seen) { seen[$2] = 1; order[++n] = $2 }
            $1 == "read" { done[$2] = 1 }
            END {
              for (i = 1; i <= n; i++) if (!(order[i] in done)) { print order[i]; p = 1 }
              if (!p) print "none"
            }' "$saves"
        else
          echo none
        fi ;;
    esac
    ;;
  usage)
    [ $# -eq 0 ] || { echo "wave-record: usage: usage takes no arguments" >&2; exit 2; }
    root=${XDG_STATE_HOME:-$HOME/.local/state}/gabo/waves
    if [ ! -d "$root" ]; then echo "no wave records"; exit 0; fi
    for d in "$root"/*/; do
      [ -f "$d/stamps" ] || continue
      t=$(awk '$1 == "wave-started" { print $NF; exit }' "$d/stamps")
      [ -n "$t" ] || continue
      printf '%s %s\n' "$t" "$(basename "$d")"
    done | sort | while read -r t w; do
      echo "W $w"
      awk '$1 == "skill-loaded" { print "S", $2, $3 } $1 == "profile-used" { print "P", $2 }' "$root/$w/stamps"
    done | awk '
      $1 == "W" { n++; next }
      $1 == "S" {
        if (!($2 in loads)) { ns++; sname[ns] = $2 }
        loads[$2]++; last[$2] = n
        if ($3 == "unknown") unk[$2]++; else sum[$2] += $3
      }
      $1 == "P" {
        if (!($2 in puses)) { np++; pname[np] = $2 }
        puses[$2]++; plast[$2] = n
      }
      END {
        if (n == 0) { print "no wave records"; exit }
        for (i = 1; i <= ns; i++) {
          s = sname[i]
          cost = (loads[s] > unk[s]) ? sum[s] : "unknown"
          line = "skill " s ": loads " loads[s] ", cost " cost
          if (unk[s] > 0 && loads[s] > unk[s]) line = line " (" unk[s] " loads unknown)"
          print line
        }
        for (i = 1; i <= np; i++) print "profile " pname[i] ": uses " puses[pname[i]]
        if (np == 0) print "profile uses: unknown (no wave recorded a profile)"
        for (i = 1; i <= ns; i++) { s = sname[i]; if (n - last[s] >= 5) print "removal candidate: skill " s " (not loaded in the last " n - last[s] " waves)" }
        for (i = 1; i <= np; i++) { p = pname[i]; if (n - plast[p] >= 5) print "removal candidate: profile " p " (not used in the last " n - plast[p] " waves)" }
      }'
    ;;
  caps)
    engine=
    paused=
    while [ $# -gt 0 ]; do
      case $1 in
        --engine) [ $# -ge 2 ] || { echo "wave-record: caps: --engine needs a value" >&2; exit 2; }; engine=$2; shift 2 ;;
        --paused) paused=1; shift ;;
        *) echo "wave-record: usage: caps --engine <engine> [--paused]" >&2; exit 2 ;;
      esac
    done
    [ -n "$engine" ] || { echo "wave-record: usage: caps --engine <engine> [--paused]" >&2; exit 2; }
    case $engine in
      claude|opencode) turns="enforced by the engine" ;;
      *) turns=advisory ;;
    esac
    if [ -f gabo.yaml ]; then
      awk -v turns="$turns" '
        /^[^ \t#]/ { w = ($0 ~ /^wave:/) }
        w && /^[ \t]+max_coders:/ { c = 1 }
        w && /^[ \t]+max_fix_rounds:/ { f = 1 }
        w && /^[ \t]+max_coder_turns:/ { t = 1 }
        END {
          if (c) print "max_coders: enforced by the cycle"
          if (f) print "max_fix_rounds: advisory"
          if (t) print "max_coder_turns: " turns
        }' gabo.yaml
    fi
    echo "spend is not capped by gabo"
    [ -z "$paused" ] || echo "continue or stop"
    ;;
  outcome)
    kind=${1:-}
    [ $# -eq 0 ] || shift
    answer=
    has_answer=
    if [ "${1:-}" = --answer ]; then
      [ $# -ge 2 ] || { echo "wave-record: outcome: --answer needs a value" >&2; exit 2; }
      answer=$2
      has_answer=1
      shift 2
    fi
    lock=${1:-}
    task=${2:-}
    engine=${3:-}
    if [ $# -ge 3 ]; then shift 3; else set --; fi
    rule="$*"
    case $kind in
      blocked | warned | asked | not-run) ;;
      *) echo "wave-record: outcome: the kind is blocked, warned, asked or not-run" >&2; exit 2 ;;
    esac
    if [ "$kind" = asked ]; then
      [ -n "$has_answer" ] || { echo "wave-record: outcome: asked needs --answer" >&2; exit 2; }
    elif [ -n "$has_answer" ]; then
      echo "wave-record: outcome: --answer is for asked only" >&2; exit 2
    fi
    case $lock in
      shell_guard | release_gate | human_only_paths | credentials | test_files) ;;
      *) echo "wave-record: outcome: unknown lock" >&2; exit 2 ;;
    esac
    case $task in '' | *[[:space:]]*) echo "wave-record: outcome: the task is one word" >&2; exit 2 ;; esac
    case $engine in '' | *[[:space:]]*) echo "wave-record: outcome: the engine is one word" >&2; exit 2 ;; esac
    nl='
'
    case $rule in '' | *"$nl"*) echo "wave-record: outcome: the rule is one non-empty line" >&2; exit 2 ;; esac
    if [ "$kind" = asked ]; then
      printf '%s\n' "asked: $lock $task $engine $rule; answer: $answer"
    else
      label=$kind
      [ "$kind" = not-run ] && label='not run'
      printf '%s\n' "$label: $lock $task $engine $rule"
    fi
    ;;
  outcomes)
    file=${1:-}
    [ $# -eq 0 ] || shift
    [ -n "$file" ] && [ $# -eq 0 ] || { echo "wave-record: usage: outcomes <file>" >&2; exit 2; }
    # No file means no hook wrote a record yet: nothing to print.
    [ -f "$file" ] || exit 0
    awk '
      function unesc(s,   out, i, n, c, d) {
        out = ""; n = length(s)
        for (i = 1; i <= n; i++) {
          c = substr(s, i, 1)
          if (c == "\\" && i < n) {
            d = substr(s, i + 1, 1)
            if (d == "\"" || d == "\\") { out = out d; i++; continue }
            if (d == "n" || d == "t" || d == "r") { out = out " "; i++; continue }
          }
          out = out c
        }
        return out
      }
      function field(key,   re, s) {
        re = "\"" key "\":\"([^\"\\\\]|\\\\.)*\""
        if (!match($0, re)) return ""
        s = substr($0, RSTART + length(key) + 4, RLENGTH - length(key) - 5)
        return unesc(s)
      }
      {
        kind = field("outcome"); lock = field("lock"); task = field("task")
        engine = field("engine"); rule = field("rule")
        if (kind == "" || lock == "" || task == "" || engine == "") {
          printf "wave-record: outcomes: unreadable record on line %d\n", NR > "/dev/stderr"
          exit 1
        }
        line = (kind == "asked") ? "asked: " lock " " task " " engine " " rule "; answer: " field("answer") : kind ": " lock " " task " " engine " " rule
        note = field("note")
        if (note != "") line = line "; note: " note
        print line
      }' "$file"
    ;;
  final-run)
    [ $# -eq 0 ] || { echo "wave-record: usage: final-run takes no arguments" >&2; exit 2; }
    [ -f "$stamps" ] || stamps=/dev/null
    awk '
      function epoch(t,  y, m, d, a) {
        y = substr(t, 1, 4) + 0; m = substr(t, 6, 2) + 0; d = substr(t, 9, 2) + 0
        a = int((14 - m) / 12); y -= a; m += 12 * a - 3
        d = d + int((153 * m + 2) / 5) + 365 * y + int(y / 4) - int(y / 100) + int(y / 400)
        return d * 86400 + substr(t, 12, 2) * 3600 + substr(t, 15, 2) * 60 + substr(t, 18, 2)
      }
      # The final run is shown by its latest start: the build, the time from that start to its finish,
      # and the cost after it. Rows keep their latest result and commit, because a new commit runs again
      # only the rows it affects (intent 0048 S10).
      $1 == "final-run-started" { started = 1; intent = $2; build = $3; st = epoch($NF); fin = ""; cost = "" }
      $1 == "final-run-row" && started {
        if (!($2 in rowS)) rorder[++rown] = $2
        rowS[$2] = $3; rowres[$2] = $4; rowsha[$2] = $5; why[$2] = ""
        for (j = 6; j < NF; j++) why[$2] = why[$2] (j > 6 ? " " : "") $j
      }
      $1 == "final-run-finished" && started { fin = epoch($NF) }
      $1 == "final-run-cost" && started { cost = $2 }
      # A code read that did not run (not-run) is not a read (intent 0048 S13, S16).
      $1 == "code-read" {
        stamped++
        if ($4 == "not-run") next
        reads++
        if ($2 in seen) reread++
        seen[$2] = 1
      }
      END {
        if (!started) {
          print "final run: unknown (no final run recorded)"
          print "final run rows: unknown (no final run recorded)"
          print "final run time: unknown (no final run recorded)"
          print "final run cost: unknown (no final run recorded)"
        } else {
          print "final run: intent " intent ", build " build
          if (rown == 0) print "final run rows: unknown (no row recorded)"
          for (i = 1; i <= rown; i++) {
            k = rorder[i]
            res = rowres[k]
            if (res == "not-run") res = "not run: " why[k]
            print "final run row " k " " rowS[k] ": " res ", commit " rowsha[k]
          }
          if (fin == "") print "final run time: unknown (no final-run-finished stamp)"
          else if (fin < st) print "final run time: unknown (the finish stamp is before the start)"
          else print "final run time: " (fin - st) " s"
          if (cost == "" || cost == "unknown") print "final run cost: unknown (no cost recorded)"
          else print "final run cost: " cost
        }
        if (stamped == 0) print "code reads: unknown (no code read recorded)"
        else print "code reads: " (reads + 0) ", re-reads: " (reread + 0)
      }' "$stamps"
    ;;
  *)
    echo "wave-record: usage: [--wave <id>] stamp <event> <args...> | measures | saves ... | caps --engine <engine> [--paused] | outcome ... | outcomes <file> | final-run" >&2
    exit 2
    ;;
esac
