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
// makes the document unreadable: a pipe line outside a table, a table that is
// not the proof table but has a when column or says close, a second proof table,
// a proof table with no rows, a line of the proof table that is not a row of it,
// an HTML comment that is not closed or that holds a pipe line. A document with
// a problem is never judged: the reviewer refuses it and gabo check names the
// same problems (Check).
func ReadProof(b []byte) ([]map[string]string, []string) {
	rows, problems, _ := readProof(b)
	return rows, problems
}

// readProof is ReadProof and also reports whether the document has the proof table.
func readProof(b []byte) ([]map[string]string, []string, bool) {
	text, problems := stripComments(string(b))
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	var (
		rows      []map[string]string
		found     bool
		inTable   bool
		inProof   bool
		ncols     int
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
		if !strings.Contains(line, "|") || strings.Trim(line, " \t>") == "" {
			closeTable()
			continue
		}
		c := rowCells(line)
		if inTable {
			if isSep(c) {
				continue
			}
			if inProof {
				if !outerPipes(line) || len(c) != ncols {
					problems = append(problems, fmt.Sprintf("line %d: a line of the proof table is not a row of it (outer pipes and %d cells)", i+1, ncols))
					continue
				}
				proofRows++
				row := make(map[string]string, len(Columns))
				for j, h := range Columns {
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
		if i+1 < len(lines) && strings.Contains(lines[i+1], "|") {
			next = lines[i+1]
		}
		if nc := rowCells(next); len(nc) > 0 && isSep(nc) {
			inTable, start = true, i+1
			if outerPipes(line) && slices.Equal(c, Columns) {
				if found {
					problems = append(problems, fmt.Sprintf("line %d: a second proof table", i+1))
				}
				found, inProof, ncols, proofRows = true, true, len(c), 0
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

var sepCellRE = regexp.MustCompile(`^:?-+:?$`)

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

// saysClose reports whether a line says close in any case.
func saysClose(line string) bool {
	return strings.Contains(strings.ToLower(line), "close")
}
