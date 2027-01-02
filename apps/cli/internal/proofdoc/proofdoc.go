// Package proofdoc reads an intent's proof.md against its spec.md (intent 0048
// S1, S2, and intent 0049 S5): one row per requirement, the ten columns of the
// template, and the lines under the table (internal, exempt, proven). It judges
// every promised behavior of the spec for a product test (a close row of any
// kind but code, or a proven line that names a product row of another intent),
// and every requirement for an agent close row. It does not judge the hash of a
// row or the comparison of a row with the accepted text: those wait for intent
// 0049 (gap G1 of 0048).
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
	givenRE   = regexp.MustCompile(`(?i)(?:^|\. |; |: |, |<br\s*/?>)[\s*_-]*given\b`)
)

const (
	columnsLine = "| id | requirement | kind | tool | services | steps | should see | who | when | check |"
)

// noChecks are the check cells that mean no check.
var noChecks = []string{"", "—", "-"}

// ProofRows returns the rows of another intent's proof.md, keyed by the
// lower-cased column names, and false when that intent has no proof.md. A
// proven line names its rows with it.
type ProofRows func(num string) ([]map[string]string, bool)

// Check returns one line per problem of proof against spec, without the path
// of the file (the caller names it). It returns nil when the document has no
// problem. spec must be the spec.md of the same intent folder. Its proven lines
// are accepted without reading the rows of other intents: use CheckWith.
func Check(spec, proof []byte) []string { return CheckWith(spec, proof, "", nil) }

// HasProven reports whether proof has a proven line, which Check does not judge
// when it has no rows of other intents (gabo check does).
func HasProven(proof []byte) bool { return len(readMarks(proof).proven) > 0 }

// CheckWith is Check for an intent numbered own (four digits, or "" when not
// known), with rowsOf, which reads the proof rows of another intent. With a nil
// rowsOf the rows of other intents are not judged here.
func CheckWith(spec, proof []byte, own string, rowsOf ProofRows) []string {
	ids, counts, specOK, specProblems := specRequirements(spec)
	rows, out, ok := readProof(proof)
	if !ok {
		return out
	}
	if !specOK {
		return append(out, "spec.md has no readable requirements table (id, requirement, acceptance criteria): add that table to spec.md")
	}
	out = append(out, specProblems...)
	mk := readMarks(proof)
	out = append(out, mk.problems...)
	known := map[string]bool{}
	for _, id := range ids {
		known[id] = true
	}
	for _, id := range sortedKeys(mk.internal) {
		if !known[id] {
			out = append(out, fmt.Sprintf("internal: %s names no requirement of spec.md: write the id of a requirement of spec.md", id))
		}
	}
	exemptHolds := mk.exempt && documentOnly(rows)
	if mk.exempt && !exemptHolds {
		out = append(out, "exempt line does not hold: its rows must be document rows of a script on pr")
	}

	covered := map[string]bool{}    // a row or a proven line names the requirement
	productAny := map[string]bool{} // a product row or a proven line names it
	productBeh := map[string]bool{} // a product row or a proven line names the behavior, as S2.3
	otherBeh := map[string]bool{}   // a proven line names the behavior in another intent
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
	proves, otherProves, provenProblems := provenBehaviors(mk.proven, rows, own, counts, rowsOf)
	out = append(out, provenProblems...)
	for _, beh := range proves {
		id, _, _ := strings.Cut(beh, ".")
		covered[id], productAny[id], productBeh[beh] = true, true, true
	}
	for _, beh := range otherProves {
		otherBeh[beh] = true
	}
	for _, id := range ids {
		switch {
		case !covered[id]:
			out = append(out, id+" has no test: "+addRow(id))
			continue
		case mk.internal[id] || exemptHolds:
			continue
		case !productAny[id]:
			out = append(out, id+" has no product test: "+addProduct(id))
			continue
		}
		allOther := true
		for k := 1; k <= counts[id]; k++ {
			beh := fmt.Sprintf("%s.%d", id, k)
			if !otherBeh[beh] {
				allOther = false
			}
			if !productBeh[beh] {
				out = append(out, beh+" has no product test: "+addProduct(beh))
			}
		}
		if !closed[id] && !allOther {
			out = append(out, id+" has no agent close row: "+addClose(id))
		}
	}
	return out
}

// The instructions that the messages of a missing row give.
func addRow(name string) string {
	return fmt.Sprintf("add a row that names %s (a product row is a close row of any kind but code)", name)
}

func addProduct(name string) string {
	return fmt.Sprintf("add a row with who agent, when close, a kind other than code, that names %s", name)
}

