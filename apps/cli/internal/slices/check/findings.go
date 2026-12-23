package check

import "strings"

// Finding is one result of a check, with the engine and the piece it judges
// (intent 0047 S16, S20). gabo check prints Text and Next as it always did;
// gabo status (T27) reads the same records, so the two never disagree.
type Finding struct {
	// Engine is the engine id the finding belongs to; empty for a project
	// piece that no engine owns.
	Engine string
	// Piece is the file or project piece the finding judges; empty when none.
	Piece string
	// Class is what the judgement found wrong with the piece, for the counts
	// of gabo status (intent 0047 S20): "missing", "edited", "pre-lock",
	// "no-row", "orphan", "stale" (built with another version), "unstamped"
	// (no version line), "not-compared" (no valid catalog stamp), "model",
	// "link", "settings" or "main-session"; empty when the finding has no class.
	Class string
	// Result is "fail" (blocks the check, D16) or "warn" (exit code unchanged).
	Result string
	// Text is the first printed line of the finding, marker included.
	Text string
	// Next is the "next:" line of the finding, empty when it has none.
	Next string
}

// nextOf returns the "next:" line among the detail lines of a finding, or,
// when the text carries its step inline ("...; next: ..."), that step.
func nextOf(text string, lines []string) string {
	for _, line := range lines {
		if strings.HasPrefix(line, "next:") {
			return line
		}
	}
	if i := strings.Index(text, "; next: "); i >= 0 {
		return text[i+2:]
	}
	return ""
}

// nextMoveEdit is the next step of an agent file edited after its build: the
// edit moves into the canonical prompt, and the next build restores the file
// (intent 0047 S16, question 16).
func nextMoveEdit(id string) string {
	return "next: move the edit into .gabo/agents/" + id + ".md, delete the file, then gabo init"
}
