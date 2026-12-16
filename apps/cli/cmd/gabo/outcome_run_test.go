package main

import (
	"regexp"
	"testing"
)

const prefillIssue = `{"title":"I0041/T37: prefill","body":""}`

// S4: trace_id is new per run.
func TestOutcomeNewTraceIDIsNewPerRun(t *testing.T) {
	first, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	second, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	a, _ := decodeSkeleton(t, first.Bytes())["trace_id"].(string)
	b, _ := decodeSkeleton(t, second.Bytes())["trace_id"].(string)
	hex := regexp.MustCompile(`^[0-9a-f]{32}$`)
	if !hex.MatchString(a) || !hex.MatchString(b) || a == b {
		t.Fatalf("trace_id %q and %q, want two new 32-hex ids", a, b)
	}
}

// S4: author and model come from gabo config show models.<engine>.coder.
func TestOutcomeNewAuthorAndModelFromTheEngineConfig(t *testing.T) {
	out, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue, engine: "claude",
		files: map[string]string{"gabo.local.yaml": "models:\n  claude:\n    coder: opus\n"}}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if m["author"] != "gabo-worker-coder (claude)" || m["model"] != "opus" {
		t.Errorf("author %v model %v, want gabo-worker-coder (claude) and opus", m["author"], m["model"])
	}
}

// S4: a model the engine does not apply reads default, never a value it did not run with.
func TestOutcomeNewModelUnsetReadsDefault(t *testing.T) {
	out, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue, engine: "claude"}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	if m := decodeSkeleton(t, out.Bytes()); m["model"] != "default" {
		t.Errorf("model %v, want default", m["model"])
	}
}

// S4: without an engine, author and model read unknown, never empty.
func TestOutcomeNewWithoutEngineSaysUnknown(t *testing.T) {
	out, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if m["author"] != "unknown" || m["model"] != "unknown" {
		t.Errorf("author %v model %v, want unknown and unknown", m["author"], m["model"])
	}
}

// S4: --engine names the engine and wins over GABO_ENGINE.
func TestOutcomeNewEngineFlagWinsOverTheEnvironment(t *testing.T) {
	out, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue, engine: "claude",
		files: map[string]string{"gabo.local.yaml": "models:\n  codex:\n    coder: g1\n"}}, "--task", "1292", "--base", "origin/0041-x", "--engine", "codex")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	if m["author"] != "gabo-worker-coder (codex)" || m["model"] != "g1" {
		t.Errorf("author %v model %v, want gabo-worker-coder (codex) and g1", m["author"], m["model"])
	}
}

// S4: prompt_version is the version of the coder skill in the project.
func TestOutcomeNewPromptVersionFromTheCoderSkill(t *testing.T) {
	skill := "---\nname: gabo-coder\nmetadata:\n  version: \"2.3\"\n---\nbody\n"
	out, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue,
		files: map[string]string{".gabo/skills/gabo-coder/SKILL.md": skill}}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	if got := decodeSkeleton(t, out.Bytes())["prompt_version"]; got != "2.3" {
		t.Errorf("prompt_version %v, want 2.3", got)
	}
	bare, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	if got := decodeSkeleton(t, bare.Bytes())["prompt_version"]; got != "unknown" {
		t.Errorf("prompt_version without the skill %v, want unknown", got)
	}
}

// S4: cost, sources and review_status read their named fallbacks.
func TestOutcomeNewFallbacksNameTheirReason(t *testing.T) {
	out, _, err := runNewOutcome(t, newOutcomeFixture{issue: prefillIssue}, "--task", "1292", "--base", "origin/0041-x")
	if err != nil {
		t.Fatalf("outcome new: %v", err)
	}
	m := decodeSkeleton(t, out.Bytes())
	sources, _ := m["sources"].([]any)
	if m["cost"] != "unknown" || m["review_status"] != "not run" || len(sources) != 1 || sources[0] != "not run: no run record" {
		t.Errorf("cost %v review_status %v sources %v", m["cost"], m["review_status"], m["sources"])
	}
}
