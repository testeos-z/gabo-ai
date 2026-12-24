package initcmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// ReviewerStamp is the user copy's own version file, inside the skill dir.
const ReviewerStamp = "VERSION"

// ReviewerHashFile is the user copy's content stamp, next to ReviewerStamp: the
// digest of the embedded reviewer files at install (intent 0016 S4, D2).
const ReviewerHashFile = "REVIEWER_HASH"

// ReviewerSettings locate the user-level gabo-reviewer copy (TRD 9.4, D20).
type ReviewerSettings struct {
	// Dir is ${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer.
	Dir string
	// ProjectDir is refused as a parent of Dir: the scripts never enter the
	// repository they review.
	ProjectDir string
	Version    string
}

// Reviewer installs the embedded gabo-reviewer skill at user level.
type Reviewer struct {
	store Store
	files []File
	s     ReviewerSettings
}

// NewReviewer wires the installer; files are relative to the skill dir
// (SKILL.md, scripts/reviewer.sh, ...).
func NewReviewer(store Store, files []File, s ReviewerSettings) *Reviewer {
	return &Reviewer{store: store, files: files, s: s}
}

// Install writes the user copy when it is missing or its VERSION differs from
// the binary version. A copy whose VERSION equals the binary version is
// refreshed only when its REVIEWER_HASH differs from the embedded reviewer
// (a missing hash counts as different); otherwise it is left untouched.
func (r *Reviewer) Install(context.Context) (Output, error) {
	bin, ok := parseVersion(strings.TrimPrefix(r.s.Version, "v"))
	if !ok {
		return Output{}, fmt.Errorf("binary version %q is not a release version x.y.z; build gabo with -ldflags \"-X main.buildVersion=<x.y.z>\"", r.s.Version)
	}
	dir := filepath.Clean(r.s.Dir)
	if err := r.checkDir(dir); err != nil {
		return Output{}, err
	}
	mode, err := r.store.Lstat(dir)
	exists := err == nil
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return Output{}, fmt.Errorf("stat %s: %w", dir, err)
	case mode&fs.ModeSymlink != 0:
		return Output{}, fmt.Errorf("%s is a symlink; gabo init installs the reviewer scripts only into a real directory, so remove the link and rerun gabo init", dir)
	case !mode.IsDir():
		return Output{}, fmt.Errorf("%s is not a directory; move it away and rerun gabo init", dir)
	}
	old := "unknown"
	if exists {
		b, err := r.store.ReadFile(filepath.Join(dir, ReviewerStamp))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return Output{}, fmt.Errorf("read %s: %w", filepath.Join(dir, ReviewerStamp), err)
		}
		if cur, ok := parseVersion(strings.TrimSpace(string(b))); ok {
			if cur.compare(bin) == 0 {
				same, err := r.sameContent(dir)
				if err != nil {
					return Output{}, err
				}
				if same {
					return Output{Lines: []string{"reviewer skill is current (" + bin.String() + ") in " + dir}}, nil
				}
				if err := r.write(dir, bin); err != nil {
					return Output{}, err
				}
				return Output{Lines: []string{"reviewer skill refreshed " + bin.String() + " in " + dir + ": content differs from the embedded reviewer"}}, nil
			}
			old = cur.String()
		}
	}
	if err := r.write(dir, bin); err != nil {
		return Output{}, err
	}
	if !exists {
		return Output{Lines: []string{"reviewer skill installed to " + dir + " (" + bin.String() + ")"}}, nil
	}
	return Output{Lines: []string{"reviewer skill replaced " + old + " → " + bin.String() + " in " + dir}}, nil
}

// sameContent reports whether the hash stamped at the last install equals the
// digest of the embedded reviewer; a missing hash counts as different.
func (r *Reviewer) sameContent(dir string) (bool, error) {
	path := filepath.Join(dir, ReviewerHashFile)
	b, err := r.store.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	return strings.TrimSpace(string(b)) == digest(r.files), nil
}

// checkDir refuses a relative dir and one inside the project.
func (r *Reviewer) checkDir(dir string) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("reviewer skill dir %q is not an absolute path; set XDG_DATA_HOME to an absolute path or unset it", dir)
	}
	rel, err := filepath.Rel(filepath.Clean(r.s.ProjectDir), dir)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("reviewer skill dir %s is inside the project; the reviewer scripts never enter the repository (D20), so point XDG_DATA_HOME outside it", dir)
	}
	return nil
}

