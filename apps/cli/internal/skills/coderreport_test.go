package skills

import (
	"strings"
	"testing"
)

// Intent 0027 S1, S2, S8, S12, S15, S18 (plan T9, intent 0041 S1): the coder
// report is one TOON outcome object. Its fields are named in the gabo-coder
// output contract and the agent template, so a coder cannot lose one silently.
var coderReportFields = []string{
	// S8: the block is complete and a field not produced never reads as a pass.
	"methodology report block",
	"A field you did not produce reads `not run: <reason>`, never as a pass",
	"one fenced `toon` block",
	// S1: ODD evidence.
	"`odd`",
	// S2: one spec entry per linked S#.
	"one `spec` entry per linked S#",
	"`covered`",
	"`not covered`",
	// S12: done contract on the task issue before the first commit.
	"before your first commit, write the done contract on the task issue",
	"`not provable: <reason>`",
	"`written on the task issue`",
	// S15: tests and integration with their results.
	"`tests`",
	"`integration`",
	"`not_applicable`",
	// S18: each review.checks command with its output and exit.
	"`checks`",
	"`exit`",
	"`output`",
	// S8: commits, verifier and the RDD outcome.
	"`commits`",
	"`verifier`",
	"`rdd`",
	"`outcome`",
	"`assessed`",
	"`risk`",
	"`review_due_reason`",
}

func TestCoderSkillNamesTheReportContract(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-coder/SKILL.md")
	requireIn(t, "gabo-coder/SKILL.md", doc, coderReportFields)
	_, contract, ok := strings.Cut(doc, "## Output Contract")
	if !ok {
		t.Fatal("gabo-coder/SKILL.md: no ## Output Contract section")
	}
	for _, s := range []string{"methodology report block", "one fenced `toon` block", "`checks`", "`spec`"} {
		if !strings.Contains(contract, s) {
			t.Errorf("gabo-coder/SKILL.md: the Output Contract does not hold %q", s)
		}
	}
}

func TestCoderTemplateNamesTheReportFields(t *testing.T) {
	t.Parallel()
	doc := agentTemplates(t)[templatesPrefix+"gabo-worker-coder.md"]
	for _, s := range []string{
		"one fenced `toon` block", "`odd`", "`spec`", "`contract`", "`tests`", "`integration`",
		"`checks`", "`commits`", "`rdd`", "`verifier`",
		"`not run: <reason>`",
		"write the done contract on the task issue before your first commit",
	} {
		if !strings.Contains(doc, s) {
			t.Errorf("gabo-coder template: missing %q", s)
		}
	}
}

// The catalog copies of the coder rules stay byte-identical: the codex plugin
// copy, the project copy and the built Claude Code agent (plan T2).
func TestCoderCopiesStayByteIdentical(t *testing.T) {
	t.Parallel()
	pairs := [][2]string{
		{"apps/cli/internal/skills/gabo-coder/SKILL.md", ".gabo/skills/gabo-coder/SKILL.md"},
		{"apps/cli/internal/skills/gabo-coder/SKILL.md", "plugins/codex/skills/gabo-coder/SKILL.md"},
		{"apps/cli/internal/skills/gabo-agent-templates/agents/gabo-worker-coder.md", ".gabo/skills/gabo-agent-templates/agents/gabo-worker-coder.md"},
		{"apps/cli/internal/skills/gabo-agent-templates/agents/gabo-worker-coder.md", "plugins/codex/skills/gabo-agent-templates/agents/gabo-worker-coder.md"},
	}
	for _, p := range pairs {
		if readRepoDoc(t, p[0]) != readRepoDoc(t, p[1]) {
			t.Errorf("%s differs from %s", p[1], p[0])
		}
	}
	// the built agent carries the TOON outcome block the template names (intent 0041 T9).
	built := readRepoDoc(t, ".claude/agents/gabo-coder.md")
	for _, s := range []string{"fenced `toon` block", "`odd`", "integer `exit`", "`rdd`"} {
		if !strings.Contains(built, s) {
			t.Errorf(".claude/agents/gabo-coder.md: missing %q (rebuild it from the template)", s)
		}
	}
}
