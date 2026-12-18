// Package catalog holds the content of the gabo skill catalog: the files the
// binary embeds and the digest that tells equal content apart (TRD 9.4). It is
// pure: it does no I/O.
package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
)

// File is one catalog file; Path is relative to the catalog directory.
type File struct {
	Path string
	Data []byte
}

// Digest is a stable SHA-256 of a set of files: every path and content, in path
// order. Equal digests mean equal content.
func Digest(files []File) string {
	files = slices.Clone(files)
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%d:%s\n%d:", len(f.Path), f.Path, len(f.Data))
		h.Write(f.Data)
		h.Write([]byte("\n"))
	}
	return hex.EncodeToString(h.Sum(nil))
}
