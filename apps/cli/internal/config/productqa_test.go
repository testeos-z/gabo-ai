package config

import (
	"slices"
	"strings"
	"testing"
)

// productQAYAML appends a review.product_qa block to minimal: its review block
// is the last key, so the block nests under it (intent 0048 S14, I0048V17).
func productQAYAML(block string) string {
	return minimal + "  product_qa:\n" + block
}

// validProductQA is the accept fixture of S14: the paths, one excluded glob,
// the build of the merge and the program the contract commands start with.
const validProductQA = `    paths: ["src/**"]
    exclude: ["src/gen/**"]
    build: go -C apps/cli build ./cmd/gabo
    program: bun run cli
`

// TestProductQAValidFixturePasses reads review.product_qa as S14 names it (I0048V17).
func TestProductQAValidFixturePasses(t *testing.T) {
	t.Parallel()
	cfg, err := Parse([]byte(productQAYAML(validProductQA)))
	if err != nil {
		t.Fatalf("Parse() error = %v, want none", err)
	}
	pq := cfg.Review.ProductQA
	if pq == nil {
		t.Fatal("Review.ProductQA = nil, want the key read")
	}
	if !slices.Equal(pq.Paths, []string{"src/**"}) || !slices.Equal(pq.Exclude, []string{"src/gen/**"}) ||
		pq.Build.Command != "go -C apps/cli build ./cmd/gabo" || pq.Program != "bun run cli" {
		t.Errorf("Review.ProductQA = %+v", *pq)
	}
}

// TestProductQABuildScriptForm accepts build as a check script with a timeout
// (TRD 9.3) and refuses a bad script name or timeout, in both validators (I0048V17).
func TestProductQABuildScriptForm(t *testing.T) {
	t.Parallel()
	doc := productQAYAML("    paths: [\"src/**\"]\n    build: {script: check-links --strict, timeout: 60}\n    program: bun run cli\n")
	cfg, err := Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse() error = %v, want none", err)
	}
	if cfg.Review.ProductQA.Build.Script == nil || *cfg.Review.ProductQA.Build.Script != "check-links --strict" {
		t.Errorf("Build.Script = %v, want check-links --strict", cfg.Review.ProductQA.Build.Script)
	}
	if err := ValidateSchema(SchemaProject, []byte(doc)); err != nil {
		t.Errorf("ValidateSchema() error = %v, want none", err)
	}
	for name, block := range map[string]string{
		"bad script name": "    paths: [\"src/**\"]\n    build: {script: Check}\n    program: bun run cli\n",
		"zero timeout":    "    paths: [\"src/**\"]\n    build: {script: check-links, timeout: 0}\n    program: bun run cli\n",
		"no script":       "    paths: [\"src/**\"]\n    build: {timeout: 5}\n    program: bun run cli\n",
	} {
		doc := productQAYAML(block)
		if _, err := Parse([]byte(doc)); err == nil {
			t.Errorf("%s: Parse() error = nil, want a refusal", name)
		}
		if err := ValidateSchema(SchemaProject, []byte(doc)); err == nil {
			t.Errorf("%s: ValidateSchema() error = nil, want a refusal", name)
		}
	}
}

// TestProductQABuildFieldTypes refuses a build script or timeout of the wrong type
// with its key, as the decoder does before any value rule (I0048V17).
func TestProductQABuildFieldTypes(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ block, want string }{
		"timeout not a number": {"    paths: [\"src/**\"]\n    build: {script: check-links, timeout: abc}\n    program: bun run cli\n", "review.product_qa.build.timeout: must be a whole number of seconds"},
		"exclude null":         {"    paths: [\"src/**\"]\n    exclude: null\n    build: git --version\n    program: bun run cli\n", "review.product_qa.exclude: must be a list of globs"},
		"script not a string":  {"    paths: [\"src/**\"]\n    build: {script: 5}\n    program: bun run cli\n", "review.product_qa.build.script: must be a string"},
	} {
		_, err := Parse([]byte(productQAYAML(tc.block)))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: Parse() error = %v, want it to contain %q", name, err, tc.want)
		}
	}
}

