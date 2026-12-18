package catalog

import (
	"strings"
	"testing"
)

func builtIn(skill string) bool { return skill == "gabo-profile-design" }

const docWithOwner = "agents:\n" +
	"  - id: gabo-pm\n" +
	"    skills: [gabo-pm]\n" +
	"  - id: gabo-worker-design\n" +
	"    skills: [gabo-profile-design]\n" +
	"    profile: design\n" +
	"  - id: gabo-worker-illustrator\n" +
	"    skills: [gabo-profile-illustrator]\n" +
	"    profile: illustrator\n" +
	"main_session:\n" +
	"  id: gabo-main\n"

const builtInDoc = "agents:\n" +
	"  - id: gabo-pm\n" +
	"    skills: [gabo-pm]\n" +
	"  - id: gabo-worker-design\n" +
	"    skills: [gabo-profile-design]\n" +
	"    profile: design\n" +
	"main_session:\n" +
	"  id: gabo-main\n"

func TestOwnerRowsKeepsOnlyProfilesNotBuiltIn(t *testing.T) {
	t.Parallel()
	got := string(OwnerRows([]byte(docWithOwner), builtIn))
	want := "  - id: gabo-worker-illustrator\n    skills: [gabo-profile-illustrator]\n    profile: illustrator\n"
	if got != want {
		t.Fatalf("OwnerRows = %q, want %q", got, want)
	}
}

func TestWithOwnerRowsInsertsAfterLastProfileRow(t *testing.T) {
	t.Parallel()
	rows := OwnerRows([]byte(docWithOwner), builtIn)
	got := string(WithOwnerRows([]byte(builtInDoc), rows))
	want := strings.Replace(builtInDoc, "main_session:", string(rows)+"main_session:", 1)
	if got != want {
		t.Fatalf("WithOwnerRows =\n%s\nwant\n%s", got, want)
	}
}

func TestWithoutOwnerRowsUndoesWithOwnerRows(t *testing.T) {
	t.Parallel()
	merged := WithOwnerRows([]byte(builtInDoc), OwnerRows([]byte(docWithOwner), builtIn))
	if got := string(WithoutOwnerRows(merged, builtIn)); got != builtInDoc {
		t.Fatalf("WithoutOwnerRows =\n%s\nwant\n%s", got, builtInDoc)
	}
}

func TestDocWithoutOwnerRowsIsUnchanged(t *testing.T) {
	t.Parallel()
	if got := WithoutOwnerRows([]byte(builtInDoc), builtIn); string(got) != builtInDoc {
		t.Fatalf("WithoutOwnerRows changed a doc with no owner rows:\n%s", got)
	}
	if rows := OwnerRows([]byte(builtInDoc), builtIn); len(rows) != 0 {
		t.Fatalf("OwnerRows = %q, want none", rows)
	}
	if got := WithOwnerRows([]byte(builtInDoc), nil); string(got) != builtInDoc {
		t.Fatal("WithOwnerRows without rows changed the doc")
	}
}
