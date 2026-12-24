package check

import (
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// credentialRoute is the route a coder reads for a write to a credential path
// (I0038 S4).
const credentialRoute = "the owner edits this credential path, or changes the credentials lock"

// credentialReadRoute is the route for a read of a credential path (I0038 S5).
const credentialReadRoute = "the owner reads this credential path, or changes the credentials lock"

// envExample is the one name the ".env.*" credential pattern does not cover
// (I0038 D8): an example file holds no secret.
const envExample = ".env.example"

// judgeCredentials judges the paths one file-tool call writes under the
// credentials lock (I0038 S4). It is judged like the human-only lock: only a
// coder session, an off lock judges nothing, and each violating path is one
// record and one Explain block. It returns the exit code and the text to print.
func (u *UseCase) judgeCredentials(paths []string, cfg config.Config, call WriteCall) (int, string) {
	if !writeSession(call.AgentID, call.Engine, call.Session) || cfg.Lock(config.LockCredentials) == config.LockOff {
		return 0, ""
	}
	exit := 0
	var b strings.Builder
	for _, p := range paths {
		target, ok := u.credentialTarget(p)
		if !ok {
			continue
		}
		act, route := "write to", credentialRoute
		if call.Read {
			act, route = "read of", credentialReadRoute
		}
		rule := "a coder " + act + " the credential path " + target + " is blocked"
		d := decideFor(cfg, config.LockCredentials, call)
		if err := u.RecordDecision(config.LockCredentials, rule, d); err != nil {
			return ExitFailed, Explain(config.LockCredentials, rule, "fix the outcome file named by GABO_OUTCOME_FILE, then retry", Decision{}) + "\n"
		}
		if d.Exit == 0 {
			continue
		}
		b.WriteString(Explain(config.LockCredentials, rule, route, d) + "\n")
		if exit == 0 || d.Exit == ExitFailed {
			exit = d.Exit
		}
	}
	return exit, b.String()
}

// judgeRead judges a read tool call (gabo_facts operation read, I0038 S5). A
// read writes nothing, so only the credentials lock judges it: the write-only
// locks (human_only_paths, test_files) and the stage gate (PreWrite) judge
// writes alone. It returns the reason lines; none lets the read run. A config
// that cannot be read fails the read closed.
func (u *UseCase) judgeRead(f Facts) []string {
	cfg, err := u.lockConfig()
	if err != nil {
		return []string{"the project config cannot be read (" + err.Error() + "); the read counts as blocked"}
	}
	code, out := u.judgeCredentials(f.TargetPaths, cfg, WriteCall{Engine: f.Engine, Read: true})
	if code == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(out, "\n"), "\n")
}

// credentialTarget returns the path to name in the rule when a write to p is a
// credential path: a project-relative target, or p itself when it lies outside
// the project or is written under "~/". It judges the path as written, the
// symlink-resolved targets (targetsOf), and the home-relative form of an
// absolute path under the user's home directory. An unresolvable path is not
// judged here; PreWrite already refuses it.
func (u *UseCase) credentialTarget(p string) (string, bool) {
	if strings.HasPrefix(p, "~/") && credentialPath(splitSlash(strings.TrimPrefix(p, "~/")), true) {
		return p, true
	}
	targets, err := u.targetsOf(p)
	if err != nil {
		return "", false
	}
	for _, t := range targets {
		if credentialPath(splitSlash(t), false) {
			return t, true
		}
	}
	abs := u.absOf(p)
	if _, inside := relInside(u.s.Root, abs, u.s.FoldCase); inside {
		return "", false
	}
	if home, err := os.UserHomeDir(); err == nil {
		if rel, ok := relInside(home, abs, false); ok && credentialPath(splitSlash(rel), true) {
			return p, true
		}
	}
	if credentialPath(splitSlash(strings.TrimPrefix(filepath.ToSlash(abs), "/")), false) {
		return p, true
	}
	return "", false
}

// credentialPath reports whether the path components comps match a base
// credential pattern (engineconfig.BaseCredentialPatterns). With home false the
// "**/" patterns apply at any depth; with home true the "~/" patterns apply to
// comps read from the home directory.
func credentialPath(comps []string, home bool) bool {
	for _, pat := range engineconfig.BaseCredentialPatterns() {
		switch {
		case home && strings.HasPrefix(pat, "~/"):
			if matchSegments(splitSlash(strings.TrimPrefix(pat, "~/")), comps) {
				return true
			}
		case !home && strings.HasPrefix(pat, "**/"):
			sub := splitSlash(strings.TrimPrefix(pat, "**/"))
			for i := range comps {
				if pat == "**/.env.*" && comps[i] == envExample {
					continue
				}
				if matchSegments(sub, comps[i:]) {
					return true
				}
			}
		}
	}
	return false
}

// matchSegments matches the pattern segments pat against the leading path
// components comps, one by one; a final "**" matches whatever remains. A segment
// that is not a valid pattern matches nothing.
func matchSegments(pat, comps []string) bool {
	for i, p := range pat {
		if p == "**" && i == len(pat)-1 {
			return true
		}
		if i >= len(comps) {
			return false
		}
		if ok, err := path.Match(p, comps[i]); err != nil || !ok {
			return false
		}
	}
	return true
}

// splitSlash splits a slash-separated path into its components, dropping empty
// and "." components.
func splitSlash(p string) []string {
	var out []string
	for _, c := range strings.Split(p, "/") {
		if c != "" && c != "." {
			out = append(out, c)
		}
	}
	return out
}
