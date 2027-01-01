// Package checkrecord keeps the record of the review checks gabo ran, in one
// file of the user outside every repository (intent 0049 S14, D6). A check is
// reused only when it passed, is less than 24 hours old and has the same
// Identity. A record that cannot be read reads as no result, and a write never
// replaces a file that cannot be read. Writers take a lock file, one at a time, so
// a write never loses another writer's entry.
package checkrecord

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// MaxAge is how long a passed check can be reused.
const MaxAge = 24 * time.Hour

const schema = 1

// lockWait is how long a write waits for another writer's lock. staleLock is the age after which
// a lock left by a writer that stopped is taken over; lockPoll is the pause between tries.
var lockWait = 10 * time.Second

const (
	lockPoll  = 5 * time.Millisecond
	staleLock = time.Minute
)

var commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Identity is what must be the same for a check result to be reused.
type Identity struct {
	// Tree is the full SHA of the tree the check ran on: the content that the
	// check sees, not the commit that holds it.
	Tree string `json:"tree"`
	// Command is the review.checks command, or "script <path> <arguments>".
	Command string `json:"command"`
	// ScriptHash is ContentHash of the script that ran; empty without a script.
	ScriptHash  string `json:"script_hash,omitempty"`
	Machine     string `json:"machine"`
	GaboVersion string `json:"gabo_version"`
	// Env names the review.check_env variables that were set.
	Env []string `json:"env,omitempty"`
}

// Key is the identity as one fixed-size string. The order of Env does not
// change it.
func (id Identity) Key() string {
	n := id
	n.Env = normalizeNames(id.Env)
	b, _ := json.Marshal(n) // plain strings and a string slice cannot fail
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Record is one check that ran: its identity, the commit it ran on, who ran
// it, and what it printed. The commit is not part of the identity.
type Record struct {
	Identity
	// Commit is the full SHA of the commit the check ran on.
	Commit string `json:"commit"`
	// By is "coder" or "reviewer".
	By      string    `json:"by"`
	Exit    int       `json:"exit"`
	Output  string    `json:"output"`
	Seconds int       `json:"seconds"`
	At      time.Time `json:"at"`
}

// SetNames keeps the names whose variable has a value, sorted, for Identity.Env.
func SetNames(names []string, getenv func(string) string) []string {
	var out []string
	for _, n := range names {
		if getenv(n) != "" {
			out = append(out, n)
		}
	}
	return normalizeNames(out)
}

// ContentHash is the hash a script contributes to the identity.
func ContentHash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Machine names this computer for the identity: its host name.
func Machine() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		return "unknown"
	}
	return h
}

func normalizeNames(names []string) []string {
	out := slices.Clone(names)
	slices.Sort(out)
	return slices.Compact(out)
}

func (r Record) validate() error {
	if !commitPattern.MatchString(r.Tree) {
		return fmt.Errorf("tree %q is not a full SHA", r.Tree)
	}
	if !commitPattern.MatchString(r.Commit) {
		return fmt.Errorf("commit %q is not a full SHA", r.Commit)
	}
	if r.Command == "" {
		return errors.New("the command is empty")
	}
	if r.By != "coder" && r.By != "reviewer" {
		return fmt.Errorf("by %q is neither coder nor reviewer", r.By)
	}
	return nil
}

// fresh reports whether a record was made within MaxAge before now.
func fresh(r Record, now time.Time) bool {
	age := now.Sub(r.At)
	return age >= 0 && age < MaxAge
}

// file is the shape of checks.json.
type file struct {
	Schema  int      `json:"schema"`
	Records []Record `json:"records"`
}

// Store is the record in one file.
type Store struct {
	Path string
	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

func (s Store) now() time.Time {
	if s.Now == nil {
		return time.Now()
	}
	return s.Now()
}

// Default returns the store at the state folder of the user, gabo/checks.json
// under XDG_STATE_HOME, or under ~/.local/state when that is not set.
func Default(getenv func(string) string) (Store, error) {
	state := getenv("XDG_STATE_HOME")
	if state == "" {
		home := getenv("HOME")
		if home == "" {
			return Store{}, errors.New("HOME is not set")
		}
		state = filepath.Join(home, ".local", "state")
	}
	if !filepath.IsAbs(state) {
		return Store{}, fmt.Errorf("%s is not an absolute path", state)
	}
	return Store{Path: filepath.Join(state, "gabo", "checks.json")}, nil
}

// Load returns every record. A missing file is an empty list; a file that
// cannot be read is an error.
func (s Store) Load() ([]Record, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s is not a record of checks: %w", s.Path, err)
	}
	if f.Schema != schema {
		return nil, fmt.Errorf("%s has schema %d; this gabo reads %d", s.Path, f.Schema, schema)
	}
	return f.Records, nil
}

// Lookup returns the passed record with the same identity when it is less
// than MaxAge old. Any read error reads as no result.
func (s Store) Lookup(id Identity) (Record, bool) {
	recs, err := s.Load()
	if err != nil {
		return Record{}, false
	}
	key, now := id.Key(), s.now()
	for _, r := range recs {
		if r.Exit == 0 && r.Identity.Key() == key && fresh(r, now) {
			return r, true
		}
	}
	return Record{}, false
}

// lock takes the lock file of the record, so one writer at a time reads, changes and
// renames it. It returns the function that releases the lock.
func (s Store) lock() (func(), error) {
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return nil, err
	}
	name := s.Path + ".lock"
	deadline := time.Now().Add(lockWait)
	for {
		f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			f.Close()
			return func() { os.Remove(name) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if st, serr := os.Stat(name); serr == nil && time.Since(st.ModTime()) > staleLock {
			if os.Remove(name) == nil {
				continue
			}
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("the record %s is locked by another writer", s.Path)
		}
		time.Sleep(lockPoll)
	}
}

// Redact replaces each value in output with [redacted]. Longer values go first, so a value
// inside a longer one is not left half shown; empty values are ignored.
func Redact(output string, values []string) string {
	vals := slices.Clone(values)
	slices.SortFunc(vals, func(a, b string) int { return len(b) - len(a) })
	for _, v := range vals {
		if v != "" {
			output = strings.ReplaceAll(output, v, "[redacted]")
		}
	}
	return output
}

// Put writes r in place of the record with the same identity, and drops the
// records older than MaxAge. A file that cannot be read is never replaced.
func (s Store) Put(r Record) error {
	if err := r.validate(); err != nil {
		return err
	}
	unlock, err := s.lock()
	if err != nil {
		return err
	}
	defer unlock()
	recs, err := s.Load()
	if err != nil {
		return err
	}
	now, key := s.now(), r.Identity.Key()
	recs = slices.DeleteFunc(recs, func(o Record) bool {
		return !fresh(o, now) || o.Identity.Key() == key
	})
	r.At = r.At.UTC().Truncate(time.Second)
	recs = append(recs, r)
	b, err := json.MarshalIndent(file{Schema: schema, Records: recs}, "", "  ")
	if err != nil {
		return err
	}
	return s.write(append(b, '\n'))
}

// write replaces the file in one rename; only the user can read it.
func (s Store) write(b []byte) error {
	folder := filepath.Dir(s.Path)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(folder, ".checks-*") // mode 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b)
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.Path)
}
