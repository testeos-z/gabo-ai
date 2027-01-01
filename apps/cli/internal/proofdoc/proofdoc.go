// Package proofdoc reads an intent's proof.md against its spec.md (intent 0048
// S1, S2): one row per requirement, the ten columns of the template, and the
// lines under the table. It judges the rows gabo can judge without running a
// product; the hash of a row, the product tests of the behaviors and the
// comparison of a row are judged by later tasks (intent 0049).
package proofdoc

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Columns are the ten columns of the proof table, in order (0048 S1).
var Columns = []string{"id", "requirement", "kind", "tool", "services", "steps", "should see", "who", "when", "check"}

// Allowed values of the columns the check judges (0048 spec, section 2).
var (
	kinds = []string{"command", "screen", "api", "document", "code"}
	whos  = []string{"script", "agent", "owner"}
	whens = []string{"pr", "close"}
	// executableKinds are the rows whose product a close agent must follow (S2).
	executableKinds = []string{"command", "screen", "api"}
)

var (
	idRE      = regexp.MustCompile(`^[A-Z][0-9]+$`)
	reqRE     = regexp.MustCompile(`^(S[0-9]+)(?:\.([0-9]+))?(?:@[0-9a-f]{8})?$`)
	reqSpecRE = regexp.MustCompile(`^S[0-9]+$`)
	givenRE   = regexp.MustCompile(`\bGiven\b`)
)

const (
	columnsLine = "| id | requirement | kind | tool | services | steps | should see | who | when | check |"
)

// noChecks are the check cells that mean no check.
var noChecks = []string{"", "—", "-"}

// Check returns one line per problem of proof against spec, without the path
// of the file (the caller names it). It returns nil when the document has no
// problem. spec must be the spec.md of the same intent folder.
func Check(spec, proof []byte) []string {
	ids, counts := specRequirements(spec)
	rows, ok := table(proof)
	if !ok {
		return []string{"proof.md has no table with the ten columns (" + columnsLine + ")"}
	}
	internal, exempt := markLines(proof)
	exemptHolds := exempt && documentOnly(rows)

	var out []string
	covered := map[string]bool{}
	closed := map[string]bool{}
	demands := map[string]bool{}
	for i, row := range rows {
		name := row["id"]
		if !idRE.MatchString(name) {
			name = fmt.Sprintf("row %d", i+1)
			out = append(out, fmt.Sprintf("%s has id %q, which is not allowed (a letter and a number, such as V1)", name, row["id"]))
		}
		refs := splitRefs(row["requirement"])
		if len(refs) == 0 {
			out = append(out, fmt.Sprintf("%s has no requirement (S2, S2.1, S2.1@<8 hex> or context: ...)", name))
		}
		for _, ref := range refs {
			if strings.HasPrefix(ref, "context:") {
				continue
			}
			m := reqRE.FindStringSubmatch(ref)
			if m == nil {
				out = append(out, fmt.Sprintf("%s has requirement %q, which is not allowed (S2, S2.1, S2.1@<8 hex>, or context: ...)", name, ref))
				continue
			}
			id, behavior := m[1], m[2]
			n := counts[id]
			if k, _ := strconv.Atoi(behavior); n == 0 || (behavior != "" && (k < 1 || k > n)) {
				out = append(out, fmt.Sprintf("%s names %s, which the spec does not have", name, ref))
				continue
			}
			covered[id] = true
			if slices.Contains(executableKinds, row["kind"]) {
				demands[id] = true
			}
			if row["who"] == "agent" && row["when"] == "close" {
				closed[id] = true
			}
		}
		if !slices.Contains(kinds, row["kind"]) {
			out = append(out, fmt.Sprintf("%s has kind %q, which is not allowed (%s)", name, row["kind"], strings.Join(kinds, ", ")))
		}
		if !slices.Contains(whos, row["who"]) {
			out = append(out, fmt.Sprintf("%s has who %q, which is not allowed (%s)", name, row["who"], strings.Join(whos, ", ")))
		}
		if !slices.Contains(whens, row["when"]) {
			out = append(out, fmt.Sprintf("%s has when %q, which is not allowed (%s)", name, row["when"], strings.Join(whens, ", ")))
		}
		if (row["who"] == "agent" || row["who"] == "owner") && row["when"] == "pr" {
			out = append(out, fmt.Sprintf("%s has who %q with when \"pr\", but every agent and owner row is close", name, row["who"]))
		}
		if row["who"] == "script" && slices.Contains(noChecks, row["check"]) {
			out = append(out, name+" is a script row with no check")
		}
	}
	for _, id := range ids {
		if !covered[id] {
			out = append(out, id+" has no test")
			continue
		}
		if demands[id] && !closed[id] && !exemptHolds && !internal[id] {
			out = append(out, id+" has no agent close row")
		}
	}
	return out
}

