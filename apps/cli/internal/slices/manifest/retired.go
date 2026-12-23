package manifest

import (
	"fmt"
	"slices"
	"strings"
)

// Retired names a piece an earlier release had and this release drops, with
// the reason. Path is a file or a directory; a directory covers its contents.
type Retired struct {
	Path   string
	Reason string
}

// RetiredPieces is the list of dropped pieces (S21).
var RetiredPieces = []Retired{
	{
		Path:   ".gabo/skills/gabo-agent-templates/agents",
		Reason: "superseded by the canonical prompts in .gabo/agents/ (intent 0047 D11); removed with the templates (plan T18)",
	},
}

// Unexplained returns the paths of previous that the manifest neither expects
// nor retires, sorted. previous is the previous release's list of project
// paths; an empty result means every path is accounted for.
func Unexplained(previous []string, m Manifest, retired []Retired) []string {
	var out []string
	for _, p := range previous {
		if !covered(p, m, retired) {
			out = append(out, p)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func covered(p string, m Manifest, retired []Retired) bool {
	for _, piece := range m.Pieces {
		if within(p, piece.Path) || slices.ContainsFunc(piece.Alternatives, func(a string) bool { return within(p, a) }) {
			return true
		}
	}
	for _, r := range retired {
		if within(p, r.Path) {
			return true
		}
	}
	return false
}

// within reports whether p is dir itself or lies under it.
func within(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

// KindProblems reports each kind a manifest uses that has no writer or no
// judge in the registry, and each registry entry left incomplete (S21).
// Equal output means every kind is covered.
func KindProblems(registry []KindInfo, m Manifest) []string {
	var out []string
	for _, k := range registry {
		if k.Writer == "" {
			out = append(out, fmt.Sprintf("kind %s has no writer", k.Kind))
		}
		if k.Judge == "" {
			out = append(out, fmt.Sprintf("kind %s has no judge", k.Kind))
		}
	}
	for _, kind := range usedKinds(m) {
		if !slices.ContainsFunc(registry, func(k KindInfo) bool { return k.Kind == kind }) {
			out = append(out, fmt.Sprintf("kind %s is not in the registry", kind))
		}
	}
	slices.Sort(out)
	return out
}

func usedKinds(m Manifest) []Kind {
	var out []Kind
	for _, p := range m.Pieces {
		if !slices.Contains(out, p.Kind) {
			out = append(out, p.Kind)
		}
	}
	return out
}
