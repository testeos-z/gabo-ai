package initcmd

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"

	gcfg "github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/discoverability"
)

// projectYAML names the repository and keeps a comment that the answer write
// must not drop.
const projectYAML = "version: 1\n# owner comment\nrepo:\n  name: testeos-z/gabo-ai\n  integration_branch: dev\n"

// scriptRunner records each call as one joined line and answers with reply.
type scriptRunner struct {
	mu    sync.Mutex
	calls []string
	reply func(args []string) (string, error)
}

func (r *scriptRunner) Run(_ context.Context, args ...string) (string, error) {
	r.mu.Lock()
	r.calls = append(r.calls, strings.Join(args, " "))
	r.mu.Unlock()
	if r.reply == nil {
		return "", nil
	}
	return r.reply(args)
}

// has counts the recorded calls that contain sub.
func (r *scriptRunner) has(sub string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, c := range r.calls {
		if strings.Contains(c, sub) {
			n++
		}
	}
	return n
}

func (r *scriptRunner) count() int { return r.has("") }

// badgeHost answers the host calls of a badge pull request: no open pull
// request, a README without the badge, and the pull request read back open
// into dev. With err set every call fails.
func badgeHost(err error) *scriptRunner {
	return &scriptRunner{reply: func(args []string) (string, error) {
		if err != nil {
			return "", err
		}
		joined := strings.Join(args, " ")
		switch {
		case strings.HasPrefix(joined, "repo view"):
			return "testeos-z/gabo-ai\n", nil
		case strings.HasPrefix(joined, "pr list"):
			return "[]", nil
		case strings.Contains(joined, "git/ref/heads"):
			return "abc123\n", nil
		case strings.Contains(joined, "contents/README.md") && !strings.Contains(joined, "-X"):
			readme := base64.StdEncoding.EncodeToString([]byte("# Project\n\nText.\n"))
			return `{"sha":"s1","encoding":"base64","content":"` + readme + `"}`, nil
		case strings.HasPrefix(joined, "pr create"):
			return "https://github.com/testeos-z/gabo-ai/pull/9\n", nil
		case strings.HasPrefix(joined, "pr view"):
			return `{"state":"OPEN","baseRefName":"dev"}`, nil
		}
		return "", nil
	}}
}

type fixture struct {
	project, user string
	gh, host      *scriptRunner
}

