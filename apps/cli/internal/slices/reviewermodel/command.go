package reviewermodel

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
)

// NewCommand builds the `reviewer` group with its `model` subcommand. stdin
// and isTerminal drive the interactive pick; without a terminal the command
// needs a model argument or --list.
func NewCommand(uc *UseCase, stdin io.Reader, isTerminal func() bool) *cobra.Command {
	group := &cobra.Command{
		Use:   "reviewer",
		Short: "Manage the reviewer: model, review plan, review profiles and check scripts",
		Args:  cobra.NoArgs,
	}
	model := &cobra.Command{
		Use:   "model [provider/model]",
		Short: "Show, list or set the OpenCode model the reviewer uses",
		Long: "Show the OpenCode model the reviewer uses, list the models it can use, or set one.\n\n" +
			"With no argument on a terminal, the command lists the models, asks for a number and sets it.\n" +
			"With provider/model it sets that model; a model outside the list is refused.\n" +
			"Setting writes only the REVIEWER_OPENCODE_MODEL line of reviewer.env (mode 600), then runs\n" +
			"the opencode isolation test and prints its result. The key is never printed.\n" +
			"--list prints one model per line and changes nothing.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, _ := cmd.Flags().GetBool("list")
			switch {
			case list:
				return printList(cmd, uc, args)
			case len(args) == 1:
				return setModel(cmd, uc, args[0])
			case !isTerminal():
				return errors.New("pass a model as provider/model, or --list to print the models the reviewer can use")
			default:
				return pick(cmd, uc, stdin)
			}
		},
	}
	model.Flags().Bool("list", false, "print the models the reviewer can use, one per line, and change nothing")
	group.AddCommand(model)
	return group
}

func printList(cmd *cobra.Command, uc *UseCase, args []string) error {
	if len(args) > 0 {
		return errors.New("--list takes no model argument")
	}
	models, err := uc.List(cmd.Context())
	if err != nil {
		return err
	}
	for _, m := range models {
		fmt.Fprintln(cmd.OutOrStdout(), m)
	}
	return nil
}

func setModel(cmd *cobra.Command, uc *UseCase, model string) error {
	res, err := uc.Set(cmd.Context(), model)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "reviewer model set to %s (REVIEWER_OPENCODE_MODEL in reviewer.env)\n", res.Model)
	if text := strings.TrimSpace(res.Test.Output); text != "" {
		fmt.Fprintln(out, text)
	}
	if !res.Test.Passed {
		return fmt.Errorf("isolation test failed for %s: read the error above, then choose another model with gabo reviewer model --list", res.Model)
	}
	return nil
}

func pick(cmd *cobra.Command, uc *UseCase, stdin io.Reader) error {
	if stdin == nil {
		return errors.New("no input to read the model choice from")
	}
	ctx := cmd.Context()
	current, err := uc.Current(ctx)
	if err != nil {
		return err
	}
	models, err := uc.List(ctx)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if current == "" {
		current = "none (the OpenCode default)"
	}
	fmt.Fprintf(out, "Current model: %s\n", current)
	for i, m := range models {
		fmt.Fprintf(out, "%3d. %s\n", i+1, m)
	}
	fmt.Fprint(out, "Pick a model by number: ")
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	choice, err := ParseChoice(models, line)
	if err != nil {
		return err
	}
	return setModel(cmd, uc, choice)
}
