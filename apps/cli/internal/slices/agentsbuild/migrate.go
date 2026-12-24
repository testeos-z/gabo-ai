package agentsbuild

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
)

// stampRE matches the gabo-version stamp that agent files built before
// agents.lock carry in their header.
var stampRE = regexp.MustCompile(`(?m)gabo-version:[ \t]*([0-9A-Za-z.+-]+)`)

// prelockWhy starts the reason of a kept file built before agents.lock.
const prelockWhy = "built before agents.lock"

// MigrateOptions are init's choices for the agent files that already exist
// (intent 0047 S15, D10).
type MigrateOptions struct {
	// ReplacePrelock replaces a stamped file that has no lock row, after a
	// backup (init --replace-prelock).
	ReplacePrelock bool
	// Stamp names the backup folder of this run, BackupDir(Stamp).
	Stamp string
}

// Migration is the outcome of Migrate.
type Migration struct {
	// Set holds the files init may write; Apply writes it. Its Notes carry the
	// warnings of the kept and the replaced files.
	Set Set
	// Kept are the paths left unchanged, sorted.
	Kept []string
	// Blocking are the kept paths that make the run fail (D16): an edited
	// file and a pre-lock file without the flag. Other kept paths only warn.
	Blocking []string
	// Backup maps each pre-lock file to replace to its old bytes; Backup
	// copies them before Apply runs.
	Backup map[string][]byte
}

// Migrate decides, for each file of set that already exists, whether init
// replaces it (intent 0047 S15, D10, D18). A file whose bytes already equal
// the render gets its lock row. An untouched locked file is replaced; an
// edited one is kept and blocks (D16). A stamped file with no lock row is kept
// and blocks, or with opt.ReplacePrelock replaced after a backup. Any other
// unlocked file is kept with a warning only. Shared files keep the merge of
// their renderer. Migrate reads its inputs only.
func Migrate(in Inputs, set Set, opt MigrateOptions) Migration {
	m := Migration{Backup: map[string][]byte{}}
	m.Set = set
	m.Set.Files = nil
	m.Set.Notes = slices.Clone(set.Notes)
	m.Set.Left = slices.Clone(set.Left)
	for _, f := range set.Files {
		// A path that exists but cannot be read is never replaced: its bytes
		// are unknown, and a link out of the project is never followed.
		if err, bad := in.Unreadable[f.Path]; bad {
			m.keep(f.Path, "cannot be read ("+err.Error()+"); left unchanged", false)
			continue
		}
		cur, exists := in.Current[f.Path]
		if f.Shared || !exists {
			m.Set.Files = append(m.Set.Files, f)
			continue
		}
		// The local lines of a file (intent 0047 S9) are not an edit: the
		// lock compares what is left, and the file keeps its local lines.
		canon, locals := cur.canonical(f.Engine)
		rendered, _ := (Node{Data: f.Data, Link: f.Link}).canonical(f.Engine)
		if !f.Shared && canon.hash() == rendered.hash() {
			// Already what this binary renders: only the lock row is missing.
			m.Set.Files = append(m.Set.Files, keepLocal(f, cur, locals))
			continue
		}
		if row, ok := lockRow(in.Lock, f.Path); ok {
			if canon.hash() == row.SHA256 {
				m.Set.Files = append(m.Set.Files, withLocal(f, locals))
				continue
			}
			m.keep(f.Path, "edited since the last build; left unchanged", true)
			continue
		}
		// A link into the catalog is gabo's own, with or without a row; the
		// build replaces it (S23 e). Another link is never replaced (see Load).
		if f.Link != "" && cur.Link != "" && catalogLink(f.Path, cur.Link) {
			m.Set.Files = append(m.Set.Files, f)
			continue
		}
		stamped := cur.Link == "" && stampRE.Match(cur.Data)
		switch {
		case stamped && opt.ReplacePrelock:
			m.Backup[f.Path] = cur.Data
			m.Set.Files = append(m.Set.Files, withLocal(f, locals))
			m.Set.note(fmt.Sprintf("%s built before agents.lock; replaced, its old copy is in %s/%s", f.Path, BackupDir(opt.Stamp), f.Path))
		case stamped:
			m.keep(f.Path, prelockWhy+"; left unchanged, run gabo init --replace-prelock to replace it", true)
		default:
			m.keep(f.Path, "is not in agents.lock and has no gabo-version stamp; left unchanged", false)
		}
	}
	m.formerAgents(in, set, opt)
	m.Set.Blocking = m.Blocking
	return m
}

// keepLocal returns f for a file that already holds what this build renders.
// A file with local lines keeps its bytes, and the lock hashes the rest.
func keepLocal(f File, cur Node, locals []byte) File {
	if len(locals) == 0 {
		return f
	}
	f.Canonical = f.Data
	f.Data = cur.Data
	return f
}

