package check

import (
	"fmt"
	"io/fs"
)

// Agent version lines (intent 0008 S7, D3): never skipped silently.
const (
	notComparedLine = "✗ agent versions not compared: no valid catalog stamp"
	nextInitRebuild = "next: run gabo init, then ask your agent to rebuild the agents"
)

// checkVersionsComparable reports once that the agent versions cannot be
// compared when there is no valid catalog stamp.
func checkVersionsComparable(r *Report, hasStamp bool) {
	if !hasStamp {
		// Class "not-compared": gabo status reads the stale count as not judged.
		r.failAt(Finding{Class: "not-compared"}, notComparedLine, nextInitRebuild)
	}
}

// checkAgentVersion requires the agent file to carry a gabo-version line
// holding x.y.z and, with a valid stamp, to equal it.
func (u *UseCase) checkAgentVersion(r *Report, id, rt, file, stamp string, hasStamp bool) error {
	b, err := fs.ReadFile(u.project, file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	v := versionLine(b)
	if _, ok := parseVersion(v); !ok {
		// Class "unstamped": no version line is not a build of another version, so it is not stale.
		r.failAt(Finding{Engine: rt, Piece: file, Class: "unstamped"}, fmt.Sprintf("✗ agent %s (%s): no gabo-version line", id, rt), "why: "+file, NextRebuild)
		return nil
	}
	if hasStamp && v != stamp {
		r.failAt(Finding{Engine: rt, Piece: file, Class: "stale"}, fmt.Sprintf("✗ agent %s built with %s, catalog is %s: ask your agent to rebuild", id, v, stamp),
			"why: "+file, NextRebuild)
	}
	return nil
}
