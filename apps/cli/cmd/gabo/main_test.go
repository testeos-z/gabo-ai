package main

import (
	"os"
	"testing"
)

// TestMain drops GABO_UPGRADE_PR: the reviewer sets it for the checks of a PR
// that changes .gabo/VERSION, and it would turn every gabo check of these tests
// into a config-only run. A test that needs it sets it itself.
func TestMain(m *testing.M) {
	if err := os.Unsetenv("GABO_UPGRADE_PR"); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
