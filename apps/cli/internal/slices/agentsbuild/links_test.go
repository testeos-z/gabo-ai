package agentsbuild_test

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

// link puts a symlink at path in the fake project tree.
func link(p *agentsbuildtest.Project, path, target string) {
	p.Tree[path] = &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink | 0o777}
}

// linkTarget returns the target of the symlink at path, or "" when path is
// absent or not a symlink.
func linkTarget(p *agentsbuildtest.Project, path string) string {
	if p.Tree[path] == nil || p.Tree[path].Mode&fs.ModeSymlink == 0 {
		return ""
	}
	target, err := p.Tree.ReadLink(path)
	if err != nil {
		return ""
	}
	return target
}

func hasNote(set agentsbuild.Set, note string) bool {
	return slices.Contains(set.Notes, note)
}

// S4: for the engines in runtimes, each spec skill is a relative link into
// .gabo/skills/ in the engine's skill dir; .agents/skills is shared (one
// File, one lock row, engine "shared"); no agent file is a link. Link rows
// carry agent "-", engine as above and the hash of the link target.
func TestSkillLinksForTheEnginesInRuntimes(t *testing.T) {
	t.Parallel()
	p := project(nil) // runtimes: claude (coder), pi (assistant)
	set := build(t, p, "")

	if got := linkTarget(p, ".claude/skills/gabo-coder"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf(".claude/skills/gabo-coder -> %q", got)
	}
	if got := linkTarget(p, ".agents/skills/gabo-coder"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf(".agents/skills/gabo-coder -> %q", got)
	}
	shared := 0
	for _, f := range set.Files {
		if p.Tree[f.Path].Mode&fs.ModeSymlink != 0 && strings.Contains(f.Path, "/agents/") {
			t.Errorf("agent file %s is a link", f.Path)
		}
		if f.Path == ".agents/skills/gabo-coder" {
			shared++
			if f.Engine != "shared" || f.Agent != "-" || f.Link != "../../.gabo/skills/gabo-coder" {
				t.Errorf("shared link file = %+v", f)
			}
		}
	}
	if shared != 1 {
		t.Fatalf(".agents/skills/gabo-coder files = %d, want 1", shared)
	}
	r := rows(t, p)
	claudeRow := r[".claude/skills/gabo-coder#-"]
	if claudeRow.Engine != "claude" || claudeRow.SHA256 != agentslock.Hash([]byte("../../.gabo/skills/gabo-coder")) || claudeRow.BodyMode != "" {
		t.Errorf("claude link row = %+v", claudeRow)
	}
	sharedRow := r[".agents/skills/gabo-coder#-"]
	if sharedRow.Engine != "shared" || sharedRow.SHA256 != agentslock.Hash([]byte("../../.gabo/skills/gabo-coder")) || sharedRow.BodyMode != "" {
		t.Errorf("shared link row = %+v", sharedRow)
	}
}

// Several shared-dir engines still give one .agents/skills link, and no
// engine outside runtimes gets its CLAUDE.md or .claude/skills links.
func TestSharedSkillLinkIsOneFileForEverySharedEngine(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{"gabo.yaml": gaboYAML("pi", "[codex, pi]", "")})
	set := build(t, p, "")
	n := 0
	for _, f := range set.Files {
		if f.Path == ".agents/skills/gabo-coder" {
			n++
		}
		if strings.HasPrefix(f.Path, ".claude/") || f.Path == "CLAUDE.md" {
			t.Errorf("file outside runtimes: %s", f.Path)
		}
	}
	if n != 1 {
		t.Fatalf(".agents/skills/gabo-coder files = %d, want 1", n)
	}
	if got := linkTarget(p, ".agents/skills/gabo-coder"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf(".agents/skills/gabo-coder -> %q", got)
	}
}

// S13: CLAUDE.md is created as a relative link to AGENTS.md when absent,
// recorded with engine claude, agent "-" and the hash of the target.
func TestClaudeMDIsLinkedWhenAbsent(t *testing.T) {
	t.Parallel()
	p := project(nil)
	build(t, p, "")
	if got := linkTarget(p, "CLAUDE.md"); got != "AGENTS.md" {
		t.Fatalf("CLAUDE.md -> %q", got)
	}
	row := rows(t, p)["CLAUDE.md#-"]
	if row.Engine != "claude" || row.SHA256 != agentslock.Hash([]byte("AGENTS.md")) || row.BodyMode != "" {
		t.Fatalf("CLAUDE.md row = %+v", row)
	}
	// A claude-less build does not create it.
	p = project(map[string]string{"gabo.yaml": gaboYAML("pi", "codex", "")})
	build(t, p, "")
	if linkTarget(p, "CLAUDE.md") != "" || p.Tree["CLAUDE.md"] != nil {
		t.Fatal("CLAUDE.md created without claude in runtimes")
	}
}

