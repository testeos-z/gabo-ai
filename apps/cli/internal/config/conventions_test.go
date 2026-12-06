package config

import (
	"slices"
	"strings"
	"testing"
)

// Spec 0036 S4: a person convention lives in the global user file only; a
// project value is ignored with a warning, and a credential-looking value is
// refused (R21).
func TestConventionsResolveFromTheUserFileOnly(t *testing.T) {
	t.Parallel()
	res, err := LoadLayers(files{
		"/home/o/.config/gabo/config.yaml": "conventions: [direct answers, short commits]\n",
		"/src/p/gabo.yaml":                 with("conventions: [from the project]\n"),
	}, twoLayers())
	if err != nil {
		t.Fatalf("LoadLayers() error = %v", err)
	}
	if want := []string{"direct answers", "short commits"}; !slices.Equal(res.Config.Conventions, want) {
		t.Errorf("conventions = %q, want the global values %q", res.Config.Conventions, want)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0], "conventions") || !strings.Contains(res.Warnings[0], "/src/p/gabo.yaml") {
		t.Errorf("warnings = %q, want one naming conventions and the project file", res.Warnings)
	}
}

func TestConventionsRefuseCredentialLookingValues(t *testing.T) {
	t.Parallel()
	_, err := LoadLayers(files{
		"/home/o/.config/gabo/config.yaml": "conventions: [\"ghp_abcdef123\"]\n",
		"/src/p/gabo.yaml":                 minimal,
	}, twoLayers())
	if err == nil || !strings.Contains(err.Error(), "conventions") {
		t.Errorf("error = %v, want the conventions key named", err)
	}
}
