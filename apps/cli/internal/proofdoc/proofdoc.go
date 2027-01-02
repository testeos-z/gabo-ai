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

// ProofRows returns the rows of another intent's proof.md, keyed by the
// lower-cased column names, and false when that intent has none. A proven line
// names its rows with it.
type ProofRows func(num string) ([]map[string]string, bool)

// Check returns one line per problem of proof against spec, without the path
// of the file (the caller names it). It returns nil when the document has no
// problem. spec must be the spec.md of the same intent folder. The rows of
// other intents that a proven line names are not read: Check accepts such a
// line and CheckWith judges it.
func Check(spec, proof []byte) []string { return CheckWith(spec, proof, nil) }

// CheckWith is Check with rowsOf, which reads the proof rows of another intent.
// With a nil rowsOf the rows of other intents are not judged here.
func CheckWith(spec, proof []byte, rowsOf ProofRows) []string {
	ids, counts, specOK := specRequirements(spec)
	rows, out, ok := readProof(proof)
	if !ok {
		return out
	}
	if !specOK {
		return append(out, "spec.md has no readable requirements table (id, requirement, acceptance criteria)")
	}
	mk := readMarks(proof)
	out = append(out, mk.problems...)
	exemptHolds := mk.exempt && documentOnly(rows)
	if mk.exempt && !exemptHolds {
		out = append(out, "exempt line does not hold: its rows must be document rows of a script on pr")
	}

	covered := map[string]bool{}    // a row or a proven line names the requirement
	productAny := map[string]bool{} // a product row or a proven line names it
	productBeh := map[string]bool{} // a product row names the behavior, as S2.3
	closed := map[string]bool{}     // an agent close row names the requirement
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
			if isProduct(row) {
				productAny[id] = true
				if behavior != "" {
					productBeh[id+"."+behavior] = true
				}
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
	proven, provenProblems := provenBehaviors(mk.proven, rows, counts, rowsOf)
	out = append(out, provenProblems...)
	for _, beh := range proven {
		id, _, _ := strings.Cut(beh, ".")
		covered[id], productAny[id], productBeh[beh] = true, true, true
	}
	for _, id := range ids {
		switch {
		case !covered[id]:
			out = append(out, id+" has no test")
			continue
		case mk.internal[id] || exemptHolds:
			continue
		case !productAny[id]:
			out = append(out, id+" has no product test")
			continue
		}
		for k := 1; k <= counts[id]; k++ {
			if beh := fmt.Sprintf("%s.%d", id, k); !productBeh[beh] {
				out = append(out, beh+" has no product test")
			}
		}
		if !closed[id] {
			out = append(out, id+" has no agent close row")
		}
	}
	return out
}

// isProduct reports whether a row is a product test: a close row of any kind
// but code (spec 0049 S1, section 1). A code row is a coder's test.
func isProduct(row map[string]string) bool {
	return row["kind"] != "code" && row["when"] == "close"
}

// behaviorRE is a behavior of a requirement, as S2.3.
var behaviorRE = regexp.MustCompile(`^(S[0-9]+)\.([0-9]+)$`)

// provenBehaviors reads the proven lines (spec section 2): behaviors, a comma,
// then product rows of this document or of another intent (0049/P2). It
// returns the behaviors that the lines prove, as S2.3, and one problem for each
// line that names a behavior the spec does not have or a row that is not a
// product row of the document or intent it names. A row of another intent is
// read only when rowsOf is set.
func provenBehaviors(lines []string, own []map[string]string, counts map[string]int, rowsOf ProofRows) ([]string, []string) {
	var proves, problems []string
	for _, line := range lines {
		beh, rowPart, found := strings.Cut(strings.TrimPrefix(line, "proven:"), ",")
		behaviors, rowIDs := tokens(beh), tokens(rowPart)
		if !found || len(behaviors) == 0 || len(rowIDs) == 0 {
			problems = append(problems, fmt.Sprintf("proven line %q needs behaviors, a comma and rows (proven: S2.3, 0049/P2)", line))
			continue
		}
		var lineProblems, lineProves []string
		for _, tok := range behaviors {
			m := behaviorRE.FindStringSubmatch(tok)
			if m == nil {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which the spec does not have", tok))
				continue
			}
			if k, _ := strconv.Atoi(m[2]); k < 1 || k > counts[m[1]] {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which the spec does not have", tok))
				continue
			}
			lineProves = append(lineProves, m[1]+"."+m[2])
		}
		for _, tok := range rowIDs {
			num, id, cross := strings.Cut(tok, "/")
			if !cross {
				row, ok := findRow(own, tok)
				switch {
				case !ok:
					lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which is not a row of this document", tok))
				case !isProduct(row):
					lineProblems = append(lineProblems, notProduct(tok, "this document"))
				}
				continue
			}
			if rowsOf == nil {
				continue
			}
			rows, found := rowsOf(num)
			if !found || !idRE.MatchString(id) {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which is not a row of intent %s", tok, num))
				continue
			}
			if row, ok := findRow(rows, id); !ok {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which is not a row of intent %s", tok, num))
			} else if !isProduct(row) {
				lineProblems = append(lineProblems, notProduct(tok, "intent "+num))
			}
		}
		if len(lineProblems) > 0 {
			problems = append(problems, lineProblems...)
			continue
		}
		proves = append(proves, lineProves...)
	}
	return proves, problems
}

// notProduct is the problem of a proven row that is no product row.
func notProduct(tok, where string) string {
	return fmt.Sprintf("proven names %s, which is not a product row of %s (a close row of any kind but code)", tok, where)
}

// findRow returns the row with the proof id, and false when rows hold none.
func findRow(rows []map[string]string, id string) (map[string]string, bool) {
	if !idRE.MatchString(id) {
		return nil, false
	}
	for _, r := range rows {
		if r["id"] == id {
			return r, true
		}
	}
	return nil, false
}

// tokens splits a cell or a line part on spaces, tabs and commas.
func tokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\t' || r == ',' })
}

