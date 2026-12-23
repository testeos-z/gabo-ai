// Package agentspec loads and validates the neutral agent spec (TRD 8.1,
// D24): the engine-independent list of gabo agents that runtime skills build
// into agent files and `gabo check` verifies.
//
// The loader reads from a catalog root: the embedded catalog
// (skills.Catalog()) or the project's .gabo/skills/ copy.
package agentspec

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	// Dir is the catalog skill that holds the spec and the agent templates.
	Dir = "gabo-agent-templates"
	// File is the spec path relative to the catalog root.
	File = Dir + "/agents.yaml"
	// MainSession is the launched_by value of an agent the main session (the
	// assistant) launches; it is not an agent file itself.
	MainSession = "main-session"
)

// Agent is one gabo agent that runs from an agent file.
type Agent struct {
	ID   string `yaml:"id"`
	Role string `yaml:"role"`
	// Skills are catalog skill names the agent loads.
	Skills []string `yaml:"skills"`
	// Tools are engine-neutral capabilities, for example tracker, git, memory.
	Tools []string `yaml:"tools"`
	// LaunchedBy is another agent id or MainSession.
	LaunchedBy string `yaml:"launched_by"`
	// Template is the canonical prompt file name (intent 0047 S1), bare.
	Template string `yaml:"template"`
	// AliasOf names the spec agent this row resolves to for one minor release
	// (intent 0041 S9): the alias is built from the same template, and gabo
	// check warns that it will be removed. Empty for an agent of its own.
	AliasOf string `yaml:"alias_of"`
	// Profile names the worker profile of a profile worker (intent 0041 S8): the
	// row lists skill gabo-profile-<Profile>, which must declare a done contract.
	Profile string `yaml:"profile"`
}

// MainSessionEntry is the owner's main-session entry (spec 0009 D4): the
// assistant agent template and the scoped block a runtime skill builds only
// for runtimes.assistant. It is no spec agent: IDs and Agents never hold it.
type MainSessionEntry struct {
	ID   string `yaml:"id"`
	Role string `yaml:"role"`
	// Skills are catalog skill names the main session loads.
	Skills []string `yaml:"skills"`
	// Template is the canonical prompt file name, as in agents.Files (intent
	// 0047 S1, D11); the template folder is retired (plan T18). The scoped
	// block is built from text by the build, so it has no file here.
	Template string `yaml:"template"`
}

// Spec is the validated content of agents.yaml.
type Spec struct {
	Agents []Agent `yaml:"agents"`
	// MainSession is nil when agents.yaml has no main_session entry.
	MainSession *MainSessionEntry `yaml:"main_session"`
}

// AliasOf returns the agent id that id is an alias of, or "" when id is no
// alias or not in the spec.
func (s Spec) AliasOf(id string) string {
	for _, a := range s.Agents {
		if a.ID == id {
			return a.AliasOf
		}
	}
	return ""
}

// IDs lists the agent ids in spec order; the main-session entry is not one.
func (s Spec) IDs() []string {
	ids := make([]string, len(s.Agents))
	for i, a := range s.Agents {
		ids[i] = a.ID
	}
	return ids
}

// Load reads File from the catalog root and validates it: required fields,
// unique ids, every launched_by and template resolves, every skill exists in
// the catalog (a directory with a SKILL.md) and launched_by has no cycle; an
// optional main_session entry needs an id that is no spec agent, a role, and
// a template and block that resolve. It reports every problem found.
func Load(root fs.FS) (Spec, error) {
	b, err := fs.ReadFile(root, File)
	if err != nil {
		return Spec{}, fmt.Errorf("read %s: %w", File, err)
	}
	var spec Spec
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&spec); err != nil {
		return Spec{}, fmt.Errorf("parse %s: %w", File, err)
	}
	if err := checkEmptyAliasOf(b); err != nil {
		return Spec{}, fmt.Errorf("%s: %w", File, err)
	}
	if err := validate(root, spec); err != nil {
		return Spec{}, fmt.Errorf("%s: %w", File, err)
	}
	return spec, nil
}

// checkEmptyAliasOf refuses an alias_of key that is present but empty or null:
// the key must be absent for an agent of its own, or name the agent it
// resolves to (intent 0041 S9). The string field cannot tell the two apart, so
// the document tree decides.
func checkEmptyAliasOf(b []byte) error {
	var root yaml.Node
	if err := yaml.Unmarshal(b, &root); err != nil {
		return err
	}
	if len(root.Content) == 0 {
		return nil
	}
	agents := mapValue(root.Content[0], "agents")
	if agents == nil || agents.Kind != yaml.SequenceNode {
		return nil
	}
	for _, a := range agents.Content {
		v := mapValue(a, "alias_of")
		if v == nil || v.Kind != yaml.ScalarNode || (v.Value != "" && v.ShortTag() != "!!null") {
			continue
		}
		id := mapValue(a, "id")
		name := "?"
		if id != nil {
			name = id.Value
		}
		return fmt.Errorf("agent %s: alias_of is empty; remove the key or name the agent it resolves to", name)
	}
	return nil
}

