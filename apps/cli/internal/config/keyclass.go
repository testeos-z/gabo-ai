package config

import (
	"fmt"
	"regexp"
	"strings"
)

// MaxVersion is the newest config schema version this loader reads. A file
// without `version` is version 0, the current shape (DB_SCHEMA migration
// step 1).
const MaxVersion = 1

// PersonalKeys belong to one person, not the project: they resolve from the
// global layers only, and a value in the project file is ignored with a
// warning (DB_SCHEMA key classes, D11). Every other key is a project key and
// keeps the user -> project deep merge.
// The list comes from the key-class table (class C).
var PersonalKeys = keysOfClass(ClassPersonal)

// Interaction levels (R17).
const (
	InteractionLow      = "low"
	InteractionBalanced = "balanced"
	InteractionHigh     = "high"
)

// languagePattern is a loose BCP 47 tag check: a primary subtag plus optional
// alphanumeric subtags.
var languagePattern = regexp.MustCompile(`^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$`)

// readingPlacePattern accepts browser, link, chat, or the name of an open page
// adapter skill (intent 0049 S16); the three words are also skill-name shaped.
var readingPlacePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// dropPersonalKeys deletes every personal key from a project layer and
// returns one warning per key removed, in PersonalKeys order.
func dropPersonalKeys(doc map[string]any, file string) []string {
	var warnings []string
	for _, k := range PersonalKeys {
		parent, leaf, ok := personalParent(doc, k)
		if !ok {
			continue
		}
		if _, ok := parent[leaf]; !ok {
			continue
		}
		delete(parent, leaf)
		warnings = append(warnings, fmt.Sprintf(
			"%s: personal key %q is ignored in the project file; set it in the global user config", file, k))
	}
	return warnings
}

// personalParent returns the map that holds the leaf of a dotted key path, and
// the leaf name, or false when a level on the way is missing or not a map.
func personalParent(doc map[string]any, key string) (map[string]any, string, bool) {
	parts := strings.Split(key, ".")
	cur := doc
	for _, p := range parts[:len(parts)-1] {
		next, ok := cur[p].(map[string]any)
		if !ok {
			return nil, "", false
		}
		cur = next
	}
	return cur, parts[len(parts)-1], true
}

func (c Config) validateKeyClasses() []error {
	var errs []error
	if c.Version < 0 || c.Version > MaxVersion {
		errs = append(errs, fmt.Errorf("version: must be between 0 and %d, got %d", MaxVersion, c.Version))
	}
	switch c.InteractionLevel {
	case "", InteractionLow, InteractionBalanced, InteractionHigh:
	default:
		errs = append(errs, fmt.Errorf("interaction_level: must be %q, %q or %q, got %q",
			InteractionLow, InteractionBalanced, InteractionHigh, c.InteractionLevel))
	}
	for _, v := range c.Conventions {
		if credentialValue.MatchString(v) {
			errs = append(errs, fmt.Errorf("conventions: a value looks like a credential; set a convention, never a secret (R21)"))
		}
	}
	for _, l := range c.Reading.Languages {
		if !languagePattern.MatchString(l) {
			errs = append(errs, fmt.Errorf("reading.languages: must be BCP 47 language tags, got %q", l))
		}
	}
	if c.Reading.Place != "" && !readingPlacePattern.MatchString(c.Reading.Place) {
		errs = append(errs, fmt.Errorf("reading.place: must be browser, link, chat or an open page adapter name, got %q", c.Reading.Place))
	}
	if c.Language != "" && !languagePattern.MatchString(c.Language) {
		errs = append(errs, fmt.Errorf("language: must be a BCP 47 language tag, got %q", c.Language))
	}
	return errs
}
