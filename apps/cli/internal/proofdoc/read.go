package proofdoc

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ReadProof reads the proof table of a proof.md without doubt (intent 0048 S12).
// It returns the rows of the one proof table, with who and when read without
// their backticks as merge-head.sh reads them, and one problem per line that
// makes the document unreadable: a table line outside a table, a table that is
// not the proof table but has a when column or says close, a second proof table,
// a proof table with no rows, a line of the proof table that is not a row of it
// (the cells of the header), and an HTML comment that is not closed or that holds
// a pipe line. Fenced code blocks are not read, and a line that is prose (no
// leading pipe and fewer than three pipes) is not a table line. A document with a
// problem is never judged: the reviewer refuses it and gabo check names the same
// problems (Check).
func ReadProof(b []byte) ([]map[string]string, []string) {
	rows, problems, _ := readProof(b)
	return rows, problems
}

// readProof is ReadProof and also reports whether the document has the proof table.
func readProof(b []byte) ([]map[string]string, []string, bool) {
	text, problems := stripComments(stripFences(string(b)))
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	var (
		rows      []map[string]string
		found     bool
		inTable   bool
		inProof   bool
		header    []string
		proofRows int
		start     int
	)
	closeTable := func() {
		if inProof && proofRows == 0 {
			problems = append(problems, fmt.Sprintf("the proof table at line %d has no rows", start))
		}
		inTable, inProof = false, false
	}
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if !tableLine(line) {
			closeTable()
			continue
		}
		c := rowCells(line)
		if inTable {
			if isSep(c) {
				continue
			}
			if inProof {
				if !outerPipes(line) || len(c) != len(header) {
					problems = append(problems, fmt.Sprintf("line %d: a line of the proof table is not a row of it (outer pipes and %d cells)", i+1, len(header)))
					continue
				}
				proofRows++
				row := make(map[string]string, len(header))
				for j, h := range header {
					row[h] = c[j]
				}
				row["who"] = strings.ReplaceAll(row["who"], "`", "")
				row["when"] = strings.ReplaceAll(row["when"], "`", "")
				rows = append(rows, row)
				continue
			}
			if saysClose(line) {
				problems = append(problems, fmt.Sprintf("line %d: a table that is not the proof table says close", i+1))
			}
			continue
		}
		next := ""
		if i+1 < len(lines) && tableLine(lines[i+1]) {
			next = lines[i+1]
		}
		if nc := rowCells(next); len(nc) > 0 && isSep(nc) {
			inTable, start = true, i+1
			lower := make([]string, len(c))
			for j := range c {
				lower[j] = strings.ToLower(c[j])
			}
			if containsAll(lower, Columns) {
				if found {
					problems = append(problems, fmt.Sprintf("line %d: a second proof table", i+1))
				}
				found, inProof, header, proofRows = true, true, lower, 0
			} else {
				if slices.ContainsFunc(c, whenHeader) {
					problems = append(problems, fmt.Sprintf("line %d: a table with a when column is not the proof table", i+1))
				}
				if saysClose(line) {
					problems = append(problems, fmt.Sprintf("line %d: a table that is not the proof table says close", i+1))
				}
			}
			i++ // the separator line
			continue
		}
		problems = append(problems, fmt.Sprintf("line %d: a pipe line belongs to no table", i+1))
	}
	closeTable()
	if !found {
		problems = append(problems, "proof.md has no table with the ten columns ("+columnsLine+")")
	}
	return rows, problems, found
}

// stripFences blanks the fenced code blocks of s (three backquotes or tildes), so
// that a table in a code block is read as code, never as a table. A fence that is
// not closed blanks the rest of the document.
func stripFences(s string) string {
	var out []string
	inFence := false
	for _, l := range strings.Split(s, "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			out = append(out, "")
			continue
		}
		if inFence {
			out = append(out, "")
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// stripComments removes the HTML comments of text, as merge-head.sh does, and
// reports a comment that is not closed or that holds a pipe line (an example
// table in a comment would be read by a person, never by gabo).
func stripComments(s string) (string, []string) {
	var problems []string
	var out strings.Builder
	rest := s
	for {
		i := strings.Index(rest, "<!--")
		if i < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:i])
		after := rest[i+4:]
		j := strings.Index(after, "-->")
		if j < 0 {
			problems = append(problems, "an HTML comment is not closed")
			break
		}
		if strings.Contains(after[:j], "|") {
			problems = append(problems, "an HTML comment holds a pipe line")
		}
		rest = after[j+3:]
	}
	return out.String(), problems
}

var (
	sepCellRE = regexp.MustCompile(`^:?-+:?$`)
	closeRE   = regexp.MustCompile(`(?i)\bclose\b`)
)

// tableLine reports whether a line can be a table line: it starts with a pipe, or
// it holds three pipes or more. A line with fewer pipes and no leading pipe is prose.
func tableLine(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " \t>"), "|") || strings.Count(line, "|") >= 3
}

// rowCells splits one line into its cells as merge-head.sh does: a leading
// quote marker and trailing blanks are dropped, the outer pipes are outside
// the cells, and an escaped pipe splits no cell.
func rowCells(line string) []string {
	q := strings.TrimRight(strings.TrimLeft(line, " \t>"), " \t")
	parts := splitCells(q)
	from, to := 0, len(parts)
	if strings.HasPrefix(q, "|") {
		from = 1
	}
	if strings.HasSuffix(q, "|") {
		to = len(parts) - 1
	}
	var out []string
	for i := from; i < to; i++ {
		out = append(out, strings.TrimSpace(parts[i]))
	}
	return out
}

// outerPipes reports whether the line starts and ends with a pipe.
func outerPipes(line string) bool {
	q := strings.TrimRight(strings.TrimLeft(line, " \t>"), " \t")
	return strings.HasPrefix(q, "|") && strings.HasSuffix(q, "|")
}

// isSep reports whether cells are the separator of a table: every cell is dashes with optional colons.
func isSep(c []string) bool {
	if len(c) == 0 {
		return false
	}
	for _, x := range c {
		if !sepCellRE.MatchString(x) {
			return false
		}
	}
	return true
}

// whenHeader reports whether a header cell is the when column (case, markdown emphasis and backticks aside).
func whenHeader(h string) bool {
	n := strings.Map(func(r rune) rune {
		if strings.ContainsRune("*_`", r) {
			return -1
		}
		return r
	}, h)
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(n)), "when")
}

// saysClose reports whether a line says close as a word, in any case.
func saysClose(line string) bool {
	return closeRE.MatchString(line)
}
