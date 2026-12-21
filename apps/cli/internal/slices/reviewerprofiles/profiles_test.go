package reviewerprofiles

import (
	"strings"
	"testing"
)

const minimalTop = `# gabo project config, hand-written
repo:
  name: cappy-lab/vulcam
  integration_branch: dev
runtimes:
  coder: claude
  reviewer: claude
  assistant: claude
parallelism: 3
review:
  # the checks every PR runs
  checks:
    - go test ./...
  human_only_paths: [.github/]
`

// base is minimalTop with two profiles; the comment sits between them.
const base = minimalTop + `  profiles:
    - name: docs
      paths: ["docs/**"]
      rubric: docs
      checks: []
    # backend is the next profile
    - name: backend
      paths:
        - "apps/cli/**"
      checks:
        - go vet ./...
`

const tail = "\n# keep this comment\nmode: auto\n"

func ptr[T any](v T) *T { return &v }

func mustAdd(t *testing.T, src string, s Spec) string {
	t.Helper()
	out, err := AddProfile([]byte(src), s)
	if err != nil {
		t.Fatalf("AddProfile() error = %v", err)
	}
	return string(out)
}

func TestAddKeepsEveryOtherByte(t *testing.T) {
	t.Parallel()
	spec := Spec{Name: "tests", Paths: []string{"tests/**"}, Rubric: "code", Checks: []Check{{Command: "go test ./..."}}}
	block := `    - name: tests
      paths:
        - tests/**
      rubric: code
      checks:
        - go test ./...
`
	got := mustAdd(t, base+tail, spec)
	want := base + block + tail
	if got != want {
		t.Fatalf("AddProfile() =\n%s\nwant\n%s", got, want)
	}
}

func TestAddWithoutProfilesKeyCreatesIt(t *testing.T) {
	t.Parallel()
	src := base[:strings.Index(base, "  profiles:")]
	got := mustAdd(t, src, Spec{Name: "docs", Paths: []string{"docs/**"}, Full: true})
	want := src + `  profiles:
    - name: docs
      paths:
        - docs/**
      full: true
`
	if got != want {
		t.Fatalf("AddProfile() =\n%s\nwant\n%s", got, want)
	}
}

func TestEditChangesOnlyTheTarget(t *testing.T) {
	t.Parallel()
	got, err := EditProfile([]byte(base+tail), "backend", Patch{Rubric: ptr("code")})
	if err != nil {
		t.Fatalf("EditProfile() error = %v", err)
	}
	want := strings.Replace(base, "      paths:\n        - \"apps/cli/**\"\n      checks:\n", "      paths:\n        - apps/cli/**\n      rubric: code\n      checks:\n", 1) + tail
	if string(got) != want {
		t.Fatalf("EditProfile() =\n%s\nwant\n%s", got, want)
	}
}

func TestRemoveChangesOnlyTheTarget(t *testing.T) {
	t.Parallel()
	got, err := RemoveProfile([]byte(base+tail), "docs")
	if err != nil {
		t.Fatalf("RemoveProfile() error = %v", err)
	}
	want := strings.Replace(base, "    - name: docs\n      paths: [\"docs/**\"]\n      rubric: docs\n      checks: []\n", "", 1) + tail
	if string(got) != want {
		t.Fatalf("RemoveProfile() =\n%s\nwant\n%s", got, want)
	}
}

func TestRemoveLastProfileKeepsEmptyList(t *testing.T) {
	t.Parallel()
	src := minimalTop + "  profiles:\n    - name: docs\n      paths: [\"docs/**\"]\n      checks: []\n"
	got, err := RemoveProfile([]byte(src), "docs")
	if err != nil {
		t.Fatalf("RemoveProfile() error = %v", err)
	}
	if want := minimalTop + "  profiles: []\n"; string(got) != want {
		t.Fatalf("RemoveProfile() =\n%s\nwant\n%s", got, want)
	}
}

func TestInvalidWritesNothing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec Spec
		want string
	}{
		{"duplicate", Spec{Name: "docs", Paths: []string{"x/**"}, Checks: []Check{{Command: "go test ./..."}}}, "review.profiles[2]: name \"docs\" is used by another profile"},
		{"no paths", Spec{Name: "tests", Checks: []Check{{Command: "go test ./..."}}}, "review.profiles[2]: paths must list at least one glob"},
		{"checks and full", Spec{Name: "tests", Paths: []string{"x/**"}, Full: true, Checks: []Check{{Command: "go test ./..."}}}, "review.profiles[2]: set either checks or full: true, not both"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			fs := &memFS{data: []byte(base)}
			err := NewUseCase(fs, func() (string, error) { return "gabo.yaml", nil }).Add(tt.spec)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Add() error = %v, want %q", err, tt.want)
			}
			if fs.writes != 0 || string(fs.data) != base {
				t.Fatalf("file changed after a refused add: writes=%d", fs.writes)
			}
		})
	}
}

func TestCommentInsideTargetRefuses(t *testing.T) {
	t.Parallel()
	src := strings.Replace(base, "      rubric: docs\n", "      rubric: docs # docs rubric\n      # keep: this note\n", 1)
	if _, err := EditProfile([]byte(src), "docs", Patch{Rubric: ptr("code")}); err == nil || !strings.Contains(err.Error(), "edit it by hand") {
		t.Fatalf("EditProfile() error = %v, want a refusal that names the manual edit", err)
	}
	if _, err := RemoveProfile([]byte(src), "docs"); err == nil || !strings.Contains(err.Error(), "edit it by hand") {
		t.Fatalf("RemoveProfile() error = %v, want a refusal that names the manual edit", err)
	}
}

func TestEditUnknownNameFails(t *testing.T) {
	t.Parallel()
	fs := &memFS{data: []byte(base)}
	err := NewUseCase(fs, func() (string, error) { return "gabo.yaml", nil }).Edit("nope", Patch{Rubric: ptr("code")})
	if err == nil || !strings.Contains(err.Error(), "nope") || fs.writes != 0 {
		t.Fatalf("Edit() error = %v writes=%d", err, fs.writes)
	}
}

type memFS struct {
	data   []byte
	writes int
}

func (m *memFS) ReadFile(string) ([]byte, error) { return m.data, nil }
func (m *memFS) WriteFile(_ string, d []byte) error {
	m.writes++
	m.data = d
	return nil
}

func TestCommentOnTheTargetLineRefuses(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		strings.Replace(base, "      rubric: docs\n", "      rubric: docs # docs rubric\n", 1),
		strings.Replace(base, "    - name: docs\n", "    - name: docs # note\n", 1),
	} {
		if _, err := EditProfile([]byte(src), "docs", Patch{Rubric: ptr("code")}); err == nil || !strings.Contains(err.Error(), "edit it by hand") {
			t.Fatalf("EditProfile() error = %v, want a refusal for a trailing comment", err)
		}
		if _, err := RemoveProfile([]byte(src), "docs"); err == nil || !strings.Contains(err.Error(), "edit it by hand") {
			t.Fatalf("RemoveProfile() error = %v, want a refusal for a trailing comment", err)
		}
	}
}
