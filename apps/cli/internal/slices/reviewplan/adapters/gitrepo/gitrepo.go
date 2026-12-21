// Package gitrepo is the driven adapter of the review plan's repository port
// (intent 0046 S5, S10): it reads commits, files and changes through git and
// writes nothing.
package gitrepo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewplan"
)

// readTimeout bounds one git read, so a hung read fails instead of blocking.
const readTimeout = 30 * time.Second

// Git reads the repository with git in Dir; an empty Dir is the process
// working directory.
type Git struct {
	Runner kernel.Runner
	Dir    string
}

var _ reviewplan.Repo = Git{}

// Commit resolves ref to a commit sha. A ref git would read as an option is
// refused before any command runs.
func (g Git) Commit(ref string) (string, error) {
	if ref == "" || strings.HasPrefix(ref, "-") {
		return "", fmt.Errorf("unknown ref: %q", ref)
	}
	out, err := g.run("rev-parse", "--verify", "-q", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("unknown ref %s: %w", ref, err)
	}
	sha := strings.TrimSpace(string(out))
	if sha == "" {
		return "", fmt.Errorf("unknown ref %s: git printed no commit", ref)
	}
	return sha, nil
}

// File returns the content of path at commit.
func (g Git) File(commit, path string) ([]byte, error) {
	out, err := g.run("show", commit+":"+path)
	if err != nil {
		return nil, fmt.Errorf("%s at %s: %w", path, commit, err)
	}
	return out, nil
}

// Changes lists the changes from the merge base of base and head to head.
func (g Git) Changes(base, head string) ([]reviewplan.Change, error) {
	mb, err := g.run("merge-base", base, head)
	if err != nil {
		return nil, err
	}
	out, err := g.run("diff", "-z", "--name-status", "-M", strings.TrimSpace(string(mb)), head, "--")
	if err != nil {
		return nil, err
	}
	return parseChanges(out)
}

// parseChanges reads the NUL-separated output of git diff --name-status -z:
// a status, then one path, or two paths for a rename or a copy.
func parseChanges(out []byte) ([]reviewplan.Change, error) {
	fields := strings.Split(string(out), "\x00")
	var changes []reviewplan.Change
	for i := 0; i < len(fields); i++ {
		status := fields[i]
		if status == "" {
			continue
		}
		switch status[0] {
		case 'R', 'C':
			if i+2 >= len(fields) {
				return nil, errors.New("git diff: truncated rename or copy record")
			}
			old, path := fields[i+1], fields[i+2]
			i += 2
			if status[0] == 'C' {
				changes = append(changes, reviewplan.Change{Kind: reviewplan.Added, Path: path})
				continue
			}
			changes = append(changes, reviewplan.Change{Kind: reviewplan.Renamed, Path: path, OldPath: old})
		default:
			if i+1 >= len(fields) {
				return nil, errors.New("git diff: truncated change record")
			}
			path := fields[i+1]
			i++
			changes = append(changes, reviewplan.Change{Kind: kindOf(status[0]), Path: path})
		}
	}
	return changes, nil
}

func kindOf(status byte) reviewplan.ChangeKind {
	switch status {
	case 'A':
		return reviewplan.Added
	case 'D':
		return reviewplan.Deleted
	default:
		return reviewplan.Modified
	}
}

// run executes git with args in Dir and returns its stdout; a non-zero exit is
// an error that carries git's stderr.
func (g Git) run(args ...string) ([]byte, error) {
	if g.Runner == nil {
		return nil, errors.New("no command runner")
	}
	ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
	defer cancel()
	res, err := g.Runner.Run(ctx, kernel.Command{Name: "git", Args: args, Dir: g.Dir})
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		if msg := strings.TrimSpace(string(res.Stderr)); msg != "" {
			return nil, fmt.Errorf("git %s exited %d: %s", args[0], res.ExitCode, msg)
		}
		return nil, fmt.Errorf("git %s exited %d", args[0], res.ExitCode)
	}
	return res.Stdout, nil
}
