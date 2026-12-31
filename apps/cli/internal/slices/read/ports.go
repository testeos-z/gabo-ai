package read

import (
	"context"
	"time"
)

// Reading is the person's reading settings (reading.languages and reading.place, intent 0049 S16).
type Reading struct {
	Languages []string
	Place     string
}

// Files gives the use case the repository and the files it reads.
type Files interface {
	// Root is the real path of the project root.
	Root(ctx context.Context) (string, error)
	// Resolve is the real path of a file, with its symbolic links followed.
	Resolve(path string) (string, error)
	// ReadFile reads a file's bytes.
	ReadFile(path string) ([]byte, error)
}

// Settings gives the use case the reading place and whether this session is remote.
type Settings interface {
	Reading(ctx context.Context) (Reading, error)
	// Remote reports a session on another machine, where no page can be reached.
	Remote() bool
}

// Pages serves reading pages and ends the pages of one document.
type Pages interface {
	// Serve starts a page of document; lifetime zero is the default of 12 hours.
	Serve(page Page, document string, lifetime time.Duration) (Server, error)
	// CloseDocument ends the live pages of document and returns how many it ended.
	CloseDocument(document string) (int, error)
}

// Server is one page that is being served.
type Server interface {
	URL() string
	Done() <-chan struct{}
	Close() error
}

// Opener opens a link in the person's browser. Only the place browser uses it.
type Opener interface {
	Open(url string) error
}
