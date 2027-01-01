package read

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// maxReasons is how many differences a refusal names before it counts the rest.
const maxReasons = 3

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
// is seen only where it moves an id, a number, code or a quote. Each reason says
// in plain words what is missing, added or out of order; at most three are
// named, then the count of the rest.
func Compare(original, translation string) Verdict {
	want, got := Extract(original), Extract(translation)
	var differences []string
	differences = append(differences, sequence("headings", headingKeys(want.Headings), headingKeys(got.Headings), "", "")...)
	differences = append(differences, sequence("table rows", rowKeys(want.Rows), rowKeys(got.Rows), "", "")...)
	differences = append(differences, sequence("ids", want.IDs, got.IDs, original, translation)...)
	differences = append(differences, codeReasons(want.Code, got.Code)...)
	differences = append(differences, sequence("inline code", want.Spans, got.Spans, original, translation)...)
	differences = append(differences, sequence("numbers", want.Numbers, got.Numbers, original, translation)...)
	differences = append(differences, sequence("quotes", want.Quotes, got.Quotes, original, translation)...)
	return Verdict{Accepted: len(differences) == 0, Reasons: capped(differences)}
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

// sequence compares two ordered lists and returns one reason for each item the
// translation lacks or adds, or for the first place where a list with the same
// items is out of order. wantText and gotText are the texts the items come from,
// so that a reason can name the heading they sit under; empty for headings and rows.
func sequence(name string, want, got []string, wantText, gotText string) []string {
	if slices.Equal(want, got) {
		return nil
	}
	var reasons []string
	for _, item := range unmatched(want, got) {
		reasons = append(reasons, fmt.Sprintf("%s: the translation lacks %s%s", name, describe(name, item), under(wantText, item)))
	}
	for _, item := range unmatched(got, want) {
		reasons = append(reasons, fmt.Sprintf("%s: the translation adds %s%s", name, describe(name, item), under(gotText, item)))
	}
	if len(reasons) == 0 {
		i := firstDifference(want, got)
		reasons = append(reasons, fmt.Sprintf("%s: out of order, first at place %d: the original has %s, the translation has %s", name, i+1, describe(name, want[i]), describe(name, got[i])))
	}
	return reasons
}

// describe says in plain words what one item of a list is.
func describe(name, item string) string {
	switch name {
	case "headings":
		return "a section title of level " + strings.TrimPrefix(item, "h")
	case "table rows":
		cells := strings.TrimPrefix(item, "cells=")
		if cells == "1" {
			return "a table row of 1 cell"
		}
		return "a table row of " + cells + " cells"
	case "ids":
		return fmt.Sprintf("the id %q", item)
	case "inline code":
		return "the code " + item
	case "numbers":
		return "the number " + item
	case "quotes":
		return "the quote " + item
	}
	return item
}

// under names the heading an item sits under in text, when it is known.
func under(text, item string) string {
	if heading := headingOf(text, item); heading != "" {
		return fmt.Sprintf(", near %q", heading)
	}
	return ""
}

// headingOf returns the text of the heading that holds every line outside code
// blocks where item occurs as a whole word. It returns "" when there is none, or
// when the occurrences sit under different headings: then the place is not known.
func headingOf(text, item string) string {
	if text == "" || item == "" {
		return ""
	}
	word := regexp.MustCompile(`(^|[^0-9A-Za-z])` + regexp.QuoteMeta(item) + `($|[^0-9A-Za-z])`)
	headings := map[string]bool{}
	heading, marker := "", ""
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if marker != "" {
			if closesFence(line, marker) {
				marker = ""
			}
			continue
		}
		if m, _, ok := openFence(line); ok {
			marker = m
			continue
		}
		if m := headingPattern.FindStringSubmatch(line); m != nil {
			heading = strings.TrimSpace(m[2])
			continue
		}
		if word.MatchString(line) {
			headings[heading] = true
		}
	}
	if len(headings) != 1 {
		return ""
	}
	for h := range headings {
		return h
	}
	return ""
}

// codeReasons compares code blocks exactly, by count and by block.
func codeReasons(want, got []CodeBlock) []string {
	if len(want) != len(got) {
		return []string{fmt.Sprintf("code blocks: the translation has %d, the original has %d", len(got), len(want))}
	}
	var reasons []string
	for i := range want {
		if want[i] != got[i] {
			reasons = append(reasons, fmt.Sprintf("code blocks: block %d is changed", i+1))
		}
	}
	return reasons
}

// capped keeps the first maxReasons differences and counts the rest.
func capped(differences []string) []string {
	if len(differences) <= maxReasons {
		return differences
	}
	kept := slices.Clone(differences[:maxReasons])
	rest := len(differences) - maxReasons
	if rest == 1 {
		return append(kept, "and 1 more difference")
	}
	return append(kept, fmt.Sprintf("and %d more differences", rest))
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