func newFixture(t *testing.T, withConfig bool) fixture {
	t.Helper()
	f := fixture{project: t.TempDir(), user: filepath.Join(t.TempDir(), "gabo", "config.yaml"), gh: &scriptRunner{}, host: badgeHost(nil)}
	if withConfig {
		if err := os.WriteFile(f.projectFile(), []byte(projectYAML), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f fixture) projectFile() string { return filepath.Join(f.project, ConfigFile) }

func (f fixture) discovery(in string, interactive bool, out io.Writer) *Discovery {
	return &Discovery{
		Store: osfs.FS{}, ProjectDir: f.project, UserConfig: f.user, Interactive: interactive,
		In: bufio.NewReader(strings.NewReader(in)), Out: out, GH: f.gh, Host: f.host,
	}
}

// answers reads the star answer from the user layer and the badge answer from gabo.yaml.
func (f fixture) answers(t *testing.T) (star, badge string) {
	t.Helper()
	var u struct {
		Discoverability gcfg.Discoverability `yaml:"discoverability"`
	}
	if b, err := os.ReadFile(f.user); err == nil {
		if err := yaml.Unmarshal(b, &u); err != nil {
			t.Fatal(err)
		}
	}
	var p struct {
		Discoverability gcfg.Discoverability `yaml:"discoverability"`
	}
	if b, err := os.ReadFile(f.projectFile()); err == nil {
		if err := yaml.Unmarshal(b, &p); err != nil {
			t.Fatal(err)
		}
	}
	return u.Discoverability.Star, p.Discoverability.Badge
}

func (f fixture) projectText(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(f.projectFile())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(b)
}

// starQuestion is the one question, about the star only (issue #1584).
const starQuestion = "Star testeos-z/gabo-ai with gh? [Y/n] "

// optOut is the key that turns the badge off, as every message names it.
const optOut = "`discoverability.badge: no`"

// S8, S10 as amended by issue #1584: one Enter answers the star question,
// which does not name the badge; the badge pull request opens without a
// question and gabo.yaml keeps its bytes.
func TestEnterStarsAndTheBadgeOpensWithoutAQuestion(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	var out bytes.Buffer
	lines, err := f.discovery("\n", true, &out).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if out.String() != starQuestion {
		t.Errorf("asked %q; want only %q", out.String(), starQuestion)
	}
	if star, badge := f.answers(t); star != "yes" || badge != "" {
		t.Fatalf("star %q badge %q; want yes and no badge answer", star, badge)
	}
	if n := f.gh.has("api -X PUT /user/starred/testeos-z/gabo-ai"); n != 1 {
		t.Errorf("star calls = %d; want 1", n)
	}
	if n := f.host.has("pr create"); n != 1 {
		t.Errorf("pr create calls = %d; want 1", n)
	}
	if text := f.projectText(t); text != projectYAML {
		t.Errorf("gabo.yaml changed:\n%s", text)
	}
	if text := strings.Join(lines, "\n"); !strings.Contains(text, "pull/9") || !strings.Contains(text, optOut) {
		t.Errorf("lines do not name the pull request and the opt-out: %q", lines)
	}
}

// S8, issue #1584: a second run asks nothing, and a badge pull request in any
// state, closed included, opens no other.
func TestSecondRunAsksNothingAndOpensNoOtherPullRequest(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"OPEN", "MERGED", "CLOSED"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, true)
			if _, err := f.discovery("\n", true, io.Discard).Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			f.gh = &scriptRunner{}
			f.host = &scriptRunner{reply: func(args []string) (string, error) {
				if args[0] == "repo" {
					return "testeos-z/gabo-ai\n", nil
				}
				return `[{"number":9,"state":"` + state + `"}]`, nil
			}}
			var out bytes.Buffer
			if _, err := f.discovery("\n", true, &out).Run(context.Background()); err != nil || out.Len() != 0 {
				t.Fatalf("second run asked %q, err %v", out.String(), err)
			}
			if n := f.gh.count(); n != 0 {
				t.Errorf("second run made %d star calls; want none", n)
			}
			if f.host.count() != 2 || f.host.has("repo view") != 1 || f.host.has("pr list") != 1 {
				t.Errorf("host calls %q; want only the repository and pull request lookups", f.host.calls)
			}
		})
	}
}

// S9, S11: a no to the star is recorded and never repeats; it says nothing
// about the badge, which still opens.
func TestNoToTheStarIsRecordedAndLeavesTheBadgeAlone(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	if _, err := f.discovery("n\n", true, io.Discard).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if star, badge := f.answers(t); star != "no" || badge != "" {
		t.Fatalf("star %q badge %q; want no and no badge answer", star, badge)
	}
	if n := f.gh.count(); n != 0 {
		t.Fatalf("a no made %d star calls; want none", n)
	}
	if n := f.host.has("pr create"); n != 1 {
		t.Errorf("pr create calls = %d; want 1", n)
	}
	var out bytes.Buffer
	if _, err := f.discovery("", true, &out).Run(context.Background()); err != nil || out.Len() != 0 {
		t.Fatalf("question repeated: %q, %v", out.String(), err)
	}
}

