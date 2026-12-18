package workers

import (
	"io/fs"
	"strings"
	"testing/fstest"
)

// profileRow is the agents.yaml row of a new profile: the shared profile
// template, its own skill, and the tools given by the built-in profile row.
func profileRow(profile string, tools []string) []string {
	return []string{
		"  - id: gabo-worker-" + profile,
		"    role: Worker for one task, profile " + profile + "; checks the done contract of gabo-profile-" + profile + ".",
		"    skills: [gabo-profile-" + profile + "]",
		"    tools: [" + strings.Join(tools, ", ") + "]",
		"    launched_by: main-session",
		"    profile: " + profile,
		"    template: agents/gabo-worker-profile.md",
	}
}

// rowID returns the id of an agent row line such as "  - id: gabo-pm".
func rowID(line string) (string, bool) {
	id, ok := strings.CutPrefix(line, "  - id: ")
	return strings.TrimSpace(id), ok
}

func indexOfRow(lines []string, id string) int {
	for i, l := range lines {
		if got, ok := rowID(l); ok && got == id {
			return i
		}
	}
	return -1
}

// rowSpan returns the index after the last line of the row starting at start:
// the row runs to the next row or the next top-level line, and trailing blank
// lines are not part of it, so comments and other rows keep their place.
func rowSpan(lines []string, start int) int {
	last := start
	for j := start + 1; j < len(lines); j++ {
		l := lines[j]
		if strings.HasPrefix(l, "  - ") || (l != "" && !strings.HasPrefix(l, " ")) {
			break
		}
		if strings.TrimSpace(l) != "" {
			last = j
		}
	}
	return last + 1
}

// insertAt is where a new profile row goes: after the last profile row, else
// before main_session, else at the end.
func insertAt(lines []string) int {
	at := -1
	for i, l := range lines {
		if _, ok := rowID(l); !ok {
			continue
		}
		end := rowSpan(lines, i)
		for _, m := range lines[i:end] {
			if strings.HasPrefix(m, "    profile: ") {
				at = end
			}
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

// overlay is the catalog with one file replaced, for validating an edit before
// it is written.
func overlay(root fs.FS, name string, data []byte) (fs.FS, error) {
	out := fstest.MapFS{name: &fstest.MapFile{Data: data}}
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == name {
			return err
		}
		b, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		out[p] = &fstest.MapFile{Data: b}
		return nil
	})
	return out, err
}
