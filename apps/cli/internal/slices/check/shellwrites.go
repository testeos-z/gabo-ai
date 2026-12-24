package check

import (
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// humanHit is one path a shell command writes that is human-only (intent 0028
// S7, S13). raw is the path as the command spells it; unresolved marks a write
// after a cd the guard cannot read, which is blocked whatever the path is.
type humanHit struct {
	raw        string
	unresolved bool
}

// writeWord is one path a command writes: raw as spelled, path (relative to the
// working directory, or absolute) after the cd commands before it on the line,
// ancestor when the command takes a whole folder (cp, mv, rm), and unresolved
// after a cd the guard cannot read.
type writeWord struct {
	raw        string
	path       string
	ancestor   bool
	unresolved bool
}

// cdState is the folder the later commands of a line run in: dir relative to
// the working directory ("" is the working directory), or unresolved.
type cdState struct {
	dir        string
	unresolved bool
}

// word returns the write of raw made in this folder. A raw path the guard
// cannot read (unreadableWord) is unresolved, as a write after a cd it cannot read.
func (st cdState) word(raw string, ancestor bool) writeWord {
	w := writeWord{raw: raw, path: raw, ancestor: ancestor, unresolved: st.unresolved || unreadableWord(raw)}
	switch {
	case w.unresolved:
		w.path = ""
	case st.dir != "" && !filepath.IsAbs(raw):
		w.path = path.Join(st.dir, raw)
	}
	return w
}

// unreadableWord reports whether a write target names a path the guard cannot
// read: it holds a variable ($), a tilde (~), a backquote, or the $ marker that
// shellCommands keeps for a command substitution, whose output only the shell
// knows (I0028 S7, S13, review round 5).
func unreadableWord(raw string) bool {
	return strings.ContainsAny(raw, "$`~")
}

// enter returns the state after a cd or pushd with args. An operand the guard
// cannot read (none, -, a variable, a glob, a brace or a tilde) makes the folder
// unresolved for the rest of the line.
func (st cdState) enter(args []string) cdState {
	if st.unresolved {
		return st
	}
	operand, found := "", false
	for _, a := range args {
		if a != "-" && strings.HasPrefix(a, "-") {
			continue
		}
		operand, found = a, true
		break
	}
	if !found || operand == "-" || strings.ContainsAny(operand, "$`~*?[{") {
		return cdState{unresolved: true}
	}
	if filepath.IsAbs(operand) {
		return cdState{dir: path.Clean(operand)}
	}
	return cdState{dir: path.Join(st.dir, operand)}
}

// humanOnlyShellWrites returns the paths one shell command line writes that are
// human-only (intent 0028 S7, S13, PD6), each once, in command order. Only a
// coder session is judged. The paths are the targets of the command's
// redirections, the operands of tee, rm, mv and sed -i, and what cp writes
// (cpWrites), read as bash reads the line (shellCommands), with command
// wrappers taken off, cd and chdir options followed, and brace expansion
// applied. A cp, mv or rm also
// writes a folder that contains an entry, so the root and such a folder are
// human-only as its target.
func (u *UseCase) humanOnlyShellWrites(command string, coder bool, list []string) []humanHit {
	return u.humanOnlyShellWritesIn(command, coder, list, cdState{})
}

// humanOnlyShellWritesIn is humanOnlyShellWrites for a command that runs in the
// folder start (the call's workdir, issue #1514): its relative paths are made
// from that folder.
func (u *UseCase) humanOnlyShellWritesIn(command string, coder bool, list []string, start cdState) []humanHit {
	if !coder {
		return nil
	}
	ws, _ := writeWords(shellCommands(command, true), true, start)
	hs := humanEntries(list, u.s.FoldCase)
	var out []humanHit
	seen := map[humanHit]bool{}
	add := func(h humanHit) {
		if !seen[h] {
			seen[h] = true
			out = append(out, h)
		}
	}
	for _, w := range ws {
		if w.unresolved {
			add(humanHit{raw: w.raw, unresolved: true})
			continue
		}
		for _, alt := range expandBraces(w.path) {
			if u.shellHumanTarget(alt, list, hs) || (w.ancestor && u.shellAncestorTarget(alt, hs)) {
				add(humanHit{raw: w.raw})
				break
			}
		}
	}
	return out
}

// writeWords returns the paths the simple commands write, in order, and the
// folder the line ends in. Redirection targets are made in the folder the line
// is in; the operands of a writing command are made in the folder it runs in,
// which a wrapper's chdir option (env -C, sudo -D) changes for that command
// only. One level of sh -c or bash -c is unwrapped (S6); its command line is
// read the same way, from the folder the command runs in, and a cd in it does
// not leave it.
func writeWords(cmds []simpleCommand, unwrap bool, st cdState) ([]writeWord, cdState) {
	var out []writeWord
	for _, c := range cmds {
		// A substitution runs first, in a subshell: its commands are judged from the
		// folder this command runs in, and a cd in them does not leave it.
		subWords, _ := writeWords(c.subs, unwrap, st)
		out = append(out, subWords...)
		for _, t := range c.targets {
			out = append(out, st.word(t, false))
		}
		argv, chdirs := stripWrappers(skipPrefix(c.words))
		if len(argv) == 0 {
			continue
		}
		cst := st
		for _, d := range chdirs {
			cst = cst.enter([]string{d})
		}
		name, args := path.Base(argv[0]), argv[1:]
		switch {
		case unwrap && shellNames[name]:
			if inner, ok := shellCommandString(args); ok {
				sub, _ := writeWords(shellCommands(inner, true), false, cst)
				out = append(out, sub...)
			}
		case name == "cd" || name == "pushd":
			st = st.enter(args)
		case name == "popd":
			st = cdState{unresolved: true}
		case name == "ln" || name == "link":
			ops := operands(args, true)
			for _, o := range ops {
				out = append(out, cst.word(o, true))
			}
			if name == "ln" && len(ops) == 1 {
				// ln -s target with one operand creates basename(target) in this folder.
				out = append(out, cst.word(path.Base(ops[0]), true))
			}
		case name == "git":
			out = append(out, gitWrites(args, cst)...)
		case name == "install" || name == "touch":
			// install copies its operands (a folder with -d) and touch creates or
			// dates them: each operand is a write, judged as cp and mv judge theirs.
			for _, o := range operands(args, true) {
				out = append(out, cst.word(o, true))
			}
		case name == "dd":
			// dd writes the file named by its of= operand.
			for _, a := range args {
				if v, ok := strings.CutPrefix(a, "of="); ok {
					out = append(out, cst.word(v, false))
				}
			}
		case name == "tee":
			for _, o := range operands(args, false) {
				out = append(out, cst.word(o, false))
			}
		case name == "rm":
			for _, o := range operands(args, false) {
				out = append(out, cst.word(o, true))
			}
		case name == "cp":
			out = append(out, cpWrites(args, cst)...)
		case name == "mv":
			for _, o := range operands(args, true) {
				out = append(out, cst.word(o, true))
			}
		case name == "sed" && inPlace(args):
			for _, o := range sedOperands(args) {
				out = append(out, cst.word(o, false))
			}
		}
	}
	return out, st
}

// commandWrappers run the command that follows them, so a write by that
// command is the write (env tee, sudo cp, xargs rm, ...).
var commandWrappers = map[string]bool{
	"env": true, "command": true, "exec": true, "builtin": true, "nohup": true,
	"nice": true, "sudo": true, "xargs": true, "timeout": true, "stdbuf": true,
	"doas": true, "ionice": true, "chrt": true,
}

// wrapperValued are the options of each wrapper that take the next word (or the
// rest of the word, attached) as their value. Each wrapper has its own set: the
// same letter means different things to different wrappers (sudo -n is a flag,
// timeout -s takes a value).
var wrapperValued = map[string]map[string]bool{
	"sudo":    {"-u": true, "-g": true, "-p": true, "-r": true, "-t": true, "-C": true, "-D": true, "--user": true, "--group": true, "--prompt": true, "--chdir": true},
	"env":     {"-u": true, "-C": true, "-S": true, "--unset": true, "--chdir": true, "--split-string": true},
	"nice":    {"-n": true, "--adjustment": true},
	"ionice":  {"-c": true, "-n": true, "-p": true, "--class": true, "--classdata": true, "--pid": true},
	"timeout": {"-k": true, "-s": true, "--kill-after": true, "--signal": true},
	"xargs":   {"-I": true, "-n": true, "-P": true, "-L": true, "-d": true, "-E": true, "-s": true, "-a": true},
	"stdbuf":  {"-i": true, "-o": true, "-e": true},
	"doas":    {"-u": true, "-C": true},
	"exec":    {"-a": true},
	"chrt":    {"-T": true, "-P": true, "-D": true},
}

// wrapperChdir are the options of a wrapper that change the folder its command
// runs in: env -C and sudo -D, short or long.
var wrapperChdir = map[string]map[string]bool{
	"env":  {"-C": true, "--chdir": true},
	"sudo": {"-D": true, "--chdir": true},
}

// wrapperNumeric are the wrappers whose first operand is a number: a duration
// (timeout) or a priority (chrt).
var wrapperNumeric = map[string]bool{"timeout": true, "chrt": true}

// number matches a duration or a priority: digits with an optional unit.
var number = regexp.MustCompile(`^[0-9.]+[smhd]?$`)

// stripWrappers drops the command wrappers in front of a command, with their
// options, the VAR=value assignments of env, and the number of timeout or chrt.
// It returns the command and the folders the wrappers' chdir options enter, in
// order.
func stripWrappers(argv []string) ([]string, []string) {
	var chdirs []string
	for len(argv) > 0 && commandWrappers[path.Base(argv[0])] {
		name := path.Base(argv[0])
		argv = argv[1:]
		var dirs []string
		argv, dirs = wrapperOptions(name, argv)
		chdirs = append(chdirs, dirs...)
		if wrapperNumeric[name] && len(argv) > 0 && number.MatchString(argv[0]) {
			argv = argv[1:]
		}
	}
	return argv, chdirs
}

// wrapperOptions skips the options of one wrapper (name) at the front of argv,
// and returns the rest and the folders its chdir options name.
func wrapperOptions(name string, argv []string) ([]string, []string) {
	valued, chdir := wrapperValued[name], wrapperChdir[name]
	var dirs []string
	for len(argv) > 0 {
		a := argv[0]
		if name == "env" && isAssignment(a) {
			argv = argv[1:]
			continue
		}
		if !strings.HasPrefix(a, "-") || a == "-" {
			break
		}
		argv = argv[1:]
		if a == "--" {
			break
		}
		if strings.HasPrefix(a, "--") {
			key, val, attached := strings.Cut(a, "=")
			switch {
			case chdir[key] && attached:
				dirs = append(dirs, val)
			case chdir[key] && len(argv) > 0:
				dirs = append(dirs, argv[0])
				argv = argv[1:]
			case valued[key] && !attached && len(argv) > 0:
				argv = argv[1:]
			}
			continue
		}
		if valued[a] {
			if len(argv) > 0 {
				if chdir[a] {
					dirs = append(dirs, argv[0])
				}
				argv = argv[1:]
			}
			continue
		}
		if len(a) > 2 && valued[a[:2]] && chdir[a[:2]] {
			dirs = append(dirs, a[2:])
		}
	}
	return argv, dirs
}

// operands returns the operands among a command's arguments: the words that
// are not options, and every word after --. With targetOpts (cp and mv) the
// directory of -t or --target-directory is an operand too.
func operands(args []string, targetOpts bool) []string {
	var out []string
	endOpts := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case !endOpts && a == "--":
			endOpts = true
		case endOpts || a == "-" || !strings.HasPrefix(a, "-"):
			out = append(out, a)
		case strings.HasPrefix(a, "--"):
			if v, ok := strings.CutPrefix(a, "--target-directory="); ok && targetOpts {
				out = append(out, v)
			} else if a == "--target-directory" && targetOpts && i+1 < len(args) {
				out = append(out, args[i+1])
				i++
			}
		case targetOpts && strings.ContainsRune(a, 't'):
			// -t in a cluster: the rest of the word, else the next word, is the directory.
			if rest := a[strings.IndexByte(a, 't')+1:]; rest != "" {
				out = append(out, rest)
			} else if i+1 < len(args) {
				out = append(out, args[i+1])
				i++
			}
		}
	}
	return out
}