// writeProject replaces gabo.yaml with text.
func (f fixture) writeProject(t *testing.T, text string) {
	t.Helper()
	if err := os.WriteFile(f.projectFile(), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Issue #1584: discoverability.badge no opens nothing and prints nothing; a
// yes recorded by an earlier release still opens the pull request.
func TestRecordedBadgeAnswerKeepsItsMeaning(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]int{"no": 0, `"no"`: 0, "yes": 1, `"yes"`: 1} {
		t.Run(value, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, true)
			text := projectYAML + "discoverability:\n  badge: " + value + "\n"
			f.writeProject(t, text)
			d := f.discovery("", false, io.Discard)
			d.UserConfig = "" // no star part, so every line is about the badge
			lines, err := d.Run(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if n := f.host.has("pr create"); n != want {
				t.Errorf("pr create calls = %d; want %d", n, want)
			}
			if want == 0 && (f.host.count() != 0 || len(lines) != 0) {
				t.Errorf("a no made calls %q and printed %q; want none", f.host.calls, lines)
			}
			if f.projectText(t) != text {
				t.Errorf("gabo.yaml changed")
			}
		})
	}
}

// Issue #1584: the badge needs repo.name and repo.integration_branch.
func TestBadgeNeedsTheRepositoryAndItsIntegrationBranch(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"no name":   "version: 1\nrepo:\n  integration_branch: dev\n",
		"no branch": "version: 1\nrepo:\n  name: o/r\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, true)
			f.writeProject(t, text)
			if _, err := f.discovery("", false, io.Discard).Run(context.Background()); err != nil {
				t.Fatal(err)
			}
			if n := f.host.count(); n != 0 {
				t.Errorf("made %d host calls; want none", n)
			}
		})
	}
}

// Issue #1584: with CI set nothing is opened, at a terminal or not.
func TestCIOpensNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	d := f.discovery("\n", false, io.Discard)
	d.CI = true
	lines, err := d.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n := f.gh.count() + f.host.count(); n != 0 {
		t.Errorf("CI made %d calls; want none", n)
	}
	if strings.Contains(strings.Join(lines, "\n"), "badge") {
		t.Errorf("CI printed a badge line: %q", lines)
	}
}

// S8: an invalid reply records nothing and says so.
func TestInvalidReplyRecordsNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	lines, err := f.discovery("maybe\n", true, io.Discard).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if star, badge := f.answers(t); star != "" || badge != "" {
		t.Fatalf("invalid reply recorded star %q badge %q", star, badge)
	}
	if n := f.host.has("pr create"); n != 1 {
		t.Errorf("pr create calls = %d; want 1: the star reply does not decide the badge", n)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "nothing recorded") {
		t.Errorf("lines %q do not say nothing was recorded", lines)
	}
}

// S11 guard: the answer is allowed only at a terminal with CI unset and no --yes.
func TestAnswerAllowedOnlyAtATerminalWithoutCIOrYes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		tty  bool
		ci   string
		yes  bool
		want bool
	}{
		{"terminal without CI or --yes", true, "", false, true},
		{"no TTY", false, "", false, false},
		{"CI set", true, "true", false, false},
		{"--yes", true, "", true, false},
		{"piped stdin", false, "", false, false},
	}
	for _, c := range cases {
		if got := AnswerAllowed(c.tty, c.ci, c.yes); got != c.want {
			t.Errorf("%s: AnswerAllowed = %v; want %v", c.name, got, c.want)
		}
	}
}

// S8, S9, S11 guard: a run without a terminal answer records and stars
// nothing, even when the input would answer yes; the badge pull request does
// not depend on that answer (issue #1584).
func TestNonInteractiveRunStarsNothingAndOpensTheBadge(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	var out bytes.Buffer
	lines, err := f.discovery("\n", false, &out).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("question asked without a terminal: %q", out.String())
	}
	if n := f.gh.count(); n != 0 {
		t.Errorf("made %d star calls; want none", n)
	}
	if n := f.host.has("pr create"); n != 1 {
		t.Errorf("pr create calls = %d; want 1", n)
	}
	if _, err := os.Stat(f.user); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("user layer written: %v", err)
	}
	if f.projectText(t) != projectYAML {
		t.Errorf("gabo.yaml changed")
	}
	if text := strings.Join(lines, "\n"); !strings.Contains(text, "star question not asked") || !strings.Contains(text, optOut) {
		t.Errorf("lines %q do not say the star was not asked and how to refuse the badge", lines)
	}
}

