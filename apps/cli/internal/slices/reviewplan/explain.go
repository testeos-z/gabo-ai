package reviewplan

import "github.com/testeos-z/gabo-ai/apps/cli/internal/config"

// Hit is a profile that matches a path, with the first of its path globs that matched (S11).
type Hit struct {
	Profile string
	Glob    string
}

// Explain lists the profiles that match file, in profile order. It uses the
// matching of Build: a path matches a profile through its paths and not
// through its exclude globs, so an excluded path matches nothing.
func Explain(profiles []config.Profile, file string) ([]Hit, error) {
	var out []Hit
	for _, p := range profiles {
		glob, err := firstMatch(p.Paths, file)
		if err != nil {
			return nil, err
		}
		if glob == "" {
			continue
		}
		excluded, err := anyGlob(p.Exclude, file)
		if err != nil {
			return nil, err
		}
		if !excluded {
			out = append(out, Hit{Profile: p.Name, Glob: glob})
		}
	}
	return out, nil
}

// firstMatch returns the first glob that matches file, or "" when none does.
func firstMatch(globs []string, file string) (string, error) {
	for _, g := range globs {
		ok, err := matchGlob(g, file)
		if err != nil {
			return "", err
		}
		if ok {
			return g, nil
		}
	}
	return "", nil
}
