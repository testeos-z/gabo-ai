package check

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// Exit codes (TRD 9.4): 0 nothing failed, 1 a check failed, 2 a usage or
// read error.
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

// preWriteFlag is the hook mode flag (intent 0001 S11).
const preWriteFlag = "pre-write"

// preCommandFlag is the shell hook mode flag (intent 0028 S2).
const preCommandFlag = "pre-command"

// sessionStartFlag prints the version notice of a session start (intent 0047 S31).
const sessionStartFlag = "session-start"

// NewCommand builds the `check` driving adapter. Without a hook mode it takes
// no arguments and no flags; --pre-write takes the paths of the pending
// writes, and --pre-command takes no arguments and reads a shell call on stdin.
func NewCommand(factory Factory) *cobra.Command {
	var preWrite, preCommand bool
	cmd := &cobra.Command{
		Use:   "check [--pre-write [<path>...] | --pre-command | --session-start]",
		Short: "Validate the config, the agents, slot coverage and the catalog version, read-only",
		Long: "Validate the project read-only, engine-neutral except for the keys below (PRD R33):\n" +
			"  - the global user file and gabo.yaml, each layer and the merged result,\n" +
			"    against the embedded JSON Schemas;\n" +
			"  - no config left under its name from before the gabo-ai rename (a project\n" +
			"    gbai.yaml, or a global gbai config dir holding config.yaml or\n" +
			"    reviewer.env): it fails with the rename to make and is never read;\n" +
			"  - every agent of the neutral agent spec (" + CatalogDir + "/) in the agent\n" +
			"    directory each runtime skill declares (metadata.agent_dir);\n" +
			"  - each agent's gabo-version line, a version x.y.z, against " + StampFile + "; a\n" +
			"    missing line fails, and without a valid stamp the versions are reported\n" +
			"    as not compared, never skipped;\n" +
			"  - each catalog skill copy under " + CatalogDir + "/ whose content differs from the\n" +
			"    embedded catalog, or that is missing, is a warning naming the skill and\n" +
			"    \"run gabo init\"; it is checked only when the stamp equals the CLI version\n" +
			"    and never fails the check;\n" +
			"  - for a runtime skill declaring metadata.agent_skills, each agent file lists\n" +
			"    exactly the skills of its spec agent plus the fixed-name links its template\n" +
			"    names, each once (or the slot adapter's own name for such a link);\n" +
			"    a skill listed more than once fails with \"listed twice\";\n" +
			"    a full-tier runtime skill without it fails, a flexible-tier one warns;\n" +
			"  - for a runtime skill declaring metadata.agent_name, each agent file's\n" +
			"    declared name equals its spec id, and a file that declares no name fails\n" +
			"    with \"declares no name\", the main-session agent file gabo-assistant\n" +
			"    included;\n" +
			"  - each agent file's filled gabo-engine line names the engine of the agent\n" +
			"    directory it is in (a file with no engine line passes);\n" +
			"  - for a runtime skill declaring metadata.agent_tools and\n" +
			"    metadata.agent_tool_requirements, each built agent file lists every tool its\n" +
			"    spec capabilities require (a required mem_<x> is also met by\n" +
			"    mcp__<server>__mem_<x> or mcp__<server>__*);\n" +
			"  - for a runtime skill declaring metadata.agent_tools_unavailable, no built\n" +
			"    agent file lists a tool a subagent never has (a trailing * matches a\n" +
			"    prefix; only gabo-runtime-pi declares it, subagent_*);\n" +
			"  - for a runtime skill declaring metadata.skill_dir, a link <skill_dir>/<name>\n" +
			"    to " + CatalogDir + "/<name> for each skill a spec agent lists, and a link\n" +
			"    <skill_dir>/gabo-<slot> to each slot adapter that is a skill folder;\n" +
			"  - no agent file left by an older build for an agent the spec no longer lists\n" +
			"    (gabo-cycle, gabo-reviewer): a file with a gabo-version line fails as\n" +
			"    \"<file>: agent <id> is no longer in the agent spec\" and names asking your\n" +
			"    agent to rebuild the agents; a file without that line is yours; a catalog\n" +
			"    copy that still lists the agent is not checked for it;\n" +
			"  - no gabo-reviewer in the project: no <skill_dir>/gabo-reviewer entry and no\n" +
			"    agent file listing it among its skills;\n" +
			"  - for a runtime skill declaring metadata.former_skill_dir, no gabo-* link left\n" +
			"    there that points into " + CatalogDir + "/ or to a slot adapter folder;\n" +
			"  - for the reviewer runtime's metadata.reviewer_link, a user-level link to\n" +
			"    ${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer holding\n" +
			"    scripts/reviewer.sh (not checked with CI set);\n" +
			"  - for each of claude, codex and pi a role runs on, the keys gabo init writes:\n" +
			"    .claude/settings.json extraKnownMarketplaces.\"gabo-ai\" and\n" +
			"    enabledPlugins.\"gabo@gabo-ai\", the .codex/config.toml tables\n" +
			"    [marketplaces.gabo-ai] and [plugins.\"gabo@gabo-ai\"], and a .pi/settings.json\n" +
			"    packages entry for npm:@gabo-ai/pi (any version); a key set to another\n" +
			"    value passes, and other engines' files are never read;\n" +
			"  - the main-session entry of every engine listed in runtimes.assistant, from\n" +
			"    each runtime skill's metadata.main_session: each listed engine's\n" +
			"    link of every main-session skill (gabo-assistant, gabo-cycle and\n" +
			"    gabo-wave-report) and its agent file plus key, or exactly one scoped\n" +
			"    block; no entry of a full-tier engine that is not listed, named as \"<file>:\n" +
			"    gabo assistant entry for <engine>, but runtimes.assistant is <the listed\n" +
			"    engines, joined with \", \">\"\n" +
			"    (a full-tier runtime skill without it fails, a flexible-tier one warns).\n" +
			"    For a full-tier engine the key is gabo init's: a missing key names \"run gabo\n" +
			"    init (it merges \"<key>\": \"gabo-assistant\" into <file>)\", a key holding\n" +
			"    another value fails as \"<file>: <key> is \"<value>\", not \"gabo-assistant\"\"\n" +
			"    and names \"change <key> to \"gabo-assistant\" in <file>, or remove it and run\n" +
			"    gabo init\", and another engine's key names \"run gabo init (it removes\n" +
			"    \"<key>\": \"gabo-assistant\" from <file>)\"; every other piece, and a\n" +
			"    flexible-tier engine's key, names asking your agent to rebuild the agents;\n" +
			"    a file gabo init refuses names \"fix <file> (<its reason>)\", and a key gabo\n" +
			"    init would leave as it is names setting or removing it by hand;\n" +
			"  - every slots.<name>.adapter file against its contract skill (" + CatalogDir + "/):\n" +
			"    a ### <operation> heading under ## Operations for each operation;\n" +
			"  - " + StampFile + " against the CLI version: older warns, missing or newer fails.\n" +
			"  - each " + IntentsDir + "/<NNNN-slug>/ folder: its name, intent.md, an accepted\n" +
			"    spec.md before any plan.md, and the plan's task ids and dependency graph.\n" +
			"  - " + DesignFile + " when present: its 15 sections, the rule-table columns,\n" +
			"    the RFC 2119 level, MUST verification, the exceptions and the changelog.\n" +
			"With GABO_UPGRADE_PR=1 only the config is validated.\n" +
			"It writes nothing and never updates itself.\n" +
			"Exit 0 when nothing fails, 1 on any failure, 2 on a usage or read error.\n" +
			"\n" +
			"Hook mode, gabo check --pre-write <path>..., judges pending writes before\n" +
			"they happen, for the engines' pre-write hooks. Every argument after\n" +
			"--pre-write is a path, relative to the working directory or absolute inside\n" +
			"the project root (the git top level). Writing " + IntentsDir + "/<NNNN-slug>/plan.md\n" +
			"is blocked while that folder's spec.md is missing, unreadable or has no filled\n" +
			"Acceptance row, and while the plan is new and its folder has no proof.md; any other\n" +
			"path, or one outside the root, passes. It reads\n" +
			"nothing else and writes nothing. Exit 0 with no output when every write\n" +
			"passes, 1 with one \"✗ <path>: <reason>\" line per blocked path (every path\n" +
			"when the project cannot be read), 2 on a usage error.\n" +
			"With no path, gabo check --pre-write < tool-call.json reads the engine hook's\n" +
			"tool-call JSON from stdin and judges the paths it would write: Claude Code's\n" +
			"tool_input.file_path, or the \"*** Add File:\", \"*** Update File:\" and\n" +
			"\"*** Move to:\" headers of a Codex apply_patch in tool_input.command. A patch\n" +
			"that writes no file passes; empty stdin or stdin that is not such a JSON\n" +
			"object exits 2 with one usage line.\n" +
			"A write by a coder session (the call has an agent_id, or the engine gives none, or\n" +
			"the engine is OpenCode or Pi and GABO_SESSION is not main)\n" +
			"to gabo.yaml, to .gabo/review/ or to a path under review.human_only_paths is\n" +
			"judged by the\n" +
			"human_only_paths lock: at block it exits 1 with one \"✗ human_only_paths: <rule>\"\n" +
			"line and its \"next:\" line (the route a coder reads: a human edits this path, or the\n" +
			"owner's main session of Claude Code, Codex, OpenCode or Pi does); at ask it exits 3; at warn\n" +
			"it records and passes; off passes. A gabo.yaml that cannot be read blocks such\n" +
			"a write. A coder write to an existing test file (*_test.go, *.test.*, *_test.*,\n" +
			"or a path under test/ or tests/) that the merge base with origin/<integration_branch>\n" +
			"tracks is judged by the test_files lock: at warn it records one warned line and\n" +
			"passes, off records nothing; it never blocks. The stage gate above still applies to every write.\n" +
			"Stdin holding a JSON object with the key gabo_facts is an engine extension's\n" +
			"session facts (intent 0003): {\"gabo_facts\": 1, \"event\": \"session_start\" or\n" +
			"\"tool_call\", \"engine\": \"pi\", \"tools\": [<registered tool names>],\n" +
			"\"package_version\": \"x.y.z\", \"target_paths\": [<paths>, tool_call only]}.\n" +
			"While no tool is subagent_run, session_start warns with the subagent refusal\n" +
			"and a tool_call writing under .pi/agents/ is blocked with it. session_start\n" +
			"also adds one info notification when package_version differs from the\n" +
			"project's " + StampFile + " (none when it is missing), and a tool_call is\n" +
			"blocked by the stage gate above with its \"✗\" lines, after the refusal,\n" +
			"one reason per line. It prints one JSON object, {\"notify\": [{\"level\":\n" +
			"\"warning\" or \"info\", \"text\": ...}], \"block\": null or {\"reason\": ...}},\n" +
			"and exits 0 without a block, 1 with one, 2 with one usage line on a bad\n" +
			"object (malformed, unknown schema version, engine or event, or a tool_call\n" +
			"without target_paths).\n" +
			"\n" +
			"Session-start mode, gabo check --session-start, prints one line when .gabo/VERSION and this gabo\n" +
			"differ, with the command that fixes it, and nothing otherwise. It always exits 0 and uses no network.\n" +
			"Hook mode, gabo check --pre-command < tool-call.json, judges one shell call before\n" +
			"it runs, for the engines' shell-call hooks. It takes no arguments and reads the\n" +
			"hook's tool-call JSON from stdin: the command of tool_input.command (a string, or\n" +
			"an argv read as one command line), the agent_id of a subagent call and the\n" +
			"workdir of tool_input.workdir (a string; the relative paths of the command are\n" +
			"read from that folder, and a folder the guard cannot read blocks them). The\n" +
			"shell_guard lock judges every command of the line (a list, a pipe, a substitution\n" +
			"or a group), unwraps one level of sh -c or bash -c, and writes no project file.\n" +
			"The release_gate lock judges a tag, a publish, a release and a merge into main in\n" +
			"every agent session, and every merge in a coder session (it reads the base of a\n" +
			"merge's pull request through gh; an unreadable base blocks the merge).\n" +
			"The human_only_paths lock judges a coder session's write to a human-only path (a\n" +
			"redirect target, or an operand of tee, sed -i, cp, mv, ln, rm, install or touch, a\n" +
			"dd of= target, or a pathspec of git restore, checkout, rm or mv (git restore --staged\n" +
			"alone writes no path), to gabo.yaml and to\n" +
			".gabo/review/ (built in, whether or not it is listed).\n" +
			"Exit 0 with no output when the call passes; 1 with one \"✗ shell_guard: <rule>\"\n" +
			"line and its \"next: <route>\" line per violation when it is blocked; 3 when the\n" +
			"lock asks (the engine shows its prompt; with mode auto a block instead, exit 1);\n" +
			"2 on a usage error or stdin that is no tool call; 1 when the project or gabo.yaml\n" +
			"cannot be read, so the hook fails closed.",
		// The command parses its own flags, so a flag error knows the mode
		// wherever --pre-write stands among the arguments.
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, raw []string) error {
			// The shell hook mode takes no arguments: anything beside its own
			// bare flag is a usage error, before the project is read.
			if hasPreCommand(raw) {
				if len(raw) != 1 || raw[0] != "--"+preCommandFlag {
					return &ExitError{Code: ExitUsage, Err: ErrPreCommandUsage}
				}
				return judgePreCommand(cmd, factory)
			}
			if len(raw) > 0 && raw[0] == "--"+sessionStartFlag {
				if len(raw) != 1 {
					return usage(fmt.Errorf("--%s takes no arguments", sessionStartFlag))
				}
				return printSessionNotice(cmd, factory)
			}
			flags, paths := splitPreWrite(raw)
			if err := cmd.Flags().Parse(flags); err != nil {
				if hasPreWrite(raw) {
					return preWriteUsage(err)
				}
				return usage(err)
			}
			if help, _ := cmd.Flags().GetBool("help"); help {
				return cmd.Help()
			}
			args := append(cmd.Flags().Args(), paths...)
			if preWrite {
				return judgePreWrite(cmd, factory, args)
			}
			if len(args) > 0 {
				return usage(fmt.Errorf("check takes no arguments, got %q", strings.Join(args, " ")))
			}
			var set []string
			cmd.Flags().Visit(func(f *pflag.Flag) { set = append(set, "--"+f.Name) })
			if len(set) > 0 {
				return usage(fmt.Errorf("check takes no flags, got %s", strings.Join(set, " ")))
			}
			uc, err := factory(cmd.Context())
			if err != nil {
				return &ExitError{Code: ExitUsage, Err: err}
			}
			rep, err := uc.Run()
			if err != nil {
				return &ExitError{Code: ExitUsage, Err: err}
			}
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), strings.Join(rep.Lines, "\n")); err != nil {
				return &ExitError{Code: ExitUsage, Err: err}
			}
			if rep.Failed {
				return &ExitError{Code: ExitFailed}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&preWrite, preWriteFlag, false, "judge the pending writes to the given paths, or to the paths of the tool-call JSON on stdin, with the intent stage gate (hook mode)")
	cmd.Flags().BoolVar(&preCommand, preCommandFlag, false, "judge the shell call of the tool-call JSON on stdin with the shell guard (hook mode)")
	cmd.Flags().Bool(sessionStartFlag, false, "print one notice when the project and the installed gabo have different versions (session-start mode)")
	return cmd
}

