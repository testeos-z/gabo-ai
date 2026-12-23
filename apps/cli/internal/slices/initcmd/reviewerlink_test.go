package initcmd

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
)

const (
	linkDir   = "/xdg/gabo/skills/gabo-reviewer"
	linkHome  = "/home/u"
	claudeLnk = "/home/u/.claude/skills/gabo-reviewer"
)

// runtimeFile is the catalog copy of a runtime skill whose metadata declares
// reviewer_link as decl.
func runtimeFile(engine, decl string) File {
	return File{
		Path: "gabo-runtime-" + engine + "/SKILL.md",
		Data: []byte("---\nname: gabo-runtime-" + engine + "\nmetadata:\n  author: gabo-ai\n  reviewer_link: " + decl + "\n---\nbody\n"),
	}
}

// fakeLinks is an in-memory UserLinks: links maps a path to its target.
type fakeLinks struct {
	links    map[string]string
	symlinks int
}

func (f *fakeLinks) Lstat(p string) (fs.FileMode, error) {
	if _, ok := f.links[p]; ok {
		return fs.ModeSymlink, nil
	}
	return 0, fs.ErrNotExist
}

func (f *fakeLinks) Readlink(p string) (string, error) {
	t, ok := f.links[p]
	if !ok {
		return "", fs.ErrNotExist
	}
	return t, nil
}

func (f *fakeLinks) Symlink(target, p string) error {
	f.symlinks++
	f.links[p] = target
	return nil
}

// reviewerUseCase is the init use case with the catalog, the environment and the links of one test.
func reviewerUseCase(files []File, links *fakeLinks) *UseCase {
	env := map[string]string{"HOME": linkHome}
	return NewUseCase(newStore(map[string]string{}), files, Settings{
		ProjectDir:  root,
		ReviewerDir: linkDir,
		Getenv:      func(k string) string { return env[k] },
		Links:       links,
	})
}

func claudeCatalog() []File {
	return []File{runtimeFile("claude", "${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills/gabo-reviewer")}
}

// S23 c: the user-level reviewer link of an engine that declares one is written when missing.
func TestReviewerLinkIsWrittenWhenMissing(t *testing.T) {
	t.Parallel()
	links := &fakeLinks{links: map[string]string{}}
	lines, _ := reviewerUseCase(claudeCatalog(), links).reviewerLinkStep([]string{"claude"})
	if got := links.links[claudeLnk]; got != linkDir {
		t.Fatalf("link %s -> %q, want %s; lines %v", claudeLnk, got, linkDir, lines)
	}
	if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, claudeLnk) }) {
		t.Fatalf("lines = %v, want the written link", lines)
	}
}

// S23 c: an entry with another target is left unchanged and reported.
func TestReviewerLinkWithAnotherTargetIsLeftAndReported(t *testing.T) {
	t.Parallel()
	links := &fakeLinks{links: map[string]string{claudeLnk: "/elsewhere"}}
	lines, _ := reviewerUseCase(claudeCatalog(), links).reviewerLinkStep([]string{"claude"})
	if got := links.links[claudeLnk]; got != "/elsewhere" || links.symlinks != 0 {
		t.Fatalf("foreign link changed: %q (symlinks %d)", got, links.symlinks)
	}
	want := "! reviewer link " + claudeLnk + " points to /elsewhere, not " + linkDir + "; left unchanged"
	if !slices.Contains(lines, want) {
		t.Fatalf("lines = %v, want %q", lines, want)
	}
}

// A second run of the step changes no link and prints nothing.
func TestReviewerLinkSecondRunChangesNothing(t *testing.T) {
	t.Parallel()
	links := &fakeLinks{links: map[string]string{}}
	u := reviewerUseCase(claudeCatalog(), links)
	u.reviewerLinkStep([]string{"claude"})
	before := links.symlinks
	if lines, _ := u.reviewerLinkStep([]string{"claude"}); len(lines) != 0 || links.symlinks != before {
		t.Fatalf("second run: lines %v, symlinks %d -> %d", lines, before, links.symlinks)
	}
}

