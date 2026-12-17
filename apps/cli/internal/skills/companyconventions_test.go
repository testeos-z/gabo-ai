package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Spec 0036 S5 and S6 (plan T3): a company convention is proposed as a documents
// PR that touches only docs/product (D7), never the instruction file, and always
// needs the owner's approval; it never uses plan_change.* nor the plan reviewer.
// The file format of docs/product/CONVENTIONS.md is fixed by gabo-pm's template.

const conventionsTemplate = "gabo-pm/templates/conventions.md"

// repoFile reads one file of the repository root; the package sits four levels below it.
func repoFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCompanyConventionsGoThroughADocumentsPROnly(t *testing.T) {
	t.Parallel()
	_, sec, ok := strings.Cut(readCatalog(t, "gabo-assistant/references/personalization.md"), "## Personalization (D22)")
	if !ok {
		t.Fatal("gabo-assistant/SKILL.md: no Personalization section")
	}
	sec, _, _ = strings.Cut(sec, "\n## ")
	requireIn(t, "gabo-assistant Personalization", sec, []string{
		"**Company conventions (intent 0036 S5 and S6):**",
		"a company-level `convention` is proposed as a PR touching only `docs/product`",
		"adds or changes an entry of `docs/product/CONVENTIONS.md` (D7)",
		"`templates/conventions.md`",
		"never the instruction file",
		"only a `mistake` reaches it, by proposal",
		"always needs the owner's approval",
		"never uses `plan_change.scope` or `plan_change.global_without_owner`",
		"never starts the plan reviewer",
		"stays pending while the owner is absent",
	})
	_, rs, ok := strings.Cut(readCatalog(t, "gabo-plan-reviewer/SKILL.md"), "## Company conventions (intent 0036 S6)")
	if !ok {
		t.Fatal("gabo-plan-reviewer/SKILL.md: no Company conventions section")
	}
	rs, _, _ = strings.Cut(rs, "\n## ")
	requireIn(t, "gabo-plan-reviewer Company conventions", rs, []string{
		"A company convention is not a plan change and never starts the plan reviewer.",
		"never uses `plan_change.scope` or `plan_change.global_without_owner`, whatever their values",
		"the owner's approval alone decides it",
		"stays pending while the owner is absent",
	})
}

func TestConventionsTemplateFixesTheFileFormat(t *testing.T) {
	t.Parallel()
	requireIn(t, conventionsTemplate, readCatalog(t, conventionsTemplate), []string{
		"`docs/product/CONVENTIONS.md`",
		"| id | convention | level | enforcement | evidence | date |",
		"`report-only`",
		"`mandatory`",
	})
}

// The catalog file and its two copies (.gabo/skills as gabo init writes it,
// plugins/codex/skills as a real copy) stay byte-identical.
func TestCompanyConventionsCopiesAreByteIdentical(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"gabo-assistant/SKILL.md", "gabo-plan-reviewer/SKILL.md", conventionsTemplate} {
		want := readCatalog(t, name)
		for _, copy := range []string{".gabo/skills/" + name, "plugins/codex/skills/" + name} {
			if got := repoFile(t, copy); got != want {
				t.Errorf("%s differs from apps/cli/internal/skills/%s", copy, name)
			}
		}
	}
}
