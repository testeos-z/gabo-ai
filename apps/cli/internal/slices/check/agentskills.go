package check

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// templateLink is a fixed-name link an agent's canonical prompt names: the
// slot and the link name gabo-<slot> ("_" written "-").
type templateLink struct{ slot, name string }

// promptLinks lists the fixed-name slot links a canonical prompt names in
// backticks, in prompt order, each once, for a slot whose adapter is a skill
// folder (intent 0047 S1). It is the rule the build applies (agentsbuild
// skills), so the agent file must list exactly these.
func promptLinks(b []byte, cfg config.Config) []templateLink {
	common, _ := agents.Split(string(b))
	var out []templateLink
	for _, slot := range config.SlotNames {
		name := "gabo-" + strings.ReplaceAll(slot, "_", "-")
		if path.Base(cfg.Slots[slot].Adapter) == "SKILL.md" && strings.Contains(common, "`"+name+"`") {
			out = append(out, templateLink{slot: slot, name: name})
		}
	}
	slices.SortStableFunc(out, func(x, y templateLink) int {
		return strings.Index(common, "`"+x.name+"`") - strings.Index(common, "`"+y.name+"`")
	})
	return out
}

// expectedSkill is one skill an agent file must list once: name, or alt (the
// frontmatter name of a fixed-name link's adapter) in its place.
type expectedSkill struct{ name, alt string }

// compareSkills matches the skills an agent file lists against want as a set
// with no duplicates: missing holds each wanted name listed under neither
// name; duplicate each wanted entry listed more than once (by its name or
// alt), once, as its first extra copy writes it; extra each listed skill that
// matches no wanted entry, every copy (spec 0014 S2). All three keep list
// order.
func compareSkills(want []expectedSkill, got []string) (missing, duplicate, extra []string) {
	matched := make([]bool, len(want))
	reported := make([]bool, len(want))
	for _, s := range got {
		first, free := -1, -1
		for i, w := range want {
			if w.name != s && (w.alt == "" || w.alt != s) {
				continue
			}
			if first < 0 {
				first = i
			}
			if !matched[i] {
				free = i
				break
			}
		}
		switch {
		case free >= 0:
			matched[free] = true
		case first < 0:
			extra = append(extra, s)
		case !reported[first]:
			reported[first] = true
			duplicate = append(duplicate, s)
		}
	}
	for i, w := range want {
		if !matched[i] {
			missing = append(missing, w.name)
		}
	}
	return missing, duplicate, extra
}

// checkAgentSkills requires the agent file to list exactly the spec skills of
// agent id plus the fixed-name links its template in the project catalog copy
// names, each once, in the place the runtime skill declares as
// metadata.agent_skills (intent 0008 S1, D2). Without that declaration it
// checks nothing (checkAgentMeta reports it).
func (u *UseCase) checkAgentSkills(r *Report, cfg config.Config, rt string, spec agentspec.Spec, id, file string) error {
	meta, ok := u.runtimeMeta(rt)
	i := slices.IndexFunc(spec.Agents, func(a agentspec.Agent) bool { return a.ID == id })
	if !ok || !meta.AgentSkills.declared() || i < 0 {
		return nil
	}
	a := spec.Agents[i]
	promptPath := path.Join(agentspec.PromptsDir, a.Prompt())
	prompt, err := fs.ReadFile(u.project, promptPath)
	if errors.Is(err, fs.ErrNotExist) {
		return nil // a missing prompt is reported by the prompts check (intent 0047 S1)
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", promptPath, err)
	}
	b, err := fs.ReadFile(u.project, file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	var want []expectedSkill
	add := func(w expectedSkill) {
		if !slices.ContainsFunc(want, func(e expectedSkill) bool { return e.name == w.name }) {
			want = append(want, w)
		}
	}
	for _, s := range a.Skills {
		add(expectedSkill{name: s})
	}
	for _, l := range promptLinks(prompt, cfg) {
		add(expectedSkill{name: l.name, alt: u.adapterName(cfg, l.slot, l.name)})
	}
	missing, duplicate, extra := compareSkills(want, meta.AgentSkills.skills(b))
	for _, s := range missing {
		r.failAt(invalidAgent(rt, file), fmt.Sprintf("✗ agent %s (%s): skill %s missing", id, rt, s), "why: "+file, NextRebuild)
	}
	for _, s := range duplicate {
		r.failAt(invalidAgent(rt, file), fmt.Sprintf("✗ agent %s (%s): skill %s listed twice", id, rt, s), "why: "+file, NextRebuild)
	}
	for _, s := range extra {
		r.failAt(invalidAgent(rt, file), fmt.Sprintf("✗ agent %s (%s): skill %s not in the agent spec", id, rt, s), "why: "+file, NextRebuild)
	}
	return nil
}

// adapterName returns the frontmatter name of the slot's adapter skill when
// it differs from the link name, else "".
func (u *UseCase) adapterName(cfg config.Config, slot, link string) string {
	s, ok := cfg.Slots[slot]
	if !ok {
		return ""
	}
	file := u.adapterPath(slot, s.Adapter)
	if !insideRepo(file) {
		return ""
	}
	b, err := fs.ReadFile(u.project, file)
	if err != nil {
		return "" // reported by checkSlots
	}
	name, _ := frontmatterValue(b, "name").(string)
	if name = strings.TrimSpace(name); name == link {
		return ""
	}
	return name
}
