package check

import (
	"fmt"
	"io/fs"
	"strings"
)

// SessionNotice is the one line a session start shows when the gabo version of
// the project and this binary differ, with the command that fixes it (intent
// 0047 S31). It informs only: no project, no readable .gabo/VERSION, equal
// versions and a version that is not x.y.z give none, and gabo check reports
// what is wrong with them. It reads one file and uses no network.
func (u *UseCase) SessionNotice() (string, bool) {
	if u.project == nil {
		return "", false
	}
	b, err := fs.ReadFile(u.project, StampFile)
	if err != nil {
		return "", false
	}
	project, okP := parseVersion(strings.TrimPrefix(strings.TrimSpace(string(b)), "v"))
	binary, okB := parseVersion(strings.TrimPrefix(u.s.Version, "v"))
	if !okP || !okB || project.compare(binary) == 0 {
		return "", false
	}
	next := "gabo init"
	if project.compare(binary) > 0 {
		next = "gabo update"
	}
	return fmt.Sprintf("gabo notice: this project is on gabo %s and the installed gabo is %s; run: %s", project, binary, next), true
}
