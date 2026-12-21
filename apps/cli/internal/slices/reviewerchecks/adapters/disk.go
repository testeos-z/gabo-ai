// Package adapters holds the disk adapter of reviewerchecks.
package adapters

import (
	"os"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
)

// Disk is the local file system with an executable write.
type Disk struct{ osfs.FS }

// WriteExecutable creates name with mode 0755 and its missing parents. It never
// overwrites: an existing name fails (O_EXCL).
func (Disk) WriteExecutable(name string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(name, 0o755)
}