func addClose(name string) string {
	return fmt.Sprintf("add a row with who agent and when close that names %s", name)
}

// isProduct reports whether a row is a product test: a close row of any kind
// but code (spec 0049 S1, section 1). A code row is a coder's test.
func isProduct(row map[string]string) bool {
	return row["kind"] != "code" && row["when"] == "close"
}

// behaviorRE is a behavior of a requirement, as S2.3.
var behaviorRE = regexp.MustCompile(`^(S[0-9]+)\.([0-9]+)$`)

// provenBehaviors reads the proven lines (spec section 2): behaviors, separated
// by spaces, a comma, then product rows of this document or of another intent
// (0049/P2), separated by spaces. It returns the behaviors that the lines prove
// (as S2.3), those that only rows of other intents prove (by an agent close row
// there, which the requirement here needs no close row for), and one problem for
// each line that names a behavior the spec does not have, a row of this document,
// or a row that is no product row of the intent it names. A row of another
// intent is read only when rowsOf is set; without it such a row counts as proven
// and gabo check judges it.
func provenBehaviors(lines []string, own []map[string]string, ownNum string, counts map[string]int, rowsOf ProofRows) ([]string, []string, []string) {
	var proves, otherProves, problems []string
	for _, line := range lines {
		beh, rowPart, found := strings.Cut(strings.TrimPrefix(line, "proven:"), ",")
		behaviors, rowIDs := tokens(beh), tokens(rowPart)
		if !found || len(behaviors) == 0 || len(rowIDs) == 0 {
			problems = append(problems, fmt.Sprintf("proven line %q needs behaviors, a comma and rows: write proven: S2.3, 0049/P2", line))
			continue
		}
		var lineProblems, lineProves []string
		for _, tok := range behaviors {
			m := behaviorRE.FindStringSubmatch(tok)
			if m == nil || !behaviorOf(m, counts) {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which the spec does not have: name a behavior of spec.md (S2.1, S2.2...)", tok))
				continue
			}
			lineProves = append(lineProves, m[1]+"."+m[2])
		}
		allAgent := true
		for _, tok := range rowIDs {
			if behaviorRE.MatchString(tok) {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s after the comma, where a row goes: separate behaviors from rows with the comma only, and behaviors with spaces (proven: S2.2 S2.3, 0049/P2)", tok))
				continue
			}
			num, id, cross := strings.Cut(tok, "/")
			if !cross {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which is not a row of another intent: a proven line names a row of another intent (for example 0049/P2)", tok))
				allAgent = false
				continue
			}
			if ownNum != "" && num == ownNum {
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which is this intent: a proven line names a row of another intent (for example 0049/P2)", tok))
				allAgent = false
				continue
			}
			if rowsOf == nil {
				continue
			}
			rows, found := rowsOf(num)
			switch row, ok := findRow(rows, id); {
			case !found:
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, but intent %s has no proof.md: write that proof.md, or name a product row of an intent that has one", tok, num))
				allAgent = false
			case !ok:
				lineProblems = append(lineProblems, fmt.Sprintf("proven names %s, which intent %s has no row %s: name a product row of intent %s that exists", tok, num, id, num))
				allAgent = false
			case !isProduct(row):
				lineProblems = append(lineProblems, notProduct(tok))
				allAgent = false
			case row["who"] != "agent":
				allAgent = false
			}
		}
		if len(lineProblems) > 0 {
			problems = append(problems, lineProblems...)
			continue
		}
		proves = append(proves, lineProves...)
		if allAgent {
			otherProves = append(otherProves, lineProves...)
		}
	}
	return proves, otherProves, problems
}

// behaviorOf reports whether the behavior of a match of behaviorRE is one of the
// spec's behaviors.
func behaviorOf(m []string, counts map[string]int) bool {
	k, _ := strconv.Atoi(m[2])
	return k >= 1 && k <= counts[m[1]]
}

