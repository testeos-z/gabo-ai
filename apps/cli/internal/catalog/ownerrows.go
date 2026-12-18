package catalog

import "strings"

// AgentsFile is the agents.yaml of the catalog, relative to the catalog directory.
const AgentsFile = "gabo-agent-templates/agents.yaml"

// ProfilePrefix starts the skill of a worker profile: gabo-profile-<profile>.
const ProfilePrefix = "gabo-profile-"

// OwnerRows returns the agents.yaml rows of owner profiles in doc: rows whose
// profile names a skill that builtIn does not report (intent 0041 S22). It
// returns nil when there is none.
func OwnerRows(doc []byte, builtIn func(skill string) bool) []byte {
	lines := splitLines(doc)
	var out []string
	for _, sp := range rowSpans(lines) {
		if isOwner(lines[sp[0]:sp[1]], builtIn) {
			out = append(out, lines[sp[0]:sp[1]]...)
		}
	}
	return joinLines(out)
}

// WithOwnerRows inserts rows (as OwnerRows returns them) into doc: after the
// last profile row, else before main_session, else at the end. Without rows
// doc is returned as it is.
func WithOwnerRows(doc, rows []byte) []byte {
	if len(rows) == 0 {
		return doc
	}
	lines := splitLines(doc)
	at := insertAt(lines)
	add := splitLines(rows)
	out := append(append(append([]string{}, lines[:at]...), add...), lines[at:]...)
	return joinLines(out)
}

// WithoutOwnerRows removes the owner profile rows from doc, the rows OwnerRows
// returns. A doc without them is returned as it is.
func WithoutOwnerRows(doc []byte, builtIn func(skill string) bool) []byte {
	lines := splitLines(doc)
	var keep []string
	prev, removed := 0, false
	for _, sp := range rowSpans(lines) {
		if isOwner(lines[sp[0]:sp[1]], builtIn) {
			keep = append(keep, lines[prev:sp[0]]...)
			prev, removed = sp[1], true
		}
	}
	if !removed {
		return doc
	}
	keep = append(keep, lines[prev:]...)
	return joinLines(keep)
}

// rowSpans returns the [start, end) line ranges of the agent rows of lines.
// A row runs to the next row or top-level line; trailing blank lines are not
// part of it.
func rowSpans(lines []string) [][2]int {
	var spans [][2]int
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "  - ") {
			continue
		}
		last := i
		for j := i + 1; j < len(lines); j++ {
			l := lines[j]
			if strings.HasPrefix(l, "  - ") || (l != "" && !strings.HasPrefix(l, " ")) {
				break
			}
			if strings.TrimSpace(l) != "" {
				last = j
			}
		}
		spans = append(spans, [2]int{i, last + 1})
		i = last
	}
	return spans
}

// profileOf returns the profile of a row, or "" when the row has none.
func profileOf(row []string) string {
	for _, l := range row {
		if p, ok := strings.CutPrefix(l, "    profile: "); ok {
			return strings.TrimSpace(p)
		}
	}
	return ""
}

func isOwner(row []string, builtIn func(skill string) bool) bool {
	p := profileOf(row)
	return p != "" && !builtIn(ProfilePrefix+p)
}

// insertAt is where new profile rows go: after the last profile row, else
// before main_session, else at the end.
func insertAt(lines []string) int {
	at := -1
	for _, sp := range rowSpans(lines) {
		if profileOf(lines[sp[0]:sp[1]]) != "" {
			at = sp[1]
		}
	}
	if at >= 0 {
		return at
	}
	for i, l := range lines {
		if strings.HasPrefix(l, "main_session:") {
			return i
		}
	}
	return len(lines)
}

func splitLines(doc []byte) []string {
	s := strings.TrimSuffix(string(doc), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func joinLines(lines []string) []byte {
	if len(lines) == 0 {
		return nil
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}
