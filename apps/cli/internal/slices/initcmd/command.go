package initcmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// Factory builds the init run lazily, so help never touches the filesystem.
type Factory func(ctx context.Context) (*Init, error)

// NewCommand builds the `init` driving adapter. --yes counts as no answer to
// the star question (intent 0037 S11).
func NewCommand(factory Factory) *cobra.Command {
	var yes, replacePrelock, dryRun bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Install the reviewer skill and copy the gabo skill catalog into this project",
		Long: "Install the embedded gabo-reviewer skill and its scripts at user level, in\n" +
			"${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer/, never in the repository;\n" +
			"on every run it replaces a copy whose " + ReviewerStamp + " differs from the binary version, and a copy of\n" +
			"the same version whose content differs from the embedded reviewer (" + ReviewerHashFile + ").\n" +
			"Copy the embedded gabo skill catalog (without gabo-reviewer) into " + CatalogDir + "/\n" +
			"and write the catalog version to " + StampFile + "; commit both.\n" +
			"An older or missing stamp refreshes the catalog; a matching stamp changes nothing;\n" +
			"a newer stamp changes nothing and exits 1 with the upgrade command, unless init runs\n" +
			"at a terminal with CI and GABO_NO_SELF_UPDATE unset and you agree to update gabo to\n" +
			"exactly that version: the release's checksums.txt must be minisign-signed by the key\n" +
			"pinned in gabo and match the asset's SHA-256, then gabo replaces itself and reruns init.\n" +
			"On a fresh project (no stamp, no " + ConfigFile + ") it prints the setup prompt to paste\n" +
			"into your agent; it writes the prompt nowhere.\n" +
			"With a valid " + ConfigFile + ", it writes the project-level gabo integration keys of each\n" +
			"engine in runtimes, merged with the existing project config (unrelated keys kept):\n" +
			engineconfig.ClaudeSettings + ", " + engineconfig.CodexConfigPath + ", " + engineconfig.PiSettings + " and the OpenCode configs\n" +
			"named below are the only engine files it writes; it never writes user-level engine config.\n" +
			"It also writes the base credential deny list into each engine's own deny format: reads and\n" +
			"edits of .env, *.pem, *.key, secrets/, ~/.ssh and other credential paths (Claude Code\n" +
			"permissions.deny, OpenCode permissions rules, the gabo-credentials Codex profile). Pi has no\n" +
			"native deny format and reports not run. A deny list or profile the project already has is\n" +
			"its own and is kept; the Codex workspace globs reach five directory levels deep.\n" +
			"It writes the main-session key of every engine listed in runtimes.assistant (one engine\n" +
			"or a list), and removes gabo's value only from an engine that is not listed.\n" +
			"With claude listed it also sets the top-level \"agent\": \"gabo-assistant\" key of\n" +
			engineconfig.ClaudeSettings + " so Claude Code starts in the gabo assistant; another value of \"agent\" is\n" +
			"yours and kept. With claude not listed it removes that exact \"agent\" value,\n" +
			"also when claude is no longer in runtimes.\n" +
			"With opencode listed it sets \"default_agent\": \"gabo-assistant\" in the first existing of\n" +
			strings.Join(engineconfig.OpencodeConfigs[:3], ", ") + " and " + engineconfig.OpencodeConfigs[3] + ", else in a new\n" +
			engineconfig.OpencodeNewConfig + ", comments kept; another value of \"default_agent\" is yours and kept.\n" +
			"With opencode not listed it removes that exact \"default_agent\" value from each of those\n" +
			"files, also when opencode is no longer in runtimes.\n" +
			"init never writes experimental.subagent_depth and leaves an existing value as it is.\n" +
			"It also adds a gabo.local.yaml line to .gitignore when the file has none (the per-user project\n" +
			"layer is never committed); the rest of .gitignore is kept and a second run adds nothing.\n" +
			"At a terminal, init then asks one question about starring the gabo-ai repository (yes by Enter,\n" +
			"asked once); --yes, CI or piped input counts as no answer and records nothing.\n" +
			"Without a question, it opens one pull request that adds the Made with gabo-ai badge line to the\n" +
			"project README, when gabo.yaml names repo.name and repo.integration_branch, repo.name is the\n" +
			"repository this clone comes from (gh repo view) and the README has no\n" +
			"badge. Closing it refuses the badge; discoverability.badge: no in gabo.yaml turns it off; with CI\n" +
			"set nothing is opened. --yes and a run without a terminal do open it.\n" +
			"Then, when gabo.yaml names repo.name and the host's delete-branch-on-merge setting is off, it\n" +
			"offers once to turn it on (yes by Enter): only after yes does it write the setting with gh api,\n" +
			"read it back and record repo.delete_branch_on_merge; a no is recorded and nothing changes on the\n" +
			"host; --yes, CI or piped input asks nothing and writes nothing.\n" +
			"init never creates or edits " + ConfigFile + " or the user config.\n" +
			"With a valid " + ConfigFile + " it also renders the agent files of runtimes before the engine step,\n" +
			"and migrates them with " + agentslock.Path + ": a file whose bytes match its lock row is replaced; an\n" +
			"edited one is kept with a ! line; a stamped agent file with no lock row is kept with a ! line, and with\n" +
			"--replace-prelock it is copied to " + agentsbuild.BackupDir("<timestamp>") + "/ and replaced. " + backupIgnore + " is\n" +
			"added to .gitignore when a copy is made. An edited file, or a pre-lock file without the flag, is kept\n" +
			"and exits 1; a file with no lock row and no stamp is kept with a ! line and does not change the exit.\n" +
			"Before it writes, init prints three lists: the project files it regenerates, the files it keeps and\n" +
			"what needs your decision (files built before " + agentslock.Path + ", new configuration keys with a proposed\n" +
			"value). --dry-run prints them with every path, writes nothing and exits 0, also when a real run\n" +
			"would exit 1. The user-level reviewer, the badge and the questions are not in the lists.\n" +
			"The project files change all together or not at all: when a write fails, init puts every file back\n" +
			"and exits 1; a file it cannot put back is named with its copy in .gabo/backup/init-<timestamp>/.\n" +
			"The user-level reviewer and the gabo binary are not part of this.\n" +
			"A run that reached the agent step ends with the gabo status table and its exit code.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			uc, err := factory(cmd.Context())
			if err != nil {
				return err
			}
			if uc.Catalog != nil {
				uc.Catalog.SetReplacePrelock(replacePrelock)
			}
			w := cmd.OutOrStdout()
			uc.DryRun = dryRun
			uc.Show = func(lines []string) error {
				_, err := fmt.Fprintln(w, strings.Join(lines, "\n"))
				return err
			}
			out, err := uc.Run(cmd.Context())
			if len(out.Lines) > 0 {
				if _, werr := fmt.Fprintln(w, strings.Join(out.Lines, "\n")); werr != nil && err == nil {
					err = werr
				}
			}
			if out.Replaced || dryRun {
				return err
			}
			// The status table ends every run that reached the catalog step with a
			// gabo.yaml, the failed ones too, and its failure is the exit code
			// (intent 0047 S22). Questions asked before it come first.
			finish := func(err error) error {
				if err != nil && !errors.Is(err, ErrEngineFailures) {
					return err
				}
				text, failed, terr := uc.Table(cmd.Context())
				if terr != nil {
					// A config the table cannot read is already reported by the engine
					// step; the run keeps its own exit code and names the reason.
					if _, werr := fmt.Fprintf(w, "! gabo status: %v; the table is not shown\n", terr); werr != nil {
						return errors.Join(err, werr)
					}
					return err
				}
				if text != "" {
					if _, werr := fmt.Fprint(w, text); werr != nil {
						return errors.Join(err, werr)
					}
					// The table ends the output (intent 0047 S22): a failure that it
					// shows exits 1 with no line after it.
					if failed {
						return silentExit{err: ErrEngineFailures}
					}
					if errors.Is(err, ErrEngineFailures) {
						return silentExit{err: err}
					}
				}
				return err
			}
			if err != nil {
				return finish(err)
			}
			print := func(lines []string) error {
				if len(lines) == 0 {
					return nil
				}
				_, werr := fmt.Fprintln(w, strings.Join(lines, "\n"))
				return werr
			}
			// --yes counts as no answer to both questions (intent 0037 S11,
			// intent 0040 S24 (d)).
			if uc.Discovery != nil {
				uc.Discovery.Interactive = uc.Discovery.Interactive && !yes
				uc.Discovery.Out = w
				lines, derr := uc.Discovery.Run(cmd.Context())
				if werr := print(lines); derr == nil {
					derr = werr
				}
				if derr != nil {
					return finish(derr)
				}
			}
			if uc.MergeDelete != nil {
				uc.MergeDelete.Interactive = uc.MergeDelete.Interactive && !yes
				uc.MergeDelete.Out = w
				lines, merr := uc.MergeDelete.Run(cmd.Context())
				if werr := print(lines); merr == nil {
					merr = werr
				}
				return finish(merr)
			}
			return finish(nil)
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "count as no answer to the star question and the delete-branch-on-merge offer; the badge pull request still opens; it never updates gabo, as gabo update --yes does")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print what init would change, keep and leave to you, and write nothing")
	cmd.Flags().BoolVar(&replacePrelock, "replace-prelock", false, "replace agent files built before agents.lock, after copying each to "+agentsbuild.BackupDir("<timestamp>"))
	return cmd
}

// silentExit is an exit 1 whose reason the output already gave: its message is
// empty, so main prints nothing after the status table (intent 0047 S22). It
// still matches its wrapped error with errors.Is.
type silentExit struct{ err error }

func (e silentExit) Error() string { return "" }

func (e silentExit) Unwrap() error { return e.err }

func (e silentExit) ExitCode() int { return 1 }
