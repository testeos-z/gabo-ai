package reviewermodel

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
)

// PlanVersion is the version field of the `reviewer plan --json` object (intent 0046 S10).
const PlanVersion = 1

// NewPlanCommand builds `reviewer plan --base <ref> --head <ref> [--json]`, which
// prints the review plan of a commit range and runs no check (intent 0046 S10).
func NewPlanCommand(reader reviewplan.Reader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Print the review plan of a commit range without running any check",
		Long: "Print the review plan of the range base..head: the matched profiles, the checks\n" +
			"that run, the checks skipped with their reasons, the full-list reason when the\n" +
			"plan cannot narrow, and the rubrics. The policy is gabo.yaml at the base commit.\n" +
			"--json prints the same content as one object with a version field.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(c *cobra.Command, _ []string) error {
			base, _ := c.Flags().GetString("base")
			head, _ := c.Flags().GetString("head")
			asJSON, _ := c.Flags().GetBool("json")
			res, err := reader.Read(base, head)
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
	cmd.Flags().Bool("json", false, "print one JSON object with a version field")
	_ = cmd.MarkFlagRequired("base")
	_ = cmd.MarkFlagRequired("head")
	return cmd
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
	for _, c := range p.Checks {
		v.Checks = append(v.Checks, checkViewOf(c))
	}
	for _, s := range p.Skipped {
		v.Skipped = append(v.Skipped, skipView{Check: s.Check, Reason: s.Reason})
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
