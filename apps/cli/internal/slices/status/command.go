package status

import (
	"context"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Exit codes (intent 0047 S20): 0 nothing required is missing, 1 a failure,
// 2 a usage or read error.
const (
	ExitFailed = 1
	ExitUsage  = 2
)

// ExitError carries the process exit code. A nil Err means the report was
// already printed and nothing else is said.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error { return e.Err }

// ExitCode is read by the composition root.
func (e *ExitError) ExitCode() int { return e.Code }

// Factory builds the run lazily, so help and usage errors never read the project.
type Factory func(ctx context.Context) (*UseCase, error)

// NewCommand builds the `status` driving adapter. It takes no arguments and
// one flag, --json; it writes nothing to the project.
func NewCommand(factory Factory) *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status [--json]",
		Short: "Show the state of every engine in use and of the project pieces, read-only",
		Long: "Show, read-only, the state of every engine in use and of the project pieces:\n" +
			"one row per engine with its agent files, links, settings, guard, installed\n" +
			"version and live loading, then the catalog and every problem with its next\n" +
			"step. The file results are the findings of gabo check; the loading column\n" +
			"comes only from .gabo/engines.probe.json. It uses no model and no network\n" +
			"and writes no file.\n" +
			"Exit 0 when nothing required is missing, 1 on a failure, 2 on a usage or\n" +
			"read error. --json prints the same facts as one object with a schema number.",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return &ExitError{Code: ExitUsage, Err: fmt.Errorf("gabo status takes no arguments, got %q", args)}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			uc, err := factory(ctx)
			if err != nil {
				return &ExitError{Code: ExitUsage, Err: err}
			}
			rep, err := uc.Run(ctx)
			if err != nil {
				return &ExitError{Code: ExitUsage, Err: err}
			}
			if err := write(cmd.OutOrStdout(), rep, asJSON); err != nil {
				return &ExitError{Code: ExitUsage, Err: err}
			}
			if rep.Failed() {
				return &ExitError{Code: ExitFailed}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the same facts as one JSON object with a schema number")
	return cmd
}

// write prints the report as text or as its JSON object.
func write(w io.Writer, rep Report, asJSON bool) error {
	if asJSON {
		b, err := rep.JSON()
		if err != nil {
			return err
		}
		_, err = w.Write(b)
		return err
	}
	_, err := io.WriteString(w, rep.Text())
	return err
}
