package reviewerprofiles

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// doc is a parsed gabo.yaml: its lines (each keeps its newline) and the nodes
// of review.profiles that the edits address.
type doc struct {
	lines []string
	// review is the review mapping; key and value are the profiles pair,
	// both nil when the key is absent.
	review *yaml.Node
	key    *yaml.Node
	value  *yaml.Node
}

// item is one profile of review.profiles: its name and the 1-based inclusive
// line range of its block, from the dash to its last value.
type item struct {
	name       string
	start, end int
	dash       int
}

func parseDoc(src []byte) (doc, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(src, &root); err != nil {
		return doc{}, fmt.Errorf("decode yaml: %w", err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return doc{}, errors.New("gabo.yaml must be a mapping")
	}
	lines := strings.SplitAfter(string(src), "\n")
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	_, review := mapPair(root.Content[0], "review")
	if review == nil {
		return doc{}, errors.New("gabo.yaml has no review block")
	}
	if review.Kind != yaml.MappingNode || review.Style&yaml.FlowStyle != 0 || len(review.Content) == 0 {
		return doc{}, errors.New("review must be a block mapping; edit it by hand")
	}
	key, value := mapPair(review, "profiles")
	return doc{lines: lines, review: review, key: key, value: value}, nil
}

func mapPair(m *yaml.Node, name string) (*yaml.Node, *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == name {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

// isEmptyFlow reports a `profiles: []` value.
func (d doc) isEmptyFlow() bool {
	return d.value != nil && d.value.Kind == yaml.SequenceNode && d.value.Style&yaml.FlowStyle != 0 && len(d.value.Content) == 0
}

// items lists the profiles of a block list; a null value has none.
func (d doc) items() ([]item, error) {
	if d.value == nil || (d.value.Kind == yaml.ScalarNode && d.value.Tag == "!!null") {
		return nil, nil
	}
	if d.value.Kind != yaml.SequenceNode || d.value.Style&yaml.FlowStyle != 0 {
		if d.isEmptyFlow() {
			return nil, nil
		}
		return nil, errors.New("review.profiles must be a block list; edit it by hand")
	}
	var out []item
	for _, n := range d.value.Content {
		start := d.dashLine(n.Line)
		_, name := mapPair(n, "name")
		nm := ""
		if name != nil {
			nm = name.Value
		}
		out = append(out, item{name: nm, start: start, end: maxLine(n), dash: indentOf(d.lines[start-1])})
	}
	return out, nil
}

// dashLine finds the line of the "-" that opens the item whose mapping starts at line.
func (d doc) dashLine(line int) int {
	if strings.HasPrefix(strings.TrimLeft(d.lines[line-1], " "), "-") {
		return line
	}
	if line > 1 && strings.HasPrefix(strings.TrimLeft(d.lines[line-2], " "), "-") {
		return line - 1
	}
	return line
}

// find returns the named profile and its position in the list.
func (d doc) find(name string) (item, int, []item, error) {
	items, err := d.items()
	if err != nil {
		return item{}, 0, nil, err
	}
	for i, it := range items {
		if it.name == name {
			return it, i, items, nil
		}
	}
	return item{}, 0, nil, fmt.Errorf("profile %q is not in review.profiles", name)
}

// AddProfile returns src with the profile added after the last profile. A
// result that fails config or schema validation is an error and no bytes.
func AddProfile(src []byte, s Spec) ([]byte, error) {
	d, err := parseDoc(src)
	if err != nil {
		return nil, err
	}
	items, err := d.items()
	if err != nil {
		return nil, err
	}
	if s.Full && s.Checks != nil {
		return nil, fmt.Errorf("review.profiles[%d]: set either checks or full: true, not both", len(items))
	}
	keyCol := d.review.Content[0].Column - 1
	var out []string
	switch {
	case d.isEmptyFlow():
		keyLine := d.key.Line
		if d.key.LineComment != "" || d.value.LineComment != "" || strings.TrimRight(d.lines[keyLine-1], "\r\n") != strings.Repeat(" ", keyCol)+"profiles: []" {
			return nil, errors.New("review.profiles is written in one line with a comment; edit it by hand")
		}
		repl := append([]string{strings.Repeat(" ", keyCol) + "profiles:\n"}, renderItem(keyCol+2, s)...)
		out = splice(d.lines, keyLine, keyLine, repl)
	case len(items) > 0:
		out = insertAfter(d.lines, items[len(items)-1].end, renderItem(items[0].dash, s))
	case d.value != nil:
		repl := renderItem(keyCol+2, s)
		out = insertAfter(d.lines, d.key.Line, repl)
	default:
		repl := append([]string{strings.Repeat(" ", keyCol) + "profiles:\n"}, renderItem(keyCol+2, s)...)
		out = insertAfter(d.lines, maxLine(d.review), repl)
	}
	return finish(out)
}

// EditProfile returns src with the named profile rewritten from its values and the patch.
func EditProfile(src []byte, name string, p Patch) ([]byte, error) {
	d, err := parseDoc(src)
	if err != nil {
		return nil, err
	}
	it, idx, _, err := d.find(name)
	if err != nil {
		return nil, err
	}
	if p.Full != nil && *p.Full && p.Checks != nil {
		return nil, fmt.Errorf("review.profiles[%d]: set either checks or full: true, not both", idx)
	}
	if err := d.refuseComments(it); err != nil {
		return nil, err
	}
	cfg, err := config.Parse(src)
	if err != nil {
		return nil, err
	}
	s := specOf(cfg.Review.Profiles[idx])
	if p.Paths != nil {
		s.Paths = *p.Paths
	}
	if p.Exclude != nil {
		s.Exclude = *p.Exclude
	}
	if p.Rubric != nil {
		s.Rubric = *p.Rubric
	}
	if p.Full != nil {
		s.Full = *p.Full
		if s.Full {
			s.Checks = nil
		}
	}
	if p.Checks != nil {
		s.Checks = *p.Checks
		s.Full = false
	}
	return finish(splice(d.lines, it.start, it.end, renderItem(it.dash, s)))
}

// RemoveProfile returns src without the named profile. Removing the last one
// leaves `profiles: []`, so the other lines stay as they were.
func RemoveProfile(src []byte, name string) ([]byte, error) {
	d, err := parseDoc(src)
	if err != nil {
		return nil, err
	}
	it, _, items, err := d.find(name)
	if err != nil {
		return nil, err
	}
	if err := d.refuseComments(it); err != nil {
		return nil, err
	}
	out := splice(d.lines, it.start, it.end, nil)
	if len(items) == 1 {
		if d.key.LineComment != "" || d.value.LineComment != "" {
			return nil, errors.New("review.profiles has a comment on its key line: remove the last profile by hand")
		}
		keyCol := d.key.Column - 1
		out = splice(out, d.key.Line, d.key.Line, []string{strings.Repeat(" ", keyCol) + "profiles: []\n"})
	}
	return finish(out)
}

// refuseComments stops an edit that would drop a comment inside the profile's block.
func (d doc) refuseComments(it item) error {
	// Any "#" in the block counts, on the dash line or below it: a trailing
	// comment is as lost as a whole-line one. A quoted "#" is refused too,
	// which is safe: the edit is only refused, never applied.
	for l := it.start; l <= it.end; l++ {
		if strings.Contains(d.lines[l-1], "#") {
			return fmt.Errorf("profile %q has comments inside its block: edit it by hand so they are kept", it.name)
		}
	}
	return nil
}

func specOf(p config.Profile) Spec {
	s := Spec{Name: p.Name, Paths: p.Paths, Exclude: p.Exclude, Rubric: p.Rubric, Full: p.Full}
	if p.Checks != nil {
		s.Checks = []Check{}
		for _, e := range *p.Checks {
			if e.Script == nil {
				s.Checks = append(s.Checks, Check{Command: e.Command})
				continue
			}
			c := Check{Script: *e.Script}
			if e.Timeout != nil {
				c.Timeout = *e.Timeout
			}
			s.Checks = append(s.Checks, c)
		}
	}
	return s
}

// renderItem writes one profile block: the dash at column dash, its keys two columns in.
func renderItem(dash int, s Spec) []string {
	key := dash + 2
	out := []string{pad(dash) + "- name: " + scalar(s.Name)}
	out = append(out, list(key, "paths", s.Paths)...)
	if len(s.Exclude) > 0 {
		out = append(out, list(key, "exclude", s.Exclude)...)
	}
	if s.Rubric != "" {
		out = append(out, pad(key)+"rubric: "+scalar(s.Rubric))
	}
	switch {
	case s.Full:
		out = append(out, pad(key)+"full: true")
	case s.Checks != nil && len(s.Checks) == 0:
		out = append(out, pad(key)+"checks: []")
	case s.Checks != nil:
		out = append(out, pad(key)+"checks:")
		for _, c := range s.Checks {
			if c.Script == "" {
				out = append(out, pad(key+2)+"- "+scalar(c.Command))
				continue
			}
			out = append(out, pad(key+2)+"- script: "+scalar(c.Script))
			if c.Timeout > 0 {
				out = append(out, pad(key+4)+"timeout: "+strconv.Itoa(c.Timeout))
			}
		}
	}
	for i := range out {
		out[i] += "\n"
	}
	return out
}

func list(key int, name string, vals []string) []string {
	if len(vals) == 0 {
		return []string{pad(key) + name + ": []"}
	}
	out := []string{pad(key) + name + ":"}
	for _, v := range vals {
		out = append(out, pad(key+2)+"- "+scalar(v))
	}
	return out
}

// scalar quotes a value only when YAML needs it.
func scalar(v string) string {
	b, err := yaml.Marshal(v)
	if err != nil {
		return strconv.Quote(v)
	}
	return strings.TrimSuffix(string(b), "\n")
}

func pad(n int) string { return strings.Repeat(" ", n) }

func indentOf(line string) int { return len(line) - len(strings.TrimLeft(line, " ")) }

func maxLine(n *yaml.Node) int {
	m := n.Line
	for _, c := range n.Content {
		m = max(m, maxLine(c))
	}
	return m
}

// insertAfter adds repl after line n, closing line n with a newline if the file lacks one.
func insertAfter(lines []string, n int, repl []string) []string {
	if !strings.HasSuffix(lines[n-1], "\n") {
		lines = append([]string{}, lines...)
		lines[n-1] += "\n"
	}
	return splice(lines, n+1, n, repl)
}

// splice replaces lines from..to (1-based, inclusive) with repl.
func splice(lines []string, from, to int, repl []string) []string {
	out := make([]string, 0, len(lines)-(to-from+1)+len(repl))
	out = append(out, lines[:from-1]...)
	out = append(out, repl...)
	return append(out, lines[to:]...)
}

// finish joins the lines and refuses the result unless gabo check accepts it.
func finish(lines []string) ([]byte, error) {
	out := []byte(strings.Join(lines, ""))
	if _, err := config.Parse(out); err != nil {
		return nil, err
	}
	if err := config.ValidateSchema(config.SchemaProject, out); err != nil {
		return nil, err
	}
	return out, nil
}
