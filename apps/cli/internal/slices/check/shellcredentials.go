package check

import (
	"path"
	"strings"
)

// printOnlyCommands print their operands and read no file, so a credential name
// among them is not a path the command touches (I0038 S4). A redirection of
// the command is still judged.
var printOnlyCommands = map[string]bool{"echo": true, "printf": true}

// homeVarPrefix are the spellings of the home directory a shell expands before
// it runs a command: a credential under it is judged as a home path (I0038 S4).
var homeVarPrefix = []string{"$HOME/", "${HOME}/"}

// shellCredentialTargets returns the credential paths a coder shell command reads
// or writes, each once, in command order (I0038 S4). Every operand and redirection
// target is judged with the same matcher as a coder's file write (credentialTarget),
// so the base credential list is the only one. Only a coder session is judged.
func (u *UseCase) shellCredentialTargets(command string, coder bool) []string {
	return u.shellCredentialTargetsIn(command, coder, cdState{})
}

// shellCredentialTargetsIn is shellCredentialTargets for a command that runs in
// the folder start (the call's workdir, issue #1514).
func (u *UseCase) shellCredentialTargetsIn(command string, coder bool, start cdState) []string {
	if !coder {
		return nil
	}
	ws, _ := shellWords(shellCommands(command, true), true, start)
	var out []string
	seen := map[string]bool{}
	for _, w := range ws {
		t, ok := u.credentialOfWord(w)
		if !ok || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	return out
}

// credentialOfWord judges one path word of a shell command. A word the guard can
// read is judged at its resolved path. A word it cannot read (a variable, a tilde,
// a command substitution, or a path after a cd it cannot read) is judged by its
// spelling: a $HOME prefix as a home path, and the any-depth patterns on its
// components, so a credential name at the end of it is still caught.
func (u *UseCase) credentialOfWord(w writeWord) (string, bool) {
	if !w.unresolved {
		return u.credentialTarget(w.path)
	}
	for _, p := range homeVarPrefix {
		if rest, ok := strings.CutPrefix(w.raw, p); ok {
			return u.credentialTarget("~/" + rest)
		}
	}
	if strings.HasPrefix(w.raw, "~/") {
		return u.credentialTarget(w.raw)
	}
	if credentialPath(splitSlash(w.raw), false) {
		return w.raw, true
	}
	return "", false
}

// shellWords returns the path words the simple commands name, in order: each
// operand of a command (options aside) and each redirection target, made in the
// folder the command runs in. It reads the commands as writeWords does (wrappers,
// cd, sh -c unwrapped one level, substitutions first), so the same folder rules
// apply to a read as to a write.
func shellWords(cmds []simpleCommand, unwrap bool, st cdState) ([]writeWord, cdState) {
	var out []writeWord
	for _, c := range cmds {
		subWords, _ := shellWords(c.subs, unwrap, st)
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
				sub, _ := shellWords(shellCommands(inner, true), false, cst)
				out = append(out, sub...)
			}
		case name == "cd" || name == "pushd":
			st = st.enter(args)
		case name == "popd":
			st = cdState{unresolved: true}
		case printOnlyCommands[name]:
		default:
			for _, o := range args {
				if o != "" && !strings.HasPrefix(o, "-") {
					out = append(out, cst.word(o, false))
				}
			}
		}
	}
	return out, st
}

// credentialViolations turns the credential paths a call reads or writes into one
// violation each (I0038 S4): the rule names the path, the route is the write path's.
func credentialViolations(targets []string) []ShellViolation {
	out := make([]ShellViolation, 0, len(targets))
	for _, t := range targets {
		out = append(out, ShellViolation{Rule: "a coder shell command reads or writes the credential path " + oneLine(t) + " is blocked", Route: credentialRoute})
	}
	return out
}
