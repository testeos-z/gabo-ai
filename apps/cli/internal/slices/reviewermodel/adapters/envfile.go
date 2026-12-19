package adapters

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

const modelKey = "REVIEWER_OPENCODE_MODEL"

// EnvFile is the reviewer's private env file (REVIEWER_ENV_FILE, else
// ${XDG_CONFIG_HOME:-~/.config}/gabo/reviewer.env). It is read and written only
// when it is mode 600 and owned by the user; a missing file reads as empty.
type EnvFile struct {
	Locate func() (string, error)
}

// Path returns the env file path.
func (f EnvFile) Path() (string, error) {
	if f.Locate == nil {
		return "", errors.New("reviewer.env path is unknown: set HOME or REVIEWER_ENV_FILE")
	}
	return f.Locate()
}

// Model returns the REVIEWER_OPENCODE_MODEL value.
func (f EnvFile) Model(_ context.Context) (string, error) { return f.Value(modelKey) }

// Value returns the first non-empty value of key, "" when unset.
func (f EnvFile) Value(key string) (string, error) {
	raw, _, err := f.read()
	if err != nil {
		return "", err
	}
	return reviewermodel.ValueOf(raw, key), nil
}

// SetModel writes the REVIEWER_OPENCODE_MODEL line; every other line stays as it was.
func (f EnvFile) SetModel(_ context.Context, model string) error {
	path, err := f.Path()
	if err != nil {
		return err
	}
	raw, _, err := f.read()
	if err != nil {
		return err
	}
	return writeAtomic(path, reviewermodel.WithLine(raw, modelKey, model))
}

func (f EnvFile) read() ([]byte, bool, error) {
	path, err := f.Path()
	if err != nil {
		return nil, false, err
	}
	fi, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if fi.Mode().Perm() != 0o600 || !ownedByMe(fi) {
		return nil, false, fmt.Errorf("%s must be mode 600 and owned by %s", path, owner())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	return raw, true, nil
}

func owner() string {
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	return "this user"
}

// writeAtomic writes a temp file in the same directory (mode 600), syncs it and renames it over path.
func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".reviewer.env-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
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
	return os.Rename(tmp.Name(), path)
}
