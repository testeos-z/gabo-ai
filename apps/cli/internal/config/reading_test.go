package config

import (
	"slices"
	"strings"
	"testing"
)

// S16 (intent 0049): reading.languages and reading.place are class C personal
// keys, read from the user layers only, with no default value.
func TestReadingKeysAreClassC(t *testing.T) {
	t.Parallel()
	for _, k := range []string{"reading.languages", "reading.place"} {
		if c, ok := ClassOf(k); !ok || c != ClassPersonal {
			t.Errorf("ClassOf(%q) = %q, %v; want class C", k, c, ok)
		}
		if !slices.Contains(PersonalKeys, k) {
			t.Errorf("PersonalKeys does not list %q", k)
		}
	}
}

func TestReadingResolvesFromUserLayersOnly(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{
		userFile:    "reading:\n  languages: [es, fr]\n  place: browser\n",
		projectFile: with("reading:\n  languages: [en]\n  place: chat\n"),
	}, twoLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	got := settingsByKey(t, res)
	eq(t, "reading.languages", got["reading.languages"].Value, "es,fr")
	eq(t, "reading.place", got["reading.place"].Value, "browser")
	eq(t, "reading.languages source", got["reading.languages"].Source, SourceUser)
	if len(res.Warnings) != 2 {
		t.Fatalf("warnings = %q, want one per ignored project key", res.Warnings)
	}
	for _, key := range []string{"reading.languages", "reading.place"} {
		found := false
		for _, w := range res.Warnings {
			if strings.Contains(w, key) && strings.Contains(w, projectFile) {
				found = true
			}
		}
		if !found {
			t.Errorf("warnings = %q, want one naming %s and the project file", res.Warnings, key)
		}
	}
}

func TestReadingWithoutValuesIsUnset(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{projectFile: minimal}, twoLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	got := settingsByKey(t, res)
	eq(t, "reading.languages", got["reading.languages"].Value, "")
	eq(t, "reading.place", got["reading.place"].Value, "")
	eq(t, "reading.place source", got["reading.place"].Source, SourceDefault)
}

func TestReadingRejectsBadValuesNamingTheKey(t *testing.T) {
	t.Parallel()
	for doc, field := range map[string]string{
		"reading:\n  languages: [spanish!]\n": "reading.languages",
		"reading:\n  place: Bad Place\n":      "reading.place",
	} {
		_, err := LoadLayers(files{userFile: doc, projectFile: minimal}, twoLayers())
		if err == nil || !strings.Contains(err.Error(), field) {
			t.Errorf("%q: error = %v, want it to name %s", doc, err, field)
		}
	}
	for _, ok := range []string{"browser", "link", "chat", "gabo-contract-open-page"} {
		if _, err := LoadLayers(files{userFile: "reading:\n  place: " + ok + "\n", projectFile: minimal}, twoLayers()); err != nil {
			t.Errorf("place %s: error = %v", ok, err)
		}
	}
}
