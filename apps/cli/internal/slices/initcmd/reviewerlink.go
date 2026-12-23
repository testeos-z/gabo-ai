package initcmd

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// reviewerLinkStep writes the user-level reviewer link of each engine in
// engines whose runtime skill declares metadata.reviewer_link (intent 0047 S23
// c). A missing link is created; a link or entry with another target is left
// unchanged and reported; the failed result is true when a link could not be
// created. An engine that declares none (OpenCode) gets none.
func (u *UseCase) reviewerLinkStep(engines []string) (lines []string, failed bool) {
	if u.s.Links == nil || u.s.ReviewerDir == "" || u.s.Getenv == nil {
		return nil, false
	}
	for _, e := range engines {
		decl := u.declaredReviewerLink(e)
		if decl == "" {
			continue
		}
		link, ok := expandEnv(decl, u.s.Getenv)
		if !ok || !filepath.IsAbs(link) {
			lines = append(lines, "! reviewer link "+decl+" is not an absolute path here; set HOME to an absolute path, then run gabo init again")
			continue
		}
		out, bad := u.linkReviewer(filepath.Clean(link))
		lines = append(lines, out...)
		failed = failed || bad
	}
	return lines, failed
}

// linkReviewer makes link a link to the user-level reviewer folder.
func (u *UseCase) linkReviewer(link string) ([]string, bool) {
	dir := filepath.Clean(u.s.ReviewerDir)
	mode, err := u.s.Links.Lstat(link)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if err := u.s.Links.Symlink(dir, link); err != nil {
			return []string{engineconfig.FailurePrefix + " reviewer link " + link + ": " + err.Error()}, true
		}
		back, err := u.s.Links.Readlink(link)
		if err != nil || back != dir {
			return []string{engineconfig.FailurePrefix + " reviewer link " + link + " does not point to " + dir + " after it was written"}, true
		}
		return []string{"linked reviewer skill: " + link + " → " + dir}, false
	case err != nil:
		return []string{engineconfig.FailurePrefix + " reviewer link " + link + ": " + err.Error()}, true
	case mode&fs.ModeSymlink == 0:
		return []string{"! reviewer link " + link + " is not a link to " + dir + "; left unchanged"}, false
	}
	target, err := u.s.Links.Readlink(link)
	if err != nil {
		return []string{"! reviewer link " + link + " cannot be read: " + err.Error() + "; left unchanged"}, false
	}
	resolved := target
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Join(filepath.Dir(link), resolved)
	}
	if filepath.Clean(resolved) == dir {
		return nil, false
	}
	return []string{"! reviewer link " + link + " points to " + target + ", not " + dir + "; left unchanged"}, false
}

// declaredReviewerLink returns metadata.reviewer_link of the catalog's runtime
// skill of engine, unexpanded; "" when the engine declares none.
func (u *UseCase) declaredReviewerLink(engine string) string {
	for _, f := range u.files {
		if f.Path != "gabo-runtime-"+engine+"/SKILL.md" {
			continue
		}
		fm, ok := frontmatter(f.Data)
		if !ok {
			return ""
		}
		var doc struct {
			Metadata struct {
				ReviewerLink string `yaml:"reviewer_link"`
			} `yaml:"metadata"`
		}
		if err := yaml.Unmarshal(fm, &doc); err != nil {
			return ""
		}
		return strings.TrimSpace(doc.Metadata.ReviewerLink)
	}
	return ""
}

// frontmatter returns the YAML between the leading --- lines of a skill file.
func frontmatter(data []byte) ([]byte, bool) {
	s := string(data)
	if !strings.HasPrefix(s, "---\n") {
		return nil, false
	}
	end := strings.Index(s[len("---\n"):], "\n---")
	if end < 0 {
		return nil, false
	}
	return []byte(s[len("---\n") : len("---\n")+end]), true
}

// expandEnv expands ${NAME:-default}, ${NAME} and $NAME the way gabo check
// expands a declared link path. ok is false when a name is unset and has no default.
func expandEnv(s string, getenv func(string) string) (string, bool) {
	ok := true
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '$' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		if s[i+1] == '{' {
			end := strings.IndexByte(s[i+2:], '}')
			if end < 0 {
				b.WriteString(s[i:])
				break
			}
			name, def, hasDef := strings.Cut(s[i+2:i+2+end], ":-")
			v := getenv(name)
			switch {
			case v == "" && hasDef:
				var defOK bool
				v, defOK = expandEnv(def, getenv)
				ok = ok && defOK
			case v == "":
				ok = false
			}
			b.WriteString(v)
			i += 2 + end
			continue
		}
		j := i + 1
		for j < len(s) && (s[j] == '_' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= 'a' && s[j] <= 'z' || s[j] >= '0' && s[j] <= '9') {
			j++
		}
		if j == i+1 {
			b.WriteByte(s[i])
			continue
		}
		v := getenv(s[i+1 : j])
		if v == "" {
			ok = false
		}
		b.WriteString(v)
		i = j - 1
	}
	return b.String(), ok
}
