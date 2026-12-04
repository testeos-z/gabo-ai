// Package gitindex is the driven adapter of the check slice's index port
// (intent 0034 S6): it reads, through git, whether a path is tracked in the
// index of the project's repository. It only reads.
package gitindex

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
)

// readTimeout bounds one git read, so a hung read counts as unreadable.
const readTimeout = 30 * time.Second

// Git reads the index with git in Dir (the project directory).
type Git struct {
	Runner kernel.Runner
	Dir    string
}

// Tracked reports whether rel is tracked in the index. A failed read, such as
// a directory that is not a git repository, is an error; a path git would
// read as an option is refused before any command runs.
func (g Git) Tracked(rel string) (bool, error) {
	if strings.HasPrefix(rel, "-") {
		return false, errors.New("path starts with -")
	}
	if g.Runner == nil {
		return false, errors.New("no command runner")
	}
	ctx, cancel := context.WithTimeout(context.Background(), readTimeout)
	defer cancel()
	res, err := g.Runner.Run(ctx, kernel.Command{Name: "git", Args: []string{"ls-files", "-z", "--", rel}, Dir: g.Dir})
	if err != nil {
		return false, err
	}
	if res.ExitCode != 0 {
		return false, fmt.Errorf("git ls-files exited %d: %s", res.ExitCode, strings.TrimSpace(string(res.Stderr)))
	}
	for _, entry := range strings.Split(string(res.Stdout), "\x00") {
		if entry == rel {
			return true, nil
		}
	}
	return false, nil
}
