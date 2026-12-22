// Package adapters holds the driven adapters of the engines probe: the scratch
// project on disk and the engine drivers.
package adapters

import "os"

// OSScratch creates scratch project directories on disk.
type OSScratch struct{}

// Prepare creates dir and its parents.
func (OSScratch) Prepare(dir string) error { return os.MkdirAll(dir, 0o755) }
