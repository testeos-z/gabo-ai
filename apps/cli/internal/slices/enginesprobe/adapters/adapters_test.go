package adapters

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOSScratchCreatesTheDirectory(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "a", "b")
	if err := (OSScratch{}).Prepare(dir); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		t.Fatalf("Stat(%s) = %v, %v", dir, fi, err)
	}
}
