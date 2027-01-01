package adapters

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read/adapters/docstore"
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

// Name is the name an approval carries: the alias of the user file, else the git user name (intent
// 0049 S18). The page shows it and never asks for it.
func (s Settings) Name(ctx context.Context) (string, error) {
	wd, err := s.Getwd()
	if err != nil {
		return "", err
	}
	root := config.ProjectRoot(ctx, s.Runner, wd)
	res, err := config.LoadLayers(osfs.FS{}, config.LayerPaths(s.Getenv, root))
	if err != nil {
		return "", err
	}
	if alias := strings.TrimSpace(res.Config.Alias); alias != "" {
		return alias, nil
	}
	out, err := s.Runner.Run(ctx, kernel.Command{Name: "git", Args: []string{"config", "user.name"}, Dir: root})
	if err != nil || out.ExitCode != 0 {
		return "", nil
	}
	return strings.TrimSpace(string(out.Stdout)), nil
}

// Documents is the driven adapter of read.DocumentStore: the documents of the project root, written
// only while they still hold the version that was read.
type Documents struct {
	Files Files
}

func (d Documents) store() (*docstore.Store, error) {
	root, err := d.Files.Root(context.Background())
	if err != nil {
		return nil, err
	}
	return docstore.New(root)
}

// Load reads a document by its repository-relative path.
func (d Documents) Load(rel string) (read.DocFile, error) {
	s, err := d.store()
	if err != nil {
		return read.DocFile{}, err
	}
	return s.Load(rel)
}

// Save writes a document, only while it still has the expected version.
func (d Documents) Save(rel string, expected read.Version, text string) error {
	s, err := d.store()
	if err != nil {
		return err
	}
	return s.Save(rel, expected, text)
}

// Remote reports an SSH session: the page would open on the other machine, so the document goes to the chat.
func (s Settings) Remote() bool {
	return s.Getenv("SSH_CONNECTION") != "" || s.Getenv("SSH_TTY") != ""
}
