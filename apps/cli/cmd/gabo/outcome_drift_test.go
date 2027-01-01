package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/spf13/cobra"
)

// skillInvocation matches one backticked `gabo outcome <sub> <args>` of the coder skill.
var skillInvocation = regexp.MustCompile("`gabo outcome ([a-z]+)([^`]*)`")

// skillFlag matches one long flag written in such an invocation.
var skillFlag = regexp.MustCompile(`--([a-z]+)`)

// Intent 0041 S9 (plan T43): the coder skill invokes only the outcome subcommands
// and flags that the command defines (apps/cli/cmd/gabo/outcome.go).
func TestCoderSkillInvokesOnlyTheOutcomeCommandAndFlags(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", ".gabo", "skills", "gabo-coder", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	subs := map[string]*cobra.Command{}
	for _, c := range newOutcomeCommand(nil, "").Commands() {
		subs[c.Name()] = c
	}
	matches := skillInvocation.FindAllStringSubmatch(string(raw), -1)
	if len(matches) == 0 {
		t.Fatal("the coder skill names no gabo outcome invocation")
	}
	for _, m := range matches {
		c, ok := subs[m[1]]
		if !ok {
			t.Errorf("the coder skill invokes gabo outcome %s, which the command does not define", m[1])
			continue
		}
		for _, f := range skillFlag.FindAllStringSubmatch(m[2], -1) {
			if c.Flags().Lookup(f[1]) == nil {
				t.Errorf("the coder skill passes --%s to gabo outcome %s, which does not define it", f[1], m[1])
			}
		}
	}
}
