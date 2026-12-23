package engineconfig

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"regexp"
	"slices"
)

// opencodeGuardFormer holds the SHA-256 digests of the eight stage-gate copies
// in the history of the catalog copy, the current one included, so a copy stays
// known when the next one replaces it. A copy with one of these digests is
// gabo's own bytes (intent 0047 S23 d, D24). The bytes are testdata of this
// package; add the digest and its bytes when the catalog copy changes.
var opencodeGuardFormer = map[string]bool{
	"24ba3a9ca5b5fa0d1cdfaa9412d60f4834ee139614ddaeed02d7eaad59edb83b": true,
	"2586f11dbc51dd07c90881b123f4226b65bb747f9e3ec6f513b07d287514fa16": true,
	"623022b45cd8af8531b402ebc11d72bc9d03dcb54f464e57ba8c542be1adc047": true,
	"ab2f0bfda8f3346d73fbf582c68dfd05e53729ef502222fcf827704a4f835e57": true,
	"bdb747db13841ee2e0b94e80d0cf8cb0577f3314093c55da38fe867d5cfc08a2": true,
	"c4698a0a2f4c68d8fbc2a7c5b4a6569492ba4745629ea0f21b07289e58eca285": true,
	"e74f59bbf7770894e7c35e78226f9a71862fa05d482c2a34c901e2c0690bcf1c": true,
	"fe55ee269cb4c8a618cd30ee151cfe3656653cab7834fd44301bb98695793942": true, // shipped from v0.10.0
}

// OpencodeGuardUntouched reports whether data is a stage-gate copy gabo wrote:
// the copy this binary renders (current, when the caller holds one) or one of
// the former copies. Any other content is an edited copy, which is never
// removed (S23 d).
func OpencodeGuardUntouched(data, current []byte) bool {
	if current != nil && bytes.Equal(data, current) {
		return true
	}
	sum := sha256.Sum256(data)
	return opencodeGuardFormer[hex.EncodeToString(sum[:])]
}

// HasOpencodeEntry reports whether the config src lists the OpenCode package
// entry, with or without a version. A config that does not parse holds none.
func HasOpencodeEntry(src []byte) bool {
	top, reason := opencodeTop(src)
	if reason != "" {
		return false
	}
	m, found := top.member(src, opencodePluginsKey)
	if !found || src[m.valStart] != '[' {
		return false
	}
	for _, it := range scanContainer(src, m.valStart).items {
		var name string
		if json.Unmarshal(src[it.start:it.end], &name) == nil && namesOpencodePackage(name) {
			return true
		}
	}
	return false
}

// guardUntouchedLine is the line of an untouched copy the rule removes; the
// caller adds its own line once the removal is verified.
func guardUntouchedLine(file string) string {
	return "untouched copy " + file + ": the plugins entry delivers the stage gate"
}

// guardRefreshedLine is the development-build line of a copy refreshed to the
// current render.
func guardRefreshedLine(file string) string {
	return "refreshed " + file + ": a development build holds the current stage gate"
}

// foreignOpencodePlugins returns a label for each plugins entry of the config
// src that gabo did not make, in order. A string prints as its name only when
// it is a plain npm package name (name, scope and version); anything else, an
// object, a tuple, a URL with credentials or a query token, prints as a
// redacted placeholder that names only its JSON kind, so no secret reaches a
// line. A config that does not parse, or has no plugins array, has none.
func foreignOpencodePlugins(src []byte) []string {
	top, reason := opencodeTop(src)
	if reason != "" {
		return nil
	}
	m, found := top.member(src, opencodePluginsKey)
	if !found || src[m.valStart] != '[' {
		return nil
	}
	var out []string
	for _, it := range scanContainer(src, m.valStart).items {
		raw := src[it.start:it.end]
		var name string
		if json.Unmarshal(raw, &name) != nil {
			out = append(out, redactedEntry(raw))
			continue
		}
		if namesOpencodePackage(name) {
			continue
		}
		if plainPluginName.MatchString(name) {
			out = append(out, name)
		} else {
			out = append(out, redactedEntry(nil))
		}
	}
	return out
}

// plainPluginName is the npm package spelling of a plugin entry: an optional
// scope, a name and an optional version, lower case, no URL, no query, no
// credentials.
var plainPluginName = regexp.MustCompile(`^(@[a-z0-9][a-z0-9._-]*/)?[a-z0-9][a-z0-9._-]*(@[a-z0-9][a-z0-9._+-]*)?$`)

// redactedEntry is the label of an entry whose value is not printed: the JSON
// kind of raw, or a plain redacted entry when raw is nil.
func redactedEntry(raw []byte) string {
	switch {
	case len(raw) > 0 && raw[0] == '{':
		return "<redacted object entry>"
	case len(raw) > 0 && raw[0] == '[':
		return "<redacted array entry>"
	}
	return "<redacted entry>"
}

// withoutLine returns lines without every line equal to line.
func withoutLine(lines []string, line string) []string {
	return slices.DeleteFunc(lines, func(l string) bool { return l == line })
}
