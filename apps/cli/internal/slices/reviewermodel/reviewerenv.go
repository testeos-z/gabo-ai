package reviewermodel

import "strings"

// ValueOf returns the value the reviewer scripts read for key: the first
// non-empty KEY=value line, "" when none. Lines are never executed.
func ValueOf(content []byte, key string) string {
	for _, line := range strings.Split(string(content), "\n") {
		if v, ok := lineValue(line, key); ok && v != "" {
			return v
		}
	}
	return ""
}

// WithLine sets key to value in content. It replaces the line the reviewer
// reads (the first non-empty one, else the first one) or appends a line; every
// other line is kept byte-for-byte.
func WithLine(content []byte, key, value string) []byte {
	text := string(content)
	lines := strings.SplitAfter(text, "\n")
	replacement := key + "=" + value + "\n"
	target, first := -1, -1
	for i, l := range lines {
		v, ok := lineValue(strings.TrimSuffix(l, "\n"), key)
		if !ok {
			continue
		}
		if first < 0 {
			first = i
		}
		if v != "" {
			target = i
			break
		}
	}
	if target < 0 {
		target = first
	}
	if target >= 0 {
		lines[target] = replacement
		return []byte(strings.Join(lines, ""))
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return []byte(text + replacement)
}

func lineValue(line, key string) (string, bool) {
	prefix := key + "="
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	return strings.TrimSuffix(strings.TrimPrefix(line, prefix), "\r"), true
}