// printSessionNotice is the session-start mode: one line or nothing, and exit
// 0. It informs only, so a project that cannot be read stays silent.
func printSessionNotice(cmd *cobra.Command, factory Factory) error {
	uc, err := factory(cmd.Context())
	if err != nil {
		return nil
	}
	if note, ok := uc.SessionNotice(); ok {
		_, _ = fmt.Fprintln(cmd.OutOrStdout(), note)
	}
	return nil
}

// hasPreCommand reports whether raw names the shell hook mode flag, bare or
// with a value, before any --pre-write: every argument after --pre-write is a
// path (TRD 9.4), so a later --pre-command is one.
func hasPreCommand(raw []string) bool {
	for _, a := range raw {
		if a == "--"+preWriteFlag || strings.HasPrefix(a, "--"+preWriteFlag+"=") {
			return false
		}
		if a == "--"+preCommandFlag || strings.HasPrefix(a, "--"+preCommandFlag+"=") {
			return true
		}
	}
	return false
}

// judgePreCommand runs the shell hook mode: silent exit 0 when the call
// passes, the message and exit 3 or 1 otherwise, exit 2 on a usage error. A
// project or config that cannot be read blocks the call with exit 1 (fail
// closed); the factory is not called before stdin has passed its usage check.
func judgePreCommand(cmd *cobra.Command, factory Factory) error {
	data, err := io.ReadAll(cmd.InOrStdin())
	if err != nil {
		return &ExitError{Code: ExitUsage, Err: fmt.Errorf("%w: stdin cannot be read (%v)", ErrPreCommandUsage, err)}
	}
	call, err := ParseShellCall(data)
	if err != nil {
		return &ExitError{Code: ExitUsage, Err: err}
	}
	uc, err := factory(cmd.Context())
	if err != nil {
		return printShellBlock(cmd, "the project cannot be read ("+err.Error()+"); the call counts as blocked")
	}
	v, err := uc.JudgeShell(call)
	if err != nil {
		return printShellBlock(cmd, "the project config cannot be read ("+err.Error()+"); the call counts as blocked")
	}
	if v.Out != "" {
		if _, err := fmt.Fprint(cmd.OutOrStdout(), v.Out); err != nil {
			return &ExitError{Code: ExitFailed, Err: err}
		}
	}
	if v.Exit == 0 {
		return nil
	}
	return &ExitError{Code: v.Exit}
}

