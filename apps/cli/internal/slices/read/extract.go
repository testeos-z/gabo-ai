// Package read compares a translation of a planning document with its
// original (intent 0049, S17 and D10). The package is pure: it does no I/O.
// It checks the structure of a Markdown document, never its meaning: the
// original decides what the translation says.
package read

import (
	"regexp"
	"strings"
)

// Heading is one ATX heading outside code blocks.
type Heading struct {
	Level int
	Text  string
}

// CodeBlock is one fenced code block: its info string and its exact text.
type CodeBlock struct {
	Info string
	Text string
}

// Document lists the parts of a Markdown document that a translation keeps.
// Headings, rows and ids keep their document order. Table rows are listed by
// their number of cells, the header row included; the separator row is not a row.
type Document struct {
	Headings []Heading
	Rows     []int
	IDs      []string
	Code     []CodeBlock
	Spans    []string
	Numbers  []string
	Quotes   []string
}

var (
	idPattern        = regexp.MustCompile(`\b[A-Z]{1,4}(?:-[0-9]+|[0-9]+[a-z]?)(?:\.[0-9]+)*\b`)
	numberPattern    = regexp.MustCompile(`[0-9]+(?:[.,][0-9]+)*`)
	codeSpanPattern  = regexp.MustCompile("`[^`\n]*`")
	quotePattern     = regexp.MustCompile(`"[^"\n]*"|“[^”\n]*”|«[^»\n]*»`)
	headingPattern   = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?[ \t]*$`)
	separatorPattern = regexp.MustCompile(`^\|?\s*:?-+:?(?:\s*\|\s*:?-+:?)*\s*\|?$`)
)

// Extract lists the structure of one Markdown document.
func Extract(text string) Document {
	var doc Document
	var prose []string
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		marker, info, ok := openFence(lines[i])
		if !ok {
			prose = append(prose, lines[i])
			continue
		}
		var body []string
		j := i + 1
		for ; j < len(lines) && !closesFence(lines[j], marker); j++ {
			body = append(body, lines[j])
		}
		doc.Code = append(doc.Code, CodeBlock{Info: info, Text: strings.Join(body, "\n")})
		i = j
	}

	for _, line := range prose {
		if m := headingPattern.FindStringSubmatch(line); m != nil {
			doc.Headings = append(doc.Headings, Heading{Level: len(m[1]), Text: strings.TrimSpace(m[2])})
			continue
		}
		if cells, ok := tableRow(line); ok {
			doc.Rows = append(doc.Rows, cells)
		}
	}

	joined := strings.Join(prose, "\n")
	withoutSpans := codeSpanPattern.ReplaceAllString(joined, " ")
	doc.IDs = idPattern.FindAllString(joined, -1)
	doc.Spans = codeSpanPattern.FindAllString(joined, -1)
	doc.Numbers = numberPattern.FindAllString(idPattern.ReplaceAllString(withoutSpans, " "), -1)
	doc.Quotes = quotePattern.FindAllString(withoutSpans, -1)
	return doc
}

// openFence reports the marker and info string of a fence that opens a code block.
func openFence(line string) (marker, info string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || len(trimmed) < 3 {
		return "", "", false
	}
	char := trimmed[0]
	if char != '`' && char != '~' {
		return "", "", false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == char {
		n++
	}
	if n < 3 {
		return "", "", false
	}
	return trimmed[:n], strings.TrimSpace(trimmed[n:]), true
}

// closesFence reports whether line closes a fence opened with marker.
func closesFence(line, marker string) bool {
	trimmed := strings.TrimSpace(line)
	return len(trimmed) >= len(marker) && strings.Trim(trimmed, string(marker[0])) == "" && strings.Count(trimmed, string(marker[0])) >= len(marker)
}

// tableRow reports the number of cells of a table row, and false for a line
// that is not a row or is the separator under the header.
func tableRow(line string) (int, bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "|") || separatorPattern.MatchString(trimmed) {
		return 0, false
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(trimmed, "|"), "|")
	return strings.Count(inner, "|") + 1, true
}
