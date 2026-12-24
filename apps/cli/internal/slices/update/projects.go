package update

import (
	"context"
	"regexp"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/knownprojects"
)

// Projects reads the user's other known projects, without the one of the
// current directory. It only reads.
type Projects interface {
	Others(ctx context.Context) ([]knownprojects.Project, error)
}

// WithProjects wires the list of known projects (intent 0047 S30).
func (u *UseCase) WithProjects(p Projects) *UseCase {
	u.projects = p
	return u
}

// otherProjects are the lines about the user's other projects; have is the
// installed version once this run ends. A list that cannot be read is one
// warning: the update goes on.
func (u *UseCase) otherProjects(ctx context.Context, have version) []string {
	if u.projects == nil {
		return nil
	}
	list, err := u.projects.Others(ctx)
	if err != nil {
		return []string{"! the list of your other gabo projects cannot be read: " + err.Error()}
	}
	if len(list) == 0 {
		return nil
	}
	out := []string{"your other gabo projects (gabo update does not change them):"}
	for _, p := range list {
		out = append(out, "  "+printable(p.Path)+": "+state(p, have))
	}
	return out
}

func state(p knownprojects.Project, have version) string {
	run := "; to update it: cd " + shellPath(p.Path) + " && gabo init"
	switch {
	case p.Gone:
		return "gone"
	case p.Err != nil:
		return "its gabo version cannot be read (" + p.Err.Error() + ")"
	case p.Version == "":
		return "no gabo version" + run
	}
	v, ok := parseVersion(p.Version)
	switch {
	case !ok:
		return "its .gabo/VERSION is not a version" + run
	case v.compare(have) < 0:
		return v.String() + ", behind " + have.String() + run
	case v.compare(have) > 0:
		return v.String() + ", newer than this gabo"
	}
	return v.String() + ", up to date"
}

var (
	plainPath = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)
	control   = regexp.MustCompile(`\p{C}`)
)

// printable is a path without the characters that would change the terminal.
func printable(p string) string { return control.ReplaceAllString(p, "?") }

// shellPath quotes a path for a POSIX shell when it needs it.
func shellPath(p string) string {
	if plainPath.MatchString(p) {
		return p
	}
	return "'" + strings.ReplaceAll(printable(p), "'", `'\''`) + "'"
}
