package reviewplan

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// ErrBadGlob is returned for a review.profiles glob that cannot be matched (S8).
var ErrBadGlob = errors.New("review.profiles glob is malformed")

// profileMatches reports whether a path matches one of the profile's paths and
// none of its exclude globs (S2).
func profileMatches(p config.Profile, file string) (bool, error) {
	in, err := anyGlob(p.Paths, file)
	if err != nil || !in {
		return false, err
	}
	out, err := anyGlob(p.Exclude, file)
	if err != nil {
		return false, err
	}
	return !out, nil
}

func anyGlob(globs []string, file string) (bool, error) {
	for _, g := range globs {
		ok, err := matchGlob(g, file)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// validateGlob checks each segment of the glob; ** is the only multi-segment
// wildcard, and the rest follow path.Match.
func validateGlob(glob string) error {
	for _, seg := range strings.Split(glob, "/") {
		if seg == "**" {
			continue
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("%w: %q", ErrBadGlob, glob)
		}
	}
	return nil
}

// matchGlob matches a slash-separated path against a glob where ** matches
// zero or more whole segments.
func matchGlob(glob, file string) (bool, error) {
	if err := validateGlob(glob); err != nil {
		return false, err
	}
	return matchSegments(strings.Split(glob, "/"), strings.Split(file, "/"))
}

func matchSegments(pat, segs []string) (bool, error) {
	if len(pat) == 0 {
		return len(segs) == 0, nil
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			ok, err := matchSegments(pat[1:], segs[i:])
			if err != nil || ok {
				return ok, err
			}
		}
		return false, nil
	}
	if len(segs) == 0 {
		return false, nil
	}
	ok, err := path.Match(pat[0], segs[0])
	if err != nil || !ok {
		return false, err
	}
	return matchSegments(pat[1:], segs[1:])
}
