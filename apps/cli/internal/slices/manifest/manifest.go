// Package manifest is the list of every project piece gabo expects (intent 0047
// S21, D17): computed from the embedded catalog's agent list, the project's
// gabo.yaml and the engines' renderer layout, never kept by hand.
//
// The package is pure: it does no I/O and imports no cobra and no slice that
// does. The renderer set reaches it as plain Engine values, so the caller maps
// the registered renderers itself (the golden test does it in a test file).
package manifest

import (
	"path"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// Kind is what a piece is. Every kind has one writer and one judge (KindInfo).
type Kind string

const (
	// KindCatalogSkill is a skill directory gabo init copies into .gabo/skills/.
	KindCatalogSkill Kind = "catalog-skill"
	// KindCanonicalPrompt is a canonical prompt in .gabo/agents/ (S1).
	KindCanonicalPrompt Kind = "canonical-prompt"
	// KindStamp is the version stamp .gabo/VERSION.
	KindStamp Kind = "stamp"
	// KindCatalogHash is the content hash .gabo/CATALOG_HASH of the catalog copy.
	KindCatalogHash Kind = "catalog-hash"
	// KindAgentFile is one agent file of one engine, rendered from the recipe.
	KindAgentFile Kind = "agent-file"
	// KindMainSessionFile is the main-session agent file of an engine that has one.
	KindMainSessionFile Kind = "main-session-file"
	// KindMainSessionBlock is the scoped main-session block of a shared instructions file.
	KindMainSessionBlock Kind = "main-session-block"
	// KindSharedEntry is a file that holds user content and gabo entries (S9).
	KindSharedEntry Kind = "shared-entry"
	// KindSkillLink is a relative link from an engine's skill dir into .gabo/skills/.
	KindSkillLink Kind = "skill-link"
	// KindSlotLink is the fixed-name gabo-<slot> link of a slot with an adapter folder.
	KindSlotLink Kind = "slot-link"
	// KindInstructionsLink is CLAUDE.md, a link to AGENTS.md (S13).
	KindInstructionsLink Kind = "instructions-link"
	// KindLock is .gabo/agents.lock (S12).
	KindLock Kind = "lock"
	// KindEngineSettings is the project settings file of an engine (intent 0010).
	KindEngineSettings Kind = "engine-settings"
	// KindOpenCodeGuard is the OpenCode stage-gate copy (D24).
	KindOpenCodeGuard Kind = "opencode-guard"
)

// KindInfo names what writes a kind and what judges it. The test fails when
// either is empty (S21: a kind with no writer or no judge).
type KindInfo struct {
	Kind   Kind
	Writer string
	Judge  string
}

// Kinds is the registry of every kind the manifest can hold.
var Kinds = []KindInfo{
	{KindCatalogSkill, "gabo init (catalog copy)", "gabo check (catalogcopy.go)"},
	{KindCanonicalPrompt, "gabo init (catalog copy)", "gabo check (prompts.go)"},
	{KindStamp, "gabo init (stamp)", "gabo check (facts.go, version note)"},
	{KindCatalogHash, "gabo init (catalog hash)", "gabo init (hash compare before a catalog refresh)"},
	{KindAgentFile, "gabo agents build (renderers)", "gabo check (lockguard.go)"},
	{KindMainSessionFile, "gabo agents build (renderers)", "gabo check (mainsession.go)"},
	{KindMainSessionBlock, "gabo agents build (mainsession.go)", "gabo check (mainsession.go)"},
	{KindSharedEntry, "gabo agents build (pi renderer, RenderShared)", "gabo check (agentmodel.go)"},
	{KindSkillLink, "gabo agents build (links.go)", "gabo check (links.go)"},
	{KindSlotLink, "gabo agents build (links.go)", "gabo check (links.go)"},
	{KindInstructionsLink, "gabo agents build (links.go)", "gabo check (links.go)"},
	{KindLock, "gabo agents build (agentslock)", "gabo check (lockguard.go)"},
	{KindEngineSettings, "gabo init (engines.go)", "gabo check (engines.go)"},
	{KindOpenCodeGuard, "gabo init (engineconfig opencode)", "gabo check (opencode.go)"},
}

// Piece is one file or link a project expects. Path is slash-separated and
// relative to the project root. Engine is the engine name, "shared" for a
// file or link several engines read, or empty for a project-wide piece.
type Piece struct {
	Path   string
	Kind   Kind
	Engine string
	Agent  string
	// Alternatives are other paths the same piece may take (the first existing
	// file of a shared instructions order); empty for most pieces.
	Alternatives []string
}

// Engine is what the manifest needs to know about one engine's renderer. It
// mirrors the renderer's layout; the caller maps the registered renderers.
type Engine struct {
	Name     string
	AgentDir string
	Ext      string
	// MainSessionFile is set when the main session is an agent file of the engine.
	MainSessionFile bool
	// MainSessionFiles is the engine's instructions-file order of a block main
	// session; empty for a file engine.
	MainSessionFiles []string
	// SharedFiles are the files the engine's renderer writes gabo entries into.
	SharedFiles []string
}

// Input is everything the manifest depends on.
type Input struct {
	Config config.Config
	Spec   agentspec.Spec
	// Catalog holds the catalog skill directory names (without gabo-reviewer,
	// which lives at user level).
	Catalog []string
	// Engines are the renderers the binary registers, in any order.
	Engines []Engine
}

// Manifest is the sorted list of expected pieces of one project.
type Manifest struct {
	Pieces []Piece
}

const (
	catalogDir = ".gabo/skills"
	stampFile  = ".gabo/VERSION"
	hashFile   = ".gabo/CATALOG_HASH"
	lockFile   = agentslock.Path
	claudeMD   = "CLAUDE.md"
	// reviewerConfigSkill is the OpenCode reviewer-configuration link name.
	reviewerConfigSkill = "gabo-reviewer-config"
)

// Compute returns the manifest of a project. Equal inputs give an equal
// manifest; the result is sorted by path, then kind, engine and agent.
func Compute(in Input) Manifest {
	rt := in.Config.Runtimes
	assistants := make([]string, len(rt.Assistant))
	for i, a := range rt.Assistant {
		assistants[i] = string(a)
	}
	engines := engineconfig.Set(engineconfig.Engines(string(rt.Coder), string(rt.Reviewer), assistants)...)

	var pieces []Piece
	add := func(p Piece) { pieces = append(pieces, p) }

	for _, name := range in.Catalog {
		add(Piece{Path: catalogDir + "/" + name, Kind: KindCatalogSkill})
	}
	add(Piece{Path: stampFile, Kind: KindStamp})
	add(Piece{Path: hashFile, Kind: KindCatalogHash})
	add(Piece{Path: lockFile, Kind: KindLock})

	// Canonical prompts: one per spec agent and main-session entry (S1).
	prompts := map[string]bool{}
	for _, a := range in.Spec.Agents {
		prompts[a.Prompt()] = true
	}
	if m := in.Spec.MainSession; m != nil {
		prompts[m.Prompt()] = true
	}
	for _, name := range sortedKeys(prompts) {
		add(Piece{Path: agentspec.PromptsDir + "/" + name, Kind: KindCanonicalPrompt})
	}

	descs := map[string]Engine{}
	for _, e := range in.Engines {
		descs[e.Name] = e
	}
	assistantSet := map[string]bool{}
	for _, a := range assistants {
		assistantSet[a] = true
	}

	for _, name := range engines {
		e, ok := descs[name]
		if !ok {
			continue // a registered renderer is missing: no pieces, as the build notes
		}
		for _, a := range in.Spec.Agents {
			add(Piece{Path: e.AgentDir + "/" + a.ID + e.Ext, Kind: KindAgentFile, Engine: name, Agent: a.ID})
		}
		if m := in.Spec.MainSession; m != nil && e.MainSessionFile && assistantSet[name] {
			add(Piece{Path: e.AgentDir + "/" + m.ID + e.Ext, Kind: KindMainSessionFile, Engine: name, Agent: m.ID})
		}
		for _, f := range e.SharedFiles {
			add(Piece{Path: f, Kind: KindSharedEntry, Engine: name})
		}
		if s := settingsOf(name); s != "" {
			add(Piece{Path: s, Kind: KindEngineSettings, Engine: name})
		}
		if g := guardOf(name); g != "" {
			add(Piece{Path: g, Kind: KindOpenCodeGuard, Engine: name})
		}
	}

	pieces = append(pieces, blockPieces(in, engines, assistantSet, descs)...)
	pieces = append(pieces, linkPieces(in, engines)...)

	slices.SortFunc(pieces, comparePieces)
	return Manifest{Pieces: uniq(pieces)}
}

// blockPieces is the one main-session block of the instructions files every
// block engine of the assistants shares (Codex and Pi). Its path is AGENTS.md,
// the file gabo creates when none of the common order exists; the earlier
// files of that order are its alternatives.
func blockPieces(in Input, engines []string, assistants map[string]bool, descs map[string]Engine) []Piece {
	m := in.Spec.MainSession
	if m == nil {
		return nil
	}
	var owners []string
	var common []string
	for _, name := range engines {
		e, ok := descs[name]
		if !ok || !assistants[name] || len(e.MainSessionFiles) == 0 {
			continue
		}
		owners = append(owners, name)
		if common == nil {
			common = slices.Clone(e.MainSessionFiles)
			continue
		}
		common = slices.DeleteFunc(common, func(f string) bool { return !slices.Contains(e.MainSessionFiles, f) })
	}
	if len(owners) == 0 {
		return nil
	}
	engine := "shared"
	if len(owners) == 1 {
		engine = owners[0]
	}
	const fallback = "AGENTS.md"
	p := Piece{Path: fallback, Kind: KindMainSessionBlock, Engine: engine, Agent: m.ID}
	for _, f := range common {
		if f != fallback {
			p.Alternatives = append(p.Alternatives, f)
		}
	}
	return []Piece{p}
}

// linkPieces are the skill links, the slot links and CLAUDE.md the build would
// link. The skill names are those the spec's agents and main session load;
// slot links exist for each slot with an adapter folder (links.go).
func linkPieces(in Input, engines []string) []Piece {
	var out []Piece
	skills := skillNames(in.Spec)
	dirs := map[string]string{} // skill dir -> row engine
	for _, name := range engines {
		dir, row, ok := skillDirOf(name)
		if !ok {
			continue
		}
		dirs[dir] = row
	}
	for _, dir := range sortedKeys(dirs) {
		row := dirs[dir]
		for _, s := range skills {
			out = append(out, Piece{Path: dir + "/" + s, Kind: KindSkillLink, Engine: row})
		}
		for _, l := range slotLinkPaths(in.Config, dir) {
			out = append(out, Piece{Path: l, Kind: KindSlotLink, Engine: row})
		}
	}
	// OpenCode's reviewer-configuration link lives in the shared dir and is
	// written whenever opencode is built (agentsbuild links.go).
	if slices.Contains(engines, "opencode") {
		out = append(out, Piece{Path: ".agents/skills/" + reviewerConfigSkill, Kind: KindSkillLink, Engine: "shared"})
	}
	if slices.Contains(engines, "claude") {
		out = append(out, Piece{Path: claudeMD, Kind: KindInstructionsLink, Engine: "claude"})
	}
	return out
}

// slotLinkPaths is dir/gabo-<slot> for each slot whose adapter folder is inside
// the project, with underscores written as hyphens. A slot whose folder already
// is the link path needs no link (agentsbuild slotCandidates).
func slotLinkPaths(cfg config.Config, dir string) []string {
	var out []string
	for _, slot := range config.SlotNames {
		folder, ok := slotFolder(cfg, slot)
		if !ok {
			continue
		}
		link := dir + "/gabo-" + strings.ReplaceAll(slot, "_", "-")
		if folder == link {
			continue
		}
		out = append(out, link)
	}
	return out
}

// slotFolder mirrors agentsbuild's adapter rule: a methodology adapter may be
// a bare skill name read from the catalog, any other adapter is a SKILL.md
// inside the project.
func slotFolder(cfg config.Config, slot string) (string, bool) {
	adapter := path.Clean(strings.TrimSpace(cfg.Slots[slot].Adapter))
	if slot == config.SlotMethodology && !strings.Contains(adapter, "/") && path.Ext(adapter) == "" {
		adapter = path.Join(catalogDir, adapter, "SKILL.md")
	}
	if path.Base(adapter) != "SKILL.md" || strings.HasPrefix(adapter, "../") || path.IsAbs(adapter) {
		return "", false
	}
	return path.Dir(adapter), true
}

// skillDirOf is where an engine's skill links live and the engine their rows
// name: Codex, OpenCode and Pi share .agents/skills.
func skillDirOf(engine string) (dir, row string, ok bool) {
	switch engine {
	case "claude":
		return ".claude/skills", "claude", true
	case "codex", "opencode", "pi":
		return ".agents/skills", "shared", true
	}
	return "", "", false
}

// skillNames is every catalog skill the spec's agents and main session load,
// each once, in spec order.
func skillNames(spec agentspec.Spec) []string {
	var out []string
	add := func(names []string) {
		for _, n := range names {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	for _, a := range spec.Agents {
		add(a.Skills)
	}
	if spec.MainSession != nil {
		add(spec.MainSession.Skills)
	}
	return out
}

// settingsOf is the project settings file gabo init writes for an engine.
func settingsOf(engine string) string {
	switch engine {
	case engineconfig.Claude:
		return engineconfig.ClaudeSettings
	case engineconfig.Codex:
		return engineconfig.CodexConfigPath
	case engineconfig.Opencode:
		return engineconfig.OpencodeNewConfig
	case engineconfig.Pi:
		return engineconfig.PiSettings
	}
	return ""
}

// guardOf is the OpenCode stage-gate copy (D24); other engines have none.
func guardOf(engine string) string {
	if engine == engineconfig.Opencode {
		return engineconfig.OpencodeStageGate
	}
	return ""
}

func comparePieces(a, b Piece) int {
	if c := strings.Compare(a.Path, b.Path); c != 0 {
		return c
	}
	if c := strings.Compare(string(a.Kind), string(b.Kind)); c != 0 {
		return c
	}
	if c := strings.Compare(a.Engine, b.Engine); c != 0 {
		return c
	}
	return strings.Compare(a.Agent, b.Agent)
}

// uniq drops a piece equal to the one before it. Shared links appear once per
// engine that reads them, and the sort puts those copies together.
func uniq(sorted []Piece) []Piece {
	out := sorted[:0]
	for i, p := range sorted {
		if i > 0 && comparePieces(sorted[i-1], p) == 0 {
			continue
		}
		out = append(out, p)
	}
	return out
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
