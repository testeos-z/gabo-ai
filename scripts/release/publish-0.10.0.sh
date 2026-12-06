#!/usr/bin/env bash
# publish-0.10.0.sh: prints the ordered owner steps of the 0.10.0 release (I0037 T14, S17, S18, S20, D9, D10).
# It only prints. It never pushes, tags, publishes, merges, deletes rulesets or changes repository
# settings; its one git call is read-only (the Pi package diff against the 0.6.0 tag).
# usage: scripts/release/publish-0.10.0.sh   (REPO_ROOT overrides the repository root for the tests)
set -uo pipefail

REPO="testeos-z/gabo-ai"
TAG="apps/cli/v0.10.0"
PI_PREVIOUS_TAG="apps/cli/v0.6.0"
PI_PATH="packages/pi"

die() { echo "publish-0.10.0: $*" >&2; exit 1; }

root=$(cd "$(dirname "$0")/../.." && pwd)
if [ -n "$(printenv REPO_ROOT)" ]; then root=$(printenv REPO_ROOT); fi

git -C "$root" rev-parse --verify -q "refs/tags/$PI_PREVIOUS_TAG" >/dev/null \
  || die "tag $PI_PREVIOUS_TAG not found; the Pi change detection needs it"

git -C "$root" diff --quiet "$PI_PREVIOUS_TAG" HEAD -- "$PI_PATH"
case $? in
  0) pi="unchanged: skip" ;;
  1) pi="changed: publish" ;;
  *) die "git diff $PI_PREVIOUS_TAG HEAD -- $PI_PATH failed" ;;
esac

cat <<OUT
publish-0.10.0: dry run. Nothing is pushed, tagged, published, merged or changed.
Run each command below yourself, in order, after reading it.

1. Delete the two stale rulesets (S18). Read them first, then delete each id listed:
   gh api repos/$REPO/rulesets --jq '.[] | select(.name == "gabo-protect-0034-per-user-configuration-layers" or .name == "gabo-protect-0035-per-engine-role-models") | {id, name}'
   gh api -X DELETE repos/$REPO/rulesets/<id>      (once per id listed above)
   gh api repos/$REPO/rulesets --jq '[.[].name]'   (read-back: neither name is listed)
2. Open the release PR from dev into main (D10):
   gh pr create -R $REPO --base main --head dev --title "release: 0.10.0" --body "Release 0.10.0, intent 0038 (0.9.0 skipped)."
3. Merge that PR after its review, then tag the merged main commit:
   gh pr merge <pr> -R $REPO --merge
   git switch main && git pull --ff-only origin main
   git tag -a $TAG -m "gabo 0.10.0" && git push origin $TAG
4. Check the binaries of the tagged release (S12, S13):
   gh run list -R $REPO --workflow release-cli.yml --limit 1
   gh release view $TAG -R $REPO --json assets --jq '[.assets[].name]'
   expected: one archive per platform, checksums.txt and checksums.txt.minisig
OUT

echo "5. @gabo-ai/pi (S17): $pi"
if [ "$pi" = "changed: publish" ]; then
  echo "   $PI_PATH changed since $PI_PREVIOUS_TAG. After the owner confirms the publish, run:"
  echo "   cd $PI_PATH && npm publish --access public"
else
  echo "   $PI_PATH did not change since $PI_PREVIOUS_TAG; @gabo-ai/pi stays 0.6.0 and no npm command runs."
fi

echo "5b. @gabo-ai/opencode (S13): new package at the release version. After the owner confirms the publish, run:"
echo "   cd packages/opencode && npm publish --access public"

cat <<OUT
6. Repository metadata (S6), with the owner's gh login. Idempotent:
   scripts/release/repo-metadata.sh
7. Social preview (S6). GitHub has no API for it: in Settings > General > Social preview, upload docs/assets/social-preview.png
8. Star check (owner's login). Exit 204 means starred, 404 means not starred:
   gh api -i user/starred/$REPO
OUT
