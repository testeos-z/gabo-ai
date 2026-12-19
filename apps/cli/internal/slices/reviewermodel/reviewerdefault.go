package reviewermodel

import (
	"bytes"
	"encoding/json"
	"unicode"
)

// DefaultModelOf returns the "model" setting of an OpenCode config document and
// nothing else. The document may be JSONC (comments and trailing commas). It is
// parsed, never kept.
func DefaultModelOf(content []byte) (string, error) {
	if len(bytes.TrimSpace(content)) == 0 {
		return "", nil
	}
	var cfg struct {
		Model string `json:"model"`
	}
	if err := json.Unmarshal(dropTrailingCommas(stripComments(content)), &cfg); err != nil {
		return "", err
	}
	return string(bytes.TrimSpace([]byte(cfg.Model))), nil
}

// stripComments removes // and /* */ comments outside JSON strings.
func stripComments(src []byte) []byte {
	var out []byte
	inStr := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inStr {
			out = append(out, c)
			if c == '\\' && i+1 < len(src) {
				i++
				out = append(out, src[i])
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		switch {
		case c == '"':
			inStr = true
			out = append(out, c)
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			if i < len(src) {
				out = append(out, '\n')
			}
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			i += 2
			for i+1 < len(src) && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i++
			out = append(out, ' ')
		default:
			out = append(out, c)
		}
	}
	return out
}

// dropTrailingCommas removes a comma that is followed only by whitespace and a closing } or ], outside strings.
func dropTrailingCommas(src []byte) []byte {
	var out []byte
	inStr := false
	for i := 0; i < len(src); i++ {
		c := src[i]
		if inStr {
			out = append(out, c)
			if c == '\\' && i+1 < len(src) {
				i++
				out = append(out, src[i])
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
		}
		if c == ',' {
			j := i + 1
			for j < len(src) && unicode.IsSpace(rune(src[j])) {
				j++
			}
			if j < len(src) && (src[j] == '}' || src[j] == ']') {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}
