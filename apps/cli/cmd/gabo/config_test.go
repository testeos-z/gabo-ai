package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const configProject = `version: 1
repo:
  name: o/r
  integration_branch: dev
runtimes:
  coder: claude
  reviewer: claude
  assistant: claude
parallelism: 3
review:
  checks: [go test ./...]
  human_only_paths: [.github/]
limits:
  allowed_engines: [claude, codex]
`

// configEnv writes a project, a global user file and a project-local file in
// scratch dirs, points the process at them and returns the project dir.
func configEnv(t *testing.T, global, local string) string {
	t.Helper()
	scratch := t.TempDir()
	project := filepath.Join(scratch, "project")
	cfgHome := filepath.Join(scratch, "xdg")
	for _, d := range []string{project, filepath.Join(cfgHome, "gabo")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string) {
		if s == "" {
			return
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(project, "gabo.yaml"), configProject)
	write(filepath.Join(cfgHome, "gabo", "config.yaml"), global)
	write(filepath.Join(project, "gabo.local.yaml"), local)
	t.Setenv("XDG_CONFIG_HOME", cfgHome)
	t.Setenv("HOME", scratch)
	t.Chdir(project)
	return project
}

func runConfig(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := newRootCommand(deps{version: "1.2.3"})
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(append([]string{"config"}, args...))
	err = root.Execute()
	return out.String(), errOut.String(), err
}

// S11, T7: one line per class B and C key, `<key>\t<value>\t<source>`, in the
// effective values after the limits.
func TestConfigShowPrintsOneLinePerKeyWithItsSource(t *testing.T) {
	configEnv(t, "models:\n  coder: global-model\nalias: Leo\nparallelism: 2\nruntimes:\n  coder: pi\n", "models:\n  coder: local-model\n")
	stdout, _, err := runConfig(t, "show")
	if err != nil {
		t.Fatalf("config show: %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
	got := map[string]string{}
	for _, l := range lines {
		f := strings.Split(l, "\t")
		if f[0] == "models.claude.coder" {
			// The one engine-keyed row (scalar models.coder resolves to it) has a
			// fourth column, the apply channel (intent 0035 S11).
			if l != "models.claude.coder\tlocal-model\tlocal\tnot applied at launch: alias only" {
				t.Errorf("engine-keyed row = %q", l)
			}
			continue
		}
		if len(f) != 3 {
			t.Fatalf("line %q is not <key>\\t<value>\\t<source>", l)
		}
		if _, dup := got[f[0]]; dup {
			t.Fatalf("key %s twice", f[0])
		}
		got[f[0]] = f[1] + "\t" + f[2]
	}
	if len(lines) != 20 {
		t.Errorf("%d lines, want 20 (11 class B and 8 class C keys, one engine-keyed row):\n%s", len(lines), stdout)
	}
	for key, want := range map[string]string{
		"models.coder":       "local-model\tlocal",
		"alias":              "Leo\tuser",
		"reading.languages":  "\tdefault",
		"parallelism":        "2\tuser",
		"runtimes.coder":     "claude\tproject", // pi is beyond limits.allowed_engines
		"runtimes.assistant": "claude\tproject",
		"tone":               "\tdefault",
	} {
		if got[key] != want {
			t.Errorf("%s = %q, want %q", key, got[key], want)
		}
	}
	for key := range got {
		if strings.HasPrefix(key, "review.") || key == "mode" || strings.Contains(key, "secret") || strings.Contains(key, "token") {
			t.Errorf("key %s is not a class B or C key", key)
		}
	}
}

func TestConfigShowOfOneKeyPrintsOnlyThatLine(t *testing.T) {
	configEnv(t, "alias: Leo\n", "")
	stdout, _, err := runConfig(t, "show", "alias")
	if err != nil {
		t.Fatalf("config show alias: %v", err)
	}
	if stdout != "alias\tLeo\tuser\n" {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestConfigShowRefusesAKeyThatIsNotClassBOrC(t *testing.T) {
	configEnv(t, "", "")
	for _, key := range []string{"review.auto_merge", "nope"} {
		stdout, _, err := runConfig(t, "show", key)
		if err == nil || stdout != "" {
			t.Errorf("show %s: err = %v, stdout = %q, want an error and no output", key, err, stdout)
		}
	}
}

// The command warns on stderr and keeps stdout to the lines.
func TestConfigShowWarnsOnStderr(t *testing.T) {
	configEnv(t, "review:\n  auto_merge: false\n", "")
	stdout, stderr, err := runConfig(t, "show")
	if err != nil {
		t.Fatalf("config show: %v", err)
	}
	if !strings.Contains(stderr, "team-locked") || strings.Contains(stdout, "team-locked") {
		t.Fatalf("stderr = %q, stdout = %q", stderr, stdout)
	}
}

// T7: read-only. Nothing is written in the project, HOME or the config dir.
func TestConfigShowChangesNothing(t *testing.T) {
	project := configEnv(t, "alias: Leo\n", "tone: calm\n")
	home, xdg := os.Getenv("HOME"), os.Getenv("XDG_CONFIG_HOME")
	before := []map[string]string{snapshot(t, project), snapshot(t, home), snapshot(t, xdg)}
	if _, _, err := runConfig(t, "show"); err != nil {
		t.Fatal(err)
	}
	after := []map[string]string{snapshot(t, project), snapshot(t, home), snapshot(t, xdg)}
	for i := range before {
		if len(before[i]) != len(after[i]) {
			t.Fatalf("tree %d changed: %v -> %v", i, before[i], after[i])
		}
		for p, v := range before[i] {
			if after[i][p] != v {
				t.Fatalf("%s changed", p)
			}
		}
	}
}

// Without any config file every key reads as its default and the command succeeds.
func TestConfigShowWithoutAConfigFileReadsDefaults(t *testing.T) {
	project := configEnv(t, "", "")
	if err := os.Remove(filepath.Join(project, "gabo.yaml")); err != nil {
		t.Fatal(err)
	}
	stdout, _, err := runConfig(t, "show", "parallelism")
	if err != nil || stdout != "parallelism\t\tdefault\n" {
		t.Fatalf("stdout = %q, err = %v", stdout, err)
	}
}
