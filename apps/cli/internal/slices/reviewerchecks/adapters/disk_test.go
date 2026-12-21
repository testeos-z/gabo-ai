package adapters

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteExecutableCreatesParentsWithModeAndNeverOverwrites(t *testing.T) {
	t.Parallel()
	name := filepath.Join(t.TempDir(), ".gabo", "review", "checks", "links")
	d := Disk{}
	if err := d.WriteExecutable(name, []byte("#!/bin/sh\n")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v, %v", info.Mode(), err)
	}
	if err := d.WriteExecutable(name, []byte("other")); err == nil {
		t.Fatal("existing file overwritten")
	}
	if b, _ := os.ReadFile(name); string(b) != "#!/bin/sh\n" {
		t.Fatalf("content = %q", b)
	}
	if _, err := d.Lstat(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Lstat missing = %v", err)
	}
}
