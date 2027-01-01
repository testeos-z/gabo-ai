package reviewplan

import "github.com/testeos-z/gabo-ai/apps/cli/internal/config"

// ProductQA is review.product_qa of the base policy (intent 0048 S14, D8). The
// loader reads the key and the same glob matcher as review.profiles judges the
// changes, so the reviewer script takes both from the plan (gabo reviewer plan
// --json) and never reads the YAML itself.
type ProductQA struct {
	// Configured is true when the base policy has the key.
	Configured bool
	// Applies is true when a changed path matches Paths and none of Exclude; a
	// rename counts both of its paths, as review.profiles does.
	Applies bool
	Paths   []string
	Exclude []string
	// Build is the one check that builds the merge: a command, or a base script with a timeout.
	Build config.CheckEntry
	// Program is the words a contract command starts with.
	Program string
}

// productQAOf returns the plan's view of review.product_qa for the changes of a range.
func productQAOf(pq *config.ProductQA, changes []Change) (ProductQA, error) {
	if pq == nil {
		return ProductQA{}, nil
	}
	out := ProductQA{Configured: true, Paths: pq.Paths, Exclude: pq.Exclude, Build: pq.Build, Program: pq.Program}
	glob := config.Profile{Paths: pq.Paths, Exclude: pq.Exclude}
	for _, file := range changedPaths(changes) {
		ok, err := profileMatches(glob, file)
		if err != nil {
			return ProductQA{}, err
		}
		if ok {
			out.Applies = true
			break
		}
	}
	return out, nil
}
