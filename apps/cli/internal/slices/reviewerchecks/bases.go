package reviewerchecks

import (
	"embed"
)

// baseFiles holds the base check scripts (intent 0046 S16) as shipped in the binary.
//
//go:embed bases
var baseFiles embed.FS

// baseNames is the catalog order of the bases.
var baseNames = []string{"markdown-links", "affected-command", "throwaway-db", "temp-project-command", "api-smoke"}

// Catalog returns the base check scripts in catalog order. A base is a starting
// point: nothing runs it until a project copies it and a profile references the copy.
func Catalog() []Base {
	out := make([]Base, 0, len(baseNames))
	for _, name := range baseNames {
		data, err := baseFiles.ReadFile("bases/" + name)
		if err != nil {
			panic("reviewerchecks: embedded base " + name + " missing: " + err.Error())
		}
		out = append(out, Base{Name: name, Data: data})
	}
	return out
}
