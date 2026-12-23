package agentspec

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// TestCapabilitiesAcceptSpawn checks the capability vocabulary of intent 0047
// S10: spawn (may launch subagents) is one of them.
func TestCapabilitiesAcceptSpawn(t *testing.T) {
	t.Parallel()
	want := []string{"read", "search", "edit", "shell", "git", "tracker", "repository-host", "memory", "web", "skills", "spawn"}
	if !slices.Equal(Capabilities, want) {
		t.Fatalf("Capabilities = %v, want %v", Capabilities, want)
	}
	spec := strings.Replace(validSpec, "tools: [shell]", "tools: [shell, spawn]", 1)
	if _, err := Load(catalog(spec)); err != nil {
		t.Fatalf("Load with spawn: %v", err)
	}
}

func TestCapabilitiesRejectAnUnknownOne(t *testing.T) {
	t.Parallel()
	spec := strings.Replace(validSpec, "tools: [shell]", "tools: [shell, Bash]", 1)
	_, err := Load(catalog(spec))
	if err == nil || !strings.Contains(err.Error(), `agent checker: tool "Bash" is not a capability`) {
		t.Fatalf("Load err = %v", err)
	}
}

// TestPromptFileFollowsTheTemplate: the canonical prompt of a row is named
// after its template, so an alias reads its target's prompt and the profile
// workers share one (intent 0047 S1).
func TestPromptFileFollowsTheTemplate(t *testing.T) {
	t.Parallel()
	if got := (Agent{ID: "gabo-coder", Template: "gabo-worker-coder.md"}).Prompt(); got != "gabo-worker-coder.md" {
		t.Fatalf("alias Prompt() = %q", got)
	}
	if got := (MainSessionEntry{ID: "gabo-assistant", Template: "gabo-assistant.md"}).Prompt(); got != "gabo-assistant.md" {
		t.Fatalf("main session Prompt() = %q", got)
	}
}

func TestPromptsDirIsOutsideEngineDiscovery(t *testing.T) {
	t.Parallel()
	if PromptsDir != ".gabo/agents" || strings.HasPrefix(PromptsDir, ".agents") {
		t.Fatalf("PromptsDir = %q, want .gabo/agents (D11)", PromptsDir)
	}
}

func TestCheckPromptsReportsMissingAndSlots(t *testing.T) {
	t.Parallel()
	spec, err := Load(mainCatalog(mainSessionSpec))
	if err != nil {
		t.Fatal(err)
	}
	prompts := fstest.MapFS{
		"gabo-pm.md":        {Data: []byte("You lead.\n")},
		"gabo-dev-lead.md":  {Data: []byte("You are {{id}}.\n")},
		"gabo-assistant.md": {Data: []byte("You assist.\n")},
	}
	got := CheckPrompts(prompts, spec)
	want := []PromptProblem{
		{File: "gabo-dev-lead.md", Problem: ProblemSlot},
		{File: "gabo-plan-reviewer.md", Problem: ProblemMissing},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("CheckPrompts = %+v, want %+v", got, want)
	}
	prompts["gabo-dev-lead.md"] = &fstest.MapFile{Data: []byte("You work.\n")}
	prompts["gabo-plan-reviewer.md"] = &fstest.MapFile{Data: []byte("You check.\n")}
	if got := CheckPrompts(prompts, spec); len(got) != 0 {
		t.Fatalf("CheckPrompts on a full set = %+v", got)
	}
}

// TestCheckPromptsReportsAnUnreadablePrompt: a prompt path that cannot be read
// (here a directory) is unreadable, not missing.
func TestCheckPromptsReportsAnUnreadablePrompt(t *testing.T) {
	t.Parallel()
	spec, err := Load(mainCatalog(mainSessionSpec))
	if err != nil {
		t.Fatal(err)
	}
	prompts := fstest.MapFS{
		"gabo-pm.md":               {Data: []byte("You lead.\n")},
		"gabo-dev-lead.md/part.md": {Data: []byte("x")},
		"gabo-plan-reviewer.md":    {Data: []byte("You check.\n")},
		"gabo-assistant.md":        {Data: []byte("You assist.\n")},
	}
	got := CheckPrompts(prompts, spec)
	if len(got) != 1 || got[0].File != "gabo-dev-lead.md" || !strings.HasPrefix(got[0].Problem, ProblemUnreadable+": ") {
		t.Fatalf("CheckPrompts = %+v", got)
	}
}
