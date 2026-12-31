package read

import "errors"

// DocFile is one planning document as the store reads it.
type DocFile struct {
	Path    string
	Text    string
	Version Version
}

// DocumentStore reads and writes planning documents. Save writes only while the
// document still has the expected version.
type DocumentStore interface {
	Load(path string) (DocFile, error)
	Save(path string, expected Version, text string) error
}

// ErrUnsafePath is a document the store refuses: outside the repository, a symbolic link, or not a regular file.
var ErrUnsafePath = errors.New("unsafe document path")
