package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// S27 point 3: gabo outcome validate <file> exits 0 on a valid file and 1 on an
// invalid one, printing each failing field. Tested through the CLI.
func TestOutcomeValidate(t *testing.T) {
	t.Parallel()
	valid, err := os.ReadFile(filepath.Join("..", "..", "internal", "outcome", "testdata", "valid.json"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	validPath := filepath.Join(dir, "valid.json")
	invalidPath := filepath.Join(dir, "invalid.json")
	// Drop the odd and rdd fields and break the contract value.
	invalid := strings.NewReplacer(
		`"odd": {`, `"odd_removed": {`,
		`"contract": "written on the task issue"`, `"contract": "done"`,
	).Replace(string(valid))
	if err := os.WriteFile(validPath, valid, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalidPath, []byte(invalid), 0o600); err != nil {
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
		for _, want := range []string{"odd", "contract"} {
			if !strings.Contains(msg, want) {
				t.Fatalf("error does not name %s:\n%s", want, msg)
			}
		}
	})

	t.Run("missing file exits 1", func(t *testing.T) {
		t.Parallel()
		root := newRootCommand(deps{version: "1.2.3"})
		root.SetOut(&bytes.Buffer{})
		root.SetArgs([]string{"outcome", "validate", filepath.Join(dir, "absent.json")})
		err := root.Execute()
		if err == nil || exitCode(&bytes.Buffer{}, err) != 1 {
			t.Fatalf("missing file: err = %v", err)
		}
	})
}