// notProduct is the problem of a proven row that is no product row.
func notProduct(tok string) string {
	return fmt.Sprintf("proven names %s, which is not a product row: name a row with who agent, when close, a kind other than code", tok)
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

// tokens splits a cell or a line part on spaces, tabs and commas, and drops the
// backticks and the final period around each item.
func tokens(s string) []string {
	var out []string
	for _, t := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == '\t' || r == ',' }) {
		t = strings.TrimSuffix(strings.Trim(t, "`"), ".")
		if t = strings.Trim(t, "`"); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// marks are the lines under the table of a proof.md (spec section 2).
type marks struct {
	internal map[string]bool // requirements marked internal, with a reason
	exempt   bool            // the document is exempt, with a reason
	proven   []string        // the proven lines, judged by provenBehaviors
	problems []string
}

// readMarks reads internal: S4, <reason>, exempt: <reason> and proven: lines.
// It skips the HTML comments (readProof names one that is not closed) and the
// code blocks, where a mark has no effect, and reads the "*" bullet as "-". A
// mark without its reason is not a mark.
func readMarks(proof []byte) marks {
	text, _ := stripComments(string(proof))
	m := marks{internal: map[string]bool{}}
	inFence := false
	for _, raw := range strings.Split(text, "\n") {
		t := strings.TrimSpace(raw)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		l := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(t, "- "), "* "), "- "))
		l = strings.Trim(l, "`")
		switch {
		case strings.HasPrefix(l, "internal:"):
			id, reason, found := strings.Cut(strings.TrimPrefix(l, "internal:"), ",")
			id, reason = strings.TrimSpace(id), strings.TrimSpace(reason)
			switch {
			case !reqSpecRE.MatchString(id):
				m.problems = append(m.problems, fmt.Sprintf("internal line %q names no requirement (write internal: S4, <reason>)", l))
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

// lineKey is the key of a spec row that holds its line number.
const lineKey = "#line"

var (
	linkCellRE = regexp.MustCompile(`^\[([^\]]*)\]\([^)]*\)$`)
	idLikeRE   = regexp.MustCompile(`(?i)^s[-_]?[0-9]`)
)

// idCell returns the id of a first cell: a bold, backticked or linked id is
// the id it shows.
func idCell(s string) string {
	s = strings.TrimSpace(s)
	if m := linkCellRE.FindStringSubmatch(s); m != nil {
		s = m[1]
	}
	return strings.Trim(strings.TrimSpace(s), "*_`")
}

// specRequirements returns the live requirements of spec.md in table order,
// with the number of behaviors of each: one for each Given at the start of the
// cell or after ". ", "; ", ": " or <br>, and whether spec.md has the requirements
// table. It reads every requirements table, and names a first cell that looks
// like an id but is not one, and an id that is named twice. A requirement whose
// text starts with "(removed" is not live.
func specRequirements(spec []byte) ([]string, map[string]int, bool, []string) {
	rows, ok := allTables(spec, "id", "requirement", "acceptance criteria")
	counts := map[string]int{}
	if !ok {
		return nil, counts, false, nil
	}
	var ids, problems []string
	first := map[string]string{}
	for _, row := range rows {
		line := row[lineKey]
		id := idCell(row["id"])
		if !reqSpecRE.MatchString(id) {
			if idLikeRE.MatchString(id) {
				problems = append(problems, fmt.Sprintf("spec.md line %s: id %q is not allowed (S<number>, such as S3)", line, row["id"]))
			}
			continue
		}
		if _, dup := first[id]; dup {
			problems = append(problems, fmt.Sprintf("spec.md line %s: %s is in the requirements table twice: give each requirement one id", line, id))
			continue
		}
		first[id] = line
		if strings.HasPrefix(strings.TrimLeft(strings.TrimSpace(row["requirement"]), "*_ "), "(removed") {
			continue
		}
		n := len(givenRE.FindAllStringIndex(row["acceptance criteria"], -1))
		counts[id] = max(n, 1)
		ids = append(ids, id)
	}
	return ids, counts, true, problems
}

// sortedKeys returns the keys of m in order, so that messages are stable.
func sortedKeys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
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

// allTables returns the rows of every Markdown table of b whose header holds
// every column in want, keyed by lower-cased header, each with its line number
// under lineKey.
func allTables(b []byte, want ...string) ([]map[string]string, bool) {
	lines := strings.Split(string(b), "\n")
	var out []map[string]string
	found := false
	for i := 0; i < len(lines); i++ {
		header := cells(lines[i])
		if header == nil {
			continue
		}
		for j := range header {
			header[j] = strings.ToLower(header[j])
		}
		if !containsAll(header, want) {
			continue
		}
		found = true
		for j := i + 1; j < len(lines); j++ {
			c := cells(lines[j])
			if c == nil {
				i = j - 1
				break
			}
			if isSeparator(c) {
				continue
			}
			row := map[string]string{lineKey: strconv.Itoa(j + 1)}
			for k, h := range header {
				if k < len(c) {
					row[h] = c[k]
				}
			}
			out = append(out, row)
			if j == len(lines)-1 {
				i = j
			}
		}
	}
	return out, found
}
