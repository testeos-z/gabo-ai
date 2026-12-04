// Package configshow is the `gabo config show` slice: a read-only view of the
// effective value and source layer of every class B and C key (intent 0034
// S11, TRD D31). It never writes a file and never prints a secret: the keys
// come from the key-class table, which holds no credential.
package configshow

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// Loader returns the layered config resolution. A missing config file is not
// an error: every key then reads as its default.
type Loader func(ctx context.Context) (config.Resolution, error)

// NewCommand builds the `config` command with its `show` subcommand.
func NewCommand(load Loader) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Show the effective per-user configuration",
		Long: "Show which value of each per-user key is in effect and which layer it comes from.\n\n" +
			"Layers, lowest to highest: gabo.yaml (project, committed), the global user\n" +
			"file (~/.config/gabo/config.yaml) and gabo.local.yaml (project root,\n" +
			"gitignored). Each key has one class:\n\n" +
			"  team-locked       only gabo.yaml counts; a user-layer value is ignored with a warning\n" +
			"  user-overridable  local, else the global user file, else gabo.yaml\n" +
			"  personal          local, else the global user file; never gabo.yaml\n",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "show [key]",
		Short: "Print the effective value and source layer of each key",
		Long: "Print one line per user-overridable (class B) and personal (class C) key:\n\n" +
			"  <key>\t<value>\t<source>\n\n" +
			"source is local (gabo.local.yaml), user (the global user file), project\n" +
			"(gabo.yaml) or default (no layer sets it). Values are the effective ones\n" +
			"after the team limits. Team-locked keys are not listed: gabo.yaml alone sets\n" +
			"them and a user-layer value is ignored with a team-locked warning.\n" +
			"An engine-keyed role value (models, effort and provider) prints\n" +
			"a fourth column, how it is applied: agent file (the team value written by\n" +
			"the runtime), launch (a user-layer value carried by the engine's per-launch\n" +
			"channel) or not applied: <reason>, for example no reviewer agent, set it in\n" +
			"your Pi profile, alias only, subagent-mode agent. The scalar form\n" +
			"models.<role> (and effort, provider) is deprecated shorthand for\n" +
			"models.<engine>.<role> with the role's configured engine. Without a key, only the\n" +
			"engine-keyed values that are set are listed; with such a key, its row prints\n" +
			"even when unset.\n" +
			"Nothing is written. Warnings go to stderr.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd.Context(), load, cmd.OutOrStdout(), cmd.ErrOrStderr(), args)
		},
	})
	return cmd
}

func run(ctx context.Context, load Loader, out, errOut io.Writer, args []string) error {
	res, err := load(ctx)
	if err != nil && !errors.Is(err, config.ErrNoConfig) {
		return err
	}
	settings := res.Settings
	var roleRows []config.RoleRow
	if len(args) == 0 {
		roleRows = res.RoleRows()
	}
	if len(args) == 1 {
		if kind, engine, role, ok := config.ParseRoleKey(args[0]); ok {
			settings = nil
			roleRows = []config.RoleRow{res.RoleRow(kind, engine, role)}
		}
	}
	if len(args) == 1 && roleRows == nil {
		settings = nil
		for _, s := range res.Settings {
			if s.Key == args[0] {
				settings = []config.Setting{s}
			}
		}
		if settings == nil {
			return fmt.Errorf("config show: %q is not a user-overridable or personal key", args[0])
		}
	}
	for _, w := range res.Warnings {
		fmt.Fprintln(errOut, "warning: "+w)
	}
	for _, s := range settings {
		if _, err := fmt.Fprintf(out, "%s\t%s\t%s\n", s.Key, s.Value, s.Source); err != nil {
			return err
		}
	}
	for _, rr := range roleRows {
		if _, err := fmt.Fprintf(out, "%s\t%s\t%s\t%s\n", rr.Key, rr.Value, rr.Source, rr.Channel); err != nil {
			return err
		}
	}
	return nil
}
