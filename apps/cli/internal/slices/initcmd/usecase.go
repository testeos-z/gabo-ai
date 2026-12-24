// Package initcmd copies the embedded gabo skill catalog into the project
// (.gabo/skills/) and keeps its version stamp (.gabo/VERSION) and content hash
// (.gabo/CATALOG_HASH), TRD 9.4.
package initcmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	skillcatalog "github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// Project-relative locations (TRD 9.4).
const (
	CatalogDir = ".gabo/skills"
	StampFile  = ".gabo/VERSION"
	// HashFile holds the content hash of the catalog copied next to the stamp,
	// so equal versions with different content are told apart.
	HashFile    = ".gabo/CATALOG_HASH"
	ConfigFile  = "gabo.yaml"
	installPath = "github.com/testeos-z/gabo-ai/apps/cli/cmd/gabo"
)

// File is one catalog file (catalog.File), as the binary embeds it.
type File = skillcatalog.File

// Settings locate the project and carry the binary version and the setup
// prompt printed on a fresh project (D25).
type Settings struct {
	ProjectDir  string
	Version     string
	SetupPrompt string
	// Pi is the subagent-package probe of the Pi section; nil means no
	// package is found (intent 0016 S2).
	Pi PiProbe
	// Prompts are the canonical agent prompts (intent 0047 S1, D11), paths
	// relative to agentspec.PromptsDir; the catalog copy installs them there.
	Prompts []File
	// Agents renders the agent files before the engine step and migrates them
	// with agents.lock (intent 0047 S15); nil skips it.
	Agents *Agents
	// Begin starts the all-or-nothing unit of a run (intent 0047 S28); nil
	// writes each file as the run reaches it.
	Begin func() Unit
	// Links writes the user-level reviewer links (intent 0047 S23 c); nil
	// skips the step. ReviewerDir is the target of each link and Getenv
	// expands the declared link path (HOME, CLAUDE_CONFIG_DIR).
	Links       UserLinks
	ReviewerDir string
	Getenv      func(string) string
}

// Output is the human-readable report.
type Output struct {
	Lines []string
	// Replaced is true when the binary was replaced by a self-update; the
	// rest of init then belongs to the new process.
	Replaced bool
}

// UseCase copies or refreshes the catalog.
type UseCase struct {
	store Store
	files []File
	s     Settings
	// run is set inside a Unit: a write that fails ends the run, and run
	// collects what the unit cannot hold.
	run *unitRun
}

// NewUseCase wires the use case. files must already exclude gabo-reviewer,
// which never enters the repository (D20).
func NewUseCase(store Store, files []File, s Settings) *UseCase {
	return &UseCase{store: store, files: files, s: s}
}

// Run copies the catalog on a fresh project and refreshes it when the stamp
// is older or missing, or equal while the content hash of the embedded
// catalog differs from the stamped one; it never touches the config and never moves the
// catalog to an older version. Every successful path then runs the engine
// step (intent 0006 S10).
func (u *UseCase) Run(context.Context) (Output, error) {
	bin, ok := parseVersion(strings.TrimPrefix(u.s.Version, "v"))
	if !ok {
		return Output{}, fmt.Errorf("binary version %q is not a release version x.y.z; build gabo with -ldflags \"-X main.buildVersion=<x.y.z>\"", u.s.Version)
	}
	cur, hasStamp, err := u.readStamp()
	if err != nil {
		return Output{}, err
	}
	hasConfig, err := u.exists(ConfigFile)
	if err != nil {
		return Output{}, err
	}
	switch {
	case !hasStamp && !hasConfig:
		if err := u.copyCatalog(bin); err != nil {
			return Output{}, err
		}
		lines := []string{
			"catalog copied to " + CatalogDir + " (" + bin.String() + ")",
			noConfigLine,
			"next: open your agent in this project and paste this prompt",
		}
		if u.s.SetupPrompt != "" {
			// Printed verbatim and written nowhere; the command adds the final newline.
			lines = append(lines, strings.TrimSuffix(u.s.SetupPrompt, "\n"))
		}
		return Output{Lines: lines}, nil
	case hasStamp && cur.compare(bin) == 0:
		same, err := u.sameContent()
		if err != nil {
			return Output{}, err
		}
		if !same {
			if err := u.copyCatalog(bin); err != nil {
				return Output{}, err
			}
			return u.withEngines([]string{
				"catalog refreshed " + bin.String() + ": content differs from the embedded catalog",
				"next: run gabo check",
			}, hasConfig, bin)
		}
		current, err := u.promptsCurrent()
		if err != nil {
			return Output{}, err
		}
		if !current {
			if err := u.checkOwnPaths(); err != nil {
				return Output{}, err
			}
			if err := u.copyPrompts(); err != nil {
				return Output{}, err
			}
			return u.withEngines([]string{PromptsRestoredLine}, hasConfig, bin)
		}
		return u.withEngines([]string{"catalog is current (" + bin.String() + "); nothing changed"}, hasConfig, bin)
	case hasStamp && cur.compare(bin) > 0:
		return Output{}, fmt.Errorf("catalog version %s is newer than gabo %s; upgrade with: go install %s@v%s",
			cur, bin, installPath, cur)
	}
	old := "none"
	if hasStamp {
		old = cur.String()
	}
	if err := u.copyCatalog(bin); err != nil {
		return Output{}, err
	}
	return u.withEngines([]string{
		"catalog updated " + old + " → " + bin.String(),
		"next: run gabo check",
	}, hasConfig, bin)
}

