package config

import (
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"
)

// Announcement tells the user about a project key that a release added and
// that a project should set (intent 0047 S29). gabo never writes it: gabo init
// shows it while the key is absent, and gabo-setup writes the value only after
// the user accepts.
type Announcement struct {
	// Key is the dotted key of gabo.yaml.
	Key string
	// Value is the proposed value, as one line of YAML.
	Value string
	// Reason is what the user gets from it.
	Reason string
}

// announcements holds one entry per new required or recommended key, in the
// order they shipped. A test fails for a new schema key with no entry.
var announcements = []Announcement{
	{
		Key:    "review.profiles",
		Value:  `[{name: docs, paths: ["**/*.md"], rubric: docs, checks: []}]`,
		Reason: "a change then runs only the checks of the files it touches, not every review.checks",
	},
}

// Announcements returns every announcement.
func Announcements() []Announcement { return slices.Clone(announcements) }

// PendingAnnouncements returns the announcements whose key is absent from the
// gabo.yaml bytes b. A null value is absent; an empty one is set.
func PendingAnnouncements(b []byte) ([]Announcement, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}
	var out []Announcement
	for _, a := range announcements {
		if parent, leaf, ok := personalParent(doc, a.Key); !ok || parent[leaf] == nil {
			out = append(out, a)
		}
	}
	return out, nil
}
