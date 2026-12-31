package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/checkrecord"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan/adapters/gitrepo"
)

// newOutcomeCommand is `gabo outcome`, the worker outcome object (intent 0040
// S27 points 2 and 3, D16). new prints the skeleton a worker fills; validate runs
// the same validator the gates and the reviewer use: the schema under schemas/,
// embedded in internal/outcome.
func newOutcomeCommand(runner kernel.Runner, version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "outcome",
		Short: "Scaffold and check a worker outcome object (S7 schema)",
		Long: "Check the one TOON object a worker returns as its outcome (0041/S1).\n\n" +
			"The object carries the trace fields (trace_id, sources, prompt_version, model,\n" +
			"cost, author, review_status) and the methodology fields (odd, spec, contract,\n" +
			"tests, integration, checks, commits, verifier, rdd). A field the worker did not\n" +
			"produce reads \"not run: <reason>\" where the schema allows it, never as a pass.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	cmd.AddCommand(newOutcomeNewCommand(runner, version))
	var specs []string
	validate := &cobra.Command{
		Use:   "validate <file>",
		Short: "Validate one outcome file: exit 0 when valid, exit 1 naming each failing field",
		Long: "Validate the outcome TOON object in <file> against the S7 schema.\n\n" +
			"Exit 0 prints the file as valid. Exit 1 prints one line per failing field,\n" +
			"for example a missing or malformed odd, spec, contract or rdd field.\n" +
			"Each --spec <S#> also requires a spec entry with that id.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			for _, id := range specs {
				if !specFlag.MatchString(id) {
					return fmt.Errorf("--spec %q: want an id such as S27", id)
				}
			}
			b, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("read outcome: %w", err)
			}
			if err := outcome.ValidateSpecs(b, specs); err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			fmt.Fprintf(c.OutOrStdout(), "outcome valid: %s\n", args[0])
			return nil
		},
	}
	validate.Flags().StringArrayVar(&specs, "spec", nil, "an S# the task links; its spec entry is required (repeatable)")
	cmd.AddCommand(validate)
	cmd.AddCommand(newOutcomeStopCommand())
	return cmd
}

// stopBlock is the exit 2 of gabo outcome stop: the session end is refused.
type stopBlock struct{ reason string }

func (b stopBlock) Error() string { return b.reason }

// ExitCode is 2, the code the Claude Code SubagentStop hook turns into a block.
func (stopBlock) ExitCode() int { return 2 }

// newOutcomeStopCommand is `gabo outcome stop`: it reads a SubagentStop hook input on
// stdin and exits 2 with the reason when a gabo coder's final report carries no valid
// outcome object; every other stop exits 0 (S27 point 4).
func newOutcomeStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Session-end check of a gabo coder's final report (reads a SubagentStop hook input on stdin)",
		Long: "Read a Claude Code SubagentStop hook input on stdin.\n\n" +
			"Exit 0 lets the stop go on: any agent but a gabo coder, or a final report with a\n" +
			"valid outcome object. A second stop after a block (stop_hook_active) goes on too,\n" +
			"with a notice on stderr when the outcome is still invalid. Exit 2 blocks the stop\n" +
			"and prints the reason: the report has no fenced toon block, the object fails the\n" +
			"same validator as gabo outcome validate, or the hook input has no\n" +
			"last_assistant_message. A crash exits 1 and is never a block.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			b, err := io.ReadAll(c.InOrStdin())
			if err != nil {
				return err
			}
			d, err := decideStop(b)
			if err != nil {
				return err
			}
			if d.Block != nil {
				return stopBlock{reason: d.Block.Error()}
			}
			if d.Notice != "" {
				fmt.Fprintln(c.ErrOrStderr(), d.Notice)
			}
			return nil
		},
	}
}

// stopDecide is the check that gabo outcome stop runs; a test replaces it to make the
// check crash.
var stopDecide = outcome.Decide

// decideStop runs the stop check. A crash inside it is an error (exit 1), never a
// block: a panic exits 2 in Go, the code the hook reads as a block.
func decideStop(input []byte) (d outcome.Decision, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("outcome stop crashed: %v", r)
		}
	}()
	return stopDecide(input), nil
}

var specFlag = regexp.MustCompile(`^S[1-9][0-9]*$`)

var issueNumber = regexp.MustCompile(`^[1-9][0-9]*$`)

