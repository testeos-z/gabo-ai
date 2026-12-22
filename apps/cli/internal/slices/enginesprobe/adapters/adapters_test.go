package adapters

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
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

func TestUnconnectedDriversRecordPorConectar(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	uc := enginesprobe.NewUseCase(fs, OSScratch{}, UnconnectedDrivers(), enginesprobe.Options{Project: "/p", Home: "/home/dev"})
	lines, err := uc.Run(context.Background(), "")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(lines) != len(Engines) {
		t.Fatalf("lines = %q, want one per engine", lines)
	}
	for i, e := range Engines {
		if want := e + ": not run: por conectar"; lines[i] != want {
			t.Fatalf("line %d = %q, want %q", i, lines[i], want)
		}
	}
}
