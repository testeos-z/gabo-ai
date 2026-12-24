package skills

import (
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
	tmpl := canonicalPrompts(t)[promptsPrefix+"gabo-worker-coder.md"]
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