// specRequirements returns the live requirements of spec.md in table order,
// with the number of behaviors of each: one for each Given (a requirement
// with no Given has one). A row whose text says "(removed" is not live.
func specRequirements(spec []byte) ([]string, map[string]int) {
	rows, ok := table(spec, "id", "requirement", "acceptance criteria")
	counts := map[string]int{}
	if !ok {
		return nil, counts
	}
	var ids []string
	for _, row := range rows {
		id := row["id"]
		if !reqSpecRE.MatchString(id) || strings.Contains(row["requirement"], "(removed") {
			continue
		}
		n := len(givenRE.FindAllStringIndex(row["acceptance criteria"], -1))
		counts[id] = max(n, 1)
		ids = append(ids, id)
	}
	return ids, counts
}

// markLines reads the lines under the table: internal: <requirement>, <reason>
// marks a requirement that needs only a code row, and exempt: <reason> marks a
// document that needs no agent close row. proven: lines are accepted here and
// judged by a later task.
func markLines(proof []byte) (internal map[string]bool, exempt bool) {
	internal = map[string]bool{}
	for _, l := range strings.Split(string(proof), "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "- "))
		l = strings.Trim(l, "`")
		switch {
		case strings.HasPrefix(l, "internal:"):
			id, _, _ := strings.Cut(strings.TrimPrefix(l, "internal:"), ",")
			internal[strings.TrimSpace(id)] = true
		case strings.HasPrefix(l, "exempt:"):
			exempt = true
		}
	}
	return internal, exempt
}

// documentOnly reports whether every row is a document row of a script that
// runs on the pull request: the rows an exempt document may have (spec S2).
func documentOnly(rows []map[string]string) bool {
	for _, r := range rows {
		if r["kind"] != "document" || r["who"] != "script" || r["when"] != "pr" {
			return false
		}
	}
	return true
}

// splitRefs splits a requirement cell on the commas outside brackets and
// parentheses, so that a context link may hold commas; an empty cell has none.
func splitRefs(cell string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range cell {
		switch r {
		case '[', '(':
			depth++
		case ']', ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, cell[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, cell[start:])
	var out []string
	for _, r := range parts {
		if r = strings.TrimSpace(r); r != "" {
			out = append(out, r)
		}
	}
	return out
}

// table returns the rows of the first Markdown table whose header holds every
// column in want (the ten columns when want is empty), keyed by lower-cased
// header.
func table(b []byte, want ...string) ([]map[string]string, bool) {
	if len(want) == 0 {
		want = Columns
	}
	lines := strings.Split(string(b), "\n")
	for i, line := range lines {
		header := cells(line)
		if header == nil {
			continue
		}
		for j := range header {
			header[j] = strings.ToLower(header[j])
		}
		if !containsAll(header, want) {
			continue
		}
		var rows []map[string]string
		for _, l := range lines[i+1:] {
			c := cells(l)
			if c == nil {
				break
			}
			if isSeparator(c) {
				continue
			}
			row := map[string]string{}
			for j, h := range header {
				if j < len(c) {
					row[h] = c[j]
				}
			}
			rows = append(rows, row)
		}
		return rows, true
	}
	return nil, false
}

func cells(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	out := splitCells(line)
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}

// splitCells splits a row's inner text on its pipes; an escaped pipe (\|) is
// a pipe inside its cell.
func splitCells(s string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s) && s[i+1] == '|':
			cur.WriteByte('|')
			i++
		case s[i] == '|':
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(s[i])
		}
	}
	return append(out, cur.String())
}

func isSeparator(c []string) bool {
	for _, x := range c {
		if strings.Trim(x, ":-") != "" {
			return false
		}
	}
	return true
}

func containsAll(have, want []string) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}