// sedOperands returns the files sed edits: the operands that are not options,
// without the values of -e and -f (a script and a read file) and, when neither
// -e nor -f is given, without the first operand, which is the script.
func sedOperands(args []string) []string {
	var files []string
	script, endOpts := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case !endOpts && a == "--":
			endOpts = true
		case endOpts || a == "-" || !strings.HasPrefix(a, "-"):
			files = append(files, a)
		case a == "--expression" || a == "--file":
			script = true
			i++
		case strings.HasPrefix(a, "--expression=") || strings.HasPrefix(a, "--file="):
			script = true
		case strings.HasPrefix(a, "--"):
		default:
			// A short cluster: -i starts a suffix, so the rest is no option; -e and
			// -f take the rest of the word, or the next word when they end it.
			for k, r := range a[1:] {
				if r == 'i' {
					break
				}
				if r == 'e' || r == 'f' {
					script = true
					if k == len(a)-2 {
						i++
					}
					break
				}
			}
		}
	}
	if !script && len(files) > 0 {
		files = files[1:]
	}
	return files
}

// inPlace reports whether sed's arguments ask for in-place editing: an -i in a
// short option cluster (before an e or f, which take the rest of the word), or
// --in-place.
func inPlace(args []string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		if a == "--in-place" || strings.HasPrefix(a, "--in-place=") {
			return true
		}
		if strings.HasPrefix(a, "--") || !strings.HasPrefix(a, "-") || a == "-" {
			continue
		}
		for _, r := range a[1:] {
			if r == 'e' || r == 'f' {
				break
			}
			if r == 'i' {
				return true
			}
		}
	}
	return false
}

