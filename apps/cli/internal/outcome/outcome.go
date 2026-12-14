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

// Validate checks one worker outcome object given as JSON. A failure lists one
// "<field path>: <reason>" line per failing value; a missing field is named in
// its reason. A value that is not JSON is rejected without a field path.
func Validate(b []byte) error {
	sch, err := compiled()
	if err != nil {
		return err
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("decode json: %w", err)
	}
	err = sch.Validate(inst)
	if err == nil {
		return nil
	}
	var verr *jsonschema.ValidationError
	if !errors.As(err, &verr) {
		return err
	}
	return leafErrors(verr)
}

// leafErrors flattens a validation error into one line per failing value,
// sorted and without duplicates. Combinators only repeat their causes, so
// the leaves of the error tree are kept.
func leafErrors(verr *jsonschema.ValidationError) error {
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
	lines = slices.Compact(lines)
	return errors.New("invalid worker outcome:\n  " + strings.Join(lines, "\n  "))
}
