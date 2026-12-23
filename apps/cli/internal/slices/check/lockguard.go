package check

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// NextLockBuild follows an agent file that has no lock row or a lock row whose
// file is gone (intent 0047 S16). A file that differs from its row has its own
// step, nextMoveEdit.
const NextLockBuild = "next: gabo agents build"

// NextOrphan follows an engine agent file with no agents.yaml row (S16).
const NextOrphan = "next: remove the file, then run gabo agents build"

// NextPreLock follows an agent file built before the lock. gabo init
// --replace-prelock copies it to .gabo/backup/ and writes its lock row, so
// the finding clears without losing the old bytes (intent 0047 S15, D10).
// gabo agents build would replace it with no backup.
const NextPreLock = "next: gabo init --replace-prelock"

// pointerRE is the pointer line of a rendered agent (intent 0047 S3): a file
// that carries it is gabo's, a hand-written file that only names the
// canonical prompts is not.
var pointerRE = regexp.MustCompile(`Before any other step, read and follow ` + regexp.QuoteMeta(agentspec.PromptsDir) + `/\S+\.md, including its "Engine notes: `)

// inlineRE is the identity line that starts an inline body (intent 0047 S3,
// D12), with its blank line after it: a file whose pointer canary failed
// carries the canonical prompt instead of the pointer, behind this line.
var inlineRE = regexp.MustCompile(`(?m)^You are \S+ \([^\n]+\)\. Engine: (claude|codex|opencode|pi)\.(?: Skills: [^\n]+\.)?\n\n`)

// readLock reads .gabo/agents.lock (intent 0047 S12). present is true only
// for a lock that exists and parses: a project without one is judged by the
// stamp rules alone, as before the lock, and an unreadable lock is one failed
// line with no rows.
func (u *UseCase) readLock(r *Report) (rows []agentslock.Row, present bool) {
	b, err := fs.ReadFile(u.project, agentslock.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false
	}
	if err != nil {
		r.failAt(Finding{Piece: agentslock.Path}, "✗ cannot read "+agentslock.Path+": "+err.Error(), NextLockBuild)
		return nil, false
	}
	rows, err = agentslock.Parse(b)
	if err != nil {
		r.failAt(Finding{Piece: agentslock.Path}, "✗ "+err.Error(), NextLockBuild)
		return nil, false
	}
	return rows, true
}

// lockedPaths is the set of files a lock row covers: their stamps are not
// compared, the lock is their version (S12).
func lockedPaths(rows []agentslock.Row) map[string]bool {
	out := make(map[string]bool, len(rows))
	for _, row := range rows {
		out[row.Path] = true
	}
	return out
}

// lockedAgents is the set of "<engine> <agent id>" pairs a lock row covers.
func lockedAgents(rows []agentslock.Row) map[string]bool {
	out := make(map[string]bool, len(rows))
	for _, row := range rows {
		if row.Agent != "-" {
			out[row.Engine+" "+row.Agent] = true
		}
	}
	return out
}

// agentDirOf is the agent directory of one runtime.
type agentDirOf struct{ rt, dir string }

// agentDirsOf returns the agent directory of each runtime of the config, once
// per directory, in runtime order; a runtime whose skill cannot be read is
// reported by checkAgents and has none here.
func (u *UseCase) agentDirsOf(cfg config.Config) []agentDirOf {
	var out []agentDirOf
	for _, rt := range runtimesOf(cfg) {
		meta, ok := u.runtimeMeta(rt)
		if !ok || meta.AgentDir == "" || !insideRepo(meta.AgentDir) {
			continue
		}
		dir := path.Clean(meta.AgentDir)
		if slices.ContainsFunc(out, func(d agentDirOf) bool { return d.dir == dir }) {
			continue
		}
		out = append(out, agentDirOf{rt: rt, dir: dir})
	}
	return out
}

// gaboFile reports whether an agent file is gabo's: it has a lock row, or
// carries a stamp of an old build, or the engine line of one, or the pointer
// line or the inline identity line of a rendered agent (intent 0047 S3, S16).
func gaboFile(b []byte, locked bool) bool {
	return locked || versionLine(b) != "none" || engineLineRE.Match(b) || pointerRE.Match(b) || inlineRE.Match(b)
}

// canonicalBytes is what the lock hashes of a file of engine: its bytes
// without the engine's local lines (intent 0047 S9, owner answer L8).
func canonicalBytes(engine string, b []byte) []byte {
	canon, _ := agentslock.Canonical(engine, b)
	return canon
}

// checkLock is the single-list guard on the lock (intent 0047 S12, S16). An
// agent file with a gabo identity and no agents.yaml row is an orphan, with
// or without a lock. With a lock (present), per agent directory: a spec agent
// file with no lock row is not built by the lock, and a file built before the
// lock (a stamp, no row) is only a warning; per lock row in an agent
// directory: its file must exist and hash to the row.
func (u *UseCase) checkLock(r *Report, cfg config.Config, rows []agentslock.Row, present bool) error {
	catalog, err := fs.Sub(u.project, CatalogDir)
	if err != nil {
		return err
	}
	spec, err := agentspec.Load(catalog)
	if err != nil {
		return nil // reported by checkAgents
	}
	known := spec.IDs()
	if spec.MainSession != nil {
		known = append(known, spec.MainSession.ID)
	}
	dirs := u.agentDirsOf(cfg)
	byPath := make(map[string]agentslock.Row, len(rows))
	for _, row := range rows {
		byPath[row.Path] = row
	}
	for _, d := range dirs {
		files, err := u.agentFiles(d.dir)
		if err != nil {
			return err
		}
		ids := slices.Collect(maps.Keys(files))
		slices.Sort(ids)
		for _, id := range ids {
			for _, name := range files[id] {
				file := path.Join(d.dir, name)
				b, err := fs.ReadFile(u.project, file)
				if err != nil {
					return fmt.Errorf("read %s: %w", file, err)
				}
				_, locked := byPath[file]
				switch {
				case slices.Contains(known, id):
					if locked || !present {
						continue
					}
					if versionLine(b) != "none" {
						r.failAt(Finding{Engine: d.rt, Piece: file, Class: "pre-lock"}, "✗ "+file+": built before agents.lock", NextPreLock)
						continue
					}
					r.failAt(Finding{Engine: d.rt, Piece: file, Class: "no-row"}, fmt.Sprintf("✗ %s: no lock row for agent %s (%s)", file, id, d.rt), NextLockBuild)
				case slices.Contains(formerAgentIDs, id):
					// checkFormerAgents reports a former agent's file.
				case gaboFile(b, locked):
					r.failAt(Finding{Engine: d.rt, Piece: file, Class: "orphan"}, "✗ orphan agent file: "+file, NextOrphan)
				}
			}
		}
	}
	for _, row := range rows {
		if !present || row.Agent == "-" || !slices.ContainsFunc(dirs, func(d agentDirOf) bool { return d.dir == path.Dir(row.Path) }) {
			continue
		}
		b, err := fs.ReadFile(u.project, row.Path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			r.failAt(Finding{Engine: row.Engine, Piece: row.Path, Class: "missing"}, "✗ "+row.Path+": lock row for "+row.Agent+" but no file", NextLockBuild)
		case err != nil:
			return fmt.Errorf("read %s: %w", row.Path, err)
		case agentslock.Hash(canonicalBytes(row.Engine, b)) != row.SHA256:
			r.failAt(Finding{Engine: row.Engine, Piece: row.Path, Class: "edited"}, "✗ "+row.Path+": differs from its lock hash", nextMoveEdit(row.Agent))
		}
	}
	return nil
}