// expandBraces returns the words a brace expression stands for, as bash expands
// them: each {a,b} group with a comma gives one word per alternative, the
// leftmost group first. A brace with no comma is a literal (intent 0028 S7).
func expandBraces(w string) []string {
	start := strings.IndexByte(w, '{')
	if start < 0 {
		return []string{w}
	}
	end, parts := braceGroup(w, start)
	if end < 0 {
		var out []string
		for _, r := range expandBraces(w[start+1:]) {
			out = append(out, w[:start+1]+r)
		}
		return out
	}
	var out []string
	for _, p := range parts {
		out = append(out, expandBraces(w[:start]+p+w[end+1:])...)
	}
	return out
}

// braceGroup finds the group that opens at w[start] and closes at its matching
// }, and the comma-separated parts of its top level. end is -1 when the brace
// has no closing brace or no top-level comma.
func braceGroup(w string, start int) (int, []string) {
	depth, from := 0, start+1
	var parts []string
	for i := start; i < len(w); i++ {
		switch w[i] {
		case '{':
			depth++
		case ',':
			if depth == 1 {
				parts = append(parts, w[from:i])
				from = i + 1
			}
		case '}':
			depth--
			if depth == 0 {
				if len(parts) == 0 {
					return -1, nil
				}
				return i, append(parts, w[from:i])
			}
		}
	}
	return -1, nil
}

