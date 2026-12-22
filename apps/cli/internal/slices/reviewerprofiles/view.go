package reviewerprofiles

import (
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
)

// noProfileMatch is what explain prints for a path no profile matches (S11).
const noProfileMatch = "no profile matches: the full review.checks list runs"

// Profiles reads review.profiles of the gabo.yaml of this checkout (S11): the
// profiles in effect here, not the ones of any other ref.
func (u *UseCase) Profiles() ([]config.Profile, error) {
	path, err := u.locate()
	if err != nil {
		return nil, err
	}
	src, err := u.fs.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	cfg, err := config.Parse(src)
	if err != nil {
		return nil, err
	}
	return cfg.Review.Profiles, nil
}

// listCommand prints each profile in effect with its path globs.
func listCommand(uc *UseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the review profiles in effect in this checkout",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			profiles, err := uc.Profiles()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if len(profiles) == 0 {
				fmt.Fprintln(w, "no review profiles: the full review.checks list runs")
				return nil
			}
			for _, p := range profiles {
				fmt.Fprintf(w, "%s: paths %s", p.Name, strings.Join(p.Paths, ", "))
				if len(p.Exclude) > 0 {
					fmt.Fprintf(w, " exclude %s", strings.Join(p.Exclude, ", "))
				}
				fmt.Fprintln(w)
			}
			return nil
		},
	}
}

// showCommand prints one profile in effect.
func showCommand(uc *UseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: "Show one review profile in effect in this checkout",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			profiles, err := uc.Profiles()
			if err != nil {
				return err
			}
			for _, p := range profiles {
				if p.Name == args[0] {
					writeProfile(cmd.OutOrStdout(), p)
					return nil
				}
			}
			return fmt.Errorf("profile %q is not in review.profiles", args[0])
		},
	}
}

func writeProfile(w io.Writer, p config.Profile) {
	fmt.Fprintf(w, "profile %s\n", p.Name)
	fmt.Fprintf(w, "paths: %s\n", joinOrNone(p.Paths))
	fmt.Fprintf(w, "exclude: %s\n", joinOrNone(p.Exclude))
	fmt.Fprintf(w, "rubric: %s\n", orNone(p.Rubric))
	fmt.Fprintf(w, "checks: %s\n", checksText(p))
}

func checksText(p config.Profile) string {
	if p.Full {
		return "full (every review.checks entry)"
	}
	if p.Checks == nil || len(*p.Checks) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(*p.Checks))
	for _, e := range *p.Checks {
		if e.Script != nil {
			parts = append(parts, "script "+*e.Script)
			continue
		}
		parts = append(parts, e.Command)
	}
	return strings.Join(parts, "; ")
}

// NewExplainCommand builds `gabo reviewer explain <path>`: the profiles in effect
// that match a path, with the glob that matched.
func NewExplainCommand(uc *UseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "explain <path>",
		Short: "Show which review profiles match a path and why",
		Long: "Show which review profiles in effect in this checkout match a path and the glob that\n" +
			"matched it. A path no profile matches runs the full review.checks list.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			profiles, err := uc.Profiles()
			if err != nil {
				return err
			}
			file := path.Clean(filepath.ToSlash(args[0]))
			hits, err := reviewplan.Explain(profiles, file)
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if len(hits) == 0 {
				fmt.Fprintln(w, noProfileMatch)
				return nil
			}
			for _, h := range hits {
				fmt.Fprintf(w, "%s matches profile %s (glob %s)\n", file, h.Profile, h.Glob)
			}
			return nil
		},
	}
}

func joinOrNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
