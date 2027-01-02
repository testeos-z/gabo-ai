package reviewermodel

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
)

// PlanVersion is the version field of the `reviewer plan --json` object (intent 0046 S10).
const PlanVersion = 1

// NewPlanCommand builds `reviewer plan --base <ref> --head <ref> [--pr-body <file>] [--json]`, which
// prints the review plan of a commit range and runs no check (intent 0046 S10).
func NewPlanCommand(reader reviewplan.Reader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Print the review plan of a commit range without running any check",
		Long: "Print the review plan of the range base..head: the matched profiles, the checks\n" +
			"that run, the checks skipped with their reasons, the full-list reason when the\n" +
			"plan cannot narrow, and the rubrics. The policy is gabo.yaml at the base commit.\n" +
			"--pr-body names a file with the PR body: its line \"worker profile: <profile>\" adds\n" +
			"the review type that profile declares at the base commit, and never removes one.\n" +
			"--json prints the same content as one object with a version field.\n" +
			"--intent <NNNN-slug> prints instead the scripted rows of the intent's proof.md at the\n" +
			"base commit, each with the review.checks entry or profile check that runs it, or\n" +
			"\"not configured\", and exits 1 on a pr row that no entry runs and on a row whose script is\n" +
			"missing (a close script marked new is not failing). It refuses a proof.md that gabo check\n" +
			"refuses, with each problem on a line (exit 1, also in --json), and lists the close rows of\n" +
			"an agent or the owner with the status agent: the final run reads them, not the reviewer.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(c *cobra.Command, _ []string) error {
			base, _ := c.Flags().GetString("base")
			head, _ := c.Flags().GetString("head")
			asJSON, _ := c.Flags().GetBool("json")
			if c.Flags().Changed("intent") {
				return runIntent(c, reader, base, head, asJSON)
			}
			res, err := readPlan(c, reader, base, head)
			if err != nil {
				return err
			}
			view := newPlanView(res)
			if asJSON {
				enc := json.NewEncoder(c.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(view)
			}
			writePlanText(c.OutOrStdout(), view)
			return nil
		},
	}
	cmd.Flags().String("base", "", "base ref: the policy is read at its commit")
	cmd.Flags().String("head", "", "head ref of the range")
	cmd.Flags().String("pr-body", "", "file with the PR body, read for its worker profile line")
	cmd.Flags().Bool("json", false, "print one JSON object with a version field")
	cmd.Flags().String("intent", "", "intent folder name NNNN-slug: print the scripted rows of its proof.md at the base")
	_ = cmd.MarkFlagRequired("base")
	_ = cmd.MarkFlagRequired("head")
	return cmd
}

func readPlan(c *cobra.Command, reader reviewplan.Reader, base, head string) (reviewplan.Result, error) {
	if !c.Flags().Changed("pr-body") {
		return reader.Read(base, head)
	}
	file, _ := c.Flags().GetString("pr-body")
	body, err := os.ReadFile(file)
	if err != nil {
		return reviewplan.Result{}, fmt.Errorf("read the PR body: %w", err)
	}
	return reader.ReadPR(base, head, string(body))
}

// planView is the content both the text and the JSON output print.
type planView struct {
	Version    int         `json:"version"`
	Base       string      `json:"base"`
	Head       string      `json:"head"`
	BaseCommit string      `json:"base_commit"`
	HeadCommit string      `json:"head_commit"`
	Profiles   []string    `json:"profiles"`
	Full       bool        `json:"full"`
	FullReason string      `json:"full_reason"`
	Rubrics    []string    `json:"rubrics"`
	Checks     []checkView `json:"checks"`
	Skipped    []skipView  `json:"skipped"`
	Worker     *workerView `json:"worker,omitempty"`
	// ProductQA is review.product_qa at the base commit (intent 0048 S14): the reviewer script reads it.
	ProductQA productQAView `json:"product_qa"`
}