// TestProductQAAbsentIsNil keeps a config without the key as it was (S14, I0048V17).
func TestProductQAAbsentIsNil(t *testing.T) {
	t.Parallel()
	cfg, err := Parse([]byte(minimal))
	if err != nil {
		t.Fatalf("Parse() error = %v, want none", err)
	}
	if cfg.Review.ProductQA != nil {
		t.Errorf("Review.ProductQA = %+v, want nil without the key", *cfg.Review.ProductQA)
	}
}

// TestProductQAValueRulesAgreeWithSchema: each value the Go validation refuses
// is refused by the schema too, and the Go line names its key (I0048V17).
func TestProductQAValueRulesAgreeWithSchema(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ block, want string }{
		"empty paths":        {"    paths: []\n    build: git --version\n    program: git\n", "review.product_qa.paths: must list at least one glob"},
		"absolute path":      {"    paths: [\"/src/**\"]\n    build: git --version\n    program: git\n", "review.product_qa.paths: entry \"/src/**\" must be a relative repository path"},
		"escaping path":      {"    paths: [\"../x/**\"]\n    build: git --version\n    program: git\n", "review.product_qa.paths: entry \"../x/**\" must be a relative repository path"},
		"escaping exclude":   {"    paths: [\"src/**\"]\n    exclude: [\"../x\"]\n    build: git --version\n    program: git\n", "review.product_qa.exclude: entry \"../x\" must be a relative repository path"},
		"blank build":        {"    paths: [\"src/**\"]\n    build: \"  \"\n    program: git\n", "review.product_qa.build: must be one check command on one line"},
		"missing program":    {"    paths: [\"src/**\"]\n    build: git --version\n", "review.product_qa.program: must be the words a contract command starts with"},
		"program with shell": {"    paths: [\"src/**\"]\n    build: git --version\n    program: \"bun run cli; rm\"\n", "review.product_qa.program: must be the words a contract command starts with"},
	}
	for name, tc := range cases {
		doc := productQAYAML(tc.block)
		if err := ValidateSchema(SchemaProject, []byte(doc)); err == nil {
			t.Errorf("%s: ValidateSchema() error = nil, want a refusal", name)
		}
		_, err := Parse([]byte(doc))
		if err == nil {
			t.Errorf("%s: Parse() error = nil, want a refusal", name)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: Parse() error = %v, want it to contain %q", name, err, tc.want)
		}
	}
}

// TestProductQAShapeNamesItsKey: a value of the wrong type fails the schema
// line that names review.product_qa, before any Go rule runs (I0048V17).
func TestProductQAShapeNamesItsKey(t *testing.T) {
	t.Parallel()
	shapes := map[string]string{
		"paths is a number": "    paths: 5\n    build: git --version\n    program: git\n",
		"paths is a string": "    paths: src/**\n    build: git --version\n    program: git\n",
	}
	for name, block := range shapes {
		err := ValidateSchema(SchemaProject, []byte(productQAYAML(block)))
		if err == nil || !strings.Contains(err.Error(), "review.product_qa") {
			t.Errorf("%s: ValidateSchema() error = %v, want a line naming review.product_qa", name, err)
		}
		// gabo check decodes before it validates: the decoder names the key too.
		_, err = Parse([]byte(productQAYAML(block)))
		if err == nil || !strings.Contains(err.Error(), "review.product_qa.paths: must be a list of globs") {
			t.Errorf("%s: Parse() error = %v, want the decoder to name review.product_qa.paths", name, err)
		}
	}
}

// TestProductQAGlobSyntax refuses a glob path.Match cannot read, with its key, and
// accepts a class that starts with ! (path.Match has no negation with !) (I0048V17).
func TestProductQAGlobSyntax(t *testing.T) {
	t.Parallel()
	doc := productQAYAML("    paths: [\"src/[ab\"]\n    build: git --version\n    program: git\n")
	if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), "review.product_qa.paths") {
		t.Errorf("unclosed class: Parse() error = %v, want review.product_qa.paths named", err)
	}
	ok := productQAYAML("    paths: [\"src/[!x]pp.txt\"]\n    build: git --version\n    program: git\n")
	if _, err := Parse([]byte(ok)); err != nil {
		t.Errorf("class with !: Parse() error = %v, want none", err)
	}
}

// withReview is the base document of the S14 forms: minimal up to its review key, then body.
func withReview(body string) string {
	return minimal + body
}

