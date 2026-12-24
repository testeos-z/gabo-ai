#!/usr/bin/env bash
# publish-0.30.0.sh: prints the ordered owner steps of the 0.30.0 release (I0037 T14, S17, S18, S20, D9, D10).
# It only prints. It never pushes, tags, publishes, merges, deletes rulesets or changes repository
# settings; its one git call is read-only (the Pi package diff against the 0.6.0 tag).
# usage: scripts/release/publish-0.30.0.sh   (REPO_ROOT overrides the repository root for the tests)
set -uo pipefail

REPO="testeos-z/gabo-ai"
TAG="apps/cli/v0.30.0"
PI_PREVIOUS_TAG="apps/cli/v0.10.0"
PI_PATH="packages/pi"

die() { echo "publish-0.30.0: $*" >&2; exit 1; }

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
publish-0.30.0: dry run. Nothing is pushed, tagged, published, merged or changed.
Run each command below yourself, in order, after reading it.

1. Delete the five stale rulesets (S18), all of intents closed. Read them first, then delete each id listed:
   gh api repos/$REPO/rulesets --jq '.[] | select(.name == "gabo-protect-0034-per-user-configuration-layers" or .name == "gabo-protect-0035-per-engine-role-models" or .name == "gabo-protect-0038-harness-parity-for-the-full-tier-engines" or .name == "gabo-protect-0040-profile-workers-human-like-review-and-measured-skills" or .name == "gabo-protect-0041-profile-workers-human-like-review-and-measured-skills-follow-up") | {id, name}'
   gh api -X DELETE repos/$REPO/rulesets/<id>      (once per id listed above)
   gh api repos/$REPO/rulesets --jq '[.[].name]'   (read-back: none of the five names is listed)
2. Open the release PR from dev into main (D10):
   gh pr create -R $REPO --base main --head dev --title "release: 0.30.0" --body "Release 0.30.0 (0.12.0 to 0.16.0 not published), notes in docs/releases/v0.30.0.md."
3. Merge that PR after its review:
   gh pr merge <pr> -R $REPO --merge
   git switch main && git pull --ff-only origin main
3a. @gabo-ai/opencode 0.30.0 (S13): publish the package before the tag, so a user who runs gabo init from this release finds it on npm. Run each step in order:
   a. Place opencode/pkg-up by hand, once, when the branch does not exist yet: git push origin <release commit>:refs/heads/opencode/pkg-up. After later pushes to main, sync-opencode-pkg-up.yml merges main into it.
   b. The publish runs through .github/workflows/publish-opencode.yml on opencode/pkg-up, not from a laptop. The merge of step 3 starts it; if no run started, dispatch it: gh workflow run publish-opencode.yml -R $REPO --ref opencode/pkg-up. Then gh run list -R $REPO --workflow publish-opencode.yml --limit 1 must show success.
   c. Read back the registry: npm view @gabo-ai/opencode@0.30.0 version prints 0.30.0.
   d. One install check in OpenCode v2 of the registry package, in a scratch directory outside the repository: opencode plugin add @gabo-ai/opencode@0.30.0, then start OpenCode there and confirm that the stage gate loads and that both execute.before and execute.after hooks fire. If the package does not install or the gate does not load, stop: do not push the tag of 3b (intent 0047 S27).
3b. Tag the merged main commit, after 3a: git tag -a $TAG -m "gabo 0.30.0" && git push origin $TAG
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
  echo "   $PI_PATH did not change since $PI_PREVIOUS_TAG; @gabo-ai/pi keeps its version and no npm command runs."
fi


cat <<OUT
6. Repository metadata (S6), with the owner's gh login. Idempotent:
   scripts/release/repo-metadata.sh
7. Social preview (S6). GitHub has no API for it: in Settings > General > Social preview, upload docs/assets/social-preview.png
8. Star check (owner's login). Exit 204 means starred, 404 means not starred:
   gh api -i user/starred/$REPO
OUT
