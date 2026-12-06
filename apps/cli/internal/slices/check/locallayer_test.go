package check

import (
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

const localFile = "/src/p/gabo.local.yaml"

// Intent 0034 S4: gabo check reads gabo.local.yaml and an unknown key fails
// naming the file and the key; a valid file passes.
func TestGaboCheckReadsTheLocalLayer(t *testing.T) {
	t.Parallel()
	three := []config.Layer{
		{Name: config.LayerUser, Path: userFile},
		{Name: config.LayerProject, Path: projectFile},
		{Name: config.LayerLocal, Path: localFile},
	}
	for name, tc := range map[string]struct {
		local string
		want  string
	}{
		"unknown key":        {"colour: blue\n", "✗ " + localFile + ": decode yaml: yaml: unmarshal errors:"},
		"credential":         {"review:\n  pi_credential_env: sk-abc123\n", "✗ " + localFile + ": review.pi_credential_env: "},
		"valid":              {"models:\n  coder: m\nprovider:\n  coder: p\n", ""},
		"valid engine-keyed": {"models:\n  claude:\n    coder: m\n    default: light\neffort:\n  codex:\n    pm: low\nlimits:\n  allowed_models:\n    claude: [m]\n", ""},
		"unknown engine":     {"models:\n  gemini:\n    coder: x\n", "field gemini not found"},
		"unknown role":       {"models:\n  claude:\n    planner: x\n", "field planner not found"},
		"credential model":   {"models:\n  claude:\n    coder: sk-abc123\n", "✗ " + localFile + ": models.claude.coder: "},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := Settings{Version: "1.2.3", Layers: three, Getenv: env("HOME", home), ReviewerDir: reviewerDir}
			rep, err := NewUseCase(project(), configFiles{projectFile: validConfig, localFile: tc.local}, goodUser(), s).Run()
			if err != nil {
				t.Fatalf("Run() error = %v", err)
			}
			if tc.want == "" {
				if rep.Failed {
					t.Fatalf("Failed = true, want a pass; output:\n%s", joined(rep))
				}
				return
			}
			if !rep.Failed || !strings.Contains(joined(rep), tc.want) || !strings.Contains(joined(rep), "✗ "+localFile+": ") {
				t.Fatalf("output:\n%s\nwant a failure containing %q", joined(rep), tc.want)
			}
		})
	}
}
