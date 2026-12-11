package initcmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	gcfg "github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/discoverability"
)

// MergeDeleteKey is where the answer is recorded in gabo.yaml: a team answer
// about the repository, asked once per project (intent 0040 question 26).
const MergeDeleteKey = "repo.delete_branch_on_merge"

// MergeDelete offers once to turn on the repository host's
// delete-branch-on-merge setting (intent 0040 S24 (d), D13, question 26). It
// writes the host setting only after the owner's yes, reads it back, and
// records the answer in gabo.yaml so it is never asked again. Interactive
// false means no answer: nothing is asked, read, written or recorded.
type MergeDelete struct {
	Store       Store
	ProjectDir  string
	Interactive bool
	// In is shared with the star and badge question, which reads first.
	In  *bufio.Reader
	Out io.Writer
	// GH runs the gh CLI (the GitHub repository host).
	GH discoverability.GHRunner
}

// Run asks the question when gabo.yaml names a repository, no answer is
// recorded and the setting is off, and returns the lines to print after it.
func (m *MergeDelete) Run(ctx context.Context) ([]string, error) {
	b, err := m.Store.ReadFile(filepath.Join(m.ProjectDir, ConfigFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	var p struct {
		Repo gcfg.Repo `yaml:"repo"`
	}
	if yaml.Unmarshal(b, &p) != nil || p.Repo.Name == "" || p.Repo.DeleteBranchOnMerge != "" {
		return nil, nil
	}
	repo := p.Repo.Name
	if !m.Interactive {
		return []string{"delete-branch-on-merge question not asked: no terminal answer (run gabo init at a terminal to answer it)"}, nil
	}
	on, err := m.read(ctx, repo)
	if err != nil {
		return []string{fmt.Sprintf("delete-branch-on-merge question not asked: could not read the setting of %s (%v)", repo, err)}, nil
	}
	if on {
		return nil, nil
	}
	fmt.Fprint(m.out(), "Turn on delete-branch-on-merge for "+repo+", so the host deletes a pull request's branch after it merges? [Y/n] ")
	line, rerr := m.In.ReadString('\n')
	if rerr != nil && line == "" {
		return []string{"no answer read: nothing recorded"}, nil
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "", "y", "yes":
	case "n", "no":
		if err := recordKey(m.Store, filepath.Join(m.ProjectDir, ConfigFile), "repo", "delete_branch_on_merge", "no"); err != nil {
			return nil, err
		}
		return []string{"delete-branch-on-merge left off for " + repo + ": nothing changed on the host"}, nil
	default:
		return []string{"reply must be yes, no or Enter: nothing recorded, the question is asked again on the next run"}, nil
	}
	patch := []string{"api", "-X", "PATCH", "repos/" + repo, "-F", "delete_branch_on_merge=true"}
	failed := func(reason string) []string {
		return []string{
			"could not turn on delete-branch-on-merge for " + repo + ": " + reason + "; nothing recorded, the question is asked again on the next run",
			"to turn it on yourself: gh " + strings.Join(patch, " "),
		}
	}
	if _, err := m.GH.Run(ctx, patch...); err != nil {
		return failed(err.Error()), nil
	}
	if on, err := m.read(ctx, repo); err != nil || !on {
		if err == nil {
			err = errors.New("read back false")
		}
		return failed(err.Error()), nil
	}
	if err := recordKey(m.Store, filepath.Join(m.ProjectDir, ConfigFile), "repo", "delete_branch_on_merge", "yes"); err != nil {
		return nil, err
	}
	return []string{"turned on delete-branch-on-merge for " + repo + " (read back: true)"}, nil
}

// read returns the host's delete_branch_on_merge value of repo.
func (m *MergeDelete) read(ctx context.Context, repo string) (bool, error) {
	out, err := m.GH.Run(ctx, "api", "repos/"+repo, "--jq", ".delete_branch_on_merge")
	if err != nil {
		return false, err
	}
	switch v := strings.TrimSpace(out); v {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("unexpected value %q", v)
	}
}

func (m *MergeDelete) out() io.Writer {
	if m.Out == nil {
		return io.Discard
	}
	return m.Out
}