// mapValue returns the value node of key in a mapping node, or nil.
func mapValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func validate(root fs.FS, spec Spec) error {
	if len(spec.Agents) == 0 {
		return errors.New("no agents")
	}
	var errs []error
	fail := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	byID := map[string]Agent{}
	for i, a := range spec.Agents {
		if a.ID == "" {
			fail("agent %d: missing id", i+1)
			continue
		}
		if _, dup := byID[a.ID]; dup {
			fail("agent %s: duplicate id", a.ID)
			continue
		}
		byID[a.ID] = a
	}
	for _, a := range spec.Agents {
		if a.ID == "" {
			continue
		}
		if a.Role == "" {
			fail("agent %s: missing role", a.ID)
		}
		if len(a.Tools) == 0 {
			fail("agent %s: missing tools", a.ID)
		}
		for _, c := range a.Tools {
			if !slices.Contains(Capabilities, c) {
				fail("agent %s: tool %q is not a capability (%s)", a.ID, c, strings.Join(Capabilities, ", "))
			}
		}
		switch _, known := byID[a.LaunchedBy]; {
		case a.LaunchedBy == "":
			fail("agent %s: missing launched_by", a.ID)
		case a.LaunchedBy != MainSession && !known:
			fail("agent %s: launched_by %q is not a spec agent or %s", a.ID, a.LaunchedBy, MainSession)
		}
		if a.AliasOf != "" {
			if t, known := byID[a.AliasOf]; !known || t.AliasOf != "" {
				fail("agent %s: alias_of %q is not a spec agent of its own", a.ID, a.AliasOf)
			}
		}
		checkPrompt(fail, "agent "+a.ID, a.Template)
		checkSkills(root, fail, "agent "+a.ID, a.Skills)
		if a.Profile != "" {
			checkProfile(root, fail, a)
		}
	}
	if m := spec.MainSession; m != nil {
		validateMainSession(root, fail, *m, byID)
	}
	if err := checkCycles(spec, byID); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func validateMainSession(root fs.FS, fail func(string, ...any), m MainSessionEntry, byID map[string]Agent) {
	const who = "main_session"
	if m.ID == "" {
		fail("%s: missing id", who)
	} else if _, clash := byID[m.ID]; clash {
		fail("%s: id %s is a spec agent", who, m.ID)
	}
	if m.Role == "" {
		fail("%s: missing role", who)
	}
	checkSkills(root, fail, who, m.Skills)
	checkPrompt(fail, who, m.Template)
}

// checkPrompt requires template p to be one bare file name: the canonical
// prompt in PromptsDir (CheckPrompts reports one that is missing or has a slot).
func checkPrompt(fail func(string, ...any), who, p string) {
	switch {
	case p == "":
		fail("%s: missing template", who)
	case !fs.ValidPath(p) || p == "." || strings.Contains(p, "/"):
		fail("%s: template %q must be a canonical prompt file name", who, p)
	}
}

// checkSkills requires every name to be a catalog skill folder.
func checkSkills(root fs.FS, fail func(string, ...any), who string, names []string) {
	for _, s := range names {
		if s == "" || strings.Contains(s, "/") || !isFile(root, s+"/SKILL.md") {
			fail("%s: skill %q not in the catalog", who, s)
		}
	}
}

// checkCycles follows each launched_by chain and reports the first cycle; with
// one launcher per agent a chain revisits an agent only through a cycle.
func checkCycles(spec Spec, byID map[string]Agent) error {
	for _, a := range spec.Agents {
		if a.ID == "" {
			continue
		}
		var chain []string
		at := map[string]int{}
		for id := a.ID; ; {
			if i, seen := at[id]; seen {
				loop := append(chain[i:], id)
				return fmt.Errorf("launched_by cycle: %s", strings.Join(loop, " -> "))
			}
			next, ok := byID[id]
			if !ok {
				break
			}
			at[id] = len(chain)
			chain = append(chain, id)
			id = next.LaunchedBy
		}
	}
	return nil
}

// DoneContractHeading names the section a profile skill uses for its done
// contract (intent 0041 S8): one bullet per observable check.
const DoneContractHeading = "## Done contract"

// CheckDoneContract requires the catalog skill file skill (for example
// "gabo-profile-design/SKILL.md") to declare a done contract: a section headed
// DoneContractHeading, ending at the next level-2 heading, with at least one
// non-blank bullet. A missing file or section is an error.
func CheckDoneContract(root fs.FS, skill string) error {
	b, err := fs.ReadFile(root, skill)
	if err != nil {
		return fmt.Errorf("%s: %w", skill, err)
	}
	checks, found := doneContractChecks(string(b))
	switch {
	case !found:
		return fmt.Errorf("%s: no %q section", skill, DoneContractHeading)
	case checks == 0:
		return fmt.Errorf("%s: %q section has no check bullet", skill, DoneContractHeading)
	}
	return nil
}

// doneContractChecks counts the non-blank bullets under DoneContractHeading and
// reports whether the heading exists.
func doneContractChecks(doc string) (checks int, found bool) {
	in := false
	for _, line := range strings.Split(doc, "\n") {
		if strings.HasPrefix(line, "## ") {
			in = strings.TrimSpace(line) == DoneContractHeading
			found = found || in
			continue
		}
		if in && strings.HasPrefix(line, "- ") && strings.TrimSpace(line[2:]) != "" {
			checks++
		}
	}
	return checks, found
}

// checkProfile requires a profile row to list its profile skill
// gabo-profile-<profile>, and that skill to declare its done contract (intent
// 0041 S8): a worker profile without one does not build.
func checkProfile(root fs.FS, fail func(string, ...any), a Agent) {
	skill := "gabo-profile-" + a.Profile
	if !slices.Contains(a.Skills, skill) {
		fail("agent %s: profile %s needs skill %s in skills", a.ID, a.Profile, skill)
		return
	}
	if err := CheckDoneContract(root, skill+"/SKILL.md"); err != nil {
		fail("agent %s: profile %s: %v", a.ID, a.Profile, err)
	}
}

func isFile(root fs.FS, p string) bool {
	info, err := fs.Stat(root, p)
	return err == nil && info.Mode().IsRegular()
}
