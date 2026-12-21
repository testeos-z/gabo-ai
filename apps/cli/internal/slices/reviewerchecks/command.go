package reviewerchecks

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

// NewCommand builds the `checks` group of `gabo reviewer`.
func NewCommand(uc *UseCase) *cobra.Command {
	group := &cobra.Command{
		Use:   "checks",
		Short: "List the base check scripts and copy one into the project",
		Long: "Base check scripts are starting points shipped with gabo. `checks new` copies one into " + ChecksDir + "\n" +
			"for you to adapt. The copy counts for review only after a human merges it and a review profile\n" +
			"references it as script: <name>. A name is lower case letters, digits and dashes, starting with a\n" +
			"letter or digit (links, check-links). `checks list` prints the bases and the project's scripts.",
		Args: cobra.NoArgs,
	}
	group.AddCommand(newCommand(uc), listCommand(uc))
	return group
}

func newCommand(uc *UseCase) *cobra.Command {
	var from string
	cmd := &cobra.Command{
		Use:     "new <name>",
		Short:   "Copy a base check script into " + ChecksDir,
		Example: "  gabo reviewer checks new links --from markdown-links",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := uc.New(args[0], from); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "check script %s written to %s/%s from %s; adapt it, then reference it from a review profile as script: %s\n",
				args[0], ChecksDir, args[0], from, args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "base to copy: "+strings.Join(uc.baseNames(), ", "))
	_ = cmd.MarkFlagRequired("from")
	return cmd
}

func listCommand(uc *UseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the base check scripts and the project's check scripts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := uc.List()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "bases:")
			for _, b := range l.Bases {
				fmt.Fprintf(out, "  %s\n", b)
			}
			fmt.Fprintf(out, "project (%s):\n", ChecksDir)
			if len(l.Scripts) == 0 {
				fmt.Fprintln(out, "  (none)")
			}
			for _, s := range l.Scripts {
				fmt.Fprintf(out, "  %s\n", s)
			}
			return nil
		},
	}
}