// gitWrites returns the paths one git command writes that the guard judges
// (intent 0028 S7; issue #1514): the pathspecs of restore, checkout and rm, and
// the operands of mv, read in the folders -C names. A write that touches only
// the index (restore --staged without --worktree, rm --cached) writes no path.
// --work-tree and --pathspec-from-file name what the guard cannot read, so
// they are unresolved.
func gitWrites(args []string, st cdState) []writeWord {
	g, ok := gitArgs(args)
	if !ok {
		return nil
	}
	for _, d := range g.dirs {
		st = st.enter([]string{d})
	}
	switch g.sub {
	case "restore":
		return gitRestoreWords(g.rest, st, g.workTree)
	case "checkout":
		return gitCheckoutWords(g.rest, st, g.workTree)
	case "rm":
		return gitRmWords(g.rest, st, g.workTree)
	case "mv":
		return gitMvWords(g.rest, st, g.workTree)
	}
	return nil
}

// gitRestoreValued are the git restore options that take a value.
var gitRestoreValued = map[string]bool{"-s": true, "--source": true, "--conflict": true, "--pathspec-from-file": true}

// gitRestoreLong are the long options of git restore that the guard reads by
// their unique prefix (git's parse-options takes one). --staged is not here:
// only its full name exempts a write, so an abbreviation of it blocks.
var gitRestoreLong = []string{"--worktree", "--source", "--conflict", "--pathspec-from-file", "--pathspec-file-nul"}

