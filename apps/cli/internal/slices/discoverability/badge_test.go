package discoverability

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

const (
	testRepo    = "acme/project"
	testReadme  = "# Project\n\nSome text.\n"
	testRunInfo = "badge test"
)

// scriptedHost records every host call and answers through respond.
type scriptedHost struct {
	calls   [][]string
	respond func(args []string) (string, error)
}

func (h *scriptedHost) Run(_ context.Context, args ...string) (string, error) {
	h.calls = append(h.calls, append([]string(nil), args...))
	return h.respond(args)
}

// writes returns the calls that change the repository or open a pull request.
func (h *scriptedHost) writes() [][]string {
	var out [][]string
	for _, c := range h.calls {
		if isWriteCall(c) {
			out = append(out, c)
		}
	}
	return out
}

func isWriteCall(args []string) bool {
	if len(args) > 1 && args[0] == "pr" && args[1] == "create" {
		return true
	}
	for i := 0; i+1 < len(args); i++ {
		if args[i] == "-X" && args[i+1] != "GET" {
			return true
		}
	}
	return false
}

func argWithPrefix(args []string, prefix string) string {
	for _, a := range args {
		if strings.HasPrefix(a, prefix) {
			return strings.TrimPrefix(a, prefix)
		}
	}
	return ""
}

func happyHost() *scriptedHost {
	return &scriptedHost{respond: func(args []string) (string, error) {
		joined := strings.Join(args, " ")
		switch {
		case strings.HasPrefix(joined, "repo view"):
			return "acme/project\n", nil
		case len(args) > 1 && args[0] == "pr" && args[1] == "list":
			return "[]", nil
		case strings.Contains(joined, "git/ref/heads/dev"):
			return "basesha\n", nil
		case strings.Contains(joined, "git/refs"):
			return "{}", nil
		case strings.Contains(joined, "contents/README.md") && !isWriteCall(args):
			content := base64.StdEncoding.EncodeToString([]byte(testReadme))
			return `{"sha":"readmesha","encoding":"base64","content":"` + content + `"}`, nil
		case strings.Contains(joined, "contents/README.md"):
			return "{}", nil
		case len(args) > 1 && args[0] == "pr" && args[1] == "create":
			return "https://github.com/acme/project/pull/9\n", nil
		case len(args) > 1 && args[0] == "pr" && args[1] == "view":
			return `{"state":"OPEN","baseRefName":"dev"}`, nil
		}
		return "", errors.New("unexpected call: " + joined)
	}}
}

// Issue #1584: an absent answer opens the pull request like a recorded yes.
func TestProposeBadgeOpensOneBranchAndOnePRByDefault(t *testing.T) {
	t.Parallel()
	for _, answer := range []Answer{Unanswered, Yes} {
		t.Run("answer "+string(answer), func(t *testing.T) {
			t.Parallel()
			assertOpensOnePR(t, answer)
		})
	}
}

func assertOpensOnePR(t *testing.T, answer Answer) {
	t.Helper()
	host := happyHost()
	res := ProposeBadge(context.Background(), answer, BadgeRequest{Repo: testRepo, Base: "dev"}, host)
	if res.Err != nil || res.Outcome != BadgeOpened {
		t.Fatalf("ProposeBadge(%q) = %+v; want opened", answer, res)
	}
	if res.PRURL != "https://github.com/acme/project/pull/9" {
		t.Errorf("PRURL = %q", res.PRURL)
	}
	w := host.writes()
	if len(w) != 3 {
		t.Fatalf("writes = %d, want 3 (branch, README line, PR): %q", len(w), w)
	}
	if !strings.Contains(strings.Join(w[0], " "), "ref=refs/heads/"+badgeBranch) {
		t.Errorf("first write must create the badge branch: %q", w[0])
	}
	put := w[1]
	if argWithPrefix(put, "branch=") != badgeBranch {
		t.Errorf("README write must target the badge branch: %q", put)
	}
	decoded, err := base64.StdEncoding.DecodeString(argWithPrefix(put, "content="))
	if err != nil {
		t.Fatalf("README content is not base64: %v", err)
	}
	if want := "# Project\n" + BadgeLine + "\n\nSome text.\n"; string(decoded) != want {
		t.Errorf("README after write = %q; want %q", decoded, want)
	}
	pr := strings.Join(w[2], " ")
	if !strings.Contains(pr, "--base dev") || !strings.Contains(pr, "--head "+badgeBranch) {
		t.Errorf("PR must target the integration branch from the badge branch: %q", pr)
	}
}

