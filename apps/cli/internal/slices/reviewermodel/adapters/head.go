package adapters

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

// HeadScript runs the user-level reviewer script with `head <pr> <sha>` (or the
// engine form), the same run the coder requested by hand before intent 0047
// S11. The run inherits the environment, so REVIEWER_BASE_BRANCH reaches it.
type HeadScript struct {
	Runner kernel.Runner
	// Locate returns the path of the user-level reviewer script.
	Locate func() (string, error)
}

// RunHead runs the script once and returns its exit status and output.
func (h HeadScript) RunHead(ctx context.Context, req reviewermodel.HeadRequest) (reviewermodel.HeadOutput, error) {
	script, err := h.Locate()
	if err != nil {
		return reviewermodel.HeadOutput{}, err
	}
	args := []string{script, "head", strconv.Itoa(req.PR), req.SHA}
	if req.Engine != "" {
		args = append(args, "engine", req.Engine)
	}
	res, err := h.Runner.Run(ctx, kernel.Command{Name: "bash", Args: args})
	out := reviewermodel.HeadOutput{ExitCode: res.ExitCode, Stdout: string(res.Stdout), Stderr: string(res.Stderr)}
	if err != nil {
		// The run did not end with a status (for example a signal), so ExitCode
		// is not one; the output it printed before that is kept with the error.
		out.ExitCode = -1
		return out, err
	}
	return out, nil
}

// ReviewerScriptPath is the engine-neutral user-level copy of the reviewer
// scripts, ${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer/scripts/reviewer.sh
// (TRD 9.4). The engine skill dirs link to it, and the Claude copy under
// ${CLAUDE_CONFIG_DIR:-~/.claude} is the fallback. exists reports whether a path is a file.
func ReviewerScriptPath(getenv func(string) string, exists func(string) bool) (string, error) {
	home := getenv("HOME")
	if !filepath.IsAbs(home) {
		return "", errors.New("reviewer script: set HOME to an absolute path")
	}
	data := getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	claude := getenv("CLAUDE_CONFIG_DIR")
	if claude == "" {
		claude = filepath.Join(home, ".claude")
	}
	candidates := []string{
		filepath.Join(data, "gabo", "skills", "gabo-reviewer", "scripts", "reviewer.sh"),
		filepath.Join(claude, "skills", "gabo-reviewer", "scripts", "reviewer.sh"),
	}
	for _, c := range candidates {
		if exists(c) {
			return c, nil
		}
	}
	return "", fmt.Errorf("reviewer scripts not found at %s: run gabo init", candidates[0])
}

// FileExists reports whether path is an existing regular file or a link to one.
func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
