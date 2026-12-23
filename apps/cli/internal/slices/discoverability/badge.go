package discoverability

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

// badgeImageURL is the badge image of the gabo-ai repository (intent 0037 S10).
const badgeImageURL = "https://raw.githubusercontent.com/testeos-z/gabo-ai/main/docs/assets/made-with-gabo-ai.png"

// badgeProjectURL is the link target of the badge.
const badgeProjectURL = "https://github.com/testeos-z/gabo-ai"

// BadgeLine is the one README line the badge pull request adds (S10, D4).
const BadgeLine = "[![Made with gabo-ai](" + badgeImageURL + ")](" + badgeProjectURL + ")"

// badgeMarker recognises a README that already carries the badge.
const badgeMarker = "made-with-gabo-ai.png"

// badgeBranch is the branch the badge pull request is opened from.
const badgeBranch = "gabo/made-with-gabo-ai-badge"

const badgeTitle = "docs: add the Made with gabo-ai badge"

// BadgeOptOut is the gabo.yaml line that turns the badge off, as the output and
// the pull request body name it (issue #1584).
const BadgeOptOut = BadgeKey + ": no"

const badgeBody = "Adds the Made with gabo-ai badge to the README; only the README badge line changes.\n\n" +
	"gabo init adds this badge by default. Close this pull request to refuse it: gabo opens no other. " +
	"`" + BadgeOptOut + "` in gabo.yaml turns the badge off."

// BadgeOutcome says what ProposeBadge did.
type BadgeOutcome string

// Badge outcomes.
const (
	BadgeSkipped         BadgeOutcome = "skipped"          // a recorded no: nothing written (S11)
	BadgeAlreadyProposed BadgeOutcome = "already-proposed" // a PR on the badge branch is open, merged or closed (S10)
	BadgeAlreadyInReadme BadgeOutcome = "already-in-readme"
	BadgeOtherRepo       BadgeOutcome = "other-repo" // gabo.yaml names another repository than the clone's: nothing written
	BadgeOpened          BadgeOutcome = "opened"
	BadgeFailed          BadgeOutcome = "failed" // gh unusable or a call failed; the badge text is printed
)

// BadgeRequest names the project repository and the branch the PR targets.
type BadgeRequest struct {
	Repo string // owner/name of the project
	Base string // the integration branch the PR targets
}

// BadgeResult is what the setup prints about the badge.
type BadgeResult struct {
	Outcome BadgeOutcome
	PRURL   string
	Remote  string // the repository of the clone, set with BadgeOtherRepo
	Text    string // the badge text, always set
	Err     error
}

// BadgeText is the badge the person can paste when no pull request is opened.
func BadgeText() string {
	return BadgeLine
}

// InsertBadge adds BadgeLine on the line after the first Markdown heading, or
// at the top when there is none. It reports false and returns readme unchanged
// when the badge is already present.
func InsertBadge(readme string) (string, bool) {
	if strings.Contains(readme, badgeMarker) {
		return readme, false
	}
	lines := strings.SplitAfter(readme, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "# ") {
			head := strings.Join(lines[:i+1], "")
			if !strings.HasSuffix(head, "\n") {
				head += "\n"
			}
			return head + BadgeLine + "\n" + strings.Join(lines[i+1:], ""), true
		}
	}
	return BadgeLine + "\n" + readme, true
}

// ProposeBadge opens one pull request that adds the badge to the project README
// unless answer is no (S10, amended by issue #1584). A no and an unusable host
// write nothing (S11). A pull request on the badge branch in any state opens no
// other: a closed one is a refusal. gabo.yaml comes with the clone, so its
// repository is used only when it is the one the clone comes from: a cloned
// project must not make gabo write to another repository of the user.
func ProposeBadge(ctx context.Context, answer Answer, req BadgeRequest, host HostRunner) BadgeResult {
	res := BadgeResult{Text: BadgeText()}
	if !BadgeWanted(answer) {
		res.Outcome = BadgeSkipped
		return res
	}
	fail := func(err error) BadgeResult {
		res.Outcome = BadgeFailed
		res.Err = err
		return res
	}

	remote, err := host.Run(ctx, "repo", "view", "--json", "nameWithOwner", "--jq", ".nameWithOwner")
	if err != nil {
		return fail(err)
	}
	if remote = strings.TrimSpace(remote); !strings.EqualFold(remote, req.Repo) {
		res.Outcome = BadgeOtherRepo
		res.Remote = remote
		return res
	}

	listed, err := host.Run(ctx, "pr", "list", "-R", req.Repo, "--head", badgeBranch, "--state", "all", "--json", "number,state")
	if err != nil {
		return fail(err)
	}
	var prs []struct {
		Number int    `json:"number"`
		State  string `json:"state"`
	}
	if err := json.Unmarshal([]byte(listed), &prs); err != nil {
		return fail(fmt.Errorf("read pull requests: %w", err))
	}
	if len(prs) > 0 {
		res.Outcome = BadgeAlreadyProposed
		return res
	}

	sha, err := host.Run(ctx, "api", "repos/"+req.Repo+"/git/ref/heads/"+req.Base, "--jq", ".object.sha")
	if err != nil {
		return fail(err)
	}
	baseSHA := strings.TrimSpace(sha)

	raw, err := host.Run(ctx, "api", "repos/"+req.Repo+"/contents/README.md?ref="+req.Base)
	if err != nil {
		return fail(err)
	}
	var file struct {
		SHA      string `json:"sha"`
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := json.Unmarshal([]byte(raw), &file); err != nil {
		return fail(fmt.Errorf("read README: %w", err))
	}
	if file.Encoding != "base64" {
		return fail(fmt.Errorf("README encoding %q is not supported", file.Encoding))
	}
	body, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(file.Content, "\n", ""))
	if err != nil {
		return fail(fmt.Errorf("decode README: %w", err))
	}
	next, changed := InsertBadge(string(body))
	if !changed {
		res.Outcome = BadgeAlreadyInReadme
		return res
	}

	if _, err := host.Run(ctx, "api", "-X", "POST", "repos/"+req.Repo+"/git/refs",
		"-f", "ref=refs/heads/"+badgeBranch, "-f", "sha="+baseSHA); err != nil {
		return fail(err)
	}
	if _, err := host.Run(ctx, "api", "-X", "PUT", "repos/"+req.Repo+"/contents/README.md",
		"-f", "message="+badgeTitle,
		"-f", "content="+base64.StdEncoding.EncodeToString([]byte(next)),
		"-f", "sha="+file.SHA,
		"-f", "branch="+badgeBranch); err != nil {
		return fail(err)
	}
	prURL, err := host.Run(ctx, "pr", "create", "-R", req.Repo,
		"--base", req.Base, "--head", badgeBranch, "--title", badgeTitle, "--body", badgeBody)
	if err != nil {
		return fail(err)
	}
	res.PRURL = strings.TrimSpace(prURL)

	view, err := host.Run(ctx, "pr", "view", badgeBranch, "-R", req.Repo, "--json", "state,baseRefName")
	if err != nil {
		return fail(err)
	}
	var seen struct {
		State       string `json:"state"`
		BaseRefName string `json:"baseRefName"`
	}
	if err := json.Unmarshal([]byte(view), &seen); err != nil {
		return fail(fmt.Errorf("read back pull request: %w", err))
	}
	if seen.State != "OPEN" || seen.BaseRefName != req.Base {
		return fail(fmt.Errorf("pull request reads back as %s into %s", seen.State, seen.BaseRefName))
	}
	res.Outcome = BadgeOpened
	return res
}
