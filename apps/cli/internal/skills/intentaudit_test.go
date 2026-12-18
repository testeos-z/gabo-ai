package skills

import (
	"strings"
	"testing"
)

// Intent 0041 T33 (0040/S19, S20, S2): the close audit over the shipped
// catalog. The web-query rules of S14 and S20 are checked by the T24 tests in
// coderweb_test.go, which this audit runs with the rest of the package and does
// not repeat.

// auditS19Fields lists the seven trace fields of 0040/S19. Each entry holds the
// spellings a skill may use; the outcome schema names them with underscores.
var auditS19Fields = []struct {
	name     string
	spelling []string
}{
	{"trace id", []string{"trace id", "trace_id"}},
	{"sources", []string{"sources"}},
	{"prompt version", []string{"prompt version", "prompt_version"}},
	{"model", []string{"model"}},
	{"cost", []string{"cost"}},
	{"author", []string{"author"}},
	{"review status", []string{"review status", "review_status"}},
}

// auditOutputSkill reports whether a catalog skill is a worker, a review skill
// or a status skill, whose output carries the S19 fields.
func auditOutputSkill(name string) bool {
	return name == "gabo-coder" ||
		strings.HasPrefix(name, "gabo-profile-") ||
		strings.HasPrefix(name, "gabo-review-") ||
		strings.HasPrefix(name, "gabo-status")
}

// auditOutputSkills lists the worker, review and status skills of the catalog.
// It fails when the list is short, so the audit cannot pass on an empty match.
func auditOutputSkills(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, name := range Names() {
		if auditOutputSkill(name) {
			out = append(out, name)
		}
	}
	if len(out) < 10 {
		t.Fatalf("found %d worker, review and status skills, want at least 10: %v", len(out), out)
	}
	return out
}

func auditHasAny(doc string, spellings []string) bool {
	for _, s := range spellings {
		if strings.Contains(doc, s) {
			return true
		}
	}
	return false
}

func TestAuditWorkerReviewAndStatusSkillsCarryTheSevenS19Fields(t *testing.T) {
	t.Parallel()
	for _, name := range auditOutputSkills(t) {
		doc := readCatalog(t, name+"/SKILL.md")
		for _, f := range auditS19Fields {
			if !auditHasAny(doc, f.spelling) {
				t.Errorf("%s/SKILL.md: missing S19 field %q", name, f.name)
			}
		}
	}
}

// auditForbiddenPublish are command forms that publish to main or force a
// change into it. The catalog may name them only to forbid them, so a line
// holding one must also say so.
var auditForbiddenPublish = []string{
	"--base main",
	"--base master",
	"push origin main",
	"push origin head:main",
	"gh pr merge --admin",
}

func TestAuditNoAutomaticPublishOrMainMergeInTheCatalog(t *testing.T) {
	t.Parallel()
	var hits []string
	files, err := Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		for _, line := range strings.Split(strings.ToLower(string(f.Data)), "\n") {
			for _, form := range auditForbiddenPublish {
				if strings.Contains(line, form) && !strings.Contains(line, "never") && !strings.Contains(line, "not ") {
					hits = append(hits, f.Path+": "+strings.TrimSpace(line))
				}
			}
		}
	}
	if len(hits) > 0 {
		t.Errorf("catalog holds a publish or main-merge command form:\n%s", strings.Join(hits, "\n"))
	}
}

// Status skills that only read: they name the writes they never make and print
// no command that writes to the tracker, a PR, git or the host.
func TestAuditReadOnlyStatusSkillsWriteNothing(t *testing.T) {
	t.Parallel()
	writes := []string{
		"gh issue edit", "gh issue comment", "gh issue close", "gh issue create",
		"gh pr comment", "gh pr merge", "gh pr create", "gh pr review",
		"gh api -x", "gh api --method", "git commit", "git push", "git add",
	}
	for _, name := range []string{"gabo-status-task", "gabo-status-wave"} {
		doc := strings.ToLower(readCatalog(t, name+"/SKILL.md"))
		if !strings.Contains(doc, "writes nothing") {
			t.Errorf("%s/SKILL.md: missing %q", name, "writes nothing")
		}
		for _, w := range writes {
			if strings.Contains(doc, w) {
				t.Errorf("%s/SKILL.md: a read-only status skill names the write %q", name, w)
			}
		}
	}
}

// gabo-status is the one status skill that writes: it refreshes the intent
// status table and may write that file and nothing else. This is pinned here
// as the current contract; a wider write is an owner decision.
func TestAuditGaboStatusWritesOnlyTheStatusTable(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-status/SKILL.md")
	requireIn(t, "gabo-status/SKILL.md", doc, []string{
		"writes it to `docs/product/intents/STATUS.md`",
	})
	for _, w := range []string{"gh pr merge", "gh pr create", "git push", "git commit"} {
		if strings.Contains(strings.ToLower(doc), w) {
			t.Errorf("gabo-status/SKILL.md: a status skill names the write %q", w)
		}
	}
}

// A programme, strategy or CRM change is a human decision (0040/S20). A catalog
// line that names one must also say it needs approval or is refused.
func TestAuditNoProgrammeStrategyOrCRMChangePath(t *testing.T) {
	t.Parallel()
	var hits []string
	files, err := Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		for _, line := range strings.Split(strings.ToLower(string(f.Data)), "\n") {
			if !strings.Contains(line, "crm") && !strings.Contains(line, "programme") && !strings.Contains(line, "strategy") {
				continue
			}
			if !strings.Contains(line, "approv") && !strings.Contains(line, "never") && !strings.Contains(line, "refus") && !strings.Contains(line, "not ") {
				hits = append(hits, f.Path+": "+strings.TrimSpace(line))
			}
		}
	}
	if len(hits) > 0 {
		t.Errorf("catalog names a programme, strategy or CRM change without approval:\n%s", strings.Join(hits, "\n"))
	}
}