// gitRestoreWords returns the pathspecs of git restore. Only --staged without
// --worktree writes the index alone, so it writes no path; the value of
// --source is a tree, never a path.
func gitRestoreWords(rest []string, st cdState, workTree bool) []writeWord {
	ops, seen, _ := gitOperands(rest, gitRestoreValued, gitRestoreLong)
	if (seen["-S"] || seen["--staged"]) && !(seen["-W"] || seen["--worktree"]) {
		return nil
	}
	if workTree {
		return unresolvedGit("git --work-tree")
	}
	if seen["--pathspec-from-file"] || seen["--pathspec-file-nul"] {
		return unresolvedGit("git restore --pathspec-from-file")
	}
	if hasPathspecMagic(ops) {
		return unresolvedGit("git restore pathspec magic")
	}
	return wordsOf(ops, st)
}

// gitCheckoutValued are the git checkout options that take a value.
var gitCheckoutValued = map[string]bool{"-b": true, "-B": true, "--orphan": true, "-U": true, "--conflict": true, "--pathspec-from-file": true}

// gitCheckoutLong are the long options of git checkout that the guard reads by
// their unique prefix.
var gitCheckoutLong = []string{"--orphan", "--conflict", "--pathspec-from-file", "--pathspec-file-nul"}

// gitCheckoutWords returns the words of git checkout that name paths (issue
// #1514, D2 and C2). With --, only the words after it are paths; the words before
// it are the tree and are not judged. Without --, an unreadable first operand is
// a revision (HEAD~1, $B) and is not judged. In a folder the guard cannot read,
// a readable first operand is judged by its spelling (issue #1561), since git
// may read it as a path; every other operand is judged, since git reads a word
// that is not a branch as a path. Pathspec magic blocks, including a first operand.
func gitCheckoutWords(rest []string, st cdState, workTree bool) []writeWord {
	ops, seen, dd := gitOperands(rest, gitCheckoutValued, gitCheckoutLong)
	if workTree {
		return unresolvedGit("git --work-tree")
	}
	if seen["--pathspec-from-file"] || seen["--pathspec-file-nul"] {
		return unresolvedGit("git checkout --pathspec-from-file")
	}
	judged := ops
	if dd >= 0 {
		judged = ops[dd:]
	}
	if hasPathspecMagic(judged) {
		return unresolvedGit("git checkout pathspec magic")
	}
	if dd >= 0 {
		return wordsOf(judged, st)
	}
	if len(ops) == 0 {
		return nil
	}
	if unreadableWord(ops[0]) {
		return wordsOf(ops[1:], st)
	}
	if st.unresolved {
		// A readable first operand of an unreadable folder may be a revision or a
		// path. It is judged by its spelling, not as unresolved, so a branch name
		// passes and a human-only path still blocks (issue #1561).
		first := writeWord{raw: ops[0], path: ops[0], ancestor: true}
		return append([]writeWord{first}, wordsOf(ops[1:], st)...)
	}
	return wordsOf(ops, st)
}

