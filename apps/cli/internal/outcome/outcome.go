// Package outcome validates the JSON object a worker returns as its outcome
// (intent 0040 S7, S19, D6). The schema under schemas/ is the one source; this
// package embeds a byte-identical copy so validation works offline, and a test
// fails when the copy drifts.
//
//go:generate cp ../../../../schemas/worker-outcome.schema.json schema/
package outcome

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schema/worker-outcome.schema.json
var schemaFS embed.FS

// schemaID is the $id the schema file declares.
const schemaID = "https://raw.githubusercontent.com/testeos-z/gabo-ai/main/schemas/worker-outcome.schema.json"

var compiled = sync.OnceValues(compileSchema)

func compileSchema() (*jsonschema.Schema, error) {
	b, err := schemaFS.ReadFile("schema/worker-outcome.schema.json")
	if err != nil {
		return nil, err
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(schemaID, doc); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	sch, err := c.Compile(schemaID)
	if err != nil {
		return nil, fmt.Errorf("compile schema: %w", err)
	}
	return sch, nil
}

// Validate checks one worker outcome object given as TOON (0041/S1). A failure lists
// one "<field path>: <reason>" line per failing value; a missing field is named in
// its reason. A value that is not TOON is rejected with the line of its syntax error.
func Validate(b []byte) error {
	lines, err := failures(b)
	if err != nil {
		return err
	}
	return joined(lines)
}

// ValidateSpecs is Validate plus one spec entry for each id in ids (the S# a
// task links): a missing one fails as "spec: <id> entry missing".
func ValidateSpecs(b []byte, ids []string) error {
	lines, err := failures(b)
	if err != nil {
		return err
	}
	m, err := DecodeTOON(b)
	if err != nil {
		return nil // already reported by failures
	}
	// A spec of the wrong shape is already a schema failure above; no entry is
	// judged missing from a spec that is not a list.
	if spec, ok := m["spec"].([]any); ok {
		for _, id := range ids {
			if !hasSpecEntry(spec, id) {
				lines = append(lines, "spec: "+id+" entry missing")
			}
		}
	}
	slices.Sort(lines)
	return joined(slices.Compact(lines))
}

// hasSpecEntry reports whether one spec entry of a decoded outcome has the id.
func hasSpecEntry(spec []any, id string) bool {
	for _, e := range spec {
		if entry, ok := e.(map[string]any); ok && entry["id"] == id {
			return true
		}
	}
	return false
}

func joined(lines []string) error {
	if len(lines) == 0 {
		return nil
	}
	return errors.New("invalid worker outcome:\n  " + strings.Join(lines, "\n  "))
}

// failures lists one "<field path>: <reason>" line per failing value; an
// error means the schema or the TOON could not be read at all. The schema applies
// to the decoded data, as JSON (0041/S2).
func failures(b []byte) ([]string, error) {
	sch, err := compiled()
	if err != nil {
		return nil, err
	}
	m, err := DecodeTOON(b)
	if err != nil {
		return nil, err
	}
	j, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(j))
	if err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}
	err = sch.Validate(inst)
	if err == nil {
		return nil, nil
	}
	var verr *jsonschema.ValidationError
	if !errors.As(err, &verr) {
		return nil, err
	}
	return leafErrors(verr), nil
}

// leafErrors flattens a validation error into one line per failing value,
// sorted and without duplicates. Combinators only repeat their causes, so
// the leaves of the error tree are kept.
func leafErrors(verr *jsonschema.ValidationError) []string {
	var lines []string
	var walk func(e *jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) == 0 {
			path := "(outcome)"
			if len(e.InstanceLocation) > 0 {
				path = strings.Join(e.InstanceLocation, "/")
			}
			lines = append(lines, path+": "+e.ErrorKind.LocalizedString(englishPrinter))
		}
		for _, c := range e.Causes {
			walk(c)
		}
	}
	walk(verr)
	slices.Sort(lines)
	return slices.Compact(lines)
}
