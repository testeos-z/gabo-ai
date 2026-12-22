package agentslock

import (
	"errors"
	"io/fs"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
)

// FileStore is the Store over the project's lock file.
type FileStore struct {
	files kernel.FileSystem
	name  string
}

var _ Store = FileStore{}

// NewFileStore returns the store of the project at root.
func NewFileStore(files kernel.FileSystem, root string) FileStore {
	return FileStore{files: files, name: filepath.Join(root, filepath.FromSlash(Path))}
}

// Load reads the lock; an absent file has no rows.
func (s FileStore) Load() ([]Row, error) {
	data, err := s.files.ReadFile(s.name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Save writes the whole lock, or nothing when a row is invalid.
func (s FileStore) Save(rows []Row) error {
	data, err := Encode(rows)
	if err != nil {
		return err
	}
	return s.files.WriteFile(s.name, data)
}
