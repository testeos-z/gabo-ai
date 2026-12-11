package initcmd

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	gcfg "github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
)

// patchCall is the one host write the offer may run (intent 0040 S24 (d)).
const patchCall = "api -X PATCH repos/testeos-z/gabo-ai -F delete_branch_on_merge=true"

// mergeHost answers the setting read with the current value, which turns true
// after a PATCH; patchErr makes the PATCH fail.
func mergeHost(on bool, patchErr error) *scriptRunner {
	return &scriptRunner{reply: func(args []string) (string, error) {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "-X PATCH") {
			if patchErr != nil {
				return "", patchErr
			}
			on = true
			return "{}", nil
		}
		if on {
			return "true\n", nil
		}
		return "false\n", nil
	}}
}

func mergeDelete(t *testing.T, project, in string, interactive bool, gh *scriptRunner) (*MergeDelete, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	return &MergeDelete{
		Store: osfs.FS{}, ProjectDir: project, Interactive: interactive,
		In: bufio.NewReader(strings.NewReader(in)), Out: &out, GH: gh,
	}, &out
}

func mergeProject(t *testing.T, extra string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ConfigFile), []byte(projectYAML+extra), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// recorded reads repo.delete_branch_on_merge and the whole gabo.yaml.
func recorded(t *testing.T, project string) (string, string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(project, ConfigFile))
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Repo gcfg.Repo `yaml:"repo"`
	}
	if err := yaml.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	return p.Repo.DeleteBranchOnMerge, string(b)
}

// S24 (d), question 26: one Enter approves; the setting is written, read back
// and the answer is recorded with the gabo.yaml comment and repo keys kept.
func TestMergeDeleteApprovalTurnsItOnAndRecordsYes(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	gh := mergeHost(false, nil)
	md, out := mergeDelete(t, project, "\n", true, gh)
	lines, err := md.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "delete-branch-on-merge") || !strings.Contains(out.String(), "[Y/n]") {
		t.Fatalf("question = %q; want the delete-branch-on-merge question with yes by Enter", out.String())
	}
	if gh.has(patchCall) != 1 {
		t.Fatalf("calls = %q; want one %q", gh.calls, patchCall)
	}
	got, text := recorded(t, project)
	if got != "yes" {
		t.Fatalf("recorded %q; want yes", got)
	}
	for _, keep := range []string{"# owner comment", "name: testeos-z/gabo-ai", "integration_branch: dev"} {
		if !strings.Contains(text, keep) {
			t.Errorf("gabo.yaml lost %q:\n%s", keep, text)
		}
	}
	if want := "turned on delete-branch-on-merge for testeos-z/gabo-ai (read back: true)"; strings.Join(lines, "\n") != want {
		t.Errorf("lines = %q; want %q", lines, want)
	}
}

// S24 (d): a refusal writes nothing on the host, records no, and a second run
// asks nothing and calls nothing.
func TestMergeDeleteRefusalWritesNothingOnTheHost(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	gh := mergeHost(false, nil)
	md, _ := mergeDelete(t, project, "n\n", true, gh)
	lines, err := md.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gh.has("PATCH") != 0 {
		t.Fatalf("refusal wrote on the host: %q", gh.calls)
	}
	if got, _ := recorded(t, project); got != "no" {
		t.Fatalf("recorded %q; want no", got)
	}
	if want := "delete-branch-on-merge left off for testeos-z/gabo-ai: nothing changed on the host"; strings.Join(lines, "\n") != want {
		t.Errorf("lines = %q; want %q", lines, want)
	}
	again := &scriptRunner{}
	md2, out2 := mergeDelete(t, project, "\n", true, again)
	if lines, err := md2.Run(context.Background()); err != nil || len(lines) != 0 || out2.Len() != 0 || again.count() != 0 {
		t.Fatalf("second run: lines %q err %v asked %q calls %q; want nothing", lines, err, out2.String(), again.calls)
	}
}

