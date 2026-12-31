package outcome

import (
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/checkrecord"
)

const (
	headCommit = "1111111111111111111111111111111111111111"
	headTree   = "2222222222222222222222222222222222222222"
	mergeTree  = "3333333333333333333333333333333333333333"
)

var reuseNow = time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

// fakeProofs keeps the records in memory. Lookup returns a record of any exit code,
// so the reuse rule itself must refuse a failure.
type fakeProofs struct{ recs []checkrecord.Record }

func (f *fakeProofs) Lookup(id checkrecord.Identity) (checkrecord.Record, bool) {
	for _, r := range f.recs {
		if r.Identity.Key() == id.Key() {
			return r, true
		}
	}
	return checkrecord.Record{}, false
}

func (f *fakeProofs) Put(r checkrecord.Record) error {
	f.recs = append(f.recs, r)
	return nil
}

func cleanSource() Source {
	return Source{Commit: headCommit, Tree: headTree, Clean: true, Version: "1.2.3", Machine: "box-1"}
}

func reuserOn(p Proofs, s Source) Reuser {
	return Reuser{Proofs: p, Source: s, Now: func() time.Time { return reuseNow }}
}

var docsEntry = Entry{Command: "sh tools/docs.sh"}

// recordPass records a passing run of docsEntry on source s, as the coder's final report does.
func recordPass(t *testing.T, p *fakeProofs, s Source) {
	t.Helper()
	ch := Check{Command: docsEntry.Command, Exit: 0, Output: "docs ok\n"}
	if err := reuserOn(p, s).Record(docsEntry, nil, ch, 3); err != nil {
		t.Fatal(err)
	}
}

// S14: a passed check of the same identity is reused, with its exit, its output and its origin.
func TestCheckRunReuseGivesThePassedRunWithItsOrigin(t *testing.T) {
	p := &fakeProofs{}
	recordPass(t, p, cleanSource())
	ch, ok := reuserOn(p, cleanSource()).Lookup(docsEntry, nil)
	if !ok {
		t.Fatal("the passed check was not reused")
	}
	if ch.Exit != 0 || ch.Output != "docs ok\n" || ch.Command != "sh tools/docs.sh" {
		t.Errorf("reused check = %+v, want the kept exit and output", ch)
	}
	want := Reuse{By: "coder", Commit: headCommit, At: "2026-12-31T10:00:00Z"}
	if ch.Reused == nil || *ch.Reused != want {
		t.Errorf("reused = %+v, want %+v", ch.Reused, want)
	}
}

// S14: an uncommitted change, another command, another gabo version, a merge with other
// content and another set of check_env names each run the check again.
func TestCheckRunReuseRunsAgainWhenTheIdentityDiffers(t *testing.T) {
	cases := []struct {
		name  string
		entry Entry
		src   func(Source) Source
	}{
		{"uncommitted change", docsEntry, func(s Source) Source { s.Clean = false; return s }},
		{"another command", Entry{Command: "sh tools/code.sh"}, func(s Source) Source { return s }},
		{"another gabo version", docsEntry, func(s Source) Source { s.Version = "9.9.9"; return s }},
		{"merge with other content", docsEntry, func(s Source) Source { s.Tree = mergeTree; return s }},
		{"another check_env set", docsEntry, func(s Source) Source { s.Env = []string{"CHECK_TEST_TOKEN"}; return s }},
		{"no gabo version", docsEntry, func(s Source) Source { s.Version = ""; return s }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProofs{}
			recordPass(t, p, cleanSource())
			if _, ok := reuserOn(p, tt.src(cleanSource())).Lookup(tt.entry, nil); ok {
				t.Error("the check was reused for a different identity")
			}
		})
	}
}

// S14: an earlier failure runs the check again; a failure is never reused.
func TestCheckRunReuseNeverGivesAFailure(t *testing.T) {
	p := &fakeProofs{}
	ch := Check{Command: docsEntry.Command, Exit: 1, Output: "broke\n"}
	if err := reuserOn(p, cleanSource()).Record(docsEntry, nil, ch, 3); err != nil {
		t.Fatal(err)
	}
	if _, ok := reuserOn(p, cleanSource()).Lookup(docsEntry, nil); ok {
		t.Error("a failed check was reused")
	}
}

// S14: a script check is keyed by the content of its base copy.
func TestCheckRunReuseKeysAScriptByItsContent(t *testing.T) {
	p := &fakeProofs{}
	e := Entry{Command: "script check-links", Script: true}
	r := reuserOn(p, cleanSource())
	if err := r.Record(e, []byte("v1"), Check{Command: e.Command, Exit: 0, Output: "ok\n"}, 1); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Lookup(e, []byte("v2")); ok {
		t.Error("a changed script was reused")
	}
	if _, ok := r.Lookup(e, []byte("v1")); !ok {
		t.Error("the same script was not reused")
	}
}

// A check that timed out is not a result, and an uncommitted state is never kept.
func TestRecordKeepsOnlyRunsOfACleanCommit(t *testing.T) {
	p := &fakeProofs{}
	timedOut := Check{Command: docsEntry.Command, Exit: -1, Output: "timed out after 1s"}
	if err := reuserOn(p, cleanSource()).Record(docsEntry, nil, timedOut, 1); err != nil {
		t.Fatal(err)
	}
	dirty := cleanSource()
	dirty.Clean = false
	if err := reuserOn(p, dirty).Record(docsEntry, nil, Check{Exit: 0, Output: "ok"}, 1); err != nil {
		t.Fatal(err)
	}
	if len(p.recs) != 0 {
		t.Errorf("kept %d records, want none", len(p.recs))
	}
}

// The record is written by the coder, on the commit, with the values of check_env removed.
func TestRecordIsByTheCoderAndRedactsSecrets(t *testing.T) {
	p := &fakeProofs{}
	s := cleanSource()
	s.Secrets = []string{"s3cret"}
	ch := Check{Command: docsEntry.Command, Exit: 0, Output: "token s3cret\n"}
	if err := reuserOn(p, s).Record(docsEntry, nil, ch, 2); err != nil {
		t.Fatal(err)
	}
	if len(p.recs) != 1 {
		t.Fatalf("kept %d records, want 1", len(p.recs))
	}
	r := p.recs[0]
	if r.By != "coder" || r.Commit != headCommit || r.Seconds != 2 {
		t.Errorf("record = by %q commit %q seconds %d", r.By, r.Commit, r.Seconds)
	}
	if r.Output != "token [redacted]\n" {
		t.Errorf("kept output = %q, want the secret removed", r.Output)
	}
	if got := reuserOn(p, s).Redacted(ch); got.Output != "token [redacted]\n" {
		t.Errorf("Redacted output = %q", got.Output)
	}
}

// S14 and the schema: reused is optional and well formed; an outcome without it still validates.
func TestSchemaAcceptsAReusedCheckAndAnOldOneStillValidates(t *testing.T) {
	m := loadValid(t)
	m["checks"] = []any{map[string]any{"command": "sh tools/docs.sh", "exit": 0, "output": "docs ok\n"}}
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("an outcome without reused rejected: %v", err)
	}
	check := m["checks"].([]any)[0].(map[string]any)
	check["reused"] = map[string]any{"by": "reviewer", "commit": headCommit, "at": "2026-12-31T10:00:00Z"}
	if err := Validate(encode(t, m)); err != nil {
		t.Fatalf("a reused check rejected: %v", err)
	}
	check["reused"] = map[string]any{"by": "someone", "commit": "short", "at": "yesterday"}
	if err := Validate(encode(t, m)); err == nil {
		t.Error("a malformed reused check accepted")
	}
}
