package agentsbuild

import (
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// The links step (intent 0047 S4, S13): where an engine reads a file whose
// whole format matches a gabo source, the build links it instead of copying
// it. Agent files are rendered, never linked. Main-session skill links are
// created for the assistant engines and fixed-name slot links
// (gabo-<slot>) for every built engine, pointing at the slot adapter
// folder, as the runtime skills created them and gabo check validates;
// OpenCode builds also link gabo-reviewer-config in the shared dir.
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

// slotAdapterFolder resolves slots.<slot>.adapter to its project folder,
// as gabo check does: a methodology adapter may be a bare skill name read
// from the catalog copy, any other adapter must be a <folder>/SKILL.md
// inside the project.
func slotAdapterFolder(in Inputs, slot string) (string, bool) {
	adapter := path.Clean(strings.TrimSpace(in.Team.Config.Slots[slot].Adapter))
	if slot == config.SlotMethodology && !strings.Contains(adapter, "/") && path.Ext(adapter) == "" {
		adapter = path.Join(skillsDir, adapter, "SKILL.md")
	}
	if path.Base(adapter) != "SKILL.md" || !insideProject(adapter) {
		return "", false
	}
	return path.Dir(adapter), true
}

// slotFolders is every configured slot's adapter folder.
func slotFolders(in Inputs) []string {
	var out []string
	for _, slot := range config.SlotNames {
		if folder, ok := slotAdapterFolder(in, slot); ok && !slices.Contains(out, folder) {
			out = append(out, folder)
		}
	}
	return out
}

// slotLinkNames is the fixed-name link of each slot with an adapter folder
// (gabo-<slot>, underscores written as hyphens).
func slotLinkNames(in Inputs) []string {
	var out []string
	for _, slot := range config.SlotNames {
		if _, ok := slotAdapterFolder(in, slot); ok {
			out = append(out, "gabo-"+strings.ReplaceAll(slot, "_", "-"))
		}
	}
	return out
}

func insideProject(p string) bool {
	return !path.IsAbs(p) && !slices.Contains(strings.Split(p, "/"), "..") && fs.ValidPath(path.Clean(p))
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

// slotCandidates is the fixed-name slot links of engines: gabo-<slot> in
// each engine's skill dir pointing at the adapter folder, relative to that
// dir. A slot whose adapter folder already is the link path needs no link.
func slotCandidates(in Inputs, engines []string) []linkCandidate {
	byPath := map[string]linkCandidate{}
	for _, slot := range config.SlotNames {
		folder, ok := slotAdapterFolder(in, slot)
		if !ok {
			continue
		}
		name := "gabo-" + strings.ReplaceAll(slot, "_", "-")
		for _, engine := range engines {
			dir, rowEngine, ok := skillDirOf(engine)
			if !ok {
				continue
			}
			p := dir + "/" + name
			if p == folder {
				continue
			}
			if _, dup := byPath[p]; !dup {
				byPath[p] = linkCandidate{Path: p, Engine: rowEngine, Target: relFrom(dir, folder), Resolved: folder}
			}
		}
	}
	out := make([]linkCandidate, 0, len(byPath))
	for _, c := range byPath {
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b linkCandidate) int { return strings.Compare(a.Path, b.Path) })
	return out
}

// relFrom returns the relative slash path from dir to target, both clean
// and project-relative (the form gabo check requires of a skill link).
func relFrom(dir, target string) string {
	d := strings.Split(dir, "/")
	t := strings.Split(target, "/")
	i := 0
	for i < len(d) && i < len(t) && d[i] == t[i] {
		i++
	}
	parts := make([]string, 0, len(d)-i+len(t)-i)
	for range d[i:] {
		parts = append(parts, "..")
	}
	parts = append(parts, t[i:]...)
	if len(parts) == 0 {
		return "."
	}
	return strings.Join(parts, "/")
}

// links adds the files of the links step for the built engines, notes each
// entry it must leave alone, and names the leftover gabo links to remove.
// enginesAll is every engine in runtimes, built or por conectar: a link any
// of them needs is never removed. only, when set, limits the step to that
// engine's own link set.
func (s *Set) links(in Inputs, enginesAll, enginesBuilt []string, only string) {
	catalog := catalogSkills(in.Spec)
	mainSession := mainSessionSkills(in.Spec)
	// Protected from removal: every link any engine in runtimes needs.
	// Catalog and slot links are needed by every engine in runtimes;
	// main-session links only by assistant engines in their own skill
	// dirs, so a departed assistant's links become removable leftovers
	// (gabo check reports them stale). The reviewer-configuration link
	// is protected whenever opencode is in runtimes.
	desiredAll := map[string]bool{}
	protect := func(cands []linkCandidate) {
		for _, c := range cands {
			desiredAll[c.Path] = true
		}
	}
	protect(desiredLinks(enginesAll, catalog, true))
	protect(desiredLinks(enginesAll, slotLinkNames(in), false))
	var assistantsAll []string
	for _, e := range enginesAll {
		if slices.Contains(in.assistants(), e) {
			assistantsAll = append(assistantsAll, e)
		}
	}
	protect(desiredLinks(assistantsAll, mainSession, false))
	if slices.Contains(enginesAll, "opencode") {
		desiredAll[".agents/skills/gabo-reviewer-config"] = true
	}
	blocked := map[string]bool{}
	lockRows := map[string]agentslock.Row{}
	for _, r := range in.Lock {
		if r.Agent == "-" {
			lockRows[r.Path] = r
		}
	}
	seen := map[string]bool{}
	add := func(c linkCandidate) {
		if !seen[c.Path] {
			seen[c.Path] = true
			s.addLink(in.Current, lockRows, c, blocked)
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
	for _, c := range slotCandidates(in, enginesBuilt) {
		add(c)
	}
	// OpenCode's reviewer-configuration link lives in the shared dir and
	// is required whenever opencode is built (runtime-opencode step 4).
	if slices.Contains(enginesBuilt, "opencode") {
		add(linkCandidate{
			Path:     ".agents/skills/gabo-reviewer-config",
			Engine:   "shared",
			Target:   "../../.gabo/skills/gabo-reviewer-config",
			Resolved: ".gabo/skills/gabo-reviewer-config",
		})
	}
	s.linkRemovals(in, enginesBuilt, only, desiredAll, blocked)
}

// addLink adds candidate's file unless the entry at its path is not gabo's:
// a regular file or directory, or a link gabo did not make. Such an entry
// is left unchanged and noted, never replaced. A gabo-made link is replaced
// with the right target: one still matching its lock row, pointing at the
// configured folder, or pointing at a wrong folder inside the catalog
// (CLAUDE.md excepted: a user link of its into the catalog is left alone).
func (s *Set) addLink(current map[string]Node, lockRows map[string]agentslock.Row, c linkCandidate, blocked map[string]bool) {
	node, exists := current[c.Path]
	if !exists {
		s.Files = append(s.Files, File{Path: c.Path, Engine: c.Engine, Agent: "-", Link: c.Target})
		return
	}
	if node.Link != "" {
		resolved := resolveLink(c.Path, node.Link)
		row, hasRow := lockRows[c.Path]
		if node.Link == c.Target || resolved == c.Resolved || (c.Path != "CLAUDE.md" && isCatalogPath(resolved)) ||
			(hasRow && row.SHA256 == (Node{Link: node.Link}).hash()) {
			s.Files = append(s.Files, File{Path: c.Path, Engine: c.Engine, Agent: "-", Link: c.Target})
			return
		}
	}
	blocked[c.Path] = true
	s.leave(Left{Path: c.Path, Why: "is not a link to " + c.Target})
}

// linkRemovals names the leftover gabo links to remove and drops the lock
// rows of removed and blocked paths from Previous. A link is removed only when
// its lock row exists, its bytes still hold the target the row records and the
// target stays inside the project (S23): the lock row and the bytes prove gabo
// owns it. A link that fails one of these is kept and named, and keeps its
// row. A link with no lock row is kept; when it looks like a gabo link it is
// named too. Anything else in a managed dir is the user's and stays.
func (s *Set) linkRemovals(in Inputs, enginesBuilt []string, only string, desiredAll, blocked map[string]bool) {
	// A stale main-session link belongs to no built engine once its engine
	// stops assisting: any build that renders an engine removes it (when
	// no assistant protects it), even if the old engine left runtimes or
	// only the new assistant is built.
	msNames := mainSessionSkills(in.Spec)
	isMainSessionLink := func(p string) bool {
		return slices.Contains(msNames, path.Base(p)) &&
			(strings.HasPrefix(p, ".claude/skills/") || strings.HasPrefix(p, ".agents/skills/"))
	}
	owned := func(p string) bool {
		owners, ok := linkOwners(p)
		if !ok {
			return false
		}
		if isMainSessionLink(p) && len(enginesBuilt) > 0 {
			return true
		}
		if only != "" {
			return slices.Contains(owners, only) && slices.Contains(enginesBuilt, only)
		}
		return slices.ContainsFunc(enginesBuilt, func(e string) bool { return slices.Contains(owners, e) })
	}
	droppedRows := map[string]bool{}
	for p := range blocked {
		droppedRows[p] = true
	}
	hasRow := map[string]bool{}
	for _, r := range in.Lock {
		if r.Agent != "-" {
			continue
		}
		hasRow[r.Path] = true
		if desiredAll[r.Path] || blocked[r.Path] || !owned(r.Path) {
			continue
		}
		node, exists := in.Current[r.Path]
		if !exists {
			droppedRows[r.Path] = true
			continue
		}
		if reason := linkBlocker(r.Path, node, r); reason != "" {
			s.leave(Left{Path: r.Path, Why: reason + "; left unchanged"})
			continue
		}
		droppedRows[r.Path] = true
		s.Removals = append(s.Removals, r.Path)
	}
	folders := slotFolders(in)
	for p, node := range in.Current {
		if desiredAll[p] || blocked[p] || hasRow[p] || !owned(p) {
			continue
		}
		// A gabo-named directory is not a link the build could remove, but
		// it is kept and named as a piece with no lock row (S23).
		if isGaboLink(p, node, folders) || (node.Dir && strings.HasPrefix(path.Base(p), "gabo-")) {
			s.leave(Left{Path: p, Why: "is not in agents.lock; left unchanged"})
		}
	}
	slices.Sort(s.Removals)
	s.Previous = slices.DeleteFunc(s.Previous, func(r agentslock.Row) bool { return droppedRows[r.Path] })
}

// linkBlocker says why the entry at p, with its lock row r, may not be removed
// (S23), or returns "" when the row and the bytes prove gabo owns the link.
func linkBlocker(p string, node Node, r agentslock.Row) string {
	switch {
	case node.Link == "":
		return "is not a link"
	case leavesProject(p, node.Link):
		return "leaves the project"
	case node.hash() != r.SHA256:
		return "edited since the last build"
	}
	return ""
}

// leavesProject reports whether the symlink at p with target does not resolve
// to a path inside the project.
func leavesProject(p, target string) bool {
	resolved := resolveLink(p, target)
	return resolved == "" || !insideProject(resolved)
}

// isGaboLink reports whether node at p looks like a link gabo made: a gabo-*
// symlink pointing into the catalog or to a slot adapter folder (or, for
// CLAUDE.md, to AGENTS.md), the leftover rule gabo check has always applied.
// It names a link that has no lock row; it never removes one. A user symlink
// of any other name that points into the catalog is the user's and stays.
func isGaboLink(p string, node Node, slotFolders []string) bool {
	if node.Link == "" {
		return false
	}
	if p == "CLAUDE.md" {
		return resolveLink(p, node.Link) == "AGENTS.md"
	}
	if !strings.HasPrefix(path.Base(p), "gabo-") {
		return false
	}
	resolved := resolveLink(p, node.Link)
	return isCatalogPath(resolved) || slices.Contains(slotFolders, resolved)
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
