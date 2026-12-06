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

// S8: one Enter answers yes to the combined question; both answers are stored
// where D2 says (star in the user layer, badge in gabo.yaml), the gabo.yaml
// comment and repo name survive, and the star and the badge pull request run.
func TestEnterAnswersYesAndRecordsEachWhereD2Says(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	var out bytes.Buffer
	lines, err := f.discovery("\n", true, &out).Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if star, badge := f.answers(t); star != "yes" || badge != "yes" {
		t.Fatalf("star %q badge %q; want yes and yes", star, badge)
	}
	if !strings.Contains(out.String(), "[Y/n]") {
		t.Errorf("question not asked:\n%s", out.String())
	}
	if n := f.gh.has("api -X PUT /user/starred/testeos-z/gabo-ai"); n != 1 {
		t.Errorf("star calls = %d; want 1", n)
	}
	if n := f.host.has("pr create"); n != 1 {
		t.Errorf("pr create calls = %d; want 1", n)
	}
	if text := f.projectText(t); !strings.Contains(text, "# owner comment") || !strings.Contains(text, "name: testeos-z/gabo-ai") {
		t.Errorf("gabo.yaml lost content:\n%s", text)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "pull/9") {
		t.Errorf("lines do not name the pull request: %q", lines)
	}
}

// S8: a second setup asks nothing already answered and repeats no action.
func TestSecondRunAsksNothingAlreadyAnswered(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	if _, err := f.discovery("\n", true, io.Discard).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.gh, f.host = &scriptRunner{}, badgeHost(nil)
	var out bytes.Buffer
	lines, err := f.discovery("\n", true, &out).Run(context.Background())
	if err != nil || len(lines) != 0 || out.Len() != 0 {
		t.Fatalf("second run: lines %q, output %q, err %v", lines, out.String(), err)
	}
	if n := f.gh.count() + f.host.count(); n != 0 {
		t.Fatalf("second run made %d calls; want none", n)
	}
}

// S11: a no is recorded for both parts, nothing is starred or edited, and the
// question never repeats.
func TestNoRecordsNoAndNeverRepeats(t *testing.T) {
	t.Parallel()
	f := newFixture(t, true)
	if _, err := f.discovery("n\n", true, io.Discard).Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if star, badge := f.answers(t); star != "no" || badge != "no" {
		t.Fatalf("star %q badge %q; want no and no", star, badge)
	}
	if n := f.gh.count() + f.host.count(); n != 0 {
		t.Fatalf("a no made %d calls; want none", n)
	}
	var out bytes.Buffer
	if _, err := f.discovery("", true, &out).Run(context.Background()); err != nil || out.Len() != 0 {
		t.Fatalf("question repeated: %q, %v", out.String(), err)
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

// S8, S9, S10, S11 guard: each non-interactive case counts as no answer, so
// nothing is recorded, nothing is starred and no pull request is opened, even
// when the input would answer yes.
func TestNonInteractiveRunCountsAsNoAnswer(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"no TTY", "CI set", "--yes", "piped stdin"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, true)
			before := f.projectText(t)
			var out bytes.Buffer
			lines, err := f.discovery("\n", false, &out).Run(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), "[Y/n]") {
				t.Errorf("question asked without a terminal: %q", out.String())
			}
			if star, badge := f.answers(t); star != "" || badge != "" {
				t.Errorf("recorded star %q badge %q", star, badge)
			}
			if n := f.gh.count() + f.host.count(); n != 0 {
				t.Errorf("made %d calls; want none", n)
			}
			if _, err := os.Stat(f.user); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("user layer written: %v", err)
			}
			if f.projectText(t) != before {
				t.Errorf("gabo.yaml changed")
			}
			if !strings.Contains(strings.Join(lines, "\n"), "not asked") {
				t.Errorf("lines %q do not say the question was not asked", lines)
			}
		})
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

// runInitWithDiscovery runs init on a project with gabo.yaml and returns its output.
func runInitWithDiscovery(t *testing.T, args []string, in string, interactive bool) (string, fixture, error) {
	t.Helper()
	userEngineDirs(t)
	f := newFixture(t, false)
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
	if star, badge := f.answers(t); star != "yes" || badge != "yes" {
		t.Fatalf("star %q badge %q; want yes and yes", star, badge)
	}
}

// S11 guard: --yes counts as no answer through the command.
func TestInitYesFlagNeverAsksOrWrites(t *testing.T) {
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
	if n := f.gh.count() + f.host.count(); n != 0 {
		t.Fatalf("--yes made %d calls; want none", n)
	}
}