// S9: a failing gh keeps the yes and prints the repository link.
func TestGhFailureKeepsYesAndPrintsTheLink(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	f.gh = &scriptRunner{reply: func([]string) (string, error) { return "", errors.New("gh not logged in") }}
	lines, err := f.discovery("\n", true, io.Discard).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if star, _ := f.answers(t); star != "yes" {
		t.Fatalf("star %q; want yes kept", star)
	}
	if !strings.Contains(strings.Join(lines, "\n"), discoverability.RepositoryURL) {
		t.Errorf("lines %q do not print the repository link", lines)
	}
}

// S10, S11: when the host is unusable, the badge text is printed and no write happens.
func TestUnusableHostPrintsTheBadgeAndWritesNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	f.host = badgeHost(errors.New("gh: not logged in"))
	lines, err := f.discovery("\n", true, io.Discard).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(lines, "\n"), discoverability.BadgeLine) {
		t.Errorf("lines %q do not print the badge text", lines)
	}
	if n := f.host.has("-X"); n != 0 {
		t.Errorf("host writes = %d; want none", n)
	}
}

// S8: a fresh project without gabo.yaml waits: the setup prompt stays the last
// output (D25), and the question is asked on the first run after gabo.yaml exists.
func TestWithoutGaboYamlTheQuestionWaits(t *testing.T) {
	t.Parallel()
	f := newFixture(t, false)
	var out bytes.Buffer
	lines, err := f.discovery("\n", true, &out).Run(context.Background())
	if err != nil || len(lines) != 0 || out.Len() != 0 {
		t.Fatalf("question on a fresh project: lines %q, output %q, err %v", lines, out.String(), err)
	}
	if star, _ := f.answers(t); star != "" {
		t.Errorf("star %q recorded without gabo.yaml; want unanswered", star)
	}
	if _, err := os.Stat(f.projectFile()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("gabo.yaml created: %v", err)
	}
	if n := f.gh.count() + f.host.count(); n != 0 {
		t.Errorf("calls = %d; want none", n)
	}
}

