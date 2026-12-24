package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	piPM       = ".pi/agents/gabo-pm.md"
	piSettings = ".pi/subagents.json"
)

// piLocalProject is agentsProject with a team model for gabo-pm on Pi, so
// .pi/subagents.json gets a gabo default for it. The team model is fast.
func piLocalProject(t *testing.T, tier string) string {
	t.Helper()
	_, project := agentsProject(t)
	conf := readHere(t, project, "gabo.yaml")
	writeHere(t, project, "gabo.yaml", conf+"models:\n  agents:\n    gabo-pm: fast\n  tiers:\n    pi:\n      fast: "+tier+"\n")
	return project
}

// setLocalModel writes a local model and thinking line into the frontmatter of
// the Pi agent file, as a Pi tool would, and a local model into subagents.json.
func setLocalModel(t *testing.T, project, model string) {
	t.Helper()
	file := readHere(t, project, piPM)
	file = strings.Replace(file, "name: gabo-pm\n", "name: gabo-pm\nmodel: "+model+"\nthinking: high\n", 1)
	writeHere(t, project, piPM, file)
	writeHere(t, project, piSettings, "{\n  \"model_profiles\": {\n    \"gabo-pm\": {\"model\": \""+model+"\"}\n  }\n}\n")
}

// Intent 0047 S9, owner answer L8: a local model and thinking line in a Pi agent
// file and a local model in subagents.json survive a second and a third init
// after the values change; init exits as it does without them.
func TestPiLocalModelSurvivesRepeatedInit(t *testing.T) {
	project := piLocalProject(t, "opencode-go/x")
	if _, err := runHere(t, "init"); !engineFailureOnly(err) {
		t.Fatalf("first init: %v", err)
	}
	for _, model := range []string{"my/one", "my/two", "my/three"} {
		setLocalModel(t, project, model)
		out, err := runHere(t, "init")
		if !engineFailureOnly(err) {
			t.Fatalf("init with local model %s: %v\n%s", model, err, out)
		}
		if got := readHere(t, project, piPM); !strings.Contains(got, "model: "+model+"\nthinking: high\n") {
			t.Fatalf("local lines of the Pi agent file were not kept for %s:\n%s", model, got)
		}
		if got := readHere(t, project, piSettings); !strings.Contains(got, `"model": "`+model+`"`) {
			t.Fatalf("local model of subagents.json was not kept for %s:\n%s", model, got)
		}
		if strings.Contains(out, "! .pi/agents/gabo-pm.md") || strings.Contains(out, "edited since the last build") {
			t.Fatalf("a local model reads as an edit:\n%s", out)
		}
	}
}

// Intent 0047 S9, owner answer L8: a gabo default changes with the team config
// until somebody edits it; after the edit gabo keeps the value.
func TestPiTeamDefaultIsGaboUntilEdited(t *testing.T) {
	project := piLocalProject(t, "opencode-go/x")
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	if got := readHere(t, project, piSettings); !strings.Contains(got, `"model": "opencode-go/x"`) {
		t.Fatalf("first build wrote no team default:\n%s", got)
	}
	conf := readHere(t, project, "gabo.yaml")
	writeHere(t, project, "gabo.yaml", strings.Replace(conf, "opencode-go/x", "opencode-go/deep", 1))
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("build after the team changed: %v\n%s", err, out)
	}
	if got := readHere(t, project, piSettings); !strings.Contains(got, `"model": "opencode-go/deep"`) {
		t.Fatalf("gabo's own default did not follow the team config:\n%s", got)
	}
	setLocalModel(t, project, "my/local")
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("build over a local model: %v\n%s", err, out)
	}
	if got := readHere(t, project, piSettings); !strings.Contains(got, `"model": "my/local"`) {
		t.Fatalf("a local model was replaced by the team config:\n%s", got)
	}
}

