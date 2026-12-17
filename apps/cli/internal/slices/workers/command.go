package workers

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
)

// Factory builds the worker run lazily, so help never touches the filesystem.
type Factory func(ctx context.Context) (*UseCase, error)

const nextRebuild = "next: the built agents of every engine are stale; run gabo-setup to rebuild them with the runtime skills (gabo check fails until then)"

// NewCommand builds the `worker` command with list, add and remove.
func NewCommand(factory Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "worker",
		Short: "List, add and remove worker profiles at setup time",
		Long: "Manage the worker profiles of the catalog agents.yaml.\n\n" +
			"  worker list           one line per profile: profile, agent id and skills, tab-separated\n" +
			"  worker add <profile>  add the row of a profile whose skill gabo-profile-<profile> is in the catalog\n" +
			"  worker remove <profile>  remove the row of a profile; refused while an open wave uses it\n\n" +
			"add and remove edit .gabo/skills/gabo-agent-templates/agents.yaml only and print the next step:\n" +
			"the built agents of every engine are rebuilt by gabo-setup with the runtime skills. The review\n" +
			"type is not declared by the spec today, so it is not listed.",
	}
	cmd.AddCommand(listCommand(factory), addCommand(factory), removeCommand(factory))
	return cmd
}

func listCommand(factory Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the worker profiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			uc, err := factory(cmd.Context())
			if err != nil {
				return err
			}
			rows, err := uc.List(cmd.Context())
			if err != nil {
				return err
			}
			for _, p := range rows {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\n", p.Profile, p.ID, joinComma(p.Skills))
			}
			return nil
		},
	}
}

func addCommand(factory Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "add <profile>",
		Short: "Add the row of a worker profile to agents.yaml",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			uc, err := factory(cmd.Context())
			if err != nil {
				return err
			}
			ch, err := uc.Add(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "added %s to agents.yaml\n%s\n", ch.ID, nextRebuild)
			return nil
		},
	}
}

func removeCommand(factory Factory) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <profile>",
		Short: "Remove the row of a worker profile from agents.yaml",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			uc, err := factory(cmd.Context())
			if err != nil {
				return err
			}
			ch, err := uc.Remove(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "removed %s from agents.yaml\n%s\n%s\n", ch.ID, ch.Note, nextRebuild)
			return nil
		},
	}
}

func joinComma(s []string) string {
	out := ""
	for i, v := range s {
		if i > 0 {
			out += ", "
		}
		out += v
	}
	return out
}
