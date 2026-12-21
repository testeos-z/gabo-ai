package reviewerprofiles

import (
	"fmt"

	"github.com/spf13/cobra"
)

// specFlags are the flags that describe a profile. Check and script entries
// keep the order: every --check first, then every --script.
type specFlags struct {
	paths, exclude, checks, scripts []string
	rubric                          string
	full                            bool
}

func (f *specFlags) bind(cmd *cobra.Command) {
	cmd.Flags().StringArrayVar(&f.paths, "paths", nil, "glob of the changed paths the profile matches (repeatable)")
	cmd.Flags().StringArrayVar(&f.exclude, "exclude", nil, "glob the profile does not match (repeatable)")
	cmd.Flags().StringVar(&f.rubric, "rubric", "", "review rubric: code, design, e2e or docs (empty clears it on edit)")
	cmd.Flags().StringArrayVar(&f.checks, "check", nil, "check command, split on whitespace like review.checks (repeatable)")
	cmd.Flags().StringArrayVar(&f.scripts, "script", nil, "check script of .gabo/review/checks with its arguments (repeatable)")
	cmd.Flags().BoolVar(&f.full, "full", false, "run every review.checks entry instead of listing checks")
}

func (f specFlags) checkList() []Check {
	out := make([]Check, 0, len(f.checks)+len(f.scripts))
	for _, c := range f.checks {
		out = append(out, Check{Command: c})
	}
	for _, s := range f.scripts {
		out = append(out, Check{Script: s})
	}
	return out
}

// NewCommand builds the `profiles` group of `gabo reviewer`.
func NewCommand(uc *UseCase) *cobra.Command {
	group := &cobra.Command{
		Use:   "profiles",
		Short: "List, show, add, edit or remove review profiles in gabo.yaml",
		Long: "List, show, add, edit or remove review.profiles in gabo.yaml. Comments and unrelated keys stay as they are;\n" +
			"a result that gabo check refuses is not written. gabo.yaml is human-only: the change reaches\n" +
			"the reviewer only after a human merges the PR.",
		Args: cobra.NoArgs,
	}
	group.AddCommand(addCommand(uc), editCommand(uc), removeCommand(uc), listCommand(uc), showCommand(uc))
	return group
}

func addCommand(uc *UseCase) *cobra.Command {
	var f specFlags
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a review profile",
		Example: "  gabo reviewer profiles add tests --paths 'tests/**' --rubric code --check 'go test ./...'\n" +
			"  gabo reviewer profiles add docs --paths 'docs/**' --full",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s := Spec{Name: args[0], Paths: f.paths, Exclude: f.exclude, Rubric: f.rubric, Full: f.full}
			if !f.full || len(f.checks)+len(f.scripts) > 0 {
				s.Checks = f.checkList()
			}
			if err := uc.Add(s); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "profile %s added to review.profiles in gabo.yaml\n", args[0])
			return nil
		},
	}
	f.bind(cmd)
	return cmd
}

func editCommand(uc *UseCase) *cobra.Command {
	var f specFlags
	cmd := &cobra.Command{
		Use:   "edit <name>",
		Short: "Change the flags given of a review profile",
		Long: "Change the flags given of a review profile; the others keep their values. --paths, --exclude\n" +
			"and --rubric replace their list or value; --check or --script replace all the checks; --full sets full.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fl := cmd.Flags()
			var p Patch
			if fl.Changed("paths") {
				p.Paths = &f.paths
			}
			if fl.Changed("exclude") {
				p.Exclude = &f.exclude
			}
			if fl.Changed("rubric") {
				p.Rubric = &f.rubric
			}
			if fl.Changed("check") || fl.Changed("script") {
				list := f.checkList()
				p.Checks = &list
			}
			if fl.Changed("full") {
				p.Full = &f.full
			}
			if err := uc.Edit(args[0], p); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "profile %s changed in review.profiles in gabo.yaml\n", args[0])
			return nil
		},
	}
	f.bind(cmd)
	return cmd
}

func removeCommand(uc *UseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a review profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := uc.Remove(args[0]); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "profile %s removed from review.profiles in gabo.yaml\n", args[0])
			return nil
		},
	}
}
