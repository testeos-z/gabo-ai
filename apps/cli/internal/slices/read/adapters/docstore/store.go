// Package docstore is the disk adapter of the approval port of the reading slice.
// It reads and writes planning documents under one repository root, and never runs git.
package docstore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
)

// Store reads and writes planning documents under one repository root.
type Store struct {
	root string // the resolved absolute path of the repository root
}

var _ read.DocumentStore = (*Store)(nil)

// New opens the store under root, the repository root.
func New(root string) (*Store, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", root)
	}
	return &Store{root: resolved}, nil
}

// Load reads a document by its repository-relative path.
func (s *Store) Load(rel string) (read.DocFile, error) {
	file, err := s.resolve(rel)
	if err != nil {
		return read.DocFile{}, err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return read.DocFile{}, err
	}
	text := string(data)
	return read.DocFile{Path: rel, Text: text, Version: read.VersionOf(text)}, nil
}

// Save replaces a document with text, only while it still has the expected version.
// The text goes to a temporary file in the same folder, which is renamed over the
// document; the mode of the document is kept.
func (s *Store) Save(rel string, expected read.Version, text string) error {
	file, err := s.check(rel, expected)
	if err != nil {
		return err
	}
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".approve-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if err := writeTemp(tmp, text, info.Mode().Perm()); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	// The version is checked again right before the rename, so a change made during the write is refused.
	if _, err := s.check(rel, expected); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, file); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func writeTemp(tmp *os.File, text string, mode os.FileMode) error {
	if _, err := tmp.WriteString(text); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Chmod(tmp.Name(), mode)
}

// check resolves a document and refuses it unless it still has the expected version.
func (s *Store) check(rel string, expected read.Version) (string, error) {
	file, err := s.resolve(rel)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	if read.VersionOf(string(data)) != expected {
		return "", fmt.Errorf("%s: %w", rel, read.ErrChanged)
	}
	return file, nil
}

// resolve returns the real path of a regular document inside the root. A symbolic link,
// a path outside the root and a file that is not regular are refused.
func (s *Store) resolve(rel string) (string, error) {
	if rel == "" || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return "", fmt.Errorf("%q: %w", rel, read.ErrUnsafePath)
	}
	full := filepath.Join(s.root, filepath.FromSlash(rel))
	info, err := os.Lstat(full)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is a symbolic link or not a regular file: %w", rel, read.ErrUnsafePath)
	}
	resolved, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(resolved, s.root+string(filepath.Separator)) {
		return "", fmt.Errorf("%s leads outside the repository: %w", rel, read.ErrUnsafePath)
	}
	return resolved, nil
}
