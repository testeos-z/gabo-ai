package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
)

// fixturePath is one outcome fixture of the internal package.
func fixturePath(name string) string {
	return filepath.Join("..", "..", "internal", "outcome", "testdata", name)
}

// toonOf encodes one JSON outcome document as the TOON object the command reads (0041/S1).
func toonOf(t *testing.T, doc []byte) []byte {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		t.Fatal(err)
	}
	b, err := outcome.EncodeTOON(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// toonFile writes the TOON form of one fixture into a temporary directory and returns its path.
func toonFile(t *testing.T, name string) string {
	t.Helper()
	doc, err := os.ReadFile(fixturePath(name))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), strings.TrimSuffix(name, ".json")+".toon")
	if err := os.WriteFile(path, toonOf(t, doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// S27 point 3: gabo outcome validate <file> exits 0 on a valid file and 1 on an
// invalid one, printing each failing field. Tested through the CLI. The file is TOON (0041/S1).
func TestOutcomeValidate(t *testing.T) {
	t.Parallel()
	valid, err := os.ReadFile(fixturePath("valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	validPath := filepath.Join(dir, "valid.toon")
	invalidPath := filepath.Join(dir, "invalid.toon")
	// Break the contract value.
	invalid := strings.NewReplacer(
		`"odd": {`, `"odd_removed": {`,
		`"contract": "written on the task issue"`, `"contract": "done"`,
	).Replace(string(valid))
	if err := os.WriteFile(validPath, toonOf(t, valid), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalidPath, toonOf(t, []byte(invalid)), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("valid file exits 0", func(t *testing.T) {
		t.Parallel()
		var out bytes.Buffer
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&out)
		root.SetArgs([]string{"outcome", "validate", validPath})
		if err := root.Execute(); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
	})

	t.Run("invalid file exits 1 and names each failing field", func(t *testing.T) {
		t.Parallel()
		var out bytes.Buffer
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&out)
		root.SetArgs([]string{"outcome", "validate", invalidPath})
		err := root.Execute()
		if err == nil {
			t.Fatal("Execute() error = nil for an invalid outcome")
		}
		if code := exitCode(&bytes.Buffer{}, err); code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
		msg := err.Error()
		for _, want := range []string{"contract"} {
			if !strings.Contains(msg, want) {
				t.Fatalf("error does not name %s:\n%s", want, msg)
			}
		}
	})

	t.Run("bare not run verifier exits 1 naming verifier", func(t *testing.T) {
		t.Parallel()
		bare := strings.Replace(string(valid), `"verifier": "not run: launched by the assistant on the head SHA"`, `"verifier": "not run:"`, 1)
		if bare == string(valid) {
			t.Fatal("fixture has no verifier line to replace")
		}
		path := filepath.Join(t.TempDir(), "bare.toon")
		if err := os.WriteFile(path, toonOf(t, []byte(bare)), 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&out)
		root.SetArgs([]string{"outcome", "validate", path})
		err := root.Execute()
		if err == nil || exitCode(&bytes.Buffer{}, err) != 1 {
			t.Fatalf("bare verifier: err = %v, want exit 1", err)
		}
		if !strings.Contains(err.Error(), "verifier") {
			t.Fatalf("error does not name verifier: %v", err)
		}
	})

	t.Run("missing file exits 1", func(t *testing.T) {
		t.Parallel()
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&bytes.Buffer{})
		root.SetArgs([]string{"outcome", "validate", filepath.Join(dir, "absent.toon")})
		err := root.Execute()
		if err == nil || exitCode(&bytes.Buffer{}, err) != 1 {
			t.Fatalf("missing file: err = %v", err)
		}
	})
}

// S1: a TOON syntax error exits 1 and names the failing line.
func TestOutcomeValidateNamesTheTOONSyntaxLine(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "broken.toon")
	if err := os.WriteFile(path, []byte("status: HANDED\ntask: T34\nchecks[2]: only-one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := newRootCommand(deps{version: "1.2.3"})
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"outcome", "validate", path})
	err := root.Execute()
	if err == nil || exitCode(&bytes.Buffer{}, err) != 1 {
		t.Fatalf("Execute() = %v, want exit 1", err)
	}
	if !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("error does not name line 3: %v", err)
	}
}

// --spec <S#> (repeatable) requires a spec entry for each linked S#.
func TestOutcomeValidateSpecFlag(t *testing.T) {
	t.Parallel()
	path := toonFile(t, "valid.json")
	run := func(args ...string) error {
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&bytes.Buffer{})
		root.SetArgs(append([]string{"outcome", "validate"}, args...))
		return root.Execute()
	}
	if err := run("--spec", "S27", "--spec", "S7", path); err != nil {
		t.Fatalf("covered specs: %v", err)
	}
	err := run("--spec", "S4", path)
	if err == nil || !strings.Contains(err.Error(), "spec: S4 entry missing") {
		t.Fatalf("missing spec: err = %v, want spec: S4 entry missing", err)
	}
	if err := run("--spec", "4", path); err == nil || !strings.Contains(err.Error(), "--spec") {
		t.Fatalf("malformed spec id: err = %v, want a --spec refusal", err)
	}
}

// 0041 S2 and S3: the fixtures the done contract names, through the CLI.
func TestOutcomeValidateFixtures(t *testing.T) {
	t.Parallel()
	cases := []struct {
		file    string
		wantErr string
	}{
		{"minimal.json", ""},
		{"extra-fields.json", ""},
		{"missing-model.json", "model"},
		{"open-questions.json", ""},
		{"open-question-no-blocks.json", "blocks"},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			root := newRootCommand(deps{version: "1.2.3"})
			root.SetOut(&out)
			root.SetArgs([]string{"outcome", "validate", toonFile(t, c.file)})
			err := root.Execute()
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("Execute() error = %v", err)
				}
				return
			}
			if err == nil || exitCode(&bytes.Buffer{}, err) != 1 || !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("err = %v, want exit 1 naming %s", err, c.wantErr)
			}
		})
	}
}
