package engineconfig

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// testGuardCurrent stands for the stage-gate copy this binary renders.
const testGuardCurrent = "// current stage gate\n"

// The catalog copy must be in the list already: when it changes, the copy it
// replaces is in users' projects and must still be known as gabo's own.
func TestOpencodeGuardListHoldsTheCatalogCopy(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("../skills/gabo-runtime-opencode/plugins/gabo-stage-gate.js")
	if err != nil {
		t.Fatal(err)
	}
	if !OpencodeGuardUntouched(b, nil) {
		sum := sha256.Sum256(b)
		t.Fatalf("digest %x of the catalog copy is not in opencodeGuardFormer: add it and its testdata copy, and keep the old ones", sum)
	}
}

// formerGuardFiles are the eight copies of the stage gate gabo shipped, one per
// distinct blob in the history of the catalog copy; each is named by its digest.
func formerGuardFiles(t *testing.T) map[string][]byte {
	t.Helper()
	paths, err := filepath.Glob("testdata/opencode-guard/*.js")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 8 {
		t.Fatalf("former copies = %d, want 8", len(paths))
	}
	out := map[string][]byte{}
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		if name := strings.TrimSuffix(filepath.Base(p), ".js"); name != hex.EncodeToString(sum[:]) {
			t.Fatalf("%s holds other bytes than its name", p)
		}
		out[p] = b
	}
	return out
}

// Intent 0047 S23 d, D24: an untouched copy gives way to the plugins entry in a
// release build; the copy is removed, the entry is written in the same run.
func TestOpencodeGuardUntouchedCopyGivesWayToEntry(t *testing.T) {
	t.Parallel()
	res := opencodeRule(Input{
		Files:                map[string][]byte{OpencodeStageGate: []byte(testGuardCurrent), "opencode.json": []byte("{}\n")},
		Version:              "0.2.6",
		OpencodeGuardCurrent: []byte(testGuardCurrent),
	})
	if !slices.Equal(res.Removals, []string{OpencodeStageGate}) {
		t.Fatalf("removals = %q, want the untouched copy", res.Removals)
	}
	if _, ok := res.Writes[OpencodeStageGate]; ok {
		t.Errorf("the copy is written as well as removed")
	}
	if got := pluginsOf(t, res.Writes["opencode.json"]); !slices.Equal(got, []string{pluginEntry}) {
		t.Errorf("plugins = %q, want [%s]", got, pluginEntry)
	}
}

// A copy of any former gabo release is untouched too (D24 with the history of
// the catalog copy).
func TestOpencodeGuardFormerCopyIsUntouched(t *testing.T) {
	t.Parallel()
	for path, b := range formerGuardFiles(t) {
		res := opencodeRule(Input{
			Files:                map[string][]byte{OpencodeStageGate: b, "opencode.json": []byte("{}\n")},
			Version:              "0.2.6",
			OpencodeGuardCurrent: []byte(testGuardCurrent),
		})
		if !slices.Equal(res.Removals, []string{OpencodeStageGate}) {
			t.Errorf("%s: removals = %q, want the former copy", path, res.Removals)
		}
	}
}

// A development build has no published package: it refreshes an untouched copy
// to the current render and writes no entry.
func TestOpencodeGuardDevelopmentRefreshesUntouchedCopy(t *testing.T) {
	t.Parallel()
	for path, b := range formerGuardFiles(t) {
		res := opencodeRule(Input{
			Files:                map[string][]byte{OpencodeStageGate: b, "opencode.json": []byte("{}\n")},
			Version:              "dev",
			OpencodeGuardCurrent: []byte(testGuardCurrent),
		})
		if got := string(res.Writes[OpencodeStageGate]); got != testGuardCurrent {
			t.Errorf("%s: copy after a development build = %q, want the current render", path, got)
		}
		if len(res.Removals) != 0 {
			t.Errorf("%s: removals = %q, want none", path, res.Removals)
		}
		if b, ok := res.Writes["opencode.json"]; ok {
			if got := pluginsOf(t, b); len(got) != 0 {
				t.Errorf("%s: plugins = %q, want none", path, got)
			}
		}
	}
}

