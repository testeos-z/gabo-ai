package skills

import (
	"strings"
	"testing"
)

// step6 returns step 6 of the gabo-cycle execution steps (one line).
func step6(t *testing.T, doc string) string {
	t.Helper()
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "6. On each outcome") {
			return line
		}
	}
	t.Fatal("gabo-cycle/SKILL.md: no step 6 (`6. On each outcome`)")
	return ""
}

// Intent 0027 S18 (plan T9): the done gate reads the outcome object only.
func TestCycleStep6DoneGate(t *testing.T) {
	t.Parallel()
	s := step6(t, readCatalog(t, "gabo-cycle/SKILL.md"))
	for _, want := range []string{
		"done gate",
		"`gabo outcome validate`",
		"`checks`",
		"each `review.checks` command of `gabo.yaml`",
		"`refused: <command>`",
		"`refused: exit missing for <command>`",
		"`passed`",
		"A refused task does not close",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("gabo-cycle step 6: done gate lacks %q", want)
		}
	}
}

// Intent 0027 S19 (plan T9): the report gate reads the object fields.
func TestCycleStep6ReportGate(t *testing.T) {
	t.Parallel()
	s := step6(t, readCatalog(t, "gabo-cycle/SKILL.md"))
	for _, want := range []string{
		"report gate",
		"`odd`", "`spec`", "`rdd`", "`contract`", "`tests`", "`integration`", "`commits`", "`verifier`",
		"`refused: <field> missing`",
		"`not_applicable`",
		"`not run: <reason>` passes the gate",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("gabo-cycle step 6: report gate lacks %q", want)
		}
	}
}

// Plan T9 (0040 S19, 0041 S1): no gate reads a prose line of the report; a
// missing or invalid object is refused, never DONE.
func TestCycleStep6ReadsTheObjectOnly(t *testing.T) {
	t.Parallel()
	s := step6(t, readCatalog(t, "gabo-cycle/SKILL.md"))
	for _, want := range []string{
		"no gate reads a prose line",
		"`refused: outcome object missing`",
		"`refused: outcome invalid: <first failing field>`",
		"one fenced `toon` block",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("gabo-cycle step 6: object gate lacks %q", want)
		}
	}
	for _, old := range []string{"labeled", "`odd: RED", "`check: <command", "until then a missing", "RDD line missing", "verifier line missing"} {
		if strings.Contains(s, old) {
			t.Errorf("gabo-cycle step 6 still reads prose: %q", old)
		}
	}
}

// The gates run on the outcome text, before the Task Close writes DONE: the
// cycle never writes DONE (D23), so a refused task is held or reopened.
func TestCycleStep6GatesRunBeforeTheClose(t *testing.T) {
	t.Parallel()
	s := step6(t, readCatalog(t, "gabo-cycle/SKILL.md"))
	for _, want := range []string{
		"text of each HANDED or DONE outcome",
		"the coder writes DONE in its Task Close, never you",
		"do not resume the coder with `PR #<n> merged`",
		"reopen the task issue",
		"count the task as not DONE",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("gabo-cycle step 6: gate ordering lacks %q", want)
		}
	}
	if strings.Contains(s, "before you write DONE") {
		t.Error("gabo-cycle step 6: still says the cycle writes DONE")
	}
}

// The gate and the coder contract name the same object fields (plan T9): each
// field the report gate reads is named in the coder's methodology report block.
func TestCycleGateFieldsAreInTheCoderReportBlock(t *testing.T) {
	t.Parallel()
	coder := readCatalog(t, "gabo-coder/SKILL.md")
	_, block, ok := strings.Cut(coder, "### Methodology report block")
	if !ok {
		t.Fatal("gabo-coder/SKILL.md: no methodology report block")
	}
	// the block ends at the next heading.
	if i := strings.Index(block, "\n#"); i >= 0 {
		block = block[:i]
	}
	gate := step6(t, readCatalog(t, "gabo-cycle/SKILL.md"))
	for _, f := range []string{"odd", "spec", "contract", "tests", "integration", "checks", "commits", "rdd", "verifier"} {
		if !strings.Contains(gate, "`"+f+"`") {
			t.Errorf("gabo-cycle step 6 does not read the field %s", f)
		}
		if !strings.Contains(block, "`"+f+"`") {
			t.Errorf("gabo-coder report block lacks the field %s that the gate reads", f)
		}
	}
}

// Step 3 (Resume) keeps a task whose DONE was refused out of the DONE skip.
func TestCycleStep3KeepsARefusedDoneOpen(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-cycle/SKILL.md")
	var step3 string
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "3. Resume") {
			step3 = line
		}
	}
	for _, want := range []string{"An open issue carrying a report gate refusal comment", "launch a coder only to complete the report and close again", "never to run the whole Task Close on a report the gates refused"} {
		if !strings.Contains(step3, want) {
			t.Errorf("gabo-cycle step 3: lacks %q", want)
		}
	}
}

// A refused DONE reaches a coder that may be gone: the rule says how.
func TestCycleStep6RefusedDoneSaysHowToReachTheCoder(t *testing.T) {
	t.Parallel()
	s := step6(t, readCatalog(t, "gabo-cycle/SKILL.md"))
	for _, want := range []string{"resumed by its handle", "a new `gabo-coder` launched from the main checkout", "never as live code work and never as DONE", "read the completed outcome through both gates again", "the coder closes the issue again with DONE via PR", "on a second refusal, mark the task BLOCKED with the refusal string"} {
		if !strings.Contains(s, want) {
			t.Errorf("gabo-cycle step 6: refused DONE lacks %q", want)
		}
	}
}

// The three copies of gabo-cycle stay byte-identical (plan T4).
func TestCycleCopiesStayByteIdentical(t *testing.T) {
	t.Parallel()
	base := readRepoDoc(t, "apps/cli/internal/skills/gabo-cycle/SKILL.md")
	for _, p := range []string{".gabo/skills/gabo-cycle/SKILL.md", "plugins/codex/skills/gabo-cycle/SKILL.md"} {
		if readRepoDoc(t, p) != base {
			t.Errorf("%s differs from the catalog copy", p)
		}
	}
}