// S13: a regular CLAUDE.md is left unchanged and reported, with no lock row.
func TestRegularClaudeMDIsLeftUnchanged(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{"CLAUDE.md": "mine\n"})
	set := build(t, p, "")
	if got := content(p, "CLAUDE.md"); got != "mine\n" || linkTarget(p, "CLAUDE.md") != "" {
		t.Fatalf("CLAUDE.md = %q", got)
	}
	if !hasNote(set, "CLAUDE.md is not a link to AGENTS.md") {
		t.Fatalf("notes = %v", set.Notes)
	}
	if _, ok := rows(t, p)["CLAUDE.md#-"]; ok {
		t.Fatal("a regular CLAUDE.md kept a lock row")
	}
}

// An entry at a skill link path that is not gabo's — a regular file, a
// directory, or a link to a target outside .gabo/skills/ — is left unchanged
// and warned about, never replaced.
func TestNonGaboSkillEntriesAreLeftUnchanged(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		seed func(p *agentsbuildtest.Project)
		path string
		note string
	}{
		"regular file": {
			seed: func(p *agentsbuildtest.Project) {
				p.Tree[".claude/skills/gabo-coder"] = &fstest.MapFile{Data: []byte("mine"), Mode: 0o644}
			},
			path: ".claude/skills/gabo-coder",
			note: ".claude/skills/gabo-coder is not a link to ../../.gabo/skills/gabo-coder",
		},
		"directory": {
			seed: func(p *agentsbuildtest.Project) {
				p.Tree[".claude/skills/gabo-coder"] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
			},
			path: ".claude/skills/gabo-coder",
			note: ".claude/skills/gabo-coder is not a link to ../../.gabo/skills/gabo-coder",
		},
		"link outside the catalog": {
			seed: func(p *agentsbuildtest.Project) { link(p, ".agents/skills/gabo-coder", "../../elsewhere/gabo-coder") },
			path: ".agents/skills/gabo-coder",
			note: ".agents/skills/gabo-coder is not a link to ../../.gabo/skills/gabo-coder",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := project(nil)
			tc.seed(p)
			set := build(t, p, "")
			if !hasNote(set, tc.note) {
				t.Fatalf("notes = %v, want %q", set.Notes, tc.note)
			}
			if slices.Contains(p.Writes, tc.path) {
				t.Fatalf("the non-gabo entry at %s was written: %v", tc.path, p.Writes)
			}
			if _, ok := rows(t, p)[tc.path+"#-"]; ok {
				t.Fatalf("the non-gabo entry at %s kept a lock row", tc.path)
			}
		})
	}
	// The seeded regular file and outside link keep their content.
	p := project(map[string]string{".claude/skills/gabo-coder": "mine"})
	build(t, p, "")
	if got := content(p, ".claude/skills/gabo-coder"); got != "mine" {
		t.Fatalf("regular entry = %q", got)
	}
	p = project(nil)
	link(p, ".agents/skills/gabo-coder", "../../elsewhere/gabo-coder")
	build(t, p, "")
	if got := linkTarget(p, ".agents/skills/gabo-coder"); got != "../../elsewhere/gabo-coder" {
		t.Fatalf("outside link -> %q", got)
	}
}

// A gabo link to a wrong folder inside the catalog is gabo's own: the build
// replaces it with the link to the right skill.
func TestGaboLinkToAWrongCatalogFolderIsReplaced(t *testing.T) {
	t.Parallel()
	p := project(nil)
	link(p, ".claude/skills/gabo-coder", "../../.gabo/skills/gabo-cycle")
	build(t, p, "")
	if got := linkTarget(p, ".claude/skills/gabo-coder"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf("link -> %q", got)
	}
}