// An edited copy is not gabo's to remove: it is kept, its step stays, and the
// plugins entry is not written, so OpenCode never loads two guards.
func TestOpencodeGuardEditedCopyKeepsAndBlocksEntry(t *testing.T) {
	t.Parallel()
	res := opencodeRule(Input{
		Files:                map[string][]byte{OpencodeStageGate: []byte("edited by hand\n"), "opencode.json": []byte("{}\n")},
		Version:              "0.2.6",
		OpencodeGuardCurrent: []byte(testGuardCurrent),
	})
	if len(res.Removals) != 0 {
		t.Errorf("removals = %q, want none for an edited copy", res.Removals)
	}
	if _, ok := res.Writes[OpencodeStageGate]; ok {
		t.Errorf("an edited copy was rewritten")
	}
	if b, ok := res.Writes["opencode.json"]; ok {
		if got := pluginsOf(t, b); len(got) != 0 {
			t.Errorf("plugins = %q, want none while the edited copy is in place", got)
		}
	}
	if !slices.ContainsFunc(res.Section.Steps, func(s string) bool { return strings.Contains(s, "delete "+OpencodeStageGate) }) {
		t.Errorf("steps = %q, want the delete step", res.Section.Steps)
	}
}

// D24: with an untouched copy and a gabo entry already in the config, the copy
// is removed and the entry stays once, in a release and in a development build.
func TestOpencodeGuardNeverTwoGuards(t *testing.T) {
	t.Parallel()
	for _, version := range []string{"0.2.6", "dev"} {
		res := opencodeRule(Input{
			Files: map[string][]byte{
				OpencodeStageGate: []byte(testGuardCurrent),
				"opencode.json":   []byte(`{"plugins": ["` + pluginEntry + `"]}`),
			},
			Version:              version,
			OpencodeGuardCurrent: []byte(testGuardCurrent),
		})
		if !slices.Equal(res.Removals, []string{OpencodeStageGate}) {
			t.Errorf("version %s: removals = %q, want the untouched copy", version, res.Removals)
		}
		if b, ok := res.Writes["opencode.json"]; ok {
			if got := pluginsOf(t, b); !slices.Equal(got, []string{pluginEntry}) {
				t.Errorf("version %s: plugins = %q, want the one entry", version, got)
			}
		}
	}
}

// Intent 0047 S23: an entry gabo did not make is left unchanged and reported as
// a plain line; S23 names no failure for it, so the run does not fail.
func TestOpencodePluginForeignEntryIsReportedAndLeft(t *testing.T) {
	t.Parallel()
	src := `{"plugins": ["other-plugin@1.0.0", "@gabo-ai/opencode@0.2.5"]}`
	const line = `left plugins entry "other-plugin@1.0.0" in opencode.json: not made by gabo; left unchanged`
	for _, version := range []string{"0.2.6", "dev"} {
		res := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte(src)}, Version: version})
		if !slices.Contains(res.Section.Lines, line) {
			t.Errorf("version %s: lines = %q, want %q", version, res.Section.Lines, line)
		}
		if (Report{Sections: []Section{res.Section}}).Failed() {
			t.Errorf("version %s: the foreign entry fails the run", version)
		}
		if b, ok := res.Writes["opencode.json"]; ok {
			if got := pluginsOf(t, b); !slices.Contains(got, "other-plugin@1.0.0") {
				t.Errorf("version %s: plugins = %q, the foreign entry was removed", version, got)
			}
		}
	}
}

// Security: a foreign plugins entry is reported by name only. A value that is
// not a plain package name (an object, a tuple, a URL with credentials or a
// query token) prints as a redacted placeholder, and no secret reaches a line.
func TestOpencodePluginForeignEntryRedactsSecrets(t *testing.T) {
	t.Parallel()
	const (
		objSecret   = "SECRETOBJ123"
		tupleSecret = "SECRETTUP456"
		urlSecret   = "SECRETURL789"
		querySecret = "SECRETQRY000"
	)
	src := `{"plugins": [` +
		`{"name": "obj-plugin", "options": {"token": "` + objSecret + `"}}, ` +
		`["tuple-plugin", {"apiKey": "` + tupleSecret + `"}], ` +
		`"https://user:` + urlSecret + `@example.com/p.js", ` +
		`"https://example.com/p.js?token=` + querySecret + `"` +
		`]}`
	res := opencodeRule(Input{Files: map[string][]byte{"opencode.json": []byte(src)}, Version: "0.2.6"})
	for _, l := range res.Section.Lines {
		for _, s := range []string{objSecret, tupleSecret, urlSecret, querySecret} {
			if strings.Contains(l, s) {
				t.Errorf("line %q carries the secret %s", l, s)
			}
		}
	}
	const object = `left plugins entry "<redacted object entry>" in opencode.json: not made by gabo; left unchanged`
	if !slices.Contains(res.Section.Lines, object) {
		t.Errorf("lines = %q, want the redacted object line %q", res.Section.Lines, object)
	}
	if b, ok := res.Writes["opencode.json"]; ok {
		for _, s := range []string{objSecret, tupleSecret, urlSecret, querySecret} {
			if !strings.Contains(string(b), s) {
				t.Errorf("the entry holding %s was removed from the config", s)
			}
		}
	}
}
