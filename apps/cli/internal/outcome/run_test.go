package outcome

import "testing"

type runIssues struct{}

func (runIssues) Issue(string) (string, string, error) { return "I0041/T37: prefill", "", nil }

type runCommits struct{}

func (runCommits) Commits(string) ([]Commit, error) { return nil, nil }

func TestRunOfNamesTheEngineAuthorAndModel(t *testing.T) {
	r := RunOf(Facts{Engine: "claude", Model: "opus", Channel: "launch"})
	if r.Author != "gabo-worker-coder (claude)" || r.Model != "opus" {
		t.Fatalf("author %q model %q, want gabo-worker-coder (claude) and opus", r.Author, r.Model)
	}
}

func TestRunOfModelNotAppliedOrUnsetReadsDefault(t *testing.T) {
	if r := RunOf(Facts{Engine: "claude", Model: "opus", Channel: "not applied at launch: alias only"}); r.Model != "default" {
		t.Errorf("not applied: model %q, want default", r.Model)
	}
	if r := RunOf(Facts{Engine: "claude"}); r.Model != "default" || r.Author != "gabo-worker-coder (claude)" {
		t.Errorf("unset: model %q author %q, want default and gabo-worker-coder (claude)", r.Model, r.Author)
	}
}

func TestRunOfWithoutEngineReadsUnknown(t *testing.T) {
	r := RunOf(Facts{Model: "opus", Channel: "launch"})
	if r.Author != "unknown" || r.Model != "unknown" {
		t.Fatalf("author %q model %q, want unknown and unknown", r.Author, r.Model)
	}
}

func TestRunOfFallbacksNameTheirReason(t *testing.T) {
	r := RunOf(Facts{TraceID: "abc"})
	if r.Cost != "unknown" || r.ReviewStatus != "not run" || r.PromptVersion != "unknown" || r.TraceID != "abc" {
		t.Errorf("cost %q review %q prompt %q trace %q", r.Cost, r.ReviewStatus, r.PromptVersion, r.TraceID)
	}
	if len(r.Sources) != 1 || r.Sources[0] != NoRunRecord {
		t.Errorf("sources %v, want [%q]", r.Sources, NoRunRecord)
	}
}

func TestSkillVersionReadsTheFrontmatterVersion(t *testing.T) {
	skill := "---\nname: gabo-coder\nmetadata:\n  author: gabo-ai\n  version: \"2.3\"\n---\n## Body\nversion: 9\n"
	if got := SkillVersion(skill); got != "2.3" {
		t.Errorf("SkillVersion = %q, want 2.3", got)
	}
	if got := SkillVersion("no frontmatter\nversion: 1\n"); got != "" {
		t.Errorf("SkillVersion without frontmatter = %q, want empty", got)
	}
}

func TestGatherRunWritesThePrefilledFields(t *testing.T) {
	run := RunOf(Facts{Engine: "claude", Model: "opus", Channel: "launch", Skill: "---\nmetadata:\n  version: \"2.3\"\n---\n", TraceID: "0123456789abcdef0123456789abcdef"})
	b, err := GatherRun("1292", Ports{Issues: runIssues{}, Commits: runCommits{}}, "origin/dev", nil, run)
	if err != nil {
		t.Fatalf("GatherRun: %v", err)
	}
	m, err := DecodeTOON(b)
	if err != nil {
		t.Fatalf("DecodeTOON: %v\n%s", err, b)
	}
	if m["trace_id"] != "0123456789abcdef0123456789abcdef" || m["author"] != "gabo-worker-coder (claude)" || m["model"] != "opus" ||
		m["prompt_version"] != "2.3" || m["cost"] != "unknown" || m["review_status"] != "not run" {
		t.Errorf("prefilled fields = %v", m)
	}
	if s, _ := m["sources"].([]any); len(s) != 1 || s[0] != NoRunRecord {
		t.Errorf("sources = %v, want [%q]", m["sources"], NoRunRecord)
	}
}