// Former skill dirs lose only gabo links: a gabo link pointing into
// .gabo/skills/ is removed; a regular file and a link to elsewhere stay.
func TestFormerSkillDirsLoseOnlyGaboLinks(t *testing.T) {
	t.Parallel()
	p := project(nil) // pi in runtimes: .pi/skills is its former dir
	link(p, ".pi/skills/gabo-coder", "../../.gabo/skills/gabo-coder")
	link(p, ".pi/skills/my-skill", "../../.gabo/skills/gabo-coder")
	link(p, ".pi/skills/gabo-other", "../../elsewhere/gabo-other")
	p.Tree[".pi/skills/gabo-mine"] = &fstest.MapFile{Data: []byte("mine"), Mode: 0o644}
	// A removal needs the lock row of the link (S23): the bytes it still holds.
	seedLock(t, p, linkRow(".pi/skills/gabo-coder", "pi", "../../.gabo/skills/gabo-coder"))
	set := build(t, p, "")
	if p.Tree[".pi/skills/gabo-coder"] != nil || !slices.Contains(set.Removals, ".pi/skills/gabo-coder") || !slices.Contains(p.Removals, ".pi/skills/gabo-coder") {
		t.Fatalf("gabo former link not removed: removals = %v / %v", set.Removals, p.Removals)
	}
	if got := linkTarget(p, ".pi/skills/my-skill"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf("non-gabo-named catalog link -> %q, want it kept", got)
	}
	if got := linkTarget(p, ".pi/skills/gabo-other"); got != "../../elsewhere/gabo-other" {
		t.Fatalf("non-gabo former link -> %q", got)
	}
	if got := content(p, ".pi/skills/gabo-mine"); got != "mine" {
		t.Fatalf("regular former entry = %q", got)
	}
	if slices.Contains(set.Removals, ".pi/skills/my-skill") || slices.Contains(set.Removals, ".pi/skills/gabo-other") || slices.Contains(set.Removals, ".pi/skills/gabo-mine") {
		t.Fatalf("removals = %v", set.Removals)
	}

	// OpenCode's former dir is cleaned by an opencode build.
	p = project(map[string]string{"gabo.yaml": gaboYAML("opencode", "pi", "")})
	link(p, ".opencode/skills/gabo-coder", "../../.gabo/skills/gabo-coder")
	seedLock(t, p, linkRow(".opencode/skills/gabo-coder", "opencode", "../../.gabo/skills/gabo-coder"))
	opencode := agentsbuildtest.NewRenderer("opencode")
	build(t, p, "", opencode, agentsbuildtest.NewRenderer("pi"))
	if p.Tree[".opencode/skills/gabo-coder"] != nil {
		t.Fatal("gabo link in .opencode/skills was not removed")
	}
}

// A leftover link recorded in the lock (agent "-") whose skill the spec no
// longer lists is removed and its row dropped; with --engine only the
// requested engine's links are touched.
func TestLeftoverLockLinksAreRemoved(t *testing.T) {
	t.Parallel()
	withoutSkill := strings.ReplaceAll(specYAML, "skills: [gabo-coder]", "skills: []")

	p := project(nil)
	build(t, p, "")
	p.Tree[".gabo/skills/gabo-agent-templates/agents.yaml"].Data = []byte(withoutSkill)
	set := build(t, p, "")
	for _, path := range []string{".claude/skills/gabo-coder", ".agents/skills/gabo-coder"} {
		if p.Tree[path] != nil || !slices.Contains(set.Removals, path) {
			t.Errorf("%s not removed: removals = %v", path, set.Removals)
		}
		if _, ok := rows(t, p)[path+"#-"]; ok {
			t.Errorf("%s kept its lock row", path)
		}
	}

	// --engine claude removes the claude link and leaves the shared one.
	p = project(nil)
	build(t, p, "")
	p.Tree[".gabo/skills/gabo-agent-templates/agents.yaml"].Data = []byte(withoutSkill)
	build(t, p, "claude")
	if p.Tree[".claude/skills/gabo-coder"] != nil {
		t.Fatal("claude leftover link not removed")
	}
	if got := linkTarget(p, ".agents/skills/gabo-coder"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf("shared link touched by a claude build: %q", got)
	}
	if _, ok := rows(t, p)[".agents/skills/gabo-coder#-"]; !ok {
		t.Fatal("a claude build dropped the shared row")
	}
}

