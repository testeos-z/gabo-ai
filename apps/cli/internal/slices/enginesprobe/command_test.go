package enginesprobe

import (
	"bytes"
	"context"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
)

func TestProbeCommandPrintsOneLinePerEngineAndExitsZeroOnAnUntrustedCodex(t *testing.T) {
	t.Parallel()
	fs := &kerneltest.FS{}
	factory := func(context.Context) (*UseCase, error) {
		return newUC(fs, &fakeScratch{},
			&fakeDriver{name: "claude", version: "2.1.0", checks: allPass},
			&fakeDriver{name: "codex", version: "0.50.0", untrusted: true},
		), nil
	}
	cmd := NewCommand(factory)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"probe"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v, want exit 0", err)
	}
	want := "claude 2.1.0: symlinked_agent pass, no_model_inherits pass, launch_model_channel pass, pointer_canary pass\n" +
		"codex: not run: trust /home/dev/.local/share/gabo/probe/codex first\n" +
		"wrote .gabo/engines.probe.json\n"
	if out.String() != want {
		t.Fatalf("output =\n%s\nwant\n%s", out.String(), want)
	}
}

func TestProbeCommandEngineFlagProbesOnlyThatEngine(t *testing.T) {
	t.Parallel()
	claude := &fakeDriver{name: "claude", version: "1", checks: allPass}
	pi := &fakeDriver{name: "pi", version: "1", checks: allPass}
	factory := func(context.Context) (*UseCase, error) {
		return newUC(&kerneltest.FS{}, &fakeScratch{}, claude, pi), nil
	}
	cmd := NewCommand(factory)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"probe", "--engine", "pi"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(claude.probed) != 0 || len(pi.probed) != 1 {
		t.Fatalf("probed claude %d, pi %d; want 0 and 1", len(claude.probed), len(pi.probed))
	}
}