// A user config that cannot be read fails the star part only: the badge still
// opens and the error is returned.
func TestUnreadableUserConfigStillOpensTheBadge(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	if err := os.MkdirAll(f.user, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := f.discovery("\n", true, io.Discard).Run(context.Background()); err == nil {
		t.Error("Run() = nil error; want the user config error")
	}
	if n := f.host.has("pr create"); n != 1 {
		t.Errorf("pr create calls = %d; want 1", n)
	}
}

// runInitWithDiscovery runs init on a project with gabo.yaml and returns its output.
func runInitWithDiscovery(t *testing.T, args []string, in string, interactive bool) (string, fixture, error) {
	t.Helper()
	return runInitOnHost(t, args, in, interactive, badgeHost(nil))
}

// runInitOnHost is runInitWithDiscovery with the fake repository host given.
func runInitOnHost(t *testing.T, args []string, in string, interactive bool, host *scriptRunner) (string, fixture, error) {
	t.Helper()
	userEngineDirs(t)
	f := newFixture(t, false)
	f.host = host
	if err := os.WriteFile(f.projectFile(), []byte(projectYAML+"runtimes:\n  coder: claude\n  reviewer: claude\n  assistant: claude\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reviewerDir := filepath.Join(t.TempDir(), "gabo-reviewer")
	factory := func(context.Context) (*Init, error) {
		return &Init{
			Reviewer:  NewReviewer(osfs.FS{}, []File{{Path: "SKILL.md", Data: []byte("reviewer")}}, ReviewerSettings{Dir: reviewerDir, ProjectDir: f.project, Version: "0.2.6"}),
			Catalog:   NewUseCase(osfs.FS{}, catalog, Settings{ProjectDir: f.project, Version: "0.2.6"}),
			Discovery: f.discovery(in, interactive, nil),
		}, nil
	}
	var out bytes.Buffer
	cmd := NewCommand(factory)
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), f, err
}

// S8: the question comes after the existing init lines, and one Enter answers it.
func TestInitAsksTheQuestionAfterTheExistingLines(t *testing.T) {
	out, f, err := runInitWithDiscovery(t, []string{}, "\n", true)
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	catalogAt, questionAt := strings.Index(out, "catalog"), strings.Index(out, "[Y/n]")
	if catalogAt < 0 || questionAt <= catalogAt {
		t.Fatalf("question not after the catalog lines:\n%s", out)
	}
	if star, badge := f.answers(t); star != "yes" || badge != "" {
		t.Fatalf("star %q badge %q; want yes and no badge answer", star, badge)
	}
}

// S11 guard: --yes counts as no answer to the star question; the badge pull
// request opens (issue #1584).
func TestInitYesFlagAsksNothingAndOpensTheBadge(t *testing.T) {
	out, f, err := runInitWithDiscovery(t, []string{"--yes"}, "\n", true)
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if strings.Contains(out, "[Y/n]") {
		t.Fatalf("--yes asked the question:\n%s", out)
	}
	if star, badge := f.answers(t); star != "" || badge != "" {
		t.Fatalf("--yes recorded star %q badge %q", star, badge)
	}
	if n := f.gh.count(); n != 0 {
		t.Fatalf("--yes made %d star calls; want none", n)
	}
	if n := f.host.has("pr create"); n != 1 || !strings.Contains(out, optOut) {
		t.Fatalf("pr create calls = %d; want 1 and the opt-out in the output:\n%s", n, out)
	}
}

// Issue #1584: a failed badge call prints the line to add by hand and init
// still succeeds.
func TestInitBadgeFailureKeepsTheExitCode(t *testing.T) {
	out, _, err := runInitOnHost(t, nil, "", false, badgeHost(errors.New("gh: not logged in")))
	if err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	if !strings.Contains(out, discoverability.BadgeLine) {
		t.Fatalf("output does not print the badge line:\n%s", out)
	}
}

// Issue #1584: a gabo.yaml that names another repository opens nothing there,
// and the output names both repositories.
func TestBadgeOnAnotherRepositoryOpensNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	f.host = &scriptRunner{reply: func([]string) (string, error) { return "someone/clone\n", nil }}
	lines, err := f.discovery("", false, io.Discard).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if f.host.count() != 1 {
		t.Errorf("host calls %q; want only the repository lookup", f.host.calls)
	}
	out := strings.Join(lines, "\n")
	for _, want := range []string{"testeos-z/gabo-ai", "someone/clone", "nothing opened"} {
		if !strings.Contains(out, want) {
			t.Errorf("output misses %q:\n%s", want, out)
		}
	}
}

// A README that already has the badge needs no call to the host.
func TestBadgeInTheLocalReadmeMakesNoCall(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	if err := os.WriteFile(filepath.Join(f.project, "README.md"), []byte("# Project\n"+discoverability.BadgeLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lines, err := f.discovery("", false, io.Discard).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if f.host.count() != 0 {
		t.Errorf("host calls %q; want none", f.host.calls)
	}
	if out := strings.Join(lines, "\n"); !strings.Contains(out, "README already has the badge") {
		t.Errorf("output does not say why nothing opened:\n%s", out)
	}
}

// A gabo.yaml that does not parse opens nothing and says so.
func TestBadgeWithABrokenGaboYamlSaysSo(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	if err := os.WriteFile(f.projectFile(), []byte("repo: [\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lines, err := f.discovery("", false, io.Discard).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if out := strings.Join(lines, "\n"); f.host.count() != 0 || !strings.Contains(out, "badge pull request: nothing opened, "+ConfigFile) {
		t.Errorf("host calls %q, output:\n%s", f.host.calls, out)
	}
}