// withLocal returns f with the local lines of the file it replaces put back
// into its frontmatter (intent 0047 S9), and the lock hashing the rendered bytes.
func withLocal(f File, locals []byte) File {
	if len(locals) == 0 {
		return f
	}
	f.Canonical = f.Data
	f.Data = agentslock.RestoreLocal(f.Data, locals)
	return f
}

// formerAgentPaths are the agent files two former runtime skills wrote: gabo-cycle
// and gabo-reviewer under .claude/agents and .opencode/agents (build step 3 of
// gabo-runtime-claude and gabo-runtime-opencode). No build renders them now.
var formerAgentPaths = []string{
	".claude/agents/gabo-cycle.md",
	".claude/agents/gabo-reviewer.md",
	".opencode/agents/gabo-cycle.md",
	".opencode/agents/gabo-reviewer.md",
}

// formerAgents removes each former agent file only while it is untouched (intent
// 0047 S23 e): its lock row and its bytes match, or, with no row, it is a
// stamped pre-lock file replaced after a backup (S15, D10). Anything else is
// kept with its warning: an edited or pre-lock file blocks the run (D16), a
// link, a directory or an unstamped file does not.
func (m *Migration) formerAgents(in Inputs, set Set, opt MigrateOptions) {
	for _, p := range formerAgentPaths {
		if err, bad := in.Unreadable[p]; bad {
			m.keep(p, "cannot be read ("+err.Error()+"); left unchanged", false)
			continue
		}
		cur, exists := in.Current[p]
		if !exists || slices.ContainsFunc(set.Files, func(f File) bool { return f.Path == p }) {
			continue
		}
		if cur.Link != "" || cur.Dir {
			m.keep(p, "is not a file gabo wrote; left unchanged", false)
			continue
		}
		if row, ok := lockRow(in.Lock, p); ok {
			if cur.hash() == row.SHA256 {
				m.removeFormer(p)
			} else {
				m.keep(p, "edited since the last build; left unchanged", true)
			}
			continue
		}
		if !stampRE.Match(cur.Data) {
			m.keep(p, "is not in agents.lock and has no gabo-version stamp; left unchanged", false)
			continue
		}
		if !opt.ReplacePrelock {
			m.keep(p, prelockWhy+"; left unchanged, run gabo init --replace-prelock to remove it", true)
			continue
		}
		m.Backup[p] = cur.Data
		m.removeFormer(p)
		m.Set.note(fmt.Sprintf("%s built before agents.lock; removed, its old copy is in %s/%s", p, BackupDir(opt.Stamp), p))
	}
	slices.Sort(m.Set.Removals)
}

// removeFormer names a former agent file for removal and drops its lock row
// from the rows the build keeps.
func (m *Migration) removeFormer(p string) {
	m.Set.Removals = append(m.Set.Removals, p)
	m.Set.Previous = slices.DeleteFunc(m.Set.Previous, func(r agentslock.Row) bool { return r.Path == p })
}

// keep records path as kept, adds its warning line, and records it as blocking
// when the run must fail.
func (m *Migration) keep(path, why string, blocking bool) {
	m.Kept = append(m.Kept, path)
	m.Set.leave(Left{Path: path, Why: why, Prelock: strings.HasPrefix(why, prelockWhy)})
	if blocking {
		m.Blocking = append(m.Blocking, path)
	}
}

// catalogLink reports whether the link at linkPath with the given target
// points into the project's skill catalog, which only gabo writes.
func catalogLink(linkPath, target string) bool {
	resolved := path.Clean(path.Join(path.Dir(linkPath), target))
	return strings.HasPrefix(resolved, skillsDir+"/")
}

// lockRow returns the lock row of a non-shared path.
func lockRow(lock []agentslock.Row, path string) (agentslock.Row, bool) {
	for _, r := range lock {
		if r.Path == path {
			return r, true
		}
	}
	return agentslock.Row{}, false
}

// BackupDir is the folder of one run's backups: .gabo/backup/agents-<stamp>.
func BackupDir(stamp string) string { return ".gabo/backup/agents-" + stamp }

// Backup copies each file to BackupDir(stamp)/<path> through w, in path
// order, reads each copy back (S12), and returns that folder. A build calls it
// once per run before it replaces files it must not lose (intent 0047 S15).
func Backup(w Writer, stamp string, files map[string][]byte) (string, error) {
	dir := BackupDir(stamp)
	for _, p := range slices.Sorted(maps.Keys(files)) {
		if err := w.Write(dir+"/"+p, files[p]); err != nil {
			return "", fmt.Errorf("backup %s: %w", p, err)
		}
		if err := readBack(w, dir+"/"+p, Node{Data: files[p]}); err != nil {
			return "", fmt.Errorf("backup %s: %w", p, err)
		}
	}
	return dir, nil
}
