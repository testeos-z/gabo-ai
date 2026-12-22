package agentsbuild_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

func execute(t *testing.T, p *agentsbuildtest.Project, renderers []agentsbuild.Renderer, args ...string) string {
	t.Helper()
	cmd := agentsbuild.NewCommand(func(context.Context) (*agentsbuild.UseCase, error) {
		return agentsbuild.NewUseCase(p.Tree, p, &kerneltest.AgentsLock{}, renderers, "1"), nil
	})
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetArgs(append([]string{"build"}, args...))
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	return out.String()
}

func TestBuildCommandPrintsNotesAndCounts(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{".gabo/engines.probe.json": probeJSON("pi", "fail")})
	want := "! pi: canary failed; prompts rendered inline\nclaude: 5 files\npi: 2 files\nshared: 3 files\nwrote .gabo/agents.lock\n"
	if got := execute(t, p, fakes()); got != want {
		t.Fatalf("output =\n%s\nwant\n%s", got, want)
	}
}

func TestBuildCommandEngineFlagAndNothingBuilt(t *testing.T) {
	t.Parallel()
	if got, want := execute(t, project(nil), fakes(), "--engine", "pi"), "pi: 2 files\nshared: 3 files\nwrote .gabo/agents.lock\n"; got != want {
		t.Fatalf("output =\n%s\nwant\n%s", got, want)
	}
	want := "! claude: renderer por conectar; its files were not built\nnothing written\n"
	if got := execute(t, project(nil), nil, "--engine", "claude"); got != want {
		t.Fatalf("output =\n%s\nwant\n%s", got, want)
	}
}