// printShellBlock prints one blocked shell call with its lock and route and
// exits 1: the hook fails closed.
func printShellBlock(cmd *cobra.Command, reason string) error {
	out := Explain(config.LockShellGuard, reason, "fix the project, its gabo.yaml or the working directory, then retry", Decision{Exit: ExitFailed, Outcome: OutcomeBlocked})
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), out); err != nil {
		return &ExitError{Code: ExitFailed, Err: err}
	}
	return &ExitError{Code: ExitFailed}
}

// splitPreWrite splits raw after the first --pre-write in any form (bare or
// --pre-write=<value>, before any "--"): every later argument is a path,
// also one that starts with "-", so a path's name can never turn a hook's
// call into a usage error. One "--" right after the flag is dropped.
func splitPreWrite(raw []string) (flags, paths []string) {
	for i, a := range raw {
		if a == "--" {
			break
		}
		if isPreWriteArg(a) {
			paths = raw[i+1:]
			if len(paths) > 0 && paths[0] == "--" {
				paths = paths[1:]
			}
			return raw[:i+1], paths
		}
	}
	return raw, nil
}

// isPreWriteArg reports whether a is the hook mode flag, bare or with a
// value.
func isPreWriteArg(a string) bool {
	return a == "--"+preWriteFlag || strings.HasPrefix(a, "--"+preWriteFlag+"=")
}

