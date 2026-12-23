package agentslock

import (
	"bytes"
	"strings"
)

// LocalKeys returns the top-level frontmatter keys that the user of an engine
// may set in an agent file without making the file an edit (intent 0047 S9,
// owner answer L8 of 2026-12-23). Only Pi has them: a Pi model is local state
// whichever tool wrote it, so gabo keeps the line and the lock hash ignores it.
func LocalKeys(engine string) []string {
	if engine == "pi" {
		return []string{"model", "thinking"}
	}
	return nil
}

// Canonical returns the bytes that an agent file of engine holds without its
// local frontmatter lines (see LocalKeys), and those lines in file order with
// their line endings. Only a line of the frontmatter that starts at column 0
// with one of the keys followed by a colon counts; a line of the body never
// does, and a file without a closed frontmatter is returned as it is. The lock
// hashes the canonical bytes. Without local lines it returns data and nil.
func Canonical(engine string, data []byte) (canon, locals []byte) {
	keys := LocalKeys(engine)
	if len(keys) == 0 {
		return data, nil
	}
	lines := splitLines(data)
	end := closingLine(lines)
	if end < 0 {
		return data, nil
	}
	var kept []byte
	for i, line := range lines {
		if i > 0 && i < end && isLocal(lineText(line), keys) {
			locals = append(locals, line...)
			continue
		}
		kept = append(kept, line...)
	}
	if len(locals) == 0 {
		return data, nil
	}
	return kept, locals
}

// RestoreLocal puts the local lines back into the frontmatter of canon, before
// its closing line, in their order. Without local lines, or when canon has no
// closed frontmatter, it returns canon.
func RestoreLocal(canon, locals []byte) []byte {
	if len(locals) == 0 {
		return canon
	}
	lines := splitLines(canon)
	end := closingLine(lines)
	if end < 0 {
		return canon
	}
	var out []byte
	for i, line := range lines {
		if i == end {
			out = append(out, locals...)
		}
		out = append(out, line...)
	}
	return out
}

// closingLine returns the index of the line that closes a frontmatter which
// opens at the first line, or -1 when there is none.
func closingLine(lines [][]byte) int {
	if len(lines) < 2 || lineText(lines[0]) != "---" {
		return -1
	}
	for i := 1; i < len(lines); i++ {
		if lineText(lines[i]) == "---" {
			return i
		}
	}
	return -1
}

// isLocal reports whether a frontmatter line, without its line ending, sets
// one of the keys: the key, a colon, then the value.
func isLocal(text string, keys []string) bool {
	for _, k := range keys {
		if strings.HasPrefix(text, k+":") {
			return true
		}
	}
	return false
}

// splitLines cuts data after each newline; the last line may have none.
func splitLines(data []byte) [][]byte {
	var lines [][]byte
	for len(data) > 0 {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			return append(lines, data)
		}
		lines = append(lines, data[:i+1])
		data = data[i+1:]
	}
	return lines
}

// lineText is a line without its LF or CRLF ending.
func lineText(line []byte) string {
	return strings.TrimSuffix(strings.TrimSuffix(string(line), "\n"), "\r")
}
