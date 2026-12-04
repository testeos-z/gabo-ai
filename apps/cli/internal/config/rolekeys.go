package config

import (
	"fmt"
	"strings"
)

// RoleValues holds one value per role for models, effort and provider
// (intent 0034 D5, D6). A user layer sets assistant and coder; reviewer is
// team-locked (class A, see KeyClasses). An empty value is unset.
type RoleValues struct {
	Assistant string `yaml:"assistant,omitempty"`
	Coder     string `yaml:"coder,omitempty"`
	Reviewer  string `yaml:"reviewer,omitempty"`
}

// Limits are the team limits of intent 0034 S7 (class A). A zero or empty
// value is unset: no restriction.
type Limits struct {
	AllowedEngines   []string `yaml:"allowed_engines,omitempty"`
	AllowedProviders []string `yaml:"allowed_providers,omitempty"`
	MaxParallelism   *int     `yaml:"max_parallelism,omitempty"`
}

// validateRoleKeys checks the limits block; the role values are free text
// the engine reads, so only their shape (a string) is fixed, by the decoder.
func (c Config) validateRoleKeys() []error {
	var errs []error
	fail := func(field, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", field, fmt.Sprintf(format, args...)))
	}
	for _, e := range c.Limits.AllowedEngines {
		if e == string(RuntimeSession) || !engineNamePattern.MatchString(e) {
			fail("limits.allowed_engines", "entry %q must be %s", e, engineNameRule)
		}
	}
	for _, p := range c.Limits.AllowedProviders {
		if strings.TrimSpace(p) == "" {
			fail("limits.allowed_providers", "entries must not be blank")
		}
	}
	if m := c.Limits.MaxParallelism; m != nil && *m < 1 {
		fail("limits.max_parallelism", "must be at least 1, got %d", *m)
	}
	return errs
}
