// Package agentslock is the domain and port of .gabo/agents.lock, the one
// record of the engine files gabo renders or links (intent 0047 S12, D9).
//
// The lock is one JSON object per line, sorted by path and agent, so the same
// rows always give the same bytes and a malformed row has a line number.
package agentslock

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
)

// Path is the lock file, slash-separated and relative to the project root.
const Path = ".gabo/agents.lock"

// BodyMode says how a rendered agent file carries its canonical prompt (S3).
// It is empty for an entry with no prompt body: a subagents.json entry or an
// instruction link.
type BodyMode string

const (
	Pointer BodyMode = "pointer"
	Inline  BodyMode = "inline"
)

// Row records one file, or one agent's entry in a file several agents share.
type Row struct {
	Path        string   `json:"path"` // slash-separated, relative to the project root
	Engine      string   `json:"engine"`
	Agent       string   `json:"agent"`
	GaboVersion string   `json:"gabo_version"`
	RecipeHash  string   `json:"recipe_hash"`
	SHA256      string   `json:"sha256"` // Hash of the written bytes
	BodyMode    BodyMode `json:"body_mode,omitempty"`
}

// Store is the port that reads and replaces the lock of one project.
type Store interface {
	// Load returns the rows in lock order; an absent lock has none.
	Load() ([]Row, error)
	// Save replaces the whole lock; an invalid row leaves it unchanged.
	Save(rows []Row) error
}

// Hash returns the lower-case hex sha256 the lock records for data.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Encode returns the lock bytes of rows, whatever their order.
func Encode(rows []Row) ([]byte, error) {
	sorted := slices.Clone(rows)
	slices.SortFunc(sorted, compare)
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	for i, r := range sorted {
		if err := r.validate(); err != nil {
			return nil, fmt.Errorf("%s: row %q: %w", Path, r.Path, err)
		}
		if i > 0 && compare(sorted[i-1], r) == 0 {
			return nil, fmt.Errorf("%s: %w", Path, duplicate(r))
		}
		if err := enc.Encode(r); err != nil {
			return nil, fmt.Errorf("%s: row %q: %w", Path, r.Path, err)
		}
	}
	return out.Bytes(), nil
}

// Parse reads lock bytes. An error names the lock and the line.
func Parse(data []byte) ([]Row, error) {
	if len(data) == 0 {
		return nil, nil
	}
	type key struct{ path, agent string }
	seen := map[key]bool{}
	var rows []Row
	for i, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		r, err := parseRow(line)
		if err == nil && seen[key{r.Path, r.Agent}] {
			err = duplicate(r)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: line %d: %w", Path, i+1, err)
		}
		seen[key{r.Path, r.Agent}] = true
		rows = append(rows, r)
	}
	slices.SortFunc(rows, compare)
	return rows, nil
}

func parseRow(line string) (Row, error) {
	if strings.TrimSpace(line) == "" {
		return Row{}, errors.New("blank line")
	}
	dec := json.NewDecoder(strings.NewReader(line))
	dec.DisallowUnknownFields()
	var r Row
	if err := dec.Decode(&r); err != nil {
		return Row{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Row{}, errors.New("content after the row")
	}
	return r, r.validate()
}

// compare orders rows by path and agent, the pair that identifies a row.
func compare(a, b Row) int {
	return cmp.Or(strings.Compare(a.Path, b.Path), strings.Compare(a.Agent, b.Agent))
}

func duplicate(r Row) error {
	return fmt.Errorf("second row for path %q and agent %q", r.Path, r.Agent)
}

// validate refuses a row that lacks a field or whose path leaves the project:
// callers replace the files the lock names.
func (r Row) validate() error {
	if r.Path == "." || !fs.ValidPath(r.Path) {
		return fmt.Errorf("path %q is not a clean path inside the project", r.Path)
	}
	for _, f := range []struct{ name, value string }{
		{"engine", r.Engine}, {"agent", r.Agent}, {"gabo_version", r.GaboVersion},
	} {
		if f.value == "" {
			return fmt.Errorf("%s is empty", f.name)
		}
	}
	for _, f := range []struct{ name, value string }{
		{"recipe_hash", r.RecipeHash}, {"sha256", r.SHA256},
	} {
		if !isHash(f.value) {
			return fmt.Errorf("%s %q is not a lower-case hex sha256", f.name, f.value)
		}
	}
	if r.BodyMode != "" && r.BodyMode != Pointer && r.BodyMode != Inline {
		return fmt.Errorf("body_mode %q is not %s or %s", r.BodyMode, Pointer, Inline)
	}
	return nil
}

func isHash(s string) bool {
	return len(s) == hex.EncodedLen(sha256.Size) && strings.Trim(s, "0123456789abcdef") == ""
}