// hasPreWrite reports whether raw sets the hook mode flag before a "--".
func hasPreWrite(raw []string) bool {
	for _, a := range raw {
		if a == "--" {
			return false
		}
		if isPreWriteArg(a) {
			return true
		}
	}
	return false
}

// judgePreWrite runs the hook mode: silent exit 0 when every write passes,
// the blocked lines and exit 1 otherwise, exit 2 on a usage error. A project
// that cannot be loaded (the factory fails, e.g. the working directory
// cannot be read) blocks every path with exit 1: the hook fails closed.
//
// With no path the targets and the subagent's agent_id come from the engine
// hook's tool-call JSON on stdin (PreWriteCall); stdin that cannot be read or
// is no tool call exits 2, and a tool call that writes no file passes. The
// stage gate and the human-only lock (JudgeWrites) both judge the paths, and
// the strictest outcome is printed and exits.
func judgePreWrite(cmd *cobra.Command, factory Factory, paths []string) error {
	var agentID string
	if len(paths) == 0 {
		data, err := io.ReadAll(cmd.InOrStdin())
		if err != nil {
			return &ExitError{Code: ExitUsage, Err: fmt.Errorf("%w: stdin cannot be read (%v)", ErrPreWriteUsage, err)}
		}
		if IsFacts(data) {
			return judgeFacts(cmd, factory, data)
		}
		if paths, agentID, err = PreWriteCall(data); err != nil {
			return &ExitError{Code: ExitUsage, Err: err}
		}
		if len(paths) == 0 {
			return nil
		}
	}
	if err := checkPreWritePaths(paths); err != nil {
		return &ExitError{Code: ExitUsage, Err: err}
	}
	uc, err := factory(cmd.Context())
	if err != nil {
		var r Report
		for _, p := range paths {
			r.fail("✗ " + p + ": the project cannot be read (" + err.Error() + "); it counts as not accepted")
		}
		return printBlocked(cmd, r)
	}
	rep, err := uc.PreWrite(paths)
	if err != nil {
		return &ExitError{Code: ExitUsage, Err: err}
	}
	return printWrites(cmd, rep, uc.JudgeWrites(paths, WriteCall{AgentID: agentID, Engine: uc.s.Engine, Session: uc.s.Session, CanAsk: true, Gated: rep.Failed}))
}