// Main-session skills (main_session.skills of the spec) are linked for the
// assistant engines: claude in .claude/skills, a shared engine in
// .agents/skills, under the same lock convention as catalog skills.
func TestMainSessionSkillLinksFollowTheAssistants(t *testing.T) {
	t.Parallel()
	// Default project: assistant is pi, so only the shared dir gets them.
	p := project(nil)
	build(t, p, "")
	if got := linkTarget(p, ".agents/skills/gabo-cycle"); got != "../../.gabo/skills/gabo-cycle" {
		t.Fatalf(".agents/skills/gabo-cycle -> %q", got)
	}
	if p.Tree[".claude/skills/gabo-cycle"] != nil {
		t.Fatal(".claude/skills/gabo-cycle created though claude is not an assistant")
	}
	if row := rows(t, p)[".agents/skills/gabo-cycle#-"]; row.Engine != "shared" || row.SHA256 != agentslock.Hash([]byte("../../.gabo/skills/gabo-cycle")) {
		t.Fatalf("main-session shared row = %+v", row)
	}

	// Claude and pi as assistants: both dirs get them.
	p = project(map[string]string{"gabo.yaml": gaboYAML("claude", "[claude, pi]", "")})
	build(t, p, "")
	if got := linkTarget(p, ".claude/skills/gabo-cycle"); got != "../../.gabo/skills/gabo-cycle" {
		t.Fatalf(".claude/skills/gabo-cycle -> %q", got)
	}
	if row := rows(t, p)[".claude/skills/gabo-cycle#-"]; row.Engine != "claude" {
		t.Fatalf("main-session claude row = %+v", row)
	}

	// --engine claude while only pi assists: no main-session link anywhere.
	p = project(nil)
	build(t, p, "claude")
	if p.Tree[".claude/skills/gabo-cycle"] != nil || p.Tree[".agents/skills/gabo-cycle"] != nil {
		t.Fatal("main-session link created for a non-assistant engine")
	}
}

// Slot links are created like catalog links: gabo-<slot> in each built
// engine's skill dir, pointing at the slot adapter folder relative to that
// dir, under the same lock convention. An existing correct link is kept;
// in a former dir the same link is a leftover of the move and goes, as
// today — including when it points at a slot adapter folder outside the
// catalog copy.
func TestSlotLinks(t *testing.T) {
	t.Parallel()
	p := project(nil) // slots.tasks adapter .gabo/skills/tasks/SKILL.md
	link(p, ".claude/skills/gabo-tasks", "../../.gabo/skills/tasks")
	set := build(t, p, "")
	for path, engine := range map[string]string{".claude/skills/gabo-tasks": "claude", ".agents/skills/gabo-tasks": "shared"} {
		if got := linkTarget(p, path); got != "../../.gabo/skills/tasks" {
			t.Errorf("%s -> %q", path, got)
		}
		if slices.Contains(set.Removals, path) {
			t.Errorf("%s removed", path)
		}
		if row := rows(t, p)[path+"#-"]; row.Engine != engine || row.SHA256 != agentslock.Hash([]byte("../../.gabo/skills/tasks")) {
			t.Errorf("%s row = %+v", path, row)
		}
	}

	// The adapter folder may live outside .gabo/skills: the link target is
	// relative to the skill dir, and a former-dir link to that folder is a
	// leftover gabo link.
	conf := strings.Replace(gaboYAML("claude", "pi", ""), ".gabo/skills/tasks/SKILL.md", ".claude/skills/gabo-tasks-github/SKILL.md", 1)
	p = project(map[string]string{"gabo.yaml": conf})
	link(p, ".pi/skills/gabo-tasks", "../../.claude/skills/gabo-tasks-github")
	seedLock(t, p, linkRow(".pi/skills/gabo-tasks", "pi", "../../.claude/skills/gabo-tasks-github"))
	build(t, p, "")
	if got := linkTarget(p, ".claude/skills/gabo-tasks"); got != "gabo-tasks-github" {
		t.Fatalf(".claude/skills/gabo-tasks -> %q", got)
	}
	if got := linkTarget(p, ".agents/skills/gabo-tasks"); got != "../../.claude/skills/gabo-tasks-github" {
		t.Fatalf(".agents/skills/gabo-tasks -> %q", got)
	}
	if p.Tree[".pi/skills/gabo-tasks"] != nil {
		t.Fatal("the former-dir slot link to an adapter folder was kept")
	}

	// A methodology adapter given as a bare skill name resolves to its
	// catalog folder (the rule gabo check applies).
	p = project(map[string]string{"gabo.yaml": gaboYAML("claude", "pi", "  methodology:\n    adapter: gabo-methodology\n")})
	build(t, p, "")
	if got := linkTarget(p, ".claude/skills/gabo-methodology"); got != "../../.gabo/skills/gabo-methodology" {
		t.Fatalf(".claude/skills/gabo-methodology -> %q", got)
	}
	if got := linkTarget(p, ".agents/skills/gabo-methodology"); got != "../../.gabo/skills/gabo-methodology" {
		t.Fatalf(".agents/skills/gabo-methodology -> %q", got)
	}
}

