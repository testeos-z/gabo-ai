package reviewermodel

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewHeadCommand builds `reviewer head <pr> <sha> [engine <engine>]`, the one
// review request of a coder (intent 0047 S11). It prints the reviewer's output
// as it ran and fails with the script's exit status when the run failed.
func NewHeadCommand(uc *HeadUseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "head <pr> <sha> [engine <engine>]",
		Short: "Review one PR head with the user-level reviewer and print its VERDICT line",
		Long: "Run the user-level gabo reviewer for the PR head <sha>, the same run a coder\n" +
			"requests after a push. The reviewer's variables, such as REVIEWER_BASE_BRANCH,\n" +
			"come from the environment. The engine form is for a session reviewer only.",
		Args:         cobra.RangeArgs(2, 4),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			req, err := ParseHead(args)
			if err != nil {
				return err
			}
			res, err := uc.Head(cmd.Context(), req)
			// The output is printed even when the run failed: a failed review
			// keeps what the reviewer said before it stopped.
			fmt.Fprint(cmd.OutOrStdout(), res.Stdout)
			fmt.Fprint(cmd.ErrOrStderr(), res.Stderr)
			if err != nil {
				return err
			}
			if res.ExitCode != 0 {
				return fmt.Errorf("reviewer exited with status %d", res.ExitCode)
			}
			return nil
		},
	}
}
