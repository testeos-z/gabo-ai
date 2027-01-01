package config

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// optionalKeys are the project keys added after 0.30.0 that nobody has to set
// or is advised to set, so gabo init announces nothing for them.
// The reading keys (intent 0049 S16) are personal: they live in the user file,
// the assistant asks for them, and gabo init never announces them for gabo.yaml.
var optionalKeys = []string{"reading.languages", "reading.place", "review.product_qa.paths", "review.product_qa.exclude", "review.product_qa.build", "review.product_qa.program"}

// Intent 0047 S29: a new required or recommended key ships with an announcement.
// testdata/project-keys-0.30.0.txt holds the keys of the release before the
// rule, and never grows.
func TestEveryNewProjectKeyIsAnnouncedOrOptional(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/project-keys-0.30.0.txt")
	if err != nil {
		t.Fatal(err)
	}
	keys := schemaKeyPaths(t)
	for _, k := range unannounced(keys, strings.Fields(string(b))) {
		t.Errorf("%s is new in the project schema: add it to announcements (announcements.go) when a project must or should set it, else to optionalKeys here", k)
	}
	for _, a := range Announcements() {
		if !slices.Contains(keys, a.Key) {
			t.Errorf("%s is announced and is no key of the schema", a.Key)
		}
	}
}

func unannounced(keys, old []string) []string {
	var out []string
	for _, k := range keys {
		announced := slices.ContainsFunc(announcements, func(a Announcement) bool { return a.Key == k })
		if !announced && !slices.Contains(old, k) && !slices.Contains(optionalKeys, k) {
			out = append(out, k)
		}
	}
	return out
}

func TestANewKeyWithNoAnnouncementIsFound(t *testing.T) {
	t.Parallel()
	if got := unannounced([]string{"mode", "review.new", "review.profiles"}, []string{"mode"}); !slices.Equal(got, []string{"review.new"}) {
		t.Fatalf("unannounced = %v", got)
	}
}

// Every proposed value is one the loader accepts, on one line, with a reason.
func TestAnnouncedValuesAreValid(t *testing.T) {
	t.Parallel()
	for _, a := range Announcements() {
		if a.Reason == "" || strings.Contains(a.Value+a.Reason, "\n") {
			t.Errorf("%s: value %q, reason %q", a.Key, a.Value, a.Reason)
		}
	}
	doc := strings.Replace(minimal, "review:\n", "review:\n  profiles: "+announcements[0].Value+"\n", 1)
	cfg, err := Parse([]byte(doc))
	if err != nil || len(cfg.Review.Profiles) != 1 {
		t.Fatalf("Parse = %v, %v", cfg.Review.Profiles, err)
	}
}

func TestAnnouncementsPrintWhileTheKeyIsAbsent(t *testing.T) {
	t.Parallel()
	for doc, want := range map[string]int{
		"": 1, "mode: auto\n": 1, "review:\n  checks: [x]\n": 1, "review:\n  profiles:\n": 1, "review: x\n": 1,
		"review:\n  profiles: []\n": 0, "review:\n  profiles: [{name: a}]\n": 0,
	} {
		got, err := PendingAnnouncements([]byte(doc))
		if err != nil || len(got) != want {
			t.Errorf("%q: %v, %v; want %d", doc, got, err, want)
		}
	}
	if _, err := PendingAnnouncements([]byte("a: [")); err == nil {
		t.Error("broken YAML was accepted")
	}
}