// OpenCode's reviewer-configuration link is a required catalog link in the
// shared dir: an opencode build creates it (shared row), other builds do
// not, and no build removes an existing one.
func TestReviewerConfigLinkForOpenCode(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{"gabo.yaml": gaboYAML("opencode", "pi", "")})
	link(p, ".agents/skills/gabo-reviewer-config", "../../.gabo/skills/gabo-reviewer-config")
	build(t, p, "", agentsbuildtest.NewRenderer("opencode"), agentsbuildtest.NewRenderer("pi"))
	if got := linkTarget(p, ".agents/skills/gabo-reviewer-config"); got != "../../.gabo/skills/gabo-reviewer-config" {
		t.Fatalf(".agents/skills/gabo-reviewer-config -> %q", got)
	}
	if row := rows(t, p)[".agents/skills/gabo-reviewer-config#-"]; row.Engine != "shared" || row.SHA256 != agentslock.Hash([]byte("../../.gabo/skills/gabo-reviewer-config")) {
		t.Fatalf("reviewer-config row = %+v", row)
	}
	// Without opencode in runtimes the link is not required: a shared build
	// removes it as a leftover, as the runtime builds did.
	p = project(nil)
	link(p, ".agents/skills/gabo-reviewer-config", "../../.gabo/skills/gabo-reviewer-config")
	seedLock(t, p, linkRow(".agents/skills/gabo-reviewer-config", "shared", "../../.gabo/skills/gabo-reviewer-config"))
	set := build(t, p, "")
	if p.Tree[".agents/skills/gabo-reviewer-config"] != nil || !slices.Contains(set.Removals, ".agents/skills/gabo-reviewer-config") {
		t.Fatalf("reviewer-config without opencode: removals %v", set.Removals)
	}
	p = project(nil)
	build(t, p, "")
	if p.Tree[".agents/skills/gabo-reviewer-config"] != nil {
		t.Fatal("reviewer-config link created without opencode")
	}
}

// When runtimes.assistant changes, the main-session links of an engine no
// longer listed are removed by a build of that engine (its own set), and
// their lock rows go; links an assistant engine still uses stay.
func TestStaleMainSessionLinksAreRemovedWhenAssistantsChange(t *testing.T) {
	t.Parallel()
	// Claude stops assisting (pi still does): the .claude link goes, the
	// shared one stays.
	p := project(map[string]string{"gabo.yaml": gaboYAML("claude", "[claude, pi]", "")})
	build(t, p, "")
	if linkTarget(p, ".claude/skills/gabo-cycle") == "" {
		t.Fatal("setup: no claude main-session link")
	}
	p.Tree["gabo.yaml"].Data = []byte(gaboYAML("claude", "pi", ""))
	build(t, p, "")
	if p.Tree[".claude/skills/gabo-cycle"] != nil {
		t.Fatal("stale claude main-session link kept")
	}
	if _, ok := rows(t, p)[".claude/skills/gabo-cycle#-"]; ok {
		t.Fatal("stale claude main-session row kept")
	}
	if got := linkTarget(p, ".agents/skills/gabo-cycle"); got != "../../.gabo/skills/gabo-cycle" {
		t.Fatalf("shared main-session link -> %q, want it kept", got)
	}

	// No shared engine assists any more (only claude): the shared link
	// goes on a pi build — the shared dir is pi's set, and no assistant
	// engine needs the link.
	p = project(map[string]string{"gabo.yaml": gaboYAML("pi", "codex", "")})
	build(t, p, "")
	if linkTarget(p, ".agents/skills/gabo-cycle") == "" {
		t.Fatal("setup: no shared main-session link")
	}
	p.Tree["gabo.yaml"].Data = []byte(gaboYAML("pi", "claude", ""))
	build(t, p, "pi")
	if p.Tree[".agents/skills/gabo-cycle"] != nil {
		t.Fatal("stale shared main-session link kept")
	}
	if _, ok := rows(t, p)[".agents/skills/gabo-cycle#-"]; ok {
		t.Fatal("stale shared main-session row kept")
	}
}