// withEngines ends a successful catalog step with the engine step (intent
// 0006 S10): with a gabo.yaml the engine set from it is integrated and its
// report closes the output; without one (only the fresh project prints the
// no-gabo.yaml line) nothing is added. gabo.yaml is only read. A ✗ line
// returns ErrEngineFailures after the report.
func (u *UseCase) withEngines(lines []string, hasConfig bool, bin version) (Output, error) {
	// The agent step runs before the engine step (intent 0047 S15); see agentStep.
	if !hasConfig {
		return Output{Lines: lines}, nil
	}
	b, err := u.store.ReadFile(u.path(ConfigFile))
	if err != nil {
		return Output{Lines: lines}, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	set, assistant, err := engineSet(b)
	if err != nil {
		line := engineconfig.FailurePrefix + " " + ConfigFile + ": " + err.Error() + "; fix it and run gabo init again"
		return Output{Lines: append(lines, line)}, ErrEngineFailures
	}
	ag := u.agentStep(bin.String())
	if ag.Err != nil && u.run != nil {
		return Output{Lines: lines}, ag.Err
	}
	lines = append(lines, ag.Lines...)
	report := u.engineStep(set, assistant, configMode(b), bin.String())
	lines = append(lines, strings.Split(strings.TrimSuffix(report.Render(), "\n"), "\n")...)
	var linksFailed bool
	if u.run != nil {
		// The user-level links are outside the unit: they wait for its commit.
		u.run.left, u.run.links = ag.Left, set
	} else {
		var links []string
		links, linksFailed = u.reviewerLinkStep(set)
		lines = append(lines, links...)
	}
	if ag.Kept > 0 {
		lines = append(lines, keptLine(ag.Kept))
	}
	if ag.Failed || ag.Blocked || report.Failed() || linksFailed {
		return Output{Lines: lines}, ErrEngineFailures
	}
	return Output{Lines: lines}, nil
}

// newerStamp reports the stamp and binary versions when a readable stamp is
// newer than a release binary; any other state is left to Run.
func (u *UseCase) newerStamp() (want, have string, ok bool) {
	bin, ok := parseVersion(strings.TrimPrefix(u.s.Version, "v"))
	if !ok {
		return "", "", false
	}
	cur, hasStamp, err := u.readStamp()
	if err != nil || !hasStamp || cur.compare(bin) <= 0 {
		return "", "", false
	}
	return cur.String(), bin.String(), true
}

// copyCatalog replaces the catalog directory and writes the stamp last, so an
// interrupted copy keeps the old stamp and the next run repeats it. The owner's
// profile skills and profile rows survive the replacement (ownerCopies).
func (u *UseCase) copyCatalog(v version) error {
	if err := u.checkOwnPaths(); err != nil {
		return err
	}
	dir := u.path(CatalogDir)
	owned, rows, err := u.ownerCopies(dir)
	if err != nil {
		return err
	}
	if err := u.copyPrompts(); err != nil {
		return err
	}
	if err := u.store.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove %s: %w", dir, err)
	}
	for _, f := range append(slices.Clone(u.files), owned...) {
		data := f.Data
		if f.Path == skillcatalog.AgentsFile {
			data = skillcatalog.WithOwnerRows(data, rows)
		}
		target := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := u.store.WriteFile(target, data); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	hash := u.path(HashFile)
	if err := u.store.WriteFile(hash, []byte(u.contentHash()+"\n")); err != nil {
		return fmt.Errorf("write %s: %w", hash, err)
	}
	stamp := u.path(StampFile)
	if err := u.store.WriteFile(stamp, []byte(v.String()+"\n")); err != nil {
		return fmt.Errorf("write %s: %w", stamp, err)
	}
	return nil
}

// ownerCopies reads the copy in dir and keeps what only the owner made: every
// gabo-profile-<p> file whose skill the embedded catalog does not build in, and
// the agents.yaml rows of such profiles (intent 0041 S22, #1431). It returns the
// files to write back, sorted by path, and the rows to merge into agents.yaml.
func (u *UseCase) ownerCopies(dir string) ([]File, []byte, error) {
	old, err := u.store.ReadTree(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", dir, err)
	}
	built := map[string]bool{}
	for _, f := range u.files {
		skill, _, _ := strings.Cut(f.Path, "/")
		built[skill] = true
	}
	builtIn := func(skill string) bool { return built[skill] }
	var owned []File
	for p, data := range old {
		skill, _, _ := strings.Cut(p, "/")
		if strings.HasPrefix(skill, skillcatalog.ProfilePrefix) && !builtIn(skill) {
			owned = append(owned, File{Path: p, Data: data})
		}
	}
	slices.SortFunc(owned, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return owned, skillcatalog.OwnerRows(old[skillcatalog.AgentsFile], builtIn), nil
}

// copyPrompts replaces agentspec.PromptsDir with the canonical prompts.
func (u *UseCase) copyPrompts() error {
	dir := u.path(agentspec.PromptsDir)
	if err := u.store.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove %s: %w", dir, err)
	}
	for _, f := range u.s.Prompts {
		target := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := u.store.WriteFile(target, f.Data); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	return nil
}

// PromptsRestoredLine reports that init rewrote agentspec.PromptsDir because
// it differed from the embedded canonical prompts while the catalog was current.
const PromptsRestoredLine = "canonical prompts restored in " + agentspec.PromptsDir

// promptsCurrent reports whether agentspec.PromptsDir holds exactly the
// embedded canonical prompts: no file missing, changed or extra.
func (u *UseCase) promptsCurrent() (bool, error) {
	dir := u.path(agentspec.PromptsDir)
	have, err := u.store.ReadTree(dir)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", dir, err)
	}
	if len(have) != len(u.s.Prompts) {
		return false, nil
	}
	for _, f := range u.s.Prompts {
		if b, ok := have[f.Path]; !ok || !bytes.Equal(b, f.Data) {
			return false, nil
		}
	}
	return true, nil
}

// promptsKey prefixes the canonical prompts in the content hash; no catalog
// skill path starts with it.
const promptsKey = "../agents/"

// contentHash is the digest of the embedded catalog and the canonical prompts
// (see digest).
func (u *UseCase) contentHash() string {
	files := slices.Clone(u.files)
	for _, f := range u.s.Prompts {
		files = append(files, File{Path: promptsKey + f.Path, Data: f.Data})
	}
	return digest(files)
}

// digest is the content digest of a set of files (catalog.Digest): the catalog
// (HashFile) and the user-level reviewer (ReviewerHashFile) stamp it, and the check
// compares each skill copy with it.
func digest(files []File) string { return skillcatalog.Digest(files) }

// sameContent reports whether the hash stamped at the last copy equals the
// embedded catalog's; a missing hash counts as different.
func (u *UseCase) sameContent() (bool, error) {
	b, err := u.store.ReadFile(u.path(HashFile))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("read %s: %w", HashFile, err)
	}
	return strings.TrimSpace(string(b)) == u.contentHash(), nil
}