// printWrites prints the stage gate's blocked lines, then the human-only
// lock's lines, and exits with the strictest outcome: 1 when the gate blocks
// or the lock blocks, 3 when the lock asks, 0 with no output otherwise.
func printWrites(cmd *cobra.Command, rep Report, v WriteVerdict) error {
	exit := v.Exit
	var out strings.Builder
	if rep.Failed {
		out.WriteString(strings.Join(rep.Lines, "\n") + "\n")
		exit = ExitFailed
	}
	out.WriteString(v.Out)
	if out.Len() > 0 {
		if _, err := fmt.Fprint(cmd.OutOrStdout(), out.String()); err != nil {
			return &ExitError{Code: ExitFailed, Err: err}
		}
	}
	if exit == 0 {
		return nil
	}
	return &ExitError{Code: exit}
}

// judgeFacts runs the session-facts mode (intent 0003 D9): it prints one
// FactsResult JSON object and exits 0 without a block, 1 with one and 2 on
// a bad facts object. A project that cannot be loaded blocks a tool_call
// (fail closed), after the subagent refusal when it applies; session_start
// then gets the subagent rule alone, with no version notification.
func judgeFacts(cmd *cobra.Command, factory Factory, data []byte) error {
	f, err := ParseFacts(data)
	if err != nil {
		return &ExitError{Code: ExitUsage, Err: err}
	}
	uc, err := factory(cmd.Context())
	var r FactsResult
	switch {
	case err == nil:
		r = uc.JudgeFacts(f)
	case f.Event == EventToolCall:
		reasons := []string{"the project cannot be read (" + err.Error() + "); the write counts as blocked"}
		if !hasSubagentTool(f.Tools) {
			reasons = append([]string{SubagentRefusal}, reasons...)
		}
		r = FactsResult{Notify: []Notification{}, Block: &Block{Reason: strings.Join(reasons, "\n")}}
	default:
		r = (&UseCase{}).JudgeFacts(f)
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetEscapeHTML(false)
	if err := enc.Encode(r); err != nil {
		return &ExitError{Code: ExitFailed, Err: err}
	}
	if r.Block != nil {
		return &ExitError{Code: ExitFailed}
	}
	return nil
}

// printBlocked prints the blocked lines and exits 1; an output error still
// exits 1, so a hook never lets the writes through.
func printBlocked(cmd *cobra.Command, rep Report) error {
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), strings.Join(rep.Lines, "\n")); err != nil {
		return &ExitError{Code: ExitFailed, Err: err}
	}
	return &ExitError{Code: ExitFailed}
}

func preWriteUsage(err error) error {
	return &ExitError{Code: ExitUsage, Err: errors.Join(err, ErrPreWriteUsage)}
}

func usage(err error) error {
	return &ExitError{Code: ExitUsage, Err: errors.Join(err, errors.New("usage: gabo check"))}
}
