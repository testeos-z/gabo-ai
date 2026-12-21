package reviewplan

// Repo is the repository port of the review plan (intent 0046 S5, S10). It
// reads git and runs nothing else.
type Repo interface {
	// Commit resolves a ref to its commit sha; an unknown ref is an error.
	Commit(ref string) (string, error)
	// File returns the content of path at commit; a missing path is an error.
	File(commit, path string) ([]byte, error)
	// Changes lists the changes from the merge base of base and head to head (S2).
	Changes(base, head string) ([]Change, error)
}