// checkOwnPaths refuses a .gabo, .gabo/skills, .gabo/agents (the canonical
// prompts), stamp or content hash that is a symlink or of the wrong kind, so
// removing and writing never leave the project.
func (u *UseCase) checkOwnPaths() error {
	for _, p := range []struct {
		rel, kind string
		dir       bool
	}{{".gabo", "directory", true}, {CatalogDir, "directory", true}, {agentspec.PromptsDir, "directory", true}, {StampFile, "regular file", false}, {HashFile, "regular file", false}} {
		mode, err := u.store.Lstat(u.path(p.rel))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			return fmt.Errorf("stat %s: %w", p.rel, err)
		case mode&fs.ModeSymlink != 0:
			return fmt.Errorf("%s is a symlink; init writes only inside the project, so replace it with a real directory or file and rerun gabo init", p.rel)
		case mode.IsDir() != p.dir || (!p.dir && !mode.IsRegular()):
			return fmt.Errorf("%s is not a %s; move it away and rerun gabo init", p.rel, p.kind)
		}
	}
	return nil
}

func (u *UseCase) readStamp() (version, bool, error) {
	b, err := u.store.ReadFile(u.path(StampFile))
	if errors.Is(err, fs.ErrNotExist) {
		return version{}, false, nil
	}
	if err != nil {
		return version{}, false, fmt.Errorf("read %s: %w", StampFile, err)
	}
	raw := strings.TrimSpace(string(b))
	v, ok := parseVersion(raw)
	if !ok {
		return version{}, false, fmt.Errorf("%s holds %q, not a version x.y.z; restore it from git or delete it, then rerun gabo init", StampFile, raw)
	}
	return v, true, nil
}

func (u *UseCase) exists(rel string) (bool, error) {
	_, err := u.store.ReadFile(u.path(rel))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("read %s: %w", rel, err)
}

func (u *UseCase) path(rel string) string {
	return filepath.Join(u.s.ProjectDir, filepath.FromSlash(rel))
}

// version is a bare semantic version without pre-release or build parts.
type version [3]int

var versionRE = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func parseVersion(s string) (version, bool) {
	m := versionRE.FindStringSubmatch(s)
	if m == nil {
		return version{}, false
	}
	var v version
	for i := range v {
		n, err := strconv.Atoi(m[i+1])
		if err != nil {
			return version{}, false
		}
		v[i] = n
	}
	return v, true
}

func (v version) compare(o version) int {
	for i := range v {
		if v[i] != o[i] {
			if v[i] < o[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func (v version) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }
