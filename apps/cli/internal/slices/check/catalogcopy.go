package check

import (
	"io/fs"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
)

// checkCatalogCopies warns once per catalog skill whose copy under CatalogDir
// differs from the embedded catalog, with the comparison gabo init makes
// (catalog.Digest); a missing copy differs too. It runs only when the stamp
// equals the CLI version, the case where gabo init refreshes the copy, and it
// never fails the check.
func (u *UseCase) checkCatalogCopies(r *Report, stamp string, hasStamp bool) {
	if u.s.Catalog == nil || !hasStamp {
		return
	}
	cli, ok := parseVersion(strings.TrimPrefix(u.s.Version, "v"))
	if !ok || cli.String() != stamp {
		return
	}
	want := bySkill(u.s.Catalog)
	have := bySkill(withoutOwnerRows(readCopies(u.project), want))
	names := make([]string, 0, len(want))
	for name := range want {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		if catalog.Digest(want[name]) != catalog.Digest(have[name]) {
			r.warn(CatalogDir + "/" + name + " differs from the embedded catalog; next: run gabo init")
		}
	}
}

// withoutOwnerRows drops the owner's profile rows from the copy of agents.yaml:
// gabo init keeps them on refresh, so they never make the copy differ (intent
// 0041 S22, #1431). builtIn is the set of skills of the embedded catalog.
func withoutOwnerRows(files []catalog.File, builtIn map[string][]catalog.File) []catalog.File {
	known := func(skill string) bool { _, ok := builtIn[skill]; return ok }
	for i, f := range files {
		if f.Path == catalog.AgentsFile {
			files[i].Data = catalog.WithoutOwnerRows(f.Data, known)
		}
	}
	return files
}

// readCopies reads the files under CatalogDir, with paths relative to it. An
// entry that cannot be read is left out, so its skill reads as different.
func readCopies(fsys fs.FS) []catalog.File {
	var out []catalog.File
	_ = fs.WalkDir(fsys, CatalogDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return nil
		}
		out = append(out, catalog.File{Path: strings.TrimPrefix(p, CatalogDir+"/"), Data: b})
		return nil
	})
	return out
}

// bySkill groups catalog files by their skill, the first path segment.
func bySkill(files []catalog.File) map[string][]catalog.File {
	out := map[string][]catalog.File{}
	for _, f := range files {
		skill, _, _ := strings.Cut(f.Path, "/")
		out[skill] = append(out[skill], f)
	}
	return out
}
