package config

import (
	"strings"
	"testing"
)

// profilesYAML appends a review.profiles list to minimal (its review block is
// the last key, so the list nests under it).
func profilesYAML(profiles string) string {
	return minimal + "  profiles:\n" + profiles
}

// validProfiles is the accept fixture of S1 and D3: a profile with checks
// (one command, one script with a timeout), a profile with an empty check
// list and a rubric, and a profile that needs everything.
const validProfiles = `    - name: docs
      paths: ["docs/**"]
      exclude: ["docs/private/**"]
      checks: []
      rubric: docs
    - name: go
      paths: ["apps/cli/**"]
      checks:
        - go -C apps/cli vet ./...
        - script: check-links --strict
          timeout: 120
      rubric: code
    - name: everything
      paths: ["**"]
      full: true
`

func TestReviewProfilesValidFixturePasses(t *testing.T) {
	t.Parallel()
	if _, err := Parse([]byte(profilesYAML(validProfiles))); err != nil {
		t.Fatalf("Parse() error = %v, want none", err)
	}
}

// Each invalid case of S1 names its profile index and its reason.
func TestReviewProfilesInvalidCasesNameTheProfile(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		profiles string
		want     string
	}{
		{"missing paths", `    - name: docs
      checks: []
`, "review.profiles[0]: paths must list at least one glob"},
		{"duplicate name", `    - name: docs
      paths: ["docs/**"]
      checks: []
    - name: docs
      paths: ["x/**"]
      checks: []
`, "review.profiles[1]: name \"docs\" is used by another profile"},
		{"bad name", `    - name: Docs
      paths: ["docs/**"]
      checks: []
`, "review.profiles[0]: name \"Docs\" must be lower case letters, digits and dashes"},
		{"checks and full", `    - name: docs
      paths: ["docs/**"]
      checks: []
      full: true
`, "review.profiles[0]: set either checks or full: true, not both"},
		{"full false", `    - name: docs
      paths: ["docs/**"]
      full: false
`, "review.profiles[0]: full must be true when set; remove it to list checks"},
		{"neither checks nor full", `    - name: docs
      paths: ["docs/**"]
`, "review.profiles[0]: set checks or full: true"},
		{"unknown rubric", `    - name: docs
      paths: ["docs/**"]
      checks: []
      rubric: frontend
`, "review.profiles[0]: rubric \"frontend\" is unknown; use one of code, design, e2e, docs"},
		{"non-positive timeout", `    - name: go
      paths: ["apps/cli/**"]
      checks:
        - script: check-links
          timeout: 0
`, "review.profiles[0]: timeout must be a positive number of seconds"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Parse([]byte(profilesYAML(tt.profiles)))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Parse() error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

// D3: full is a typed boolean; a string with another meaning is rejected.
func TestReviewProfilesFullIsABoolean(t *testing.T) {
	t.Parallel()
	_, err := Parse([]byte(profilesYAML(`    - name: everything
      paths: ["**"]
      full: "yes"
`)))
	if err == nil {
		t.Fatal("Parse() accepted full: \"yes\", want an error")
	}
}

// The project JSON Schema accepts the valid fixture and rejects the shape
// errors of a profile (types and unknown keys). The value rules (required
// keys, names, rubric, checks or full) are gabo check's, so each error names
// its profile index (S1).
func TestReviewProfilesSchemaAgreesWithParse(t *testing.T) {
	t.Parallel()
	if err := ValidateSchema(SchemaProject, []byte(profilesYAML(validProfiles))); err != nil {
		t.Fatalf("schema rejects the valid fixture: %v", err)
	}
	bad := map[string]string{
		"paths as string": `    - name: docs
      paths: "docs/**"
      checks: []
`,
		"full as string": `    - name: everything
      paths: ["**"]
      full: "yes"
`,
		"unknown key": `    - name: docs
      paths: ["docs/**"]
      checks: []
      colour: blue
`,
	}
	for name, profiles := range bad {
		if err := ValidateSchema(SchemaProject, []byte(profilesYAML(profiles))); err == nil {
			t.Errorf("%s: schema accepted an invalid profile", name)
		}
	}
}
