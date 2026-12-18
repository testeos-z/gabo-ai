package update

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewCommand builds the `update` driving adapter.
func NewCommand(uc *UseCase) *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Update gabo to the latest published release",
		Long: "Find the latest published gabo release (tag apps/cli/vX.Y.Z). When it is newer than this\n" +
			"binary, update gabo to it after you agree at a terminal: the release's checksums.txt must be\n" +
			"minisign-signed by the key pinned in gabo and match the asset's SHA-256. Then run gabo init in\n" +
			"each project. Otherwise print that gabo is up to date and change nothing. GABO_NO_SELF_UPDATE\n" +
			"and CI skip the update, as they do for gabo init.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out, err := uc.Run(cmd.Context())
			for _, line := range out.Lines {
				if _, werr := fmt.Fprintln(cmd.OutOrStdout(), line); werr != nil && err == nil {
					err = werr
				}
			}
			return err
		},
	}
}
