//go:build !unix

package adapters

import "io/fs"

// ownedByMe is false off unix: the reviewer scripts run only on unix, so the env file is refused there.
func ownedByMe(fi fs.FileInfo) bool { return false }
