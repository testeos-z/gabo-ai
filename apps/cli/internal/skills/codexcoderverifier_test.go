package skills

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Intent 0039 S5, D5 (plan T5): the generated Codex coder drops the verifier
// launch and returns the five items instead. The shared template keeps the
// original text for Claude and Pi; the Codex runtime build swaps the two lines
// named by its fenced texts and nothing else.
const (
	codexCoderFromLaunch         = "You launch no agent except the fresh-context verifier below: you run"
	codexCoderFromVerifierPrefix = "- Before you open the PR, run the fresh-context verifier"
	codexCoderGolden             = "testdata/codex/gabo-coder.golden"
)

var codexCoderLaunchInstruction = regexp.MustCompile(`(?i)\blaunch(es)?\s+(a|an|the|it|one|any|your|this|another)\b`)

// codexFenceText returns the body of the fenced block with the given info
// string in the Codex runtime skill.
func codexFenceText(t *testing.T, doc, info string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "```"+info+"\n")
	if !ok {
		t.Fatalf("%s: no ```%s block", runtimeCodex, info)
	}
	body, _, ok := strings.Cut(rest, "\n```\n")
	if !ok {
		t.Fatalf("%s: ```%s block is not closed", runtimeCodex, info)
	}
	return body
}

// codexCoderBody applies the Codex runtime build to the shared gabo-coder
// template: the two verifier lines are replaced, every other byte is kept.
func codexCoderBody(t *testing.T) string {
	t.Helper()
	tmpl := agentTemplates(t)[templatesPrefix+"gabo-worker-coder.md"]
	if !strings.Contains(tmpl, codexCoderFromLaunch) {
		t.Fatal("shared gabo-coder template lost the launch sentence Codex swaps")
	}
	var verLine string
	for _, l := range strings.Split(tmpl, "\n") {
		if strings.HasPrefix(l, codexCoderFromVerifierPrefix) {
			verLine = l
		}
	}
	if verLine == "" {
		t.Fatal("shared gabo-coder template lost the verifier bullet Codex swaps")
	}
	doc := runtimeCodexDoc(t)
	body := strings.Replace(tmpl, codexCoderFromLaunch, codexFenceText(t, doc, "codex-coder-launch"), 1)
	return strings.Replace(body, verLine, codexFenceText(t, doc, "codex-coder-verifier"), 1)
}

// The Codex coder body equals the golden file: the swap is the one
// engine-conditional paragraph, nothing else differs from the template.
func TestCodexCoderBodyMatchesGolden(t *testing.T) {
	t.Parallel()
	want, err := os.ReadFile(codexCoderGolden)
	if err != nil {
		t.Fatal(err)
	}
	if got := codexCoderBody(t); got != string(want) {
		t.Errorf("Codex coder body differs from %s", codexCoderGolden)
	}
}

// No line of the Codex coder instructs launching an agent or a verifier: no
// imperative or present-tense "launch <a|the|it|...>" phrase.
func TestCodexCoderBodyLaunchesNoAgent(t *testing.T) {
	t.Parallel()
	for _, l := range strings.Split(codexCoderBody(t), "\n") {
		if codexCoderLaunchInstruction.MatchString(l) {
			t.Errorf("Codex coder line instructs a launch: %q", l)
		}
	}
}

// The Codex coder returns the five items instead of launching the verifier.
func TestCodexCoderReturnsTheFiveItems(t *testing.T) {
	t.Parallel()
	body := codexCoderBody(t)
	for _, s := range []string{"the task, its worktree, the exact candidate SHA, the acceptance criteria and your check evidence", "You launch no agent: you run the reviewer script yourself."} {
		if !strings.Contains(body, s) {
			t.Errorf("Codex coder body: missing %q", s)
		}
	}
}
