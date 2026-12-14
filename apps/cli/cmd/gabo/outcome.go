package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
)

// newOutcomeCommand is `gabo outcome`, the checks of the worker outcome object
// (intent 0040 S27 point 3, D16). validate runs the same validator the gates and
// the reviewer use: the schema under schemas/, embedded in internal/outcome.
func newOutcomeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "outcome",
		Short: "Check a worker outcome object against the S7 schema",
		Long: "Check the one JSON object a worker returns as its outcome.\n\n" +
			"The object carries the trace fields (trace_id, sources, prompt_version, model,\n" +
			"cost, author, review_status) and the methodology fields (odd, spec, contract,\n" +
			"tests, integration, checks, commits, verifier, rdd). A field the worker did not\n" +
			"produce reads \"not run: <reason>\" where the schema allows it, never as a pass.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "validate <file>",
		Short: "Validate one outcome file: exit 0 when valid, exit 1 naming each failing field",
		Long: "Validate the outcome JSON object in <file> against the S7 schema.\n\n" +
			"Exit 0 prints the file as valid. Exit 1 prints one line per failing field,\n" +
			"for example a missing or malformed odd, spec, contract or rdd field.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			b, err := os.ReadFile(args[0])
			if err != nil {
				return fmt.Errorf("read outcome: %w", err)
			}
			if err := outcome.Validate(b); err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			fmt.Fprintf(c.OutOrStdout(), "outcome valid: %s\n", args[0])
			return nil
		},
	})
	return cmd
}