// caseID is the id of an eval case such as eval-002 (0041/S6): an eval case has no issue number.
var caseID = regexp.MustCompile(`^[a-z][a-z0-9-]*-[0-9]+$`)

// errNoTaskIssue is the read of an eval case's task issue: an eval case has none.
var errNoTaskIssue = errors.New("an eval case has no task issue")

// noTaskIssue is the issue reader of an eval case, so contract reads not run: no task issue.
type noTaskIssue struct{}

func (noTaskIssue) Issue(string) (string, string, error) { return "", "", errNoTaskIssue }

// newOutcomeNewCommand is `gabo outcome new --task <issue>`: it prints the
// outcome skeleton with every required field, the slots the model writes empty
// and what a script knows prefilled (S27 point 2).
func newOutcomeNewCommand(runner kernel.Runner, version string) *cobra.Command {
	var task, base, engine string
	cmd := &cobra.Command{
		Use:   "new --task <issue|case id>",
		Short: "Print the outcome skeleton of one task: fill the empty slots, then run validate",
		Long: "Print the outcome TOON object of one task with every required field.\n\n" +
			"Prefilled: trace_id (new per run), author and model (the engine of --engine or GABO_ENGINE and its models.<engine>.coder: the value when applied, else default), prompt_version (the project's gabo-coder skill), cost and sources (unknown and not run: no run record, as no engine report or run record is read here), review_status (not run), task (the T# of the issue title), one spec slot per S# the task\n" +
			"issue links (its \"Spec refs:\" line when it has one), commits (git log\n" +
			"<base>..HEAD) and checks: the checks of the review plan of base..HEAD (the plan of\n" +
			"gabo reviewer plan), each with its output and exit code; each other review.checks\n" +
			"command reads \"not run: <reason>\" with exit -1. An uncommitted change, a base that\n" +
			"cannot be read or no matched profile runs every review.checks command; a script check\n" +
			"runs from its copy at the base commit. A check that a passed run proved on this commit within\n" +
			"24 hours, with the same identity, is reused: its entry reads reused with who ran it, the commit\n" +
			"and the time. The record is in the user's state folder, never in the repository. When the task issue cannot be\n" +
			"read, contract reads \"not run: no task issue\". Every other slot is empty:\n" +
			"the worker fills it, then runs `gabo outcome validate <file>`; an unfilled\n" +
			"skeleton fails validation.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			isIssue := issueNumber.MatchString(task)
			if !isIssue && !caseID.MatchString(task) {
				return fmt.Errorf("--task %q: want an issue number such as 1247 or an eval case id such as eval-002", task)
			}
			ctx := c.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			wd, err := os.Getwd()
			if err != nil {
				return err
			}
			root := config.ProjectRoot(ctx, runner, wd)
			res, err := config.LoadLayers(osfs.FS{}, []config.Layer{
				{Name: config.LayerProject, Path: path.Join(root, config.ProjectFile)},
				{Name: config.LayerLocal, Path: path.Join(root, config.LocalFile)},
			})
			if err != nil {
				return err
			}
			cfg := res.Config
			facts, err := runFacts(res, root, engine)
			if err != nil {
				return err
			}
			gh := ghIssue{runner: runner, ctx: ctx, dir: root, repo: cfg.Repo.Name, warn: c.ErrOrStderr()}
			ports := outcome.Ports{
				Issues:  gh,
				Commits: gitCommits{runner: runner, ctx: ctx, dir: root},
			}
			run := outcome.RunOf(facts)
			if !isIssue {
				ports.Issues = noTaskIssue{}
				run.Task = task
			}
			if base == "" {
				if !isIssue {
					return fmt.Errorf("--task %s: an eval case has no parent intent: name its branch with --base origin/<intent-branch>", task)
				}
				slug, err := gh.Intent(task)
				if err != nil {
					return fmt.Errorf("--task %s: the intent branch is not read (pass --base to name it): %w", task, err)
				}
				base = "origin/" + slug
			}
			entries, baseCommit, err := planEntries(ctx, runner, root, cfg, base, c.ErrOrStderr())
			if err != nil {
				return err
			}
			ports.Checks = checkRun{
				runner: runner, ctx: ctx, dir: root, base: baseCommit, proofs: proofsOf(),
				source: func() outcome.Source { return reuseSource(ctx, runner, root, cfg, version) },
			}
			b, err := outcome.GatherPlanned(task, ports, base, entries, run)
			if err != nil {
				return err
			}
			_, err = c.OutOrStdout().Write(b)
			return err
		},
	}
	cmd.Flags().StringVar(&task, "task", "", "task issue number, or an eval case id such as eval-002 (required)")
	cmd.Flags().StringVar(&base, "base", "", "base of the commit range: the intent branch of the task's parent intent (default, read through gh); required for an eval case")
	cmd.Flags().StringVar(&engine, "engine", "", "engine of the run (default GABO_ENGINE)")
	_ = cmd.MarkFlagRequired("task")
	return cmd
}

