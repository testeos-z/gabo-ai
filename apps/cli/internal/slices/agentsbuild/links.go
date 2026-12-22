package agentsbuild

import (
	"path"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// The links step (intent 0047 S4, S13): where an engine reads a file whose
// whole format matches a gabo source, the build links it instead of copying
// it. Agent files are rendered, never linked. Slot skill links
// (gabo-<slot>) are not created by this step (a later task owns them), but
// existing ones are never removed either; main-session skill links are
// created for the assistant engines, as the runtime skills created them.
//
// Lock rows of links follow one convention, so whoever reads the lock needs
// no per-engine case: agent is "-" on every row with no agent, engine is
// "claude" for .claude/skills/* and CLAUDE.md, "shared" for the one
// .agents/skills/* file several engines read, and sha256 is the hash of the
// link target, as Node.hash does for every other link.

// skillDirOf is where an engine's skill links live and the engine their
// lock rows name. Codex, OpenCode and Pi all read .agents/skills, so their
// links are one shared file, written once.
func skillDirOf(engine string) (dir, rowEngine string, ok bool) {
	switch engine {
	case "claude":
		return ".claude/skills", "claude", true
	case "codex", "opencode", "pi":
		return ".agents/skills", "shared", true
	}
	return "", "", false
}

// managedSkillDirs are the dirs whose leftover gabo links a build removes:
// the current skill dirs and the former ones (.pi/skills, .opencode/skills)
// earlier builds placed links in.
var managedSkillDirs = []string{".claude/skills", ".agents/skills", ".pi/skills", ".opencode/skills"}

// linkOwners is the set of engines whose build owns the links at p: the
// engine of a .claude/skills link and of CLAUDE.md is claude, of a shared
// .agents/skills link any of codex, opencode and pi, and of a former-dir
// link the engine that used to write there.
func linkOwners(p string) ([]string, bool) {
	switch {
	case p == "CLAUDE.md":
		return []string{"claude"}, true
	case strings.HasPrefix(p, ".claude/skills/"):
		return []string{"claude"}, true
	case strings.HasPrefix(p, ".agents/skills/"):
		return []string{"codex", "opencode", "pi"}, true
	case strings.HasPrefix(p, ".pi/skills/"):
		return []string{"pi"}, true
	case strings.HasPrefix(p, ".opencode/skills/"):
		return []string{"opencode"}, true
	}
	return nil, false
}

// catalogSkills is every skill a spec agent lists, in spec order, each once.
func catalogSkills(spec agentspec.Spec) []string {
	var out []string
	for _, a := range spec.Agents {
		for _, name := range a.Skills {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// mainSessionSkills is every skill of the spec's main_session entry.
func mainSessionSkills(spec agentspec.Spec) []string {
	if spec.MainSession == nil {
		return nil
	}
	return slices.Clone(spec.MainSession.Skills)
}

// slotLinkNames is the fixed-name link of each slot whose adapter is a
// skill folder (gabo-<slot>, underscores written as hyphens), as the
// existing builds and gabo check name them.
func slotLinkNames(in Inputs) []string {
	var out []string
	for _, slot := range config.SlotNames {
		if path.Base(in.Team.Config.Slots[slot].Adapter) == "SKILL.md" {
			out = append(out, "gabo-"+strings.ReplaceAll(slot, "_", "-"))
		}
	}
	return out
}

func unionSkills(groups ...[]string) []string {
	var out []string
	for _, g := range groups {
		for _, name := range g {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// linkCandidate is one relative symlink the build wants at Path.
type linkCandidate struct {
	Path     string
	Engine   string // the lock row's engine
	Target   string // the link target, as written
	Resolved string // the project-relative path Target resolves to
}

// desiredLinks is the link candidates of engines, one per path, sorted by
// path. CLAUDE.md is a candidate only when claudeMD is set and claude is
// among the engines (S13).
func desiredLinks(engines, skills []string, claudeMD bool) []linkCandidate {
	byPath := map[string]linkCandidate{}
	add := func(c linkCandidate) {
		if _, ok := byPath[c.Path]; !ok {
			byPath[c.Path] = c
		}
	}
	for _, engine := range engines {
		dir, rowEngine, ok := skillDirOf(engine)
		if !ok {
			continue
		}
		up := strings.Repeat("../", strings.Count(dir, "/")+1)
		for _, name := range skills {
			resolved := skillsDir + "/" + name
			add(linkCandidate{
				Path:     dir + "/" + name,
				Engine:   rowEngine,
				Target:   up + resolved,
				Resolved: resolved,
			})
		}
	}
	if claudeMD && slices.Contains(engines, "claude") {
		add(linkCandidate{Path: "CLAUDE.md", Engine: "claude", Target: "AGENTS.md", Resolved: "AGENTS.md"})
	}
	out := make([]linkCandidate, 0, len(byPath))
	for _, c := range byPath {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b linkCandidate) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// links adds the files of the links step for the built engines, notes each
// entry it must leave alone, and names the leftover gabo links to remove.
// enginesAll is every engine in runtimes, built or por conectar: a link any
// of them needs is never removed. only, when set, limits the step to that
// engine's own link set.
func (s *Set) links(in Inputs, enginesAll, enginesBuilt []string, only string) {
	catalog := catalogSkills(in.Spec)
	mainSession := mainSessionSkills(in.Spec)
	// Protected from removal: every link any engine in runtimes needs or
	// that another step owns — catalog and main-session skills, and the
	// slot links this step does not create.
	protected := unionSkills(catalog, mainSession, slotLinkNames(in))
	desiredAll := map[string]bool{}
	for _, c := range desiredLinks(enginesAll, protected, true) {
		desiredAll[c.Path] = true
	}
	blocked := map[string]bool{}
	seen := map[string]bool{}
	add := func(c linkCandidate) {
		if !seen[c.Path] {
			seen[c.Path] = true
			s.addLink(in.Current, c, blocked)
		}
	}
	for _, c := range desiredLinks(enginesBuilt, catalog, true) {
		add(c)
	}
	// Main-session skill links go only to assistant engines (the existing
	// main-session rule): claude in .claude/skills, a shared engine in
	// .agents/skills.
	assistants := in.assistants()
	var msEngines []string
	for _, e := range enginesBuilt {
		if slices.Contains(assistants, e) {
			msEngines = append(msEngines, e)
		}
	}
	for _, c := range desiredLinks(msEngines, mainSession, false) {
		add(c)
	}
	s.linkRemovals(in, enginesBuilt, only, desiredAll, blocked)
}

// addLink adds candidate's file unless the entry at its path is not gabo's:
// a regular file or directory, or a link to a target outside the catalog.
// Such an entry is left unchanged and noted, never replaced. A gabo link to
// a wrong folder inside the catalog is replaced with the right target.
func (s *Set) addLink(current map[string]Node, c linkCandidate, blocked map[string]bool) {
	node, exists := current[c.Path]
	if !exists {
		s.Files = append(s.Files, File{Path: c.Path, Engine: c.Engine, Agent: "-", Link: c.Target})
		return
	}
	if node.Link != "" {
		resolved := resolveLink(c.Path, node.Link)
		if node.Link == c.Target || resolved == c.Resolved || isCatalogPath(resolved) {
			s.Files = append(s.Files, File{Path: c.Path, Engine: c.Engine, Agent: "-", Link: c.Target})
			return
		}
	}
	blocked[c.Path] = true
	s.note(c.Path + " is not a link to " + c.Target)
}

// linkRemovals names the leftover gabo links to remove and drops the lock
// rows of removed and blocked paths from Previous. A gabo link is one
// recorded in the previous lock under the link convention (agent "-") and
// still holding that link, or a gabo-* symlink pointing into .gabo/skills/
// (or, for CLAUDE.md, to AGENTS.md), as isGaboLink says. Anything else in a
// managed dir is the user's and stays.
func (s *Set) linkRemovals(in Inputs, enginesBuilt []string, only string, desiredAll, blocked map[string]bool) {
	owned := func(p string) bool {
		owners, ok := linkOwners(p)
		if !ok {
			return false
		}
		if only != "" {
			return slices.Contains(owners, only) && slices.Contains(enginesBuilt, only)
		}
		return slices.ContainsFunc(enginesBuilt, func(e string) bool { return slices.Contains(owners, e) })
	}
	removed := map[string]bool{}
	droppedRows := map[string]bool{}
	for p := range blocked {
		droppedRows[p] = true
	}
	add := func(p string) {
		if !removed[p] {
			removed[p] = true
			s.Removals = append(s.Removals, p)
		}
	}
	for _, r := range in.Lock {
		if r.Agent != "-" || desiredAll[r.Path] || blocked[r.Path] || !owned(r.Path) {
			continue
		}
		droppedRows[r.Path] = true
		if node, ok := in.Current[r.Path]; ok && isGaboLink(r.Path, node, &r) {
			add(r.Path)
		}
	}
	for p, node := range in.Current {
		if desiredAll[p] || blocked[p] || removed[p] || !owned(p) {
			continue
		}
		if isGaboLink(p, node, nil) {
			add(p)
		}
	}
	slices.Sort(s.Removals)
	s.Previous = slices.DeleteFunc(s.Previous, func(r agentslock.Row) bool { return droppedRows[r.Path] })
}

// isGaboLink reports whether node at p is a link gabo made: it still holds
// the target its lock row records, or it is a gabo-* symlink pointing into
// the catalog (or, for CLAUDE.md, to AGENTS.md) — the leftover rule gabo
// check has always applied. A user symlink of any other name that points
// into the catalog is the user's and stays.
func isGaboLink(p string, node Node, row *agentslock.Row) bool {
	if node.Link == "" {
		return false
	}
	if row != nil && row.SHA256 == (Node{Link: node.Link}).hash() {
		return true
	}
	if p == "CLAUDE.md" {
		return resolveLink(p, node.Link) == "AGENTS.md"
	}
	if !strings.HasPrefix(path.Base(p), "gabo-") {
		return false
	}
	return isCatalogPath(resolveLink(p, node.Link))
}

// resolveLink is the project-relative path a symlink at p with target
// resolves to, or "" for an absolute target.
func resolveLink(p, target string) string {
	if path.IsAbs(target) {
		return ""
	}
	return path.Join(path.Dir(p), target)
}

func isCatalogPath(p string) bool {
	return p == skillsDir || strings.HasPrefix(p, skillsDir+"/")
}