// gitRmLong are the long options of git rm that the guard reads by prefix.
var gitRmLong = []string{"--pathspec-from-file", "--pathspec-file-nul"}

// gitRmWords returns the paths git rm removes; rm --cached removes them from the
// index only.
func gitRmWords(rest []string, st cdState, workTree bool) []writeWord {
	ops, seen, _ := gitOperands(rest, map[string]bool{"--pathspec-from-file": true}, gitRmLong)
	if seen["--cached"] {
		return nil
	}
	if workTree {
		return unresolvedGit("git --work-tree")
	}
	if seen["--pathspec-from-file"] || seen["--pathspec-file-nul"] {
		return unresolvedGit("git rm --pathspec-from-file")
	}
	if hasPathspecMagic(ops) {
		return unresolvedGit("git rm pathspec magic")
	}
	return wordsOf(ops, st)
}

// gitMvWords returns the source and the destination of git mv.
func gitMvWords(rest []string, st cdState, workTree bool) []writeWord {
	ops, _, _ := gitOperands(rest, nil, nil)
	if workTree {
		return unresolvedGit("git --work-tree")
	}
	return wordsOf(ops, st)
}

// hasPathspecMagic reports whether a pathspec starts with ":", git's pathspec
// magic (:/, :(top), :!), which names paths the guard cannot read.
func hasPathspecMagic(words []string) bool {
	for _, w := range words {
		if strings.HasPrefix(w, ":") {
			return true
		}
	}
	return false
}

// gitOperands returns the operands of a git subcommand (its words that are not
// options, and every word after --), the options it met, by name, and how many
// operands came before the -- separator (-1 without one). A long option may be
// a unique prefix of one of long, as git's parse-options reads it; valued names
// the options that take a value, which is the next word unless attached.
func gitOperands(args []string, valued map[string]bool, long []string) ([]string, map[string]bool, int) {
	var ops []string
	seen := map[string]bool{}
	endOpts := false
	dd := -1
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case !endOpts && a == "--":
			endOpts = true
			dd = len(ops)
		case endOpts || a == "-" || !strings.HasPrefix(a, "-"):
			ops = append(ops, a)
		case strings.HasPrefix(a, "--"):
			name, _, attached := strings.Cut(a, "=")
			name = gitLongName(name, long)
			seen[name] = true
			if valued[name] && !attached && i+1 < len(args) {
				i++
			}
		default:
			for k := 1; k < len(a); k++ {
				letter := "-" + a[k:k+1]
				seen[letter] = true
				if valued[letter] {
					if k == len(a)-1 && i+1 < len(args) {
						i++
					}
					break
				}
			}
		}
	}
	return ops, seen, dd
}

// gitLongName returns the long option name names: a full name, or the one
// option of long that name is a unique prefix of. A prefix of several stays as
// it is, which git rejects as ambiguous.
func gitLongName(name string, long []string) string {
	match, n := name, 0
	for _, l := range long {
		if l == name {
			return name
		}
		if strings.HasPrefix(l, name) {
			match, n = l, n+1
		}
	}
	if n == 1 {
		return match
	}
	return name
}

// wordsOf returns the operands as writes made in st, each a folder entry the
// command may take whole (ancestor).
func wordsOf(ops []string, st cdState) []writeWord {
	out := make([]writeWord, 0, len(ops))
	for _, o := range ops {
		out = append(out, st.word(o, true))
	}
	return out
}

// unresolvedGit is the one write the guard cannot read: an option whose
// effect is a path it cannot see.
func unresolvedGit(what string) []writeWord {
	return []writeWord{{raw: what, unresolved: true}}
}