// TestProductQAYAMLForms reads review.product_qa in each YAML form the loader accepts,
// and refuses a duplicate key (I0048V17). The loader is the only reader of the key.
func TestProductQAYAMLForms(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		doc     string
		paths   []string
		exclude []string
		build   string
		program string
		wantErr bool
	}{
		"block":                {doc: withReview("  product_qa:\n    paths: [\"src/**\"]\n    build: git --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"quoted key":           {doc: withReview("  \"product_qa\":\n    paths: [\"src/**\"]\n    build: git --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"space before colon":   {doc: withReview("  product_qa :\n    paths: [\"src/**\"]\n    build: git --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"anchor on paths":      {doc: withReview("  product_qa:\n    paths: &p [\"src/**\"]\n    build: git --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"list with a class":    {doc: withReview("  product_qa:\n    paths: [\"src/[a]pp.txt\",\n      \"lib/**\"]\n    build: git --version\n    program: git\n"), paths: []string{"src/[a]pp.txt", "lib/**"}, build: "git --version", program: "git"},
		"explicit key":         {doc: withReview("  ? product_qa\n  :\n    paths: [\"src/**\"]\n    build: git --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"one-line flow":        {doc: withReview("  product_qa: {paths: [\"src/**\"], build: git --version, program: git}\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"one-line review flow": {doc: head0() + "review: {checks: [go test ./...], human_only_paths: [.github/], product_qa: {paths: [\"src/**\"], build: git --version, program: git}}\n", paths: []string{"src/**"}, build: "git --version", program: "git"},
		"folded build":         {doc: withReview("  product_qa:\n    paths: [\"src/**\"]\n    build: >-\n      git --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"build on two lines":   {doc: withReview("  product_qa:\n    paths: [\"src/**\"]\n    build: git\n      --version\n    program: git\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"crlf line ends":       {doc: strings.ReplaceAll(withReview("  product_qa:\n    paths: [\"src/**\"]\n    build: git --version\n    program: git\n"), "\n", "\r\n"), paths: []string{"src/**"}, build: "git --version", program: "git"},
		"alias":                {doc: withReview("  product_qa:\n    paths: &p [\"src/**\"]\n    exclude: *p\n    build: git --version\n    program: git\n"), paths: []string{"src/**"}, exclude: []string{"src/**"}, build: "git --version", program: "git"},
		"duplicate key":        {doc: withReview("  product_qa:\n    paths: [\"src/**\"]\n    paths: [\"lib/**\"]\n    build: git --version\n    program: git\n"), wantErr: true},
	}
	for name, tc := range cases {
		cfg, err := Parse([]byte(tc.doc))
		if tc.wantErr {
			if err == nil {
				t.Errorf("%s: Parse() error = nil, want a refusal", name)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: Parse() error = %v, want none", name, err)
			continue
		}
		pq := cfg.Review.ProductQA
		if pq == nil {
			t.Errorf("%s: Review.ProductQA = nil, want the key read", name)
			continue
		}
		if !slices.Equal(pq.Paths, tc.paths) || !slices.Equal(pq.Exclude, tc.exclude) ||
			pq.Build.Command != tc.build || pq.Program != tc.program {
			t.Errorf("%s: Review.ProductQA = %+v, want paths %v exclude %v build %q program %q",
				name, *pq, tc.paths, tc.exclude, tc.build, tc.program)
		}
	}
}

// head0 is minimal up to its review key.
func head0() string {
	head, _, _ := strings.Cut(minimal, "review:\n")
	return head
}

// TestProductQASegmentGlobs refuses a glob whose class spans a slash, as the plan does
// segment by segment, so gabo check names the key and the plan never fails later (I0048V17).
func TestProductQASegmentGlobs(t *testing.T) {
	t.Parallel()
	doc := productQAYAML("    paths: [\"src/[a/b]\"]\n    build: git --version\n    program: git\n")
	if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), "review.product_qa.paths") {
		t.Errorf("class across a slash: Parse() error = %v, want review.product_qa.paths named", err)
	}
	doc = productQAYAML("    paths: [\"src/**\"]\n    exclude: [\"src/[a/b]\"]\n    build: git --version\n    program: git\n")
	if _, err := Parse([]byte(doc)); err == nil || !strings.Contains(err.Error(), "review.product_qa.exclude") {
		t.Errorf("exclude class across a slash: Parse() error = %v, want review.product_qa.exclude named", err)
	}
}
