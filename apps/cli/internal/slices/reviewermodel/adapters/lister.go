package adapters

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

// OpenCodeLister lists the models with `opencode models --standalone` under the
// reviewer's isolation: env -i, an empty HOME and XDG dirs of its own, the
// owner's login through OPENCODE_DB, and OPENCODE_API_KEY from reviewer.env only
// when it is set. --standalone keeps the owner's background
// service and its data out of the run.
type OpenCodeLister struct {
	Runner kernel.Runner
	Binary string
	Env    EnvFile
	// DB is the owner's OpenCode database (OPENCODE_DB), which holds the owner's
	// login. It is passed by path only; the run never opens it itself.
	DB string
}

// List returns the provider/model ids the reviewer can use.
func (l OpenCodeLister) List(ctx context.Context) ([]string, error) {
	key, err := l.Env.Value("OPENCODE_API_KEY")
	if err != nil {
		return nil, err
	}
	scratch, err := os.MkdirTemp("", "gabo-reviewer-model-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	home := filepath.Join(scratch, "home")
	for _, dir := range []string{".config", filepath.Join(".local", "share"), filepath.Join(".local", "state"), ".cache"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o700); err != nil {
			return nil, err
		}
	}
	env := []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"XDG_STATE_HOME=" + filepath.Join(home, ".local", "state"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"TERM=dumb",
		"NO_COLOR=1",
	}
	if db := existingFile(l.DB); db != "" {
		env = append(env, "OPENCODE_DB="+db)
	}
	if key != "" {
		env = append(env, "OPENCODE_API_KEY="+key)
	}
	res, err := l.Runner.Run(ctx, kernel.Command{
		Name: l.Binary, Args: []string{"models", "--standalone"}, Dir: scratch, Env: env, CleanEnv: true,
	})
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("opencode models exited %d: %s", res.ExitCode, redact(lastLine(res.Stderr, res.Stdout), key))
	}
	var models []string
	for _, line := range strings.Split(string(res.Stdout), "\n") {
		m := strings.TrimSpace(line)
		if strings.Contains(m, "/") && reviewermodel.ValidModel(m) {
			models = append(models, m)
		}
	}
	if len(models) == 0 {
		return nil, errors.New("opencode listed no models")
	}
	return models, nil
}

// existingFile returns path when it names an existing regular file, "" otherwise.
func existingFile(path string) string {
	if path == "" {
		return ""
	}
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	return path
}

func lastLine(parts ...[]byte) string {
	var last string
	for _, p := range parts {
		for _, line := range strings.Split(string(p), "\n") {
			if t := strings.TrimSpace(line); t != "" {
				last = t
			}
		}
	}
	return last
}

func redact(msg, secret string) string {
	if secret == "" {
		return msg
	}
	return strings.ReplaceAll(msg, secret, "<redacted>")
}