// When the last shared assistant leaves, a claude-only build (full or
// --engine claude) removes the stale shared main-session links: no
// assistant engine needs them, wherever they sit.
func TestStaleSharedMainSessionLinksRemovedWithoutASharedEngine(t *testing.T) {
	t.Parallel()
	for name, only := range map[string]string{"full build": "", "--engine claude": "claude"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := project(map[string]string{"gabo.yaml": gaboYAML("claude", "[claude, pi]", "")})
			build(t, p, "")
			if linkTarget(p, ".agents/skills/gabo-cycle") == "" {
				t.Fatal("setup: no shared main-session link")
			}
			p.Tree["gabo.yaml"].Data = []byte(gaboYAML("claude", "claude", ""))
			build(t, p, only)
			if p.Tree[".agents/skills/gabo-cycle"] != nil {
				t.Fatalf("stale shared main-session link kept (%s)", name)
			}
			if _, ok := rows(t, p)[".agents/skills/gabo-cycle#-"]; ok {
				t.Fatalf("stale shared main-session row kept (%s)", name)
			}
			if got := linkTarget(p, ".claude/skills/gabo-cycle"); got != "../../.gabo/skills/gabo-cycle" {
				t.Fatalf("claude main-session link -> %q, want it kept", got)
			}
		})
	}
}

// A user CLAUDE.md symlink to a catalog path is not gabo's instruction link:
// it is left unchanged and reported, never replaced with AGENTS.md.
func TestUserClaudeMDLinkToTheCatalogIsLeft(t *testing.T) {
	t.Parallel()
	p := project(nil)
	link(p, "CLAUDE.md", ".gabo/skills/gabo-coder")
	set := build(t, p, "")
	if got := linkTarget(p, "CLAUDE.md"); got != ".gabo/skills/gabo-coder" {
		t.Fatalf("CLAUDE.md -> %q, want it kept", got)
	}
	if !hasNote(set, "CLAUDE.md is not a link to AGENTS.md") {
		t.Fatalf("notes = %v", set.Notes)
	}
	if _, ok := rows(t, p)["CLAUDE.md#-"]; ok {
		t.Fatal("a user CLAUDE.md link kept a lock row")
	}
}

// A slot link is replaced only when it is gabo's: a matching lock row, a
// catalog target, or the configured adapter folder. A user's own symlink
// at the slot path is left and warned about.
func TestSlotLinkReplacedOnlyWhenGaboMade(t *testing.T) {
	t.Parallel()
	p := project(nil)
	link(p, ".claude/skills/gabo-tasks", "../../../my-own/tasks")
	set := build(t, p, "")
	if got := linkTarget(p, ".claude/skills/gabo-tasks"); got != "../../../my-own/tasks" {
		t.Fatalf("user slot link -> %q, want it kept", got)
	}
	if !hasNote(set, ".claude/skills/gabo-tasks is not a link to ../../.gabo/skills/tasks") {
		t.Fatalf("notes = %v", set.Notes)
	}
	if _, ok := rows(t, p)[".claude/skills/gabo-tasks#-"]; ok {
		t.Fatal("a user slot link kept a lock row")
	}

	// After a build recorded the link, changing the adapter replaces it:
	// the lock row still matches the link on disk.
	p = project(nil)
	build(t, p, "")
	p.Tree["gabo.yaml"].Data = []byte(strings.Replace(gaboYAML("claude", "pi", ""), ".gabo/skills/tasks/SKILL.md", ".claude/skills/gabo-tasks-github/SKILL.md", 1))
	build(t, p, "")
	if got := linkTarget(p, ".claude/skills/gabo-tasks"); got != "gabo-tasks-github" {
		t.Fatalf("replaced slot link -> %q", got)
	}
}

// --engine never touches links outside the requested engine's set: a codex
// build creates the shared link but no claude link, no CLAUDE.md, and does
// not remove a stale claude gabo link.
func TestEngineFlagTouchesOnlyItsLinkSet(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{"gabo.yaml": gaboYAML("codex", "[claude, pi]", "")})
	link(p, ".claude/skills/gabo-old", "../../.gabo/skills/gabo-old")
	build(t, p, "codex")
	if got := linkTarget(p, ".agents/skills/gabo-coder"); got != "../../.gabo/skills/gabo-coder" {
		t.Fatalf("shared link -> %q", got)
	}
	if p.Tree["CLAUDE.md"] != nil || p.Tree[".claude/skills/gabo-coder"] != nil {
		t.Fatal("a codex build touched claude links")
	}
	if got := linkTarget(p, ".claude/skills/gabo-old"); got != "../../.gabo/skills/gabo-old" {
		t.Fatalf("stale claude link touched by a codex build: %q", got)
	}
}
