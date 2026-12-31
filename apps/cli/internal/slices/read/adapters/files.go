package adapters

import (
	"context"
	"os"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// Files is the driven adapter of read.Files: the project root and the documents on disk.
type Files struct {
	Runner kernel.Runner
	Getwd  func() (string, error)
}

// Root is the real path of the project root.
func (f Files) Root(ctx context.Context) (string, error) {
	wd, err := f.Getwd()
	if err != nil {
		return "", err
	}
	return realPath(config.ProjectRoot(ctx, f.Runner, wd))
}

// Resolve is the real path of a file; a relative path is taken from the working directory.
func (f Files) Resolve(path string) (string, error) {
	if !filepath.IsAbs(path) {
		wd, err := f.Getwd()
		if err != nil {
			return "", err
		}
		path = filepath.Join(wd, path)
	}
	return realPath(path)
}

// ReadFile reads a file's bytes.
func (f Files) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func realPath(path string) (string, error) {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	return filepath.Abs(real)
}

// Settings is the driven adapter of read.Settings: the reading settings of the person's files
// (class C, user layers only, intent 0049 S16) and the session kind.
type Settings struct {
	Runner kernel.Runner
	Getenv func(string) string
	Getwd  func() (string, error)
}

// Reading loads the effective reading.languages and reading.place.
func (s Settings) Reading(ctx context.Context) (read.Reading, error) {
	wd, err := s.Getwd()
	if err != nil {
		return read.Reading{}, err
	}
	res, err := config.LoadLayers(osfs.FS{}, config.LayerPaths(s.Getenv, config.ProjectRoot(ctx, s.Runner, wd)))
	if err != nil {
		return read.Reading{}, err
	}
	return read.Reading{Languages: res.Config.Reading.Languages, Place: res.Config.Reading.Place}, nil
}

// Remote reports an SSH session: the page would open on the other machine, so the document goes to the chat.
func (s Settings) Remote() bool {
	return s.Getenv("SSH_CONNECTION") != "" || s.Getenv("SSH_TTY") != ""
}
