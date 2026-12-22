package agentsbuild

import (
	"context"
	"fmt"
	"slices"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
)

// Factory builds the use case lazily, so help never touches the filesystem.
type Factory func(ctx context.Context) (*UseCase, error)

// NewCommand builds the `agents` command with its `build` subcommand.
func NewCommand(factory Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agents",
		Short: "Build the engines' agent files from the one agent list",
	}
	var engine string
	build := &cobra.Command{
		Use:   "build",
		Short: "Render the agent files of every engine in runtimes",
		Long: "Render the agent files of every engine in runtimes from agents.yaml, the\n" +
			"canonical prompts in .gabo/agents/ and gabo.yaml, then record them in\n" +
			agentslock.Path + ". The same inputs give the same bytes; gabo.local.yaml and\n" +
			"the user file never reach an agent file.\n\n" +
			"Each file points its agent to the canonical prompt. An engine whose\n" +
			"pointer_canary failed in the last gabo engines probe gets the prompt inline.\n" +
			"An existing agent file at a rendered path is replaced. --engine builds one\n" +
			"engine and leaves the others as they are.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			uc, err := factory(cmd.Context())
			if err != nil {
				return err
			}
			set, err := uc.Run(engine)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, n := range set.Notes {
				fmt.Fprintln(out, "! "+n)
			}
			if len(set.Files) == 0 && len(set.Removals) == 0 {
				fmt.Fprintln(out, "nothing written")
				return nil
			}
			count := map[string]int{}
			var engines []string
			for _, f := range set.Files {
				if count[f.Engine]++; count[f.Engine] == 1 {
					engines = append(engines, f.Engine)
				}
			}
			slices.Sort(engines)
			for _, e := range engines {
				fmt.Fprintf(out, "%s: %d files\n", e, count[e])
			}
			for _, p := range set.Removals {
				fmt.Fprintln(out, "removed "+p)
			}
			fmt.Fprintln(out, "wrote "+agentslock.Path)
			return nil
		},
	}
	build.Flags().StringVar(&engine, "engine", "", "build only this engine (claude, codex, opencode, pi)")
	cmd.AddCommand(build)
	return cmd
}
