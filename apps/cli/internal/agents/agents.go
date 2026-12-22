// Package agents embeds the canonical prompts of the gabo agents (intent 0047
// S1, D11): one plain Markdown prompt per agents.yaml row and one for the main
// session, named after the row's template (agentspec.Agent.Prompt). They hold
// no slots; engine-specific text sits only under "## Engine notes: <engine>"
// headings. gabo init installs them under agentspec.PromptsDir through the
// catalog copy.
package agents

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
)

//go:embed *.md
var content embed.FS

// NotesHeading starts the engine notes section of one engine.
const NotesHeading = "## Engine notes: "

// FS returns the embedded prompts, rooted like agentspec.PromptsDir.
func FS() fs.FS { return content }

// Files returns every embedded prompt in path order, with paths relative to
// agentspec.PromptsDir.
func Files() ([]catalog.File, error) {
	entries, err := content.ReadDir(".")
	if err != nil {
		return nil, err
	}
	out := make([]catalog.File, 0, len(entries))
	for _, e := range entries {
		b, err := content.ReadFile(e.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, catalog.File{Path: e.Name(), Data: b})
	}
	return out, nil
}

// Split returns the common text of a prompt, before its first engine notes
// heading, and each engine's notes body, without its heading.
func Split(prompt string) (common string, notes map[string]string) {
	notes = map[string]string{}
	common, rest, found := strings.Cut(prompt, "\n"+NotesHeading)
	if !found {
		return prompt, notes
	}
	common = strings.TrimRight(common, "\n") + "\n"
	for _, sec := range strings.Split(rest, "\n"+NotesHeading) {
		engine, body, _ := strings.Cut(sec, "\n")
		notes[engine] = strings.TrimPrefix(body, "\n")
	}
	return common, notes
}