// Question 26 "asks once": a recorded yes is not asked again either.
func TestMergeDeleteRecordedYesAsksNothing(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	b, _ := os.ReadFile(filepath.Join(project, ConfigFile))
	if err := os.WriteFile(filepath.Join(project, ConfigFile), bytes.Replace(b, []byte("integration_branch: dev\n"), []byte("integration_branch: dev\n  delete_branch_on_merge: \"yes\"\n"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	gh := &scriptRunner{}
	md, out := mergeDelete(t, project, "\n", true, gh)
	if lines, err := md.Run(context.Background()); err != nil || len(lines) != 0 || out.Len() != 0 || gh.count() != 0 {
		t.Fatalf("lines %q err %v asked %q calls %q; want nothing", lines, err, out.String(), gh.calls)
	}
}

// No terminal answer (CI, --yes, no TTY): nothing is asked, read, written or recorded.
func TestMergeDeleteNonInteractiveDoesNothing(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	gh := mergeHost(false, nil)
	md, out := mergeDelete(t, project, "\n", false, gh)
	lines, err := md.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 || gh.count() != 0 {
		t.Fatalf("asked %q calls %q; want none", out.String(), gh.calls)
	}
	if got, _ := recorded(t, project); got != "" {
		t.Fatalf("recorded %q; want nothing", got)
	}
	if want := "delete-branch-on-merge question not asked: no terminal answer (run gabo init at a terminal to answer it)"; strings.Join(lines, "\n") != want {
		t.Errorf("lines = %q; want %q", lines, want)
	}
}

// A setting already on is not asked about and nothing is recorded.
func TestMergeDeleteAlreadyOnAsksNothing(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	gh := mergeHost(true, nil)
	md, out := mergeDelete(t, project, "\n", true, gh)
	if lines, err := md.Run(context.Background()); err != nil || len(lines) != 0 || out.Len() != 0 || gh.has("PATCH") != 0 {
		t.Fatalf("lines %q err %v asked %q calls %q; want nothing asked or written", lines, err, out.String(), gh.calls)
	}
	if got, _ := recorded(t, project); got != "" {
		t.Fatalf("recorded %q; want nothing", got)
	}
}

// An invalid reply records nothing and writes nothing.
func TestMergeDeleteInvalidReplyRecordsNothing(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	gh := mergeHost(false, nil)
	md, _ := mergeDelete(t, project, "maybe\n", true, gh)
	lines, err := md.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gh.has("PATCH") != 0 {
		t.Fatalf("calls %q; want no PATCH", gh.calls)
	}
	if got, _ := recorded(t, project); got != "" {
		t.Fatalf("recorded %q; want nothing", got)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "reply must be yes, no or Enter") {
		t.Errorf("lines = %q", lines)
	}
}

// A failed write records nothing and prints the command for the owner.
func TestMergeDeleteFailedWriteRecordsNothing(t *testing.T) {
	t.Parallel()
	project := mergeProject(t, "")
	gh := mergeHost(false, errors.New("gh exited 1: HTTP 403"))
	md, _ := mergeDelete(t, project, "y\n", true, gh)
	lines, err := md.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := recorded(t, project); got != "" {
		t.Fatalf("recorded %q; want nothing", got)
	}
	text := strings.Join(lines, "\n")
	if !strings.Contains(text, "HTTP 403") || !strings.Contains(text, "gh "+patchCall) {
		t.Errorf("lines = %q; want the error and the command", lines)
	}
}

// Without gabo.yaml or repo.name nothing is asked.
func TestMergeDeleteWithoutRepoAsksNothing(t *testing.T) {
	t.Parallel()
	gh := &scriptRunner{}
	md, out := mergeDelete(t, t.TempDir(), "\n", true, gh)
	if lines, err := md.Run(context.Background()); err != nil || len(lines) != 0 || out.Len() != 0 || gh.count() != 0 {
		t.Fatalf("lines %q err %v asked %q calls %q; want nothing", lines, err, out.String(), gh.calls)
	}
}

// Through the command: the offer comes after the star and badge question and
// reads the next line of the same input; --yes asks and writes nothing.
func TestInitAsksMergeDeleteAfterTheStarQuestion(t *testing.T) {
	for _, tc := range []struct {
		name  string
		args  []string
		patch int
		want  string
	}{
		{"enter twice", nil, 1, "yes"},
		{"--yes", []string{"--yes"}, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			userEngineDirs(t)
			f := newFixture(t, false)
			if err := os.WriteFile(f.projectFile(), []byte(projectYAML+"runtimes:\n  coder: claude\n  reviewer: claude\n  assistant: claude\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			in := bufio.NewReader(strings.NewReader("\n\n"))
			gh := mergeHost(false, nil)
			reviewerDir := filepath.Join(t.TempDir(), "gabo-reviewer")
			factory := func(context.Context) (*Init, error) {
				d := f.discovery("", true, nil)
				d.In = in
				return &Init{
					Reviewer:    NewReviewer(osfs.FS{}, []File{{Path: "SKILL.md", Data: []byte("reviewer")}}, ReviewerSettings{Dir: reviewerDir, ProjectDir: f.project, Version: "0.2.6"}),
					Catalog:     NewUseCase(osfs.FS{}, catalog, Settings{ProjectDir: f.project, Version: "0.2.6"}),
					Discovery:   d,
					MergeDelete: &MergeDelete{Store: osfs.FS{}, ProjectDir: f.project, Interactive: true, In: in, GH: gh},
				}, nil
			}
			var out bytes.Buffer
			cmd := NewCommand(factory)
			cmd.SetOut(&out)
			cmd.SetErr(io.Discard)
			cmd.SetArgs(tc.args)
			if err := cmd.Execute(); err != nil {
				t.Fatalf("init: %v\n%s", err, out.String())
			}
			if gh.has(patchCall) != tc.patch {
				t.Fatalf("PATCH calls = %d; want %d\n%s", gh.has(patchCall), tc.patch, out.String())
			}
			if got, _ := recorded(t, f.project); got != tc.want {
				t.Fatalf("recorded %q; want %q", got, tc.want)
			}
			if tc.patch == 1 {
				star, merge := strings.Index(out.String(), "Star "), strings.Index(out.String(), "delete-branch-on-merge")
				if star < 0 || merge <= star {
					t.Fatalf("offer not after the star question:\n%s", out.String())
				}
			}
		})
	}
}
