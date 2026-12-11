package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Intent 0040 S2, D1 (plan T3): every later change of the intent lands as its own
// task PR that names the accepted baseline and carries the after-run report per
// engine, and a drop below the threshold or the baseline on an engine that ran
// holds the automatic merge with the existing intent 0030 notice. The rule is
// pinned in the cycle, which judges the task PRs, and in the eval notice, which
// the reviewer's merge hold reads. eval-run.test.sh checks the notice behavior.

func TestEvalPRRuleInCycle(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/SKILL.md", readCatalog(t, "gabo-cycle/SKILL.md"), []string{
		"Eval PR rule (intent 0040 S2, D1)",
		"a task PR of intent 0040",
		"names the baseline file `evals/baseline/baseline.json`",
		"the after-run report per engine",
		"`eval: not run: <reason>` per engine",
		"below `eval.pass_threshold` or below the baseline on an engine that ran",
		"holds the automatic merge with the existing intent 0030 notice",
	})
}

func TestEvalPRRuleInNotice(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join(evalRunnerSkill, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	i := strings.Index(doc, "## Notice on the PR (intent 0030 S9, D6, PD4, PD5)")
	if i < 0 {
		t.Fatal("gabo-eval-runner/SKILL.md: the notice section is missing")
	}
	section := doc[i:]
	if j := strings.Index(section[1:], "\n## "); j >= 0 {
		section = section[:j+1]
	}
	requireIn(t, "gabo-eval-runner/SKILL.md notice section", section, []string{
		"Eval PR rule (intent 0040 S2, D1)",
		"a task PR of intent 0040",
		"names the baseline file `evals/baseline/baseline.json`",
		"the after-run report per engine",
		"`eval: not run: <reason>` per engine",
		"below `eval.pass_threshold` or below the baseline on an engine that ran",
		"holds the automatic merge with the existing intent 0030 notice",
		"a task that passed on the accepted baseline fails now",
		"Eval run below the baseline on this head (intent 0040 S2)",
	})
}

func TestEvalNoticeScriptNamesTheBaselineDrop(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile(filepath.Join(evalRunnerSkill, "scripts", "eval-run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(script), "Eval run below the baseline on this head (intent 0040 S2)") {
		t.Error("eval-run.sh: the notice for a drop below the baseline is missing")
	}
}
