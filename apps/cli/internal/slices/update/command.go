package update

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewCommand builds the `update` driving adapter.
func NewCommand(uc *UseCase) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update gabo to the latest published release",
		Long: "Find the latest published gabo release (tag apps/cli/vX.Y.Z). When it is newer than this\n" +
			"binary, update gabo to it after you agree at a terminal: the release's checksums.txt must be\n" +
			"minisign-signed by the key pinned in gabo and match the asset's SHA-256. Then, in a gabo\n" +
			"project (one with .gabo/VERSION or the project config), run the new gabo init there. Without\n" +
			"a newer release, print that gabo is up to date and run gabo init there. It also lists your\n" +
			"other known projects with their gabo version and the command that updates each one; it never\n" +
			"writes in them. gabo init adds a project to that list, a file only you can read in\n" +
			"${XDG_STATE_HOME:-~/.local/state}/gabo/projects.json that gabo sends nowhere. A refused update\n" +
			"(no terminal, CI, GABO_NO_SELF_UPDATE or a package manager) changes nothing and exits 1.\n" +
			"--yes answers the terminal question, so the update also runs without a terminal; every other\n" +
			"check stays. It is for you and your main session: gabo blocks it in a coder session, because it\n" +
			"changes the gabo of all your projects. gabo init --yes is another flag: it means no answer to the\n" +
			"questions of init, and it never updates gabo.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if yes {
				uc.AssumeYes()
			}
			out, err := uc.Run(ctx)
			err = printLines(cmd, out.Lines, err)
			if err == nil && out.Restart {
				restart, rerr := uc.Restart(ctx, out.Replaced)
				err = printLines(cmd, restart.Lines, rerr)
			}
			return err
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "update without the terminal question; the signature and checksum checks, CI, GABO_NO_SELF_UPDATE and the package-manager refusal stay")
	return cmd
}

// printLines writes one line each and keeps the first error, the run's or a write's.
func printLines(cmd *cobra.Command, lines []string, err error) error {
	for _, line := range lines {
		if _, werr := fmt.Fprintln(cmd.OutOrStdout(), line); werr != nil && err == nil {
			err = werr
		}
	}
	return err
}
