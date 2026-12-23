package agentsbuild

import (
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
)

// stampRE matches the gabo-version stamp that agent files built before
// agents.lock carry in their header.
var stampRE = regexp.MustCompile(`(?m)gabo-version:[ \t]*([0-9A-Za-z.+-]+)`)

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
	// Backup maps each pre-lock file to replace to its old bytes; Backup
	// copies them before Apply runs.
	Backup map[string][]byte
}

// Migrate decides, for each file of set that already exists, whether init
// replaces it (intent 0047 S15, D10). An untouched locked file is replaced;
// an edited one is kept with a warning; a stamped file with no lock row is
// kept with a warning, or with opt.ReplacePrelock replaced after a backup; any
// other unlocked file is kept with a warning. Shared files keep the merge of
// their renderer. Migrate reads its inputs only.
func Migrate(in Inputs, set Set, opt MigrateOptions) Migration {
	m := Migration{Backup: map[string][]byte{}}
	m.Set = set
	m.Set.Files = nil
	m.Set.Notes = slices.Clone(set.Notes)
	for _, f := range set.Files {
		// A path that exists but cannot be read is never replaced: its bytes
		// are unknown, and a link out of the project is never followed.
		if err, bad := in.Unreadable[f.Path]; bad {
			m.keep(f.Path, f.Path+" cannot be read ("+err.Error()+"); left unchanged")
			continue
		}
		cur, exists := in.Current[f.Path]
		if f.Shared || !exists {
			m.Set.Files = append(m.Set.Files, f)
			continue
		}
		if row, ok := lockRow(in.Lock, f.Path); ok {
			if cur.hash() == row.SHA256 {
				m.Set.Files = append(m.Set.Files, f)
				continue
			}
			m.keep(f.Path, f.Path+" edited since the last build; left unchanged")
			continue
		}
		stamped := cur.Link == "" && stampRE.Match(cur.Data)
		switch {
		case stamped && opt.ReplacePrelock:
			m.Backup[f.Path] = cur.Data
			m.Set.Files = append(m.Set.Files, f)
			m.Set.note(fmt.Sprintf("%s built before agents.lock; replaced, its old copy is in %s/%s", f.Path, BackupDir(opt.Stamp), f.Path))
		case stamped:
			m.keep(f.Path, f.Path+" built before agents.lock; left unchanged, run gabo init --replace-prelock to replace it")
		default:
			m.keep(f.Path, f.Path+" is not in agents.lock and has no gabo-version stamp; left unchanged")
		}
	}
	return m
}

// keep records path as kept and adds its warning line.
func (m *Migration) keep(path, note string) {
	m.Kept = append(m.Kept, path)
	m.Set.note(note)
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