// Intent 0047 S9, S15, owner answer L8: a body edit still fails with a local
// model in the file; the file keeps both.
func TestPiBodyEditWithLocalModelStillFails(t *testing.T) {
	project := piLocalProject(t, "opencode-go/x")
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	setLocalModel(t, project, "my/local")
	writeHere(t, project, piPM, readHere(t, project, piPM)+"hand edit\n")
	out, err := runHere(t, "agents", "build")
	if err == nil {
		t.Fatalf("an edited Pi agent file must exit 1; output:\n%s", out)
	}
	if !strings.Contains(out, "! "+piPM+" edited since the last build; left unchanged") {
		t.Fatalf("output does not name the edited file:\n%s", out)
	}
	if got := readHere(t, project, piPM); !strings.Contains(got, "model: my/local\n") || !strings.HasSuffix(got, "hand edit\n") {
		t.Fatalf("the edited file lost its bytes:\n%s", got)
	}
}

// Intent 0047 S9, S15, owner answer L8: a model line in a body is body text, so
// a file whose only added line is in the body is an edit.
func TestPiModelTextInTheBodyIsAnEdit(t *testing.T) {
	project := piLocalProject(t, "opencode-go/x")
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	writeHere(t, project, piPM, readHere(t, project, piPM)+"model: in the body\n")
	if out, err := runHere(t, "agents", "build"); err == nil {
		t.Fatalf("a model line in the body must be an edit; output:\n%s", out)
	}
}

// Intent 0047 S9, owner answer L8: a local line in a CRLF file keeps the file
// local; a file that is CRLF throughout differs in every line, so it is an edit.
func TestPiCRLFLocalLine(t *testing.T) {
	project := piLocalProject(t, "opencode-go/x")
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	mixed := strings.Replace(readHere(t, project, piPM), "name: gabo-pm\n", "name: gabo-pm\nmodel: my/local\r\n", 1)
	writeHere(t, project, piPM, mixed)
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("a CRLF local line in a LF file must not be an edit: %v\n%s", err, out)
	}
	if got := readHere(t, project, piPM); got != mixed {
		t.Fatalf("the CRLF local line was not kept:\n%q", got)
	}
	whole := strings.ReplaceAll(readHere(t, project, piPM), "\n", "\r\n")
	writeHere(t, project, piPM, whole)
	if out, err := runHere(t, "agents", "build"); err == nil {
		t.Fatalf("a file that is CRLF throughout is an edit; output:\n%s", out)
	}
}

// Intent 0047 S15, owner answer L8: a pre-lock Pi agent file with a local model
// is kept without the flag and replaced with it; the local lines are put back
// and the old copy is in the backup folder.
func TestPiPreLockFileKeepsItsLocalLines(t *testing.T) {
	project := piLocalProject(t, "opencode-go/x")
	if out, err := runHere(t, "agents", "build"); err != nil {
		t.Fatalf("first build: %v\n%s", err, out)
	}
	if err := os.Remove(filepath.Join(project, ".gabo", "agents.lock")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	const stamped = "---\nname: gabo-pm\ngabo-version: 0.22.0\nmodel: my/local\n---\nold body\n"
	writeHere(t, project, piPM, stamped)
	if out, err := runHere(t, "agents", "build"); err == nil {
		t.Fatalf("a pre-lock file without the flag must exit 1; output:\n%s", out)
	}
	if got := readHere(t, project, piPM); got != stamped {
		t.Fatalf("pre-lock file changed without the flag: %q", got)
	}
	if out, err := runHere(t, "agents", "build", "--replace-prelock"); err != nil {
		t.Fatalf("--replace-prelock: %v\n%s", err, out)
	}
	got := readHere(t, project, piPM)
	if got == stamped || !strings.Contains(got, "model: my/local\n") || strings.Contains(got, "gabo-version") {
		t.Fatalf("pre-lock file was not replaced with its local line kept:\n%s", got)
	}
	backups, _ := filepath.Glob(filepath.Join(project, ".gabo", "backup", "agents-*", filepath.FromSlash(piPM)))
	if len(backups) != 1 {
		t.Fatalf("backups of %s = %v, want one", piPM, backups)
	}
	if b, _ := os.ReadFile(backups[0]); string(b) != stamped {
		t.Fatalf("backup = %q, want the old bytes", b)
	}
}