// marks are the lines under the table of a proof.md (spec section 2).
type marks struct {
	internal map[string]bool // requirements marked internal, with a reason
	exempt   bool            // the document is exempt, with a reason
	proven   []string        // the proven lines, judged by provenBehaviors
	problems []string
}

// readMarks reads internal: S4, <reason>, exempt: <reason> and proven: lines,
// outside the HTML comments (readProof names a comment that is not closed). A
// mark without its reason is not a mark.
func readMarks(proof []byte) marks {
	text, _ := stripComments(string(proof))
	m := marks{internal: map[string]bool{}}
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "- "))
		l = strings.Trim(l, "`")
		switch {
		case strings.HasPrefix(l, "internal:"):
			id, reason, found := strings.Cut(strings.TrimPrefix(l, "internal:"), ",")
			id, reason = strings.TrimSpace(id), strings.TrimSpace(reason)
			switch {
			case !reqSpecRE.MatchString(id):
				m.problems = append(m.problems, fmt.Sprintf("internal line %q names no requirement (internal: S4, <reason>)", l))
			case !found || reason == "":
				m.problems = append(m.problems, fmt.Sprintf("internal: %s has no reason (write internal: %s, <reason>)", id, id))
			default:
				m.internal[id] = true
			}
		case strings.HasPrefix(l, "exempt:"):
			if strings.TrimSpace(strings.TrimPrefix(l, "exempt:")) == "" {
				m.problems = append(m.problems, "exempt: has no reason (write exempt: <reason>)")
			} else {
				m.exempt = true
			}
		case strings.HasPrefix(l, "proven:"):
			m.proven = append(m.proven, l)
		}
	}
	return m
}

// specRequirements returns the live requirements of spec.md in table order,
// with the number of behaviors of each: one for each Given (a requirement
// with no Given has one), and whether spec.md has the requirements table. A
// row whose text says "(removed" is not live.
func specRequirements(spec []byte) ([]string, map[string]int, bool) {
	rows, ok := table(spec, "id", "requirement", "acceptance criteria")
	counts := map[string]int{}
	if !ok {
		return nil, counts, false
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
	return ids, counts, true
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

// Table returns the rows of the first Markdown table of b whose header holds
// every column in want (the ten proof columns when want is empty), keyed by the
// lower-cased header. An escaped pipe is a pipe inside its cell.
func Table(b []byte, want ...string) ([]map[string]string, bool) {
	return table(b, want...)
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
