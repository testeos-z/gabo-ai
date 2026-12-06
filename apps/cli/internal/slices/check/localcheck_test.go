package check

import (
	"errors"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// fakeIndex answers whether a project-relative path is tracked by git.
type fakeIndex struct {
	tracked map[string]bool
	err     error
	asked   []string
}

func (f *fakeIndex) Tracked(rel string) (bool, error) {
	f.asked = append(f.asked, rel)
	return f.tracked[rel], f.err
}

func threeLayers() []config.Layer {
	return []config.Layer{
		{Name: config.LayerUser, Path: userFile},
		{Name: config.LayerProject, Path: projectFile},
		{Name: config.LayerLocal, Path: localFile},
	}
}

func runLocal(t *testing.T, files configFiles, idx IndexTracker) Report {
	t.Helper()
	s := Settings{Version: "1.2.3", Layers: threeLayers(), Getenv: env("HOME", home), ReviewerDir: reviewerDir, Index: idx}
	rep, err := NewUseCase(project(), files, goodUser(), s).Run()
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return rep
}

// Intent 0034 S6: gabo check fails, naming the file, when gabo.local.yaml is
// tracked by git.
func TestCheckFailsWhenTheLocalFileIsTracked(t *testing.T) {
	t.Parallel()
	files := configFiles{projectFile: validConfig, localFile: "models:\n  coder: m\n"}
	rep := runLocal(t, files, &fakeIndex{tracked: map[string]bool{"gabo.local.yaml": true}})
	wantFailed(t, rep, "✗ gabo.local.yaml is tracked by git; it is personal and must never be committed",
		"next: run git rm --cached gabo.local.yaml and keep it in .gitignore, then rerun gabo check")
}

// An untracked file, an unreadable index and a missing file do not fail.
func TestCheckPassesWhenTheLocalFileIsNotTracked(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		files configFiles
		idx   *fakeIndex
	}{
		"untracked":        {configFiles{projectFile: validConfig, localFile: ""}, &fakeIndex{}},
		"index unreadable": {configFiles{projectFile: validConfig, localFile: ""}, &fakeIndex{err: errors.New("not a git repository")}},
		"no local file":    {configFiles{projectFile: validConfig}, &fakeIndex{tracked: map[string]bool{"gabo.local.yaml": true}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rep := runLocal(t, tc.files, tc.idx)
			if rep.Failed {
				t.Fatalf("Failed = true, want a pass; output:\n%s", joined(rep))
			}
		})
	}
}

// Intent 0034 S8, D4: the project file's own class B default beyond its limits
// is an error naming the file, the key, the value and the limit.
func TestCheckFailsWhenTheProjectDefaultViolatesItsLimits(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		project string
		want    string
	}{
		"parallelism": {
			strings.Replace(validConfig, "parallelism: 3", "parallelism: 5", 1) + "limits:\n  max_parallelism: 3\n",
			"✗ " + projectFile + ": parallelism: value 5 is beyond limits.max_parallelism 3",
		},
		"engine": {
			validConfig + "limits:\n  allowed_engines: [codex]\n",
			"✗ " + projectFile + ": runtimes.coder: value claude is beyond limits.allowed_engines [codex]",
		},
		"provider": {
			validConfig + "provider:\n  coder: other\nlimits:\n  allowed_providers: [anthropic]\n",
			"✗ " + projectFile + ": provider.coder: value other is beyond limits.allowed_providers [anthropic]",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantFailed(t, runLocal(t, configFiles{projectFile: tc.project}, nil), tc.want, NextFixConfig)
		})
	}
}

// The same violation only in gabo.local.yaml is a warning and the check
// passes; a project within its limits passes.
func TestCheckWarnsOnAUserLayerLimitViolation(t *testing.T) {
	t.Parallel()
	limited := validConfig + "limits:\n  max_parallelism: 3\n"
	rep := runLocal(t, configFiles{projectFile: limited, localFile: "parallelism: 5\n"}, nil)
	if rep.Failed {
		t.Fatalf("Failed = true, want a pass with a warning; output:\n%s", joined(rep))
	}
	if want := "! " + localFile + ": key \"parallelism\" value 5 is beyond the team limit limits.max_parallelism 3"; !strings.Contains(joined(rep), want) {
		t.Fatalf("output:\n%s\nwant a warning containing %q", joined(rep), want)
	}
	if rep := runLocal(t, configFiles{projectFile: limited}, nil); rep.Failed {
		t.Fatalf("a project within its limits failed:\n%s", joined(rep))
	}
}

// Intent 0035 S8, D6: the project file's own model beyond limits.allowed_models
// is an error naming the file, the key, the value and the limit; the same value
// only in gabo.local.yaml is a warning and the check passes.
func TestCheckFailsWhenTheProjectModelViolatesAllowedModels(t *testing.T) {
	t.Parallel()
	limits := "limits:\n  allowed_models:\n    claude: [a]\n"
	for name, tc := range map[string]struct {
		project string
		want    string
	}{
		"engine-keyed": {
			validConfig + "models:\n  claude:\n    coder: c\n" + limits,
			"✗ " + projectFile + ": models.claude.coder: value c is beyond limits.allowed_models.claude [a]",
		},
		"scalar on the engine": {
			validConfig + "models:\n  coder: c\n" + limits,
			"✗ " + projectFile + ": models.coder: value c is beyond limits.allowed_models.claude [a]",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			wantFailed(t, runLocal(t, configFiles{projectFile: tc.project}, nil), tc.want, NextFixConfig)
		})
	}
}

func TestCheckPassesOnAllowedModelsWithinLimitsAndWarnsOnUserLayer(t *testing.T) {
	t.Parallel()
	limits := "limits:\n  allowed_models:\n    claude: [a]\n"
	for name, project := range map[string]string{
		"within the list": validConfig + "models:\n  claude:\n    coder: a\n" + limits,
		"no list":         validConfig + "models:\n  claude:\n    coder: c\n",
		"other engine":    validConfig + "models:\n  codex:\n    coder: c\n" + limits,
	} {
		if rep := runLocal(t, configFiles{projectFile: project}, nil); rep.Failed {
			t.Fatalf("%s: Failed = true, want a pass; output:\n%s", name, joined(rep))
		}
	}
	rep := runLocal(t, configFiles{projectFile: validConfig + limits, localFile: "models:\n  claude:\n    coder: c\n"}, nil)
	if rep.Failed {
		t.Fatalf("Failed = true, want a pass with a warning; output:\n%s", joined(rep))
	}
	want := "! " + localFile + ": key \"models.claude.coder\" value c is beyond the team limit limits.allowed_models.claude [a]"
	if !strings.Contains(joined(rep), want) {
		t.Fatalf("output:\n%s\nwant a warning containing %q", joined(rep), want)
	}
}