// productQAView is review.product_qa in the plan; build is null when the key is not configured.
type productQAView struct {
	Configured bool       `json:"configured"`
	Applies    bool       `json:"applies"`
	Paths      []string   `json:"paths"`
	Exclude    []string   `json:"exclude"`
	Build      *checkView `json:"build"`
	Program    string     `json:"program"`
}

// workerView is the worker profile of the PR body; note is why it was not used.
type workerView struct {
	Profile string `json:"profile"`
	Review  string `json:"review"`
	Note    string `json:"note"`
}

type checkView struct {
	Command string `json:"command,omitempty"`
	Script  string `json:"script,omitempty"`
	Timeout *int   `json:"timeout,omitempty"`
}

type skipView struct {
	Check  string `json:"check"`
	Reason string `json:"reason"`
}

func newPlanView(res reviewplan.Result) planView {
	p := res.Plan
	v := planView{
		Version:    PlanVersion,
		Base:       res.Base,
		Head:       res.Head,
		BaseCommit: res.BaseCommit,
		HeadCommit: res.HeadCommit,
		Profiles:   nonNil(p.Profiles),
		Full:       p.Full,
		FullReason: p.FullReason,
		Rubrics:    nonNil(p.Rubrics),
		Checks:     []checkView{},
		Skipped:    []skipView{},
	}
	if res.Worker != nil {
		w := workerView(*res.Worker)
		v.Worker = &w
	}
	for _, c := range p.Checks {
		v.Checks = append(v.Checks, checkViewOf(c))
	}
	for _, s := range p.Skipped {
		v.Skipped = append(v.Skipped, skipView{Check: s.Check, Reason: s.Reason})
	}
	v.ProductQA = productQAViewOf(res.ProductQA)
	return v
}

func productQAViewOf(pq reviewplan.ProductQA) productQAView {
	v := productQAView{Configured: pq.Configured, Applies: pq.Applies, Paths: nonNil(pq.Paths), Exclude: nonNil(pq.Exclude), Program: pq.Program}
	if pq.Configured {
		b := checkViewOf(pq.Build)
		v.Build = &b
	}
	return v
}

func checkViewOf(e config.CheckEntry) checkView {
	if e.Script != nil {
		return checkView{Script: *e.Script, Timeout: e.Timeout}
	}
	return checkView{Command: e.Command}
}

func (c checkView) text() string {
	if c.Script == "" {
		return c.Command
	}
	s := "script " + c.Script
	if c.Timeout != nil {
		s += fmt.Sprintf(" (timeout %ds)", *c.Timeout)
	}
	return s
}

func writePlanText(w io.Writer, v planView) {
	fmt.Fprintf(w, "review plan %s..%s\n", v.Base, v.Head)
	fmt.Fprintf(w, "policy: gabo.yaml at %s (%s)\n", v.Base, v.BaseCommit)
	fmt.Fprintf(w, "profiles: %s\n", listOrNone(v.Profiles))
	if v.Full {
		fmt.Fprintf(w, "full review: yes (%s)\n", v.FullReason)
	} else {
		fmt.Fprintln(w, "full review: no")
	}
	fmt.Fprintf(w, "rubrics: %s\n", listOrNone(v.Rubrics))
	if v.Worker != nil && v.Worker.Note != "" {
		fmt.Fprintf(w, "worker profile: not used (%s)\n", v.Worker.Note)
	} else if v.Worker != nil {
		fmt.Fprintf(w, "worker profile: %s (%s)\n", v.Worker.Profile, v.Worker.Review)
	}
	fmt.Fprintln(w, "checks to run:")
	if len(v.Checks) == 0 {
		fmt.Fprintln(w, "  none")
	}
	for _, c := range v.Checks {
		fmt.Fprintf(w, "  %s\n", c.text())
	}
	fmt.Fprintln(w, "skipped:")
	if len(v.Skipped) == 0 {
		fmt.Fprintln(w, "  none")
	}
	for _, s := range v.Skipped {
		fmt.Fprintf(w, "  %s (%s)\n", s.Check, s.Reason)
	}
}

func listOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// runIntent prints the scripted rows of an intent's proof.md at the base (--intent).
// It returns an error, exit 1, when a row fails the plan, after printing every row.
func runIntent(c *cobra.Command, reader reviewplan.Reader, base, head string, asJSON bool) error {
	if c.Flags().Changed("pr-body") {
		return fmt.Errorf("--intent and --pr-body cannot be combined")
	}
	intent, _ := c.Flags().GetString("intent")
	res, err := reader.ReadIntent(base, head, intent)
	if err != nil && !errors.Is(err, reviewplan.ErrUnreadable) {
		return err
	}
	if asJSON {
		enc := json.NewEncoder(c.OutOrStdout())
		enc.SetIndent("", "  ")
		if err := enc.Encode(newIntentView(res)); err != nil {
			return err
		}
	} else {
		writeIntentText(c.OutOrStdout(), res)
	}
	if err != nil {
		return err
	}
	if n := res.Failing(); n > 0 {
		return fmt.Errorf("%d scripted row(s) fail the plan", n)
	}
	return nil
}

// intentView is the content both the text and the JSON output of --intent print.
type intentView struct {
	Version    int       `json:"version"`
	Intent     string    `json:"intent"`
	Base       string    `json:"base"`
	Head       string    `json:"head"`
	BaseCommit string    `json:"base_commit"`
	HeadCommit string    `json:"head_commit"`
	Rows       []rowView `json:"rows"`
	Failing    int       `json:"failing"`
	Problems   []string  `json:"problems,omitempty"`
	// ProvenNotJudged is true when the document has proven lines that this plan does not judge.
	ProvenNotJudged bool `json:"proven_not_judged"`
}

type rowView struct {
	ID      string `json:"id"`
	When    string `json:"when"`
	Kind    string `json:"kind"`
	Check   string `json:"check"`
	New     bool   `json:"new"`
	Status  string `json:"status"`
	Runs    string `json:"runs,omitempty"`
	Timeout int    `json:"timeout,omitempty"`
}

func newIntentView(res reviewplan.IntentResult) intentView {
	v := intentView{
		Version:         PlanVersion,
		Intent:          res.Intent,
		Base:            res.Base,
		Head:            res.Head,
		BaseCommit:      res.BaseCommit,
		HeadCommit:      res.HeadCommit,
		Rows:            []rowView{},
		Failing:         res.Failing(),
		Problems:        res.Problems,
		ProvenNotJudged: res.ProvenNotJudged,
	}
	for _, r := range res.Rows {
		v.Rows = append(v.Rows, rowView{ID: r.ID, When: r.When, Kind: kindWord(r), Check: r.Check, New: r.New, Status: r.Status, Runs: r.Runs, Timeout: r.Timeout})
	}
	return v
}

func kindWord(r reviewplan.IntentRow) string {
	if r.Who != "" {
		return r.Who
	}
	if r.Script {
		return "script"
	}
	return "command"
}

func writeIntentText(w io.Writer, res reviewplan.IntentResult) {
	fmt.Fprintf(w, "intent %s at %s (%s)\n", res.Intent, res.Base, res.BaseCommit)
	for _, r := range res.Rows {
		status := r.Status
		if r.Status == reviewplan.StatusRuns {
			status = "runs by " + r.Runs
		}
		fmt.Fprintf(w, "%s %s %s %s: %s\n", r.ID, r.When, kindWord(r), r.Check, status)
	}
	scripted, agent := 0, 0
	for _, r := range res.Rows {
		if r.Who == "" {
			scripted++
		} else {
			agent++
		}
	}
	fmt.Fprintf(w, "scripted rows: %d, failing: %d\n", scripted, res.Failing())
	if res.ProvenNotJudged {
		fmt.Fprintf(w, "proven: lines are not judged here: gabo check judges them\n")
	}
	if agent > 0 {
		fmt.Fprintf(w, "agent close rows: %d\n", agent)
	}
}
