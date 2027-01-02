package skills

import (
	"os"
	"path/filepath"
	"testing"
)

// Intent 0049 T34 (S2, S3, S4, S8; D2, D3): the independent author writes a
// missing product row from the accepted text only, and a third agent agrees
// on accepted text only. Each test names its proof row (I0049P<n>).

const independentTestsRef = "gabo-assistant/references/independent-tests.md"

func TestI0049P3AssistantStartsAFreshAuthorForAMissingRow(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-assistant/SKILL.md", readCatalog(t, "gabo-assistant/SKILL.md"), []string{
		"## Independent Product Tests",
		"`.gabo/skills/gabo-assistant/references/independent-tests.md`",
	})
	requireIn(t, independentTestsRef, readCatalog(t, independentTestsRef), []string{
		"fresh `gabo-pm` session",
		"wrote code of this intent",
		"at most 2 attempts for each behavior",
		"author session:",
	})
}

func TestI0049P3AuthorWritesNoProductScriptOverItsOwnCode(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-pm/SKILL.md", readCatalog(t, "gabo-pm/SKILL.md"), []string{
		"A session that wrote code of the intent writes no product script",
		"at most 2 attempts for each behavior",
	})
}

func TestI0049P5ThirdAgentAgreesOnAcceptedText(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-plan-reviewer/SKILL.md", readCatalog(t, "gabo-plan-reviewer/SKILL.md"), []string{
		"## Product-Row Review",
		"`PRODUCT-ROW PR #<n>`",
		"wrote neither the code nor the row",
		"replies `AGREE`",
	})
	requireIn(t, independentTestsRef, readCatalog(t, independentTestsRef), []string{
		"approved without the owner",
		"`gabo-plan-reviewer`",
	})
}

func TestI0049P6AnythingElseWaitsForTheOwner(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-plan-reviewer/SKILL.md", readCatalog(t, "gabo-plan-reviewer/SKILL.md"), []string{
		"Any other reply",
		"waits for the owner",
		"there is no second round",
	})
	requireIn(t, independentTestsRef, readCatalog(t, independentTestsRef), []string{
		"quote the accepted text exactly",
		"what the test expects",
		"the row does not count",
	})
}

func TestI0049P7AuthorInputRecordHoldsNoDiffOrCoderReport(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-pm/SKILL.md", readCatalog(t, "gabo-pm/SKILL.md"), []string{
		"## Author input",
		"author input:",
		"in the body of the pull request that adds the row",
		"the accepted spec and the user docs",
		"no diff",
		"no coder report",
	})
	requireIn(t, independentTestsRef, readCatalog(t, independentTestsRef), []string{
		"## Author input",
	})
}

func TestI0049P18ScriptRowNeedsAFailingWrongExpectedRun(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-pm/SKILL.md", readCatalog(t, "gabo-pm/SKILL.md"), []string{
		"wrong expected result",
		"only the script that failed",
	})
	requireIn(t, independentTestsRef, readCatalog(t, independentTestsRef), []string{
		"wrong expected result",
		"only the script that failed",
		"never by the third agent",
	})
	requireIn(t, "gabo-plan-reviewer/SKILL.md", readCatalog(t, "gabo-plan-reviewer/SKILL.md"), []string{
		"Never agree to a row whose script is new",
	})
}

// I0049P3: the product-row rules bind only an intent that has proof.md, and
// a product-row review covers rows added to an approved proof.md only.
func TestI0049P3ProductRowsNeedAnIntentWithProofDocument(t *testing.T) {
	t.Parallel()
	requireIn(t, "gabo-cycle/SKILL.md", readCatalog(t, "gabo-cycle/SKILL.md"), []string{
		"For an intent that has `proof.md`",
		"An intent without `proof.md` keeps today's rules",
	})
	requireIn(t, independentTestsRef, readCatalog(t, independentTestsRef), []string{
		"For an intent that has `proof.md`",
		"On `AGREE` for the pull request's head SHA",
	})
	requireIn(t, "gabo-plan-reviewer/SKILL.md", readCatalog(t, "gabo-plan-reviewer/SKILL.md"), []string{
		"only adds rows to a `proof.md` approved before it and creates no `proof.md`",
		"A product-row review replies `AGREE`, `NOT AGREE` or `COUNTER-PROPOSAL`",
	})
}

// The catalog file and its two copies stay byte-identical (intent 0049 T34).
func TestI0049CopiesStayByteIdentical(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"gabo-pm/SKILL.md",
		"gabo-plan-reviewer/SKILL.md",
		"gabo-assistant/SKILL.md",
		"gabo-cycle/SKILL.md",
		independentTestsRef,
	} {
		want := readCatalog(t, name)
		for _, copy := range []string{".gabo/skills/" + name, "plugins/codex/skills/" + name} {
			b, err := os.ReadFile(filepath.Join(repoRoot, copy))
			if err != nil {
				t.Errorf("%s: %v", copy, err)
				continue
			}
			if string(b) != want {
				t.Errorf("%s differs from the catalog file", copy)
			}
		}
	}
}