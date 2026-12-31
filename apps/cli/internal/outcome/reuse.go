package outcome

import (
	"regexp"
	"strings"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/checkrecord"
)

// Proofs is the record of the checks gabo ran (intent 0049 S14, D6): checkrecord.Store in the
// composition root, and an in-memory fake in the tests.
type Proofs interface {
	Lookup(id checkrecord.Identity) (checkrecord.Record, bool)
	Put(r checkrecord.Record) error
}

// Source is the state a check result is keyed by (S14): the commit HEAD and its tree, whether
// nothing is uncommitted, the gabo version and machine, the review.check_env names that are set,
// and the values of those names, which are removed from the output kept.
type Source struct {
	Commit  string
	Tree    string
	Clean   bool
	Version string
	Machine string
	Env     []string
	Secrets []string
}

// Reuse says where a reused check result comes from: who ran it, on which commit and when
// (RFC 3339, UTC).
type Reuse struct {
	By     string `json:"by"`
	Commit string `json:"commit"`
	At     string `json:"at"`
}

// Reuser decides whether a check runs again or reuses a proven result, and keeps the results
// of the checks the final report runs. A nil Proofs reuses nothing and keeps nothing.
type Reuser struct {
	Proofs Proofs
	Source Source
	Now    func() time.Time // nil means time.Now
}

// Same reports whether two readings name the same commit and tree, and whether both are clean:
// nothing a check could key a result on changed between them.
func (s Source) Same(o Source) bool {
	return s.Commit == o.Commit && s.Tree == o.Tree && s.Clean == o.Clean
}

var fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Identity is what must be the same for a result to be reused. ok is false when this source
// keys no result: an uncommitted change, an unreadable commit or tree, no gabo version, or a
// script check without its content.
func (r Reuser) Identity(e Entry, script []byte) (checkrecord.Identity, bool) {
	s := r.Source
	if !s.Clean || !fullSHA.MatchString(s.Commit) || !fullSHA.MatchString(s.Tree) || s.Version == "" {
		return checkrecord.Identity{}, false
	}
	id := checkrecord.Identity{
		Tree:        s.Tree,
		Command:     strings.Join(strings.Fields(e.Command), " "),
		Machine:     s.Machine,
		GaboVersion: s.Version,
		Env:         s.Env,
	}
	if e.Script {
		if len(script) == 0 {
			return checkrecord.Identity{}, false
		}
		id.ScriptHash = checkrecord.ContentHash(script)
	}
	return id, true
}

// Lookup returns the check of this entry as reused, when a passed result of the same identity
// is less than 24 hours old. A failure is never reused.
func (r Reuser) Lookup(e Entry, script []byte) (Check, bool) {
	if r.Proofs == nil {
		return Check{}, false
	}
	id, ok := r.Identity(e, script)
	if !ok {
		return Check{}, false
	}
	rec, ok := r.Proofs.Lookup(id)
	if !ok || rec.Exit != 0 {
		return Check{}, false
	}
	return Check{
		Command: e.Command,
		Exit:    0,
		Output:  rec.Output,
		Reused:  &Reuse{By: rec.By, Commit: rec.Commit, At: rec.At.UTC().Format(time.RFC3339)},
	}, true
}

// Record keeps a check that ran on this source, by the coder, with the values of check_env
// removed from its output. A check that did not finish (exit -1) and a source that keys no
// result keep nothing.
func (r Reuser) Record(e Entry, script []byte, ch Check, seconds int) error {
	if r.Proofs == nil || ch.Exit < 0 {
		return nil
	}
	id, ok := r.Identity(e, script)
	if !ok {
		return nil
	}
	return r.Proofs.Put(checkrecord.Record{
		Identity: id,
		Commit:   r.Source.Commit,
		By:       "coder",
		Exit:     ch.Exit,
		Output:   r.Redact(ch.Output),
		Seconds:  seconds,
		At:       r.now().UTC().Truncate(time.Second),
	})
}

// Redact is text with the values of the review.check_env names removed (S14). A check's output is
// redacted before it is bounded, so a value that the bound cuts is never kept half.
func (r Reuser) Redact(text string) string {
	return checkrecord.Redact(text, r.Source.Secrets)
}

func (r Reuser) now() time.Time {
	if r.Now == nil {
		return time.Now()
	}
	return r.Now()
}
