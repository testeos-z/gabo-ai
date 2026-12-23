package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// ReviewRubrics lists the rubrics a review profile may name (intent 0046 S7,
// open question 5). The review skill of each one is named in the reviewer.
var ReviewRubrics = []string{"code", "design", "e2e", "docs"}

var (
	profileNamePattern = regexp.MustCompile(`^[a-z0-9-]+$`)
	// scriptNamePattern is the name rule of a review check script (intent 0046 S9),
	// the one the reviewer runner applies when it copies a script (review-head.sh
	// copy_base_script). Every place that accepts a script name uses ValidScriptName.
	scriptNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
)

// ValidScriptName reports whether name is a review check script name: lower case
// letters, digits and dashes, starting with a letter or digit.
func ValidScriptName(name string) bool {
	return scriptNamePattern.MatchString(name)
}

// Profile is one entry of review.profiles (intent 0046 S1): the paths it
// matches, and either its checks or every check of review.checks (full).
type Profile struct {
	Name    string   `yaml:"name"`
	Paths   []string `yaml:"paths"`
	Exclude []string `yaml:"exclude,omitempty"`
	// Checks is nil when the key is absent; an empty list is a profile that
	// runs no check of its own. Full and Checks are exclusive.
	Checks *[]CheckEntry `yaml:"checks,omitempty"`
	Full   bool          `yaml:"full,omitempty"`
	// fullFalse records an explicit full: false, which is refused (D3).
	fullFalse bool
	Rubric    string `yaml:"rubric,omitempty"`
}

// CheckEntry is one check of a profile (intent 0046 S1, S9): a command
// string with the rules of review.checks, or a mapping with script: naming a
// check script and its arguments, and an optional timeout in seconds.
type CheckEntry struct {
	// Command is the command string of a plain entry; empty for a script.
	Command string
	// Script is the "<name> [args...]" of a script entry; nil for a command.
	Script *string
	// Timeout is the script's timeout in seconds; nil when absent.
	Timeout *int
	// unknown lists the keys of a mapping entry that are not script or
	// timeout; validation names them.
	unknown []string
	// invalid is the reason an entry is neither a string nor a mapping; it is
	// reported on the entry's profile, not as a decode error.
	invalid string
}

// UnmarshalYAML reads a profile and refuses a full value that is not a YAML
// boolean: yaml.v3 would read a quoted "yes" as true (D3).
func (p *Profile) UnmarshalYAML(n *yaml.Node) error {
	type plain Profile
	var v plain
	var fullFalse bool
	if err := n.Decode(&v); err != nil {
		return err
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value != "full" {
			continue
		}
		full := n.Content[i+1]
		if full.Tag != "!!bool" && full.Tag != "!!null" {
			return fmt.Errorf("full must be true or false, got %q", full.Value)
		}
		// The decoded value covers every spelling of false (False, FALSE).
		fullFalse = full.Tag == "!!bool" && !v.Full
	}
	*p = Profile(v)
	p.fullFalse = fullFalse
	return nil
}

// ScriptName is the check script a script entry runs: the first word of its
// script value. Empty for a command entry or a script value with no word.
func (e CheckEntry) ScriptName() string {
	if e.Script == nil {
		return ""
	}
	fields := strings.Fields(*e.Script)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

// UnmarshalYAML reads a check entry: a scalar is a command, a mapping is a
// script entry.
func (e *CheckEntry) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		// Only a string is a command: "- 123" or "- true" is refused (D3).
		if n.Tag != "!!str" && n.Tag != "!!null" {
			e.invalid = "check command must be a string"
			return nil
		}
		e.Command = n.Value
		return nil
	case yaml.MappingNode:
		var m struct {
			Script  *string `yaml:"script"`
			Timeout *int    `yaml:"timeout"`
		}
		if err := n.Decode(&m); err != nil {
			return err
		}
		e.Script, e.Timeout = m.Script, m.Timeout
		for i := 0; i+1 < len(n.Content); i += 2 {
			if k := n.Content[i].Value; k != "script" && k != "timeout" {
				e.unknown = append(e.unknown, k)
			}
		}
		return nil
	default:
		e.invalid = "check entry must be a command string or a mapping with script:"
		return nil
	}
}

// profileErrors validates review.profiles (intent 0046 S1, S9, D3): one
// error per bad value, each naming its profile index.
func (c Config) profileErrors() []fieldError {
	var errs []fieldError
	seen := map[string]bool{}
	for i, p := range c.Review.Profiles {
		field := fmt.Sprintf("review.profiles[%d]", i)
		fail := func(msg string) { errs = append(errs, fieldError{field, msg}) }
		// Only a valid name is recorded: a bad name is reported on its own
		// profile and never counts as a duplicate of a later one.
		switch {
		case p.Name == "":
			fail("name must be set")
		case !profileNamePattern.MatchString(p.Name):
			fail(fmt.Sprintf("name %q must be lower case letters, digits and dashes", p.Name))
		case seen[p.Name]:
			fail(fmt.Sprintf("name %q is used by another profile", p.Name))
		default:
			seen[p.Name] = true
		}
		if len(p.Paths) == 0 {
			fail("paths must list at least one glob")
		}
		for _, g := range append(slices.Clone(p.Paths), p.Exclude...) {
			if strings.TrimSpace(g) == "" {
				fail("paths and exclude entries must not be blank")
				break
			}
		}
		if p.fullFalse {
			fail("full must be true when set; remove it to list checks")
		}
		switch {
		case p.Checks != nil && p.Full:
			fail("set either checks or full: true, not both")
		case p.Checks == nil && !p.Full:
			fail("set checks or full: true")
		}
		if p.Rubric != "" && !slices.Contains(ReviewRubrics, p.Rubric) {
			fail(fmt.Sprintf("rubric %q is unknown; use one of %s", p.Rubric, strings.Join(ReviewRubrics, ", ")))
		}
		if p.Checks == nil {
			continue
		}
		for _, e := range *p.Checks {
			switch {
			case e.invalid != "":
				fail(e.invalid)
			case len(e.unknown) > 0:
				fail(fmt.Sprintf("check entry has unknown key %q; use script and timeout", e.unknown[0]))
			case e.Script != nil && e.ScriptName() == "":
				fail("script must name a check script")
			case e.Script != nil && !ValidScriptName(e.ScriptName()):
				fail(fmt.Sprintf("script name %q must be lower case letters, digits and dashes", e.ScriptName()))
			case e.Script == nil && e.Timeout != nil:
				fail("timeout is valid only on a script check")
			case e.Script == nil && strings.TrimSpace(e.Command) == "":
				fail("check entries must not be blank")
			}
			if e.Timeout != nil && *e.Timeout <= 0 {
				fail("timeout must be a positive number of seconds")
			}
		}
	}
	return errs
}