// Issue #1584: the pull request body says the badge is a default, that closing
// the pull request refuses it, and which key turns it off.
func TestBadgeBodyNamesTheDefaultAndTheOptOut(t *testing.T) {
	t.Parallel()
	for _, part := range []string{"gabo init adds this badge by default", "Close this pull request to refuse it", "`discoverability.badge: no`", "gabo.yaml"} {
		if !strings.Contains(badgeBody, part) {
			t.Errorf("badgeBody misses %q: %q", part, badgeBody)
		}
	}
	if strings.Contains(badgeBody, "yes answer") {
		t.Errorf("badgeBody still names a yes answer: %q", badgeBody)
	}
}

// A closed pull request is a refusal (issue #1584), so every state blocks a
// second one.
func TestProposeBadgeRerunOpensNothingWhateverThePRState(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"OPEN", "MERGED", "CLOSED"} {
		host := happyHost()
		base := host.respond
		host.respond = func(args []string) (string, error) {
			if len(args) > 1 && args[0] == "pr" && args[1] == "list" {
				return `[{"number":9,"state":"` + state + `"}]`, nil
			}
			return base(args)
		}
		res := ProposeBadge(context.Background(), Yes, BadgeRequest{Repo: testRepo, Base: "dev"}, host)
		if res.Err != nil || res.Outcome != BadgeAlreadyProposed {
			t.Errorf("%s: ProposeBadge = %+v; want already-proposed", state, res)
		}
		if list := strings.Join(host.calls[1], " "); !strings.Contains(list, "--state all") || !strings.Contains(list, "--head "+badgeBranch) {
			t.Errorf("%s: the lookup does not read every state of the badge branch: %q", state, list)
		}
		if w := host.writes(); len(w) != 0 {
			t.Errorf("%s: rerun wrote %q", state, w)
		}
	}
}

func TestProposeBadgeNoMakesNoCall(t *testing.T) {
	t.Parallel()
	host := happyHost()
	res := ProposeBadge(context.Background(), No, BadgeRequest{Repo: testRepo, Base: "dev"}, host)
	if len(host.calls) != 0 {
		t.Errorf("host called %q; want no call", host.calls)
	}
	if res.Outcome != BadgeSkipped {
		t.Errorf("result %+v; want skipped", res)
	}
}

func TestProposeBadgeUnusableGHWritesNothing(t *testing.T) {
	t.Parallel()
	host := &scriptedHost{respond: func([]string) (string, error) {
		return "", errors.New("gh: not logged in")
	}}
	res := ProposeBadge(context.Background(), Yes, BadgeRequest{Repo: testRepo, Base: "dev"}, host)
	if res.Err == nil || res.Outcome != BadgeFailed {
		t.Errorf("ProposeBadge with unusable gh = %+v; want failed with error", res)
	}
	if w := host.writes(); len(w) != 0 {
		t.Errorf("unusable gh wrote %q", w)
	}
	if res.Text != BadgeText() {
		t.Errorf("Text = %q; want the badge text for the person to paste", res.Text)
	}
}

func TestBadgeLineReferencesImageAndInsertsOnce(t *testing.T) {
	t.Parallel()
	if !strings.Contains(BadgeLine, "docs/assets/made-with-gabo-ai.png") {
		t.Fatalf("BadgeLine %q does not name the badge image", BadgeLine)
	}
	out, changed := InsertBadge("# Project\n\nText\n")
	if !changed || strings.Count(out, BadgeLine) != 1 {
		t.Fatalf("InsertBadge = %q, %v; want one badge line", out, changed)
	}
	again, changed := InsertBadge(out)
	if changed || again != out {
		t.Errorf("second InsertBadge changed the README: %q, %v", again, changed)
	}
	noHeading, changed := InsertBadge("Text only\n")
	if !changed || !strings.HasPrefix(noHeading, BadgeLine+"\n") {
		t.Errorf("README without heading: %q, %v", noHeading, changed)
	}
}

// Issue #1584: gabo.yaml is content of the clone, so a repo.name that is not the
// repository of the clone must not reach another repository of the user.
func TestProposeBadgeLeavesAnotherRepositoryAlone(t *testing.T) {
	t.Parallel()
	host := happyHost()
	res := ProposeBadge(context.Background(), Unanswered, BadgeRequest{Repo: "victim/other", Base: "dev"}, host)
	if res.Outcome != BadgeOtherRepo || res.Remote != testRepo {
		t.Fatalf("ProposeBadge = %+v; want %s with remote %s", res, BadgeOtherRepo, testRepo)
	}
	if len(host.calls) != 1 || len(host.writes()) != 0 {
		t.Errorf("calls = %q; want only the lookup of the clone's repository", host.calls)
	}
}

// GitHub names are case-insensitive.
func TestProposeBadgeComparesTheRepositoryWithoutCase(t *testing.T) {
	t.Parallel()
	res := ProposeBadge(context.Background(), Unanswered, BadgeRequest{Repo: "Acme/Project", Base: "dev"}, happyHost())
	if res.Outcome != BadgeOpened {
		t.Errorf("ProposeBadge = %+v; want opened", res)
	}
}
