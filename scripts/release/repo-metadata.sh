#!/usr/bin/env bash
# repo-metadata.sh: sets the GitHub description, homepage and the D5 topics of
# testeos-z/gabo-ai from one pinned list (I0037 T3, S6, D5). The owner runs it with
# the owner's gh login; nothing else calls it. It writes only the fields that differ,
# so a second run changes nothing, and it prints a read-back with gh repo view.
# usage: scripts/release/repo-metadata.sh
set -euo pipefail

REPO="testeos-z/gabo-ai"
DESCRIPTION="A team of coding agents for your project that follows the AI-Native SDLC: every change goes from intent to spec to plan to reviewed PRs."
HOMEPAGE="https://github.com/testeos-z/gabo-ai#readme"
# the 19 topics of decision D5 (GitHub keeps at most 20)
TOPICS=(ai-native-sdlc ai-native sdlc spec-driven-development sdd context-engineering claude-code codex pi opencode coding-agent agentic-ai multi-agent workflow-automation code-review developer-tools llm golang cli)

body=$(mktemp)
trap 'rm -f "$body"' EXIT

die() { echo "repo-metadata: $*" >&2; exit 1; }

# read_state sets cur_desc, cur_home and cur_topics (sorted, space-separated) from gh
read_state() {
  local raw
  raw=$(gh repo view "$REPO" --json description,homepageUrl,repositoryTopics \
    --jq '.description, .homepageUrl, ([.repositoryTopics[]?.name] | sort | join(" "))') \
    || die "gh repo view failed"
  cur_desc=$(sed -n 1p <<<"$raw")
  cur_home=$(sed -n 2p <<<"$raw")
  local names=()
  read -r -a names <<<"$(sed -n 3p <<<"$raw")" || true
  cur_topics=$(printf '%s\n' "${names[@]+"${names[@]}"}" | sort | tr '\n' ' ')
}

read_state
want_topics=$(printf '%s\n' "${TOPICS[@]}" | sort | tr '\n' ' ')

if [ "$cur_desc" != "$DESCRIPTION" ] || [ "$cur_home" != "$HOMEPAGE" ]; then
  gh repo edit "$REPO" --description "$DESCRIPTION" --homepage "$HOMEPAGE" >/dev/null \
    || die "gh repo edit failed"
  echo "set: description and homepage"
else
  echo "unchanged: description and homepage"
fi

if [ "$cur_topics" != "$want_topics" ]; then
  {
    printf '{"names":['
    sep=""
    for t in "${TOPICS[@]}"; do
      printf '%s"%s"' "$sep" "$t"
      sep=","
    done
    printf ']}\n'
  } > "$body"
  gh api -X PUT "repos/$REPO/topics" --input "$body" >/dev/null || die "gh api topics failed"
  echo "set: ${#TOPICS[@]} topics"
else
  echo "unchanged: topics"
fi

echo "read-back (gh repo view):"
gh repo view "$REPO" --json description,homepageUrl,repositoryTopics \
  --jq '.description, .homepageUrl, ([.repositoryTopics[]?.name] | sort | join(" "))'
read_state
if [ "$cur_desc" != "$DESCRIPTION" ] || [ "$cur_home" != "$HOMEPAGE" ] || [ "$cur_topics" != "$want_topics" ]; then
  die "read-back does not show the pinned description, homepage and topics"
fi
echo "verified: description, homepage and ${#TOPICS[@]} topics"
