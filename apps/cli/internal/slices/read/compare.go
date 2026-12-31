package read

import (
	"fmt"
	"slices"
	"strings"
)

// Verdict is the result of comparing a translation with its original. A
// translation is accepted only with no reasons.
type Verdict struct {
	Accepted bool
	Reasons  []string
}

// Compare checks that translation keeps the structure of original: the same
// heading levels, table rows, ids, code blocks, inline code, numbers and quotes,
// in the same order. The text of headings and cells may change. Headings and
// table rows are compared by their level and cell count only: a reorder of them
// is seen only where it moves an id, a number, code or a quote.
func Compare(original, translation string) Verdict {
	want, got := Extract(original), Extract(translation)
	var reasons []string
	reasons = append(reasons, sequence("headings", headingKeys(want.Headings), headingKeys(got.Headings))...)
	reasons = append(reasons, sequence("table rows", rowKeys(want.Rows), rowKeys(got.Rows))...)
	reasons = append(reasons, sequence("ids", want.IDs, got.IDs)...)
	reasons = append(reasons, codeReasons(want.Code, got.Code)...)
	reasons = append(reasons, sequence("inline code", want.Spans, got.Spans)...)
	reasons = append(reasons, sequence("numbers", want.Numbers, got.Numbers)...)
	reasons = append(reasons, sequence("quotes", want.Quotes, got.Quotes)...)
	return Verdict{Accepted: len(reasons) == 0, Reasons: reasons}
}

func headingKeys(headings []Heading) []string {
	keys := make([]string, 0, len(headings))
	for _, h := range headings {
		keys = append(keys, fmt.Sprintf("h%d", h.Level))
	}
	return keys
}

func rowKeys(rows []int) []string {
	keys := make([]string, 0, len(rows))
	for _, cells := range rows {
		keys = append(keys, fmt.Sprintf("cells=%d", cells))
	}
	return keys
}

// sequence compares two ordered lists. It names what the translation lacks or
// adds, and the first position where a list with the same items is out of order.
func sequence(name string, want, got []string) []string {
	if slices.Equal(want, got) {
		return nil
	}
	missing := unmatched(want, got)
	extra := unmatched(got, want)
	var reasons []string
	if len(missing) > 0 {
		reasons = append(reasons, fmt.Sprintf("%s: the translation lacks %s", name, quoteAll(missing)))
	}
	if len(extra) > 0 {
		reasons = append(reasons, fmt.Sprintf("%s: the translation adds %s", name, quoteAll(extra)))
	}
	if len(reasons) == 0 {
		i := firstDifference(want, got)
		reasons = append(reasons, fmt.Sprintf("%s: the translation reorders them, first at position %d (original %q, translation %q)", name, i+1, want[i], got[i]))
	}
	return reasons
}

// codeReasons compares code blocks exactly, by count and by block.
func codeReasons(want, got []CodeBlock) []string {
	if len(want) != len(got) {
		return []string{fmt.Sprintf("code blocks: the translation has %d, the original %d", len(got), len(want))}
	}
	var reasons []string
	for i := range want {
		if want[i] != got[i] {
			reasons = append(reasons, fmt.Sprintf("code blocks: block %d is changed", i+1))
		}
	}
	return reasons
}

// unmatched returns the items of a that b does not hold, counting repeats, in order.
func unmatched(a, b []string) []string {
	counts := make(map[string]int, len(b))
	for _, x := range b {
		counts[x]++
	}
	var out []string
	for _, x := range a {
		if counts[x] > 0 {
			counts[x]--
			continue
		}
		out = append(out, x)
	}
	return out
}

func firstDifference(a, b []string) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

func quoteAll(items []string) string {
	quoted := make([]string, 0, len(items))
	for _, item := range items {
		quoted = append(quoted, fmt.Sprintf("%q", item))
	}
	return strings.Join(quoted, ", ")
}