// write replaces the dir, stamps the content hash and writes VERSION last, so
// an interrupted install is repeated on the next run.
func (r *Reviewer) write(dir string, v version) error {
	if err := r.store.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove %s: %w", dir, err)
	}
	for _, f := range r.files {
		target := filepath.Join(dir, filepath.FromSlash(f.Path))
		if err := r.store.WriteFile(target, f.Data); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	hash := filepath.Join(dir, ReviewerHashFile)
	if err := r.store.WriteFile(hash, []byte(digest(r.files)+"\n")); err != nil {
		return fmt.Errorf("write %s: %w", hash, err)
	}
	stamp := filepath.Join(dir, ReviewerStamp)
	if err := r.store.WriteFile(stamp, []byte(v.String()+"\n")); err != nil {
		return fmt.Errorf("write %s: %w", stamp, err)
	}
	return nil
}

// Init is one `init` run: the self-update offer for a newer stamp, the
// user-level reviewer install, then the catalog.
type Init struct {
	Reviewer *Reviewer
	Catalog  *UseCase
	// Discovery is the star question and the badge pull request, after the
	// lines above; nil skips both.
	Discovery *Discovery
	// MergeDelete is the delete-branch-on-merge offer, asked after the star
	// question and the badge; nil skips it.
	MergeDelete *MergeDelete
	// Updater is optional; without it a newer stamp only prints the upgrade
	// command.
	Updater Updater
	// Status prints the gabo status table that ends a run with a gabo.yaml
	// (intent 0047 S22); nil prints none.
	Status StatusTable
	// Remember adds the project to the user's list of known projects (intent
	// 0047 S30); nil skips it.
	Remember func(project string) error
	// DryRun prints the lists of the run and writes nothing (intent 0047 S29).
	DryRun bool
	// Show prints the lists before the first write.
	Show func(lines []string) error
}

// StatusTable is the table of `gabo status` for the project, as the run ends
// with it. failed is true when the table holds a failure (exit 1).
type StatusTable interface {
	Table(ctx context.Context) (text string, failed bool, err error)
}

// remember records a project with a gabo.yaml. A list that cannot be written
// is one warning and never the failure of a run.
func (i *Init) remember() []string {
	if i.Remember == nil {
		return nil
	}
	if ok, err := i.Catalog.exists(ConfigFile); err != nil || !ok {
		return nil
	}
	if err := i.Remember(i.Catalog.s.ProjectDir); err != nil {
		return []string{"! this project is not in the list that gabo update shows: " + err.Error()}
	}
	return nil
}

// Table returns the status table that ends the run. A project with no
// gabo.yaml has none (a fresh project keeps today's output).
func (i *Init) Table(ctx context.Context) (string, bool, error) {
	if i.Status == nil {
		return "", false, nil
	}
	ok, err := i.Catalog.exists(ConfigFile)
	if err != nil || !ok {
		return "", false, err
	}
	return i.Status.Table(ctx)
}

// Run first offers the self-update when the stamp is newer than the binary;
// an updated binary re-executes init, so nothing else runs here. Otherwise it
// installs the reviewer on every run, whatever the repository stamp says,
// then copies or refreshes the catalog; output keeps that order. The project
// part is computed first, and its lists are shown before the first write
// (intent 0047 S29).
func (i *Init) Run(ctx context.Context) (Output, error) {
	if i.DryRun {
		return i.Catalog.preview(ctx)
	}
	var pre []string
	if want, have, ok := i.Catalog.newerStamp(); ok && i.Updater != nil {
		lines, updated, err := i.Updater.Update(ctx, want, have)
		if updated {
			return Output{Lines: lines, Replaced: true}, err
		}
		pre = lines
	}
	p, perr := i.Catalog.prepare(ctx)
	if perr == nil && p.unit != nil && i.Show != nil {
		lists, err := p.lists(false)
		if err == nil {
			err = i.Show(lists)
		}
		if err != nil {
			return Output{Lines: pre}, unchanged(err)
		}
	}
	// The reviewer is its own unit (D20): a project that fails does not hold it back.
	rev, err := i.Reviewer.Install(ctx)
	if err != nil {
		return Output{Lines: append(pre, rev.Lines...)}, err
	}
	lines := append(pre, rev.Lines...)
	if perr != nil {
		return Output{Lines: lines}, perr
	}
	project, err := p.finish(ctx)
	lines = append(lines, project...)
	if err == nil || errors.Is(err, ErrEngineFailures) {
		lines = append(lines, i.remember()...)
	}
	return Output{Lines: lines}, err
}