// ghIssue reads the task issue through gh.
// A read that fails is named on warn, so the worker sees why contract reads
// "not run: no task issue".
type ghIssue struct {
	runner    kernel.Runner
	ctx       context.Context
	dir, repo string
	warn      io.Writer
}

func (g ghIssue) Issue(number string) (string, string, error) {
	title, body, err := g.read(number)
	if err != nil && g.warn != nil {
		fmt.Fprintf(g.warn, "gabo outcome new: task issue #%s not read: %v\n", number, err)
	}
	return title, body, err
}

func (g ghIssue) read(number string) (string, string, error) {
	args := []string{"issue", "view", number, "--json", "title,body"}
	if g.repo != "" {
		args = append(args, "-R", g.repo)
	}
	r, err := g.runner.Run(g.ctx, kernel.Command{Name: "gh", Args: args, Dir: g.dir})
	if err != nil {
		return "", "", err
	}
	if r.ExitCode != 0 {
		return "", "", fmt.Errorf("gh issue view exited %d: %s", r.ExitCode, strings.TrimSpace(string(r.Stderr)))
	}
	var v struct{ Title, Body string }
	if err := json.Unmarshal(r.Stdout, &v); err != nil {
		return "", "", fmt.Errorf("gh issue view: %w", err)
	}
	return v.Title, v.Body, nil
}

// intentFolder finds the intent folder an intent issue links, e.g. docs/product/intents/0041-<slug>/.
var intentFolder = regexp.MustCompile(`docs/product/intents/([0-9]{4}-[a-z0-9-]+)/`)

// Intent reads the parent intent issue of a task through gh and returns its intent folder
// name, which is the intent branch (0041/D9). A failed read or a parent without a folder is an error.
func (g ghIssue) Intent(number string) (string, error) {
	repo := g.repo
	if repo == "" {
		repo = "{owner}/{repo}"
	}
	args := []string{"api", "repos/" + repo + "/issues/" + number + "/parent", "--jq", "{number,title,body}"}
	r, err := g.runner.Run(g.ctx, kernel.Command{Name: "gh", Args: args, Dir: g.dir})
	if err != nil {
		return "", fmt.Errorf("parent of #%s: %w", number, err)
	}
	if r.ExitCode != 0 {
		return "", fmt.Errorf("parent of #%s: gh api exited %d: %s", number, r.ExitCode, strings.TrimSpace(string(r.Stderr)))
	}
	var v struct {
		Number int
		Title  string
		Body   string
	}
	if err := json.Unmarshal(r.Stdout, &v); err != nil {
		return "", fmt.Errorf("parent of #%s: %w", number, err)
	}
	m := intentFolder.FindStringSubmatch(v.Body)
	if m == nil {
		return "", fmt.Errorf("parent of #%s (#%d %q) links no docs/product/intents folder", number, v.Number, v.Title)
	}
	return m[1], nil
}

// gitCommits lists base..HEAD oldest first, one "<sha> US <subject>" line each.
type gitCommits struct {
	runner kernel.Runner
	ctx    context.Context
	dir    string
}

func (g gitCommits) Commits(base string) ([]outcome.Commit, error) {
	if strings.HasPrefix(base, "-") {
		return nil, fmt.Errorf("base %q looks like an option", base)
	}
	r, err := g.runner.Run(g.ctx, kernel.Command{Name: "git", Args: []string{"log", "--reverse", "--format=%H%x1f%s", base + "..HEAD", "--"}, Dir: g.dir})
	if err != nil {
		return nil, err
	}
	if r.ExitCode != 0 {
		return nil, fmt.Errorf("exited %d: %s", r.ExitCode, strings.TrimSpace(string(r.Stderr)))
	}
	var out []outcome.Commit
	for _, line := range strings.Split(strings.TrimRight(string(r.Stdout), "\n"), "\n") {
		sha, msg, ok := strings.Cut(line, "\x1f")
		if !ok {
			continue
		}
		out = append(out, outcome.Commit{SHA: sha, Message: msg})
	}
	return out, nil
}

// maxCheckLines and maxCheckBytes bound the output one check keeps in the outcome:
// its last lines, and at most maxCheckBytes bytes. Early output (a printed secret,
// a long dump) is dropped. The bound limits the size of what is kept; it is not a
// redaction: a secret in the kept lines is still kept, so review.checks commands
// must not print secrets.
const (
	maxCheckLines = 20
	maxCheckBytes = 2048
)

// boundCheckOutput keeps the tail of one check's output within the bounds above.
func boundCheckOutput(b []byte) string {
	lines := strings.SplitAfter(string(b), "\n")
	if last := lines[len(lines)-1]; last == "" {
		lines = lines[:len(lines)-1]
	}
	truncated := false
	if len(lines) > maxCheckLines {
		lines = lines[len(lines)-maxCheckLines:]
		truncated = true
	}
	s := strings.Join(lines, "")
	if len(s) > maxCheckBytes {
		s = s[len(s)-maxCheckBytes:]
		for s != "" && !utf8.RuneStart(s[0]) {
			s = s[1:]
		}
		truncated = true
	}
	if truncated {
		return "[output truncated: last lines only]\n" + s
	}
	return s
}

// checkRun runs one check entry: a command split on whitespace, as the reviewer does, or a script
// from its copy at the base commit. A check that a passed run proved on this commit is reused, and
// a check that runs is kept for the next report (intent 0049 S14).
type checkRun struct {
	runner kernel.Runner
	ctx    context.Context
	dir    string
	base   string                // the base commit the script checks are copied from; "" when unreadable
	proofs outcome.Proofs        // the record of passed checks; nil keeps and reuses nothing
	source func() outcome.Source // reads the state a result is keyed by, fresh for each check
}

func (g checkRun) Run(e outcome.Entry) (outcome.Check, error) {
	var script []byte
	if e.Script {
		b, err := g.scriptSource(e)
		if err != nil {
			return outcome.Check{}, err
		}
		script = b
	}
	before := g.state()
	reuse := outcome.Reuser{Proofs: g.proofs, Source: before}
	if ch, ok := reuse.Lookup(e, script); ok {
		return ch, nil
	}
	start := time.Now()
	ch, err := g.execute(e, script, reuse)
	if err != nil {
		return outcome.Check{}, err
	}
	// Kept only when the commit and tree stayed the same and clean while the check ran (a check that
	// edits a tracked file changes what the next checks see). A record that cannot be written changes
	// nothing in the report: the check still ran.
	if g.state().Same(before) {
		_ = reuse.Record(e, script, ch, int(time.Since(start).Seconds()))
	}
	return ch, nil
}

// state reads the state a result is keyed by; a checkRun without a source keys no result.
func (g checkRun) state() outcome.Source {
	if g.source == nil {
		return outcome.Source{}
	}
	return g.source()
}

// execute runs one check entry: a command, or a script from the bytes of its base copy.
func (g checkRun) execute(e outcome.Entry, script []byte, reuse outcome.Reuser) (outcome.Check, error) {
	if e.Script {
		return g.runScript(e, script, reuse)
	}
	f := strings.Fields(e.Command)
	if len(f) == 0 {
		return outcome.Check{}, errors.New("empty check command")
	}
	r, err := g.runner.Run(g.ctx, kernel.Command{Name: f[0], Args: f[1:], Dir: g.dir})
	if err != nil {
		return outcome.Check{}, err
	}
	return outcome.Check{Command: e.Command, Exit: r.ExitCode, Output: keptOutput(r, reuse)}, nil
}

// keptOutput is the output of a check as the outcome keeps it: redacted first, then bounded.
func keptOutput(r kernel.Result, reuse outcome.Reuser) string {
	return boundCheckOutput([]byte(reuse.Redact(string(combined(r)))))
}

// scriptSource reads a script check's file from the base commit: the head copy never runs, and
// the base file must be an executable blob there, as the reviewer requires (intent 0046 S9).
func (g checkRun) scriptSource(e outcome.Entry) ([]byte, error) {
	f := strings.Fields(strings.TrimPrefix(e.Command, "script "))
	if len(f) == 0 || !config.ValidScriptName(f[0]) {
		return nil, fmt.Errorf("script check %q: the name must be lower case letters, digits and dashes", e.Command)
	}
	if g.base == "" {
		return nil, errors.New("the base commit is unreadable, so the script has no base copy")
	}
	return g.baseBlob(f[0])
}

// runScript runs a script check from its base copy, written to a scratch file for the run.
func (g checkRun) runScript(e outcome.Entry, script []byte, reuse outcome.Reuser) (outcome.Check, error) {
	f := strings.Fields(strings.TrimPrefix(e.Command, "script "))
	dir, err := os.MkdirTemp("", "gabo-check-")
	if err != nil {
		return outcome.Check{}, err
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, f[0])
	if err := os.WriteFile(bin, script, 0o700); err != nil {
		return outcome.Check{}, err
	}
	limit := scriptLimit(e)
	ctx, cancel := context.WithTimeout(g.ctx, time.Duration(limit)*time.Second)
	defer cancel()
	r, exited, err := runScript(ctx, bin, f[1:], g.dir)
	if !exited && ctx.Err() == context.DeadlineExceeded {
		return outcome.Check{Command: e.Command, Exit: -1, Output: fmt.Sprintf("timed out after %ds", limit)}, nil
	}
	if err != nil {
		return outcome.Check{}, err
	}
	return outcome.Check{Command: e.Command, Exit: r.ExitCode, Output: keptOutput(r, reuse)}, nil
}

// baseBlob returns the bytes of .gabo/review/checks/<name> at the base commit, which must be an
// executable file there.
func (g checkRun) baseBlob(name string) ([]byte, error) {
	ls, err := g.runner.Run(g.ctx, kernel.Command{Name: "git", Args: []string{"ls-tree", g.base, "--", ".gabo/review/checks/" + name}, Dir: g.dir})
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(string(ls.Stdout))
	if ls.ExitCode != 0 || len(fields) < 3 || fields[0] != "100755" || fields[1] != "blob" {
		return nil, fmt.Errorf("script %s is not an executable file at the base commit", name)
	}
	blob, err := g.runner.Run(g.ctx, kernel.Command{Name: "git", Args: []string{"cat-file", "blob", fields[2]}, Dir: g.dir})
	if err != nil {
		return nil, err
	}
	if blob.ExitCode != 0 {
		return nil, fmt.Errorf("script %s: git cat-file exited %d", name, blob.ExitCode)
	}
	return blob.Stdout, nil
}

// proofsOf is the record of the checks in the user's state folder; without one (no HOME), nothing is reused.
func proofsOf() outcome.Proofs {
	store, err := checkrecord.Default(os.Getenv)
	if err != nil {
		return nil
	}
	return store
}

// reuseSource reads the state a check result is keyed by (intent 0049 S14): HEAD and its tree,
// whether nothing is uncommitted, the gabo version, and the review.check_env names that are set
// with their values.
func reuseSource(ctx context.Context, runner kernel.Runner, root string, cfg config.Config, version string) outcome.Source {
	src := outcome.Source{Version: version, Machine: checkrecord.Machine()}
	if r, err := runner.Run(ctx, kernel.Command{Name: "git", Args: []string{"rev-parse", "HEAD", "HEAD^{tree}"}, Dir: root}); err == nil && r.ExitCode == 0 {
		if f := strings.Fields(string(r.Stdout)); len(f) == 2 {
			src.Commit, src.Tree = f[0], f[1]
		}
	}
	dirty, err := uncommitted(ctx, runner, root)
	src.Clean = err == nil && !dirty
	src.Env = checkrecord.SetNames(cfg.Review.CheckEnv, os.Getenv)
	for _, n := range src.Env {
		src.Secrets = append(src.Secrets, os.Getenv(n))
	}
	return src
}

// runScript runs a script check with os/exec, as piProbe does: WaitDelay bounds the wait for its
// output, so a child that keeps stdout or stderr open cannot hold gabo after the script ends. The
// bool reports that the script ended by itself (its exit code is its own), not killed by a limit.
func runScript(ctx context.Context, bin string, args []string, dir string) (kernel.Result, bool, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	res := kernel.Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if st := cmd.ProcessState; st != nil {
		res.ExitCode = st.ExitCode()
		return res, st.Exited(), nil
	}
	return res, false, err
}

