package skills

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

// gabo-coder is an alias of gabo-worker-coder for one minor release (intent
// 0041 S9). The guides of the main session launch the current name. The
// gabo-coder skill keeps its name.
func TestGuidesLaunchTheCurrentCoderName(t *testing.T) {
	old := regexp.MustCompile("`gabo-coder`")
	skill := "the commands of its own agent file and `gabo-coder`"
	for _, dir := range []string{"gabo-cycle", "gabo-assistant", "gabo-wave-report"} {
		err := fs.WalkDir(content, dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
				return err
			}
			data, err := fs.ReadFile(content, path)
			if err != nil {
				return err
			}
			for i, line := range strings.Split(strings.ReplaceAll(string(data), skill, ""), "\n") {
				if old.MatchString(line) {
					t.Errorf("%s:%d names the agent gabo-coder, want gabo-worker-coder", path, i+1)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
