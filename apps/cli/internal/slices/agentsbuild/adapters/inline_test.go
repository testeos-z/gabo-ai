package adapters

import (
	"regexp"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// identityOf returns the identity line that starts an inline body of the agent
// whose pointer is pointer (intent 0047 S3, D12) and the blank line after it.
// The pointer states the same id, role, engine and skills, so the test reads
// them from there. pointer is a whole agent file or a body alone.
func identityOf(pointer string) string {
	body := pointer
	if _, rest, ok := strings.Cut(pointer, "\n---\n"); ok {
		body = rest
	}
	line, _, _ := strings.Cut(body, "\n")
	head, rest, _ := strings.Cut(line, " Before any other step")
	skills := ""
	if _, tail, ok := strings.Cut(rest, "section."); ok {
		skills = tail
	}
	return head + skills + "\n\n"
}

// TestInlineBodyStartsWithTheIdentityLine: an inline body is one identity line,
// one blank line, then the canonical prompt byte for byte. The skills part is
// left out for an engine that preloads skills and for an agent with none.
func TestInlineBodyStartsWithTheIdentityLine(t *testing.T) {
	t.Parallel()
	const prompt = "Canonical rules.\n\n## Engine notes: x\n\nNotes.\n"
	renderers := []agentsbuild.Renderer{Claude{}, Codex{}, OpenCode{}, Pi{}}
	for _, r := range renderers {
		e := r.Engine()
		for name, skills := range map[string][]string{
			"with skills": {"gabo-coder", "gabo-tasks"},
			"no skills":   nil,
		} {
			a := agentsbuild.Agent{ID: "gabo-coder", Role: "Coder", Skills: skills, Tools: []string{"read"}, Mode: agentslock.Inline, Body: prompt}
			want := "You are gabo-coder (Coder). Engine: " + e.Name + "."
			if !e.SkillsInHeader && len(skills) > 0 {
				want += " Skills: gabo-coder, gabo-tasks."
			}
			want += "\n\n" + prompt
			data, _, err := r.Render(a)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), want) {
				t.Errorf("%s, %s: inline file lacks\n%s\nin\n%s", e.Name, name, want, data)
			}
			if e.SkillsInHeader && strings.Contains(string(data), "Skills:") {
				t.Errorf("%s, %s: the skills part is written, though the header preloads them:\n%s", e.Name, name, data)
			}
		}
	}
}

// TestPointerBodyIsUnchangedWithoutInline: a pointer agent renders its body as
// the core gave it, with no identity line added.
func TestPointerBodyIsUnchangedWithoutInline(t *testing.T) {
	t.Parallel()
	const body = "You are gabo-coder (Coder). Engine: pi. Before any other step, read and follow .gabo/agents/gabo-coder.md, including its \"Engine notes: pi\" section.\n"
	data, _, err := Pi{}.Render(agentsbuild.Agent{ID: "gabo-coder", Role: "Coder", Tools: []string{"read"}, Body: body})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(data), "---\n"+body) {
		t.Fatalf("pointer body changed:\n%s", data)
	}
}

// TestPointerNamesAnExistingPrompt: every pointer names a canonical prompt that
// exists, the profile workers' included (they share .gabo/agents/gabo-worker-profile.md).
func TestPointerNamesAnExistingPrompt(t *testing.T) {
	t.Parallel()
	prompts, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	existing := map[string]bool{}
	for _, f := range prompts {
		existing[f.Path] = true
	}
	pointer := regexp.MustCompile(`read and follow \.gabo/agents/(\S+\.md), including its`)
	files, _ := compute(t, catalogProject(t, "claude", "", ""), Claude{})
	if len(files) == 0 {
		t.Fatal("no agent files rendered")
	}
	for name, file := range files {
		m := pointer.FindStringSubmatch(file)
		if m == nil {
			t.Errorf("%s: no pointer line", name)
			continue
		}
		if !existing[m[1]] {
			t.Errorf("%s: the pointer names %s, which does not exist", name, m[1])
		}
	}
}