// S23 c: OpenCode declares no reviewer link, so none is written for it.
func TestOpencodeGetsNoReviewerLink(t *testing.T) {
	t.Parallel()
	links := &fakeLinks{links: map[string]string{}}
	files := []File{{Path: "gabo-runtime-opencode/SKILL.md", Data: []byte("---\nname: gabo-runtime-opencode\nmetadata:\n  skill_dir: .agents/skills\n---\nbody\n")}}
	if lines, _ := reviewerUseCase(files, links).reviewerLinkStep([]string{"opencode"}); len(lines) != 0 || links.symlinks != 0 {
		t.Fatalf("opencode: lines %v, symlinks %d; want none", lines, links.symlinks)
	}
}

const piLinkDir = "/home/u/.pi/agent/skills/gabo-reviewer"

// piUseCase has no catalog metadata for Pi: its link comes from the P3 path (intent 0047 S23 c).
func piUseCase(env map[string]string, links *fakeLinks) *UseCase {
	return NewUseCase(newStore(map[string]string{}), nil, Settings{
		ProjectDir:  root,
		ReviewerDir: linkDir,
		Getenv:      func(k string) string { return env[k] },
		Links:       links,
	})
}

// The Pi link follows the active agent home: GENTLE_PI_AGENT_HOME, then
// PI_CODING_AGENT_DIR, then ~/.pi/agent (intent 0047 P3).
func TestPiReviewerLinkFollowsTheActiveHome(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"plain pi", map[string]string{"HOME": linkHome}, piLinkDir},
		{"PI_CODING_AGENT_DIR", map[string]string{"HOME": linkHome, "PI_CODING_AGENT_DIR": "/pia"}, "/pia/skills/gabo-reviewer"},
		{"GENTLE_PI_AGENT_HOME wins", map[string]string{"HOME": linkHome, "PI_CODING_AGENT_DIR": "/pia", "GENTLE_PI_AGENT_HOME": "/gh"}, "/gh/skills/gabo-reviewer"},
	}
	for _, tc := range cases {
		links := &fakeLinks{links: map[string]string{}}
		lines, failed := piUseCase(tc.env, links).reviewerLinkStep([]string{"pi"})
		if failed || links.links[tc.want] != linkDir {
			t.Fatalf("%s: links %v, lines %v, failed %v; want %s -> %s", tc.name, links.links, lines, failed, tc.want, linkDir)
		}
	}
}

// A Pi entry with another target is left untouched and reported.
func TestPiForeignReviewerLinkIsLeft(t *testing.T) {
	t.Parallel()
	links := &fakeLinks{links: map[string]string{piLinkDir: "/elsewhere"}}
	lines, _ := piUseCase(map[string]string{"HOME": linkHome}, links).reviewerLinkStep([]string{"pi"})
	if links.links[piLinkDir] != "/elsewhere" || links.symlinks != 0 {
		t.Fatalf("foreign Pi link changed: %v", links.links)
	}
	want := "! reviewer link " + piLinkDir + " points to /elsewhere, not " + linkDir + "; left unchanged"
	if !slices.Contains(lines, want) {
		t.Fatalf("lines = %v, want %q", lines, want)
	}
}

// The P3 paths nest a default inside a default: the inner brace closes the inner one only.
func TestExpandEnvNestedDefaults(t *testing.T) {
	t.Parallel()
	env := map[string]string{"HOME": "/h"}
	got, ok := expandEnv("${GENTLE_PI_AGENT_HOME:-${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}}/skills", func(k string) string { return env[k] })
	if !ok || got != "/h/.pi/agent/skills" {
		t.Fatalf("expandEnv = %q, %v; want /h/.pi/agent/skills", got, ok)
	}
}
