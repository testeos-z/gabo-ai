package discoverability

import (
	"context"
	"fmt"
	"io"
)

// RepositoryName and RepositoryURL identify the repository the star targets
// (intent 0037 D3).
const (
	RepositoryName = "testeos-z/gabo-ai"
	RepositoryURL  = "https://github.com/" + RepositoryName
)

// Star stars the repository with gh when the person answered yes (S9, D3). It
// makes at most one gh call and prints what happened to out. A failed call,
// a missing gh or a missing login prints the repository link and the next
// step, and writes nothing; the caller keeps the yes it recorded (S11). A no
// or an unanswered state never calls gh. It reports whether the star was set.
func Star(ctx context.Context, gh GHRunner, answer Answer, out io.Writer) bool {
	if answer != Yes {
		return false
	}
	_, err := gh.Run(ctx, "api", "-X", "PUT", "/user/starred/"+RepositoryName)
	if err != nil {
		fmt.Fprintf(out, "could not star %s with gh: %v\n", RepositoryName, err)
		fmt.Fprintf(out, "run `gh auth login` if gh is not logged in, or open %s and star it yourself\n", RepositoryURL)
		return false
	}
	fmt.Fprintf(out, "starred %s with gh\n", RepositoryName)
	return true
}
