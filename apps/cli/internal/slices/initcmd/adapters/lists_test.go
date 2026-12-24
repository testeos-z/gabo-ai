package adapters_test

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/stage/stagetest"
)

// lists splits the output of a run into its three lists, without indentation.
func lists(t *testing.T, out string) map[string][]string {
	t.Helper()
	got, title := map[string][]string{}, ""
	for _, l := range strings.Split(out, "\n") {
		if item, ok := strings.CutPrefix(l, "  "); ok && title != "" {
			got[title] = append(got[title], item)
			continue
		}
		title = ""
		for _, name := range []string{"regenerates", "keeps", "needs your decision"} {
			if strings.HasPrefix(l, name+" (") {
				title = name
			}
			if strings.HasPrefix(l, name) {
				got[name] = []string{}
			}
		}
	}
	if len(got) != 3 {
		t.Fatalf("the output holds %d lists:\n%s", len(got), out)
	}
	return got
}

func write(t *testing.T, dir, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(name)), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// mixed is a project with an outdated, an edited and a pre-lock agent file.
func mixed(t *testing.T) string {
	t.Helper()
	dir := project(t)
	if _, err := run(t, dir, stagetest.Open(t, dir)); !finished(err) {
		t.Fatal(err)
	}
	write(t, dir, ".codex/agents/gabo-pm.toml", "edited by hand\n")
	// A file with a stamp and no lock row is from before the lock.
	lock := filepath.Join(dir, ".gabo", "agents.lock")
	b, err := os.ReadFile(lock)
	if err != nil {
		t.Fatal(err)
	}
	rows := slices.DeleteFunc(strings.SplitAfter(string(b), "\n"), func(l string) bool { return strings.Contains(l, prelock) })
	write(t, dir, ".gabo/agents.lock", strings.Join(rows, ""))
	write(t, dir, prelock, "---\nname: gabo-pm\n---\n<!-- gabo-version: 1.0.0 -->\nold\n")
	write(t, dir, ".gabo/skills/gabo-pm/SKILL.md", "an older skill\n")
	write(t, dir, ".gabo/VERSION", "1.9.0\n")
	return dir
}

// Intent 0047 S29: each file is in its own list, --dry-run changes nothing,
// and the lists are what the run then does.
func TestDryRunListsAreWhatTheRunDoes(t *testing.T) {
	t.Parallel()
	dir := mixed(t)
	before := stagetest.Snapshot(t, dir)
	disk := stagetest.Open(t, dir)
	out, err := start(t, dir, disk, options{dryRun: true})
	if err != nil {
		t.Fatalf("dry run: %v\n%s", err, out)
	}
	if disk.Writes != 0 || !maps.Equal(before, stagetest.Snapshot(t, dir)) {
		t.Fatalf("the dry run wrote (%d writes)", disk.Writes)
	}
	got := lists(t, out)
	if !strings.HasSuffix(out, "dry run: no file changed") {
		t.Errorf("last line of:\n%s", out)
	}
	for list, want := range map[string]string{
		"regenerates":         "replace .gabo/skills/gabo-pm/SKILL.md",
		"keeps":               ".codex/agents/gabo-pm.toml: edited since the last build; left unchanged",
		"needs your decision": prelock + ": built before agents.lock; left unchanged, run gabo init --replace-prelock to replace it",
	} {
		if !slices.Contains(got[list], want) {
			t.Errorf("%s does not hold %q: %q", list, want, got[list])
		}
	}

	if out, err = start(t, dir, stagetest.Open(t, dir), options{}); !errors.Is(err, initcmd.ErrEngineFailures) {
		t.Fatalf("the run with a kept file: %v\n%s", err, out)
	}
	after := stagetest.Snapshot(t, dir)
	var did []string
	for _, name := range slices.Sorted(maps.Keys(before)) {
		if _, ok := after[name]; !ok && before[name] != "dir" {
			did = append(did, "remove "+name)
		}
	}
	for name, data := range after {
		if old, ok := before[name]; data != "dir" && (!ok || old != data) {
			verb := "create "
			if ok {
				verb = "replace "
			}
			did = append(did, verb+name)
		}
	}
	slices.Sort(did)
	slices.Sort(got["regenerates"])
	if !slices.Equal(did, got["regenerates"]) {
		t.Errorf("the run did %q\nthe list said %q", did, got["regenerates"])
	}
}

// The lists come before the first write, also the one of the user-level reviewer.
func TestListsAreShownBeforeTheFirstWrite(t *testing.T) {
	t.Parallel()
	dir := mixed(t)
	disk := stagetest.Open(t, dir)
	shown := 0
	out, _ := start(t, dir, disk, options{show: func(home string) {
		shown++
		if left, _ := os.ReadDir(home); disk.Writes != 0 || len(left) != 0 {
			t.Errorf("%d project writes and %d user files before the lists", disk.Writes, len(left))
		}
	}})
	if shown != 1 {
		t.Fatalf("the lists were shown %d times:\n%s", shown, out)
	}
	if got := lists(t, out); !slices.Contains(got["regenerates"], "replace .gabo/VERSION") {
		t.Errorf("regenerates = %q", got["regenerates"])
	}
}

// Intent 0047 S29: an announced key that is absent prints its proposed value,
// and gabo.yaml never changes.
func TestAnnouncedKeyPrintsWhileItIsAbsent(t *testing.T) {
	t.Parallel()
	dir := project(t)
	const want = "gabo.yaml review.profiles is not set. Proposed: "
	has := func(out string) bool {
		return slices.ContainsFunc(lists(t, out)["needs your decision"], func(l string) bool {
			return strings.HasPrefix(l, want) && strings.Contains(l, "gabo-setup")
		})
	}
	out, err := run(t, dir, stagetest.Open(t, dir))
	if !finished(err) || !has(out) {
		t.Fatalf("err = %v, output:\n%s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "gabo.yaml")); string(b) != config {
		t.Errorf("gabo.yaml changed:\n%s", b)
	}
	write(t, dir, "gabo.yaml", strings.Replace(config, "review:\n", "review:\n  profiles: [{name: docs, paths: [\"**/*.md\"], rubric: docs, checks: []}]\n", 1))
	if out, _ := run(t, dir, stagetest.Open(t, dir)); has(out) {
		t.Errorf("a key that is set is still announced:\n%s", out)
	}
}

func TestASecondRunListsNothing(t *testing.T) {
	t.Parallel()
	dir := project(t)
	for range 2 {
		out, err := run(t, dir, stagetest.Open(t, dir))
		if !finished(err) {
			t.Fatal(err)
		}
		if got := lists(t, out); strings.Contains(out, "nothing changed") && len(got["regenerates"]) != 0 {
			t.Errorf("a current project regenerates %q", got["regenerates"])
		}
	}
}