// defaultScriptLimit is the reviewer's CHECK_TIMEOUT default in seconds: a script check with no
// timeout still has a limit, so gabo never waits on it forever (intent 0046 S9).
const defaultScriptLimit = 1800

// scriptLimit is the limit of a script check in seconds: its timeout, else the default.
func scriptLimit(e outcome.Entry) int {
	if e.Timeout > 0 {
		return e.Timeout
	}
	return defaultScriptLimit
}

// combined is the stdout of a command with its stderr after it.
func combined(r kernel.Result) []byte {
	out := r.Stdout
	if len(r.Stderr) > 0 {
		out = append(bytes.Clone(out), r.Stderr...)
	}
	return out
}

// planEntries are the checks of the final report (intent 0049 S14): the review plan of base..HEAD
// (the plan of gabo reviewer plan) runs its checks, and each other review.checks command reads not
// run with the plan's reason. An uncommitted change, a base the plan cannot read or a project with
// no matched profile runs the full list, as the reviewer does. It returns the base commit the
// script checks are copied from, "" when the base cannot be read.
func planEntries(ctx context.Context, runner kernel.Runner, root string, cfg config.Config, base string, warn io.Writer) ([]outcome.Entry, string, error) {
	repo := gitrepo.Git{Runner: runner, Dir: root}
	baseCommit, _ := repo.Commit(base)
	var reason string
	dirty, err := uncommitted(ctx, runner, root)
	switch {
	case err != nil:
		reason = err.Error()
	case dirty:
		reason = "uncommitted change"
	default:
		res, rerr := reviewplan.Reader{Repo: repo}.Read(base, "HEAD")
		if rerr == nil {
			return entriesOf(cfg, res.Plan), baseCommit, nil
		}
		reason = rerr.Error()
	}
	fmt.Fprintf(warn, "gabo outcome new: review plan: full list: %s\n", oneLine(reason))
	plan, err := reviewplan.Build(reviewplan.Input{Checks: cfg.Review.Checks, Profiles: cfg.Review.Profiles})
	if err != nil {
		return nil, baseCommit, err
	}
	// Fail closed: with no changed path to match, every profile's checks join the full list.
	for _, p := range cfg.Review.Profiles {
		if p.Checks != nil {
			plan.Checks = append(plan.Checks, *p.Checks...)
		}
	}
	return entriesOf(cfg, plan), baseCommit, nil
}

// entriesOf lists the review.checks commands in their order, each run or not run with the plan's
// reason, then the plan's own checks that review.checks does not list (profile and script checks).
func entriesOf(cfg config.Config, plan reviewplan.Plan) []outcome.Entry {
	skipped := map[string]string{}
	for _, s := range plan.Skipped {
		skipped[checkWords(s.Check)] = s.Reason
	}
	listed := map[string]bool{}
	var out []outcome.Entry
	for _, c := range cfg.Review.Checks {
		listed[checkWords(c)] = true
		out = append(out, outcome.Entry{Command: c, NotRun: skipped[checkWords(c)]})
	}
	for _, e := range plan.Checks {
		key, display := checkWords(e.Command), e.Command
		if e.Script != nil {
			key, display = "script "+checkWords(*e.Script), "script "+*e.Script
		}
		if listed[key] {
			continue
		}
		listed[key] = true
		entry := outcome.Entry{Command: display, Script: e.Script != nil}
		if e.Timeout != nil {
			entry.Timeout = *e.Timeout
		}
		out = append(out, entry)
	}
	return out
}

// checkWords is a check's words joined by one space, so the same command with other spacing is one check.
func checkWords(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// uncommitted reports whether the worktree holds a change that is not committed (ignored files do not count).
func uncommitted(ctx context.Context, runner kernel.Runner, root string) (bool, error) {
	r, err := runner.Run(ctx, kernel.Command{Name: "git", Args: []string{"status", "--porcelain"}, Dir: root})
	if err != nil {
		return false, err
	}
	if r.ExitCode != 0 {
		return false, fmt.Errorf("git status exited %d: %s", r.ExitCode, strings.TrimSpace(string(r.Stderr)))
	}
	return len(bytes.TrimSpace(r.Stdout)) > 0, nil
}

// oneLine is s with its runs of white space joined by one space, for one-line messages.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
