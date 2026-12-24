package reviewplan

import (
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
)

// The coder profile has no profile row: its rules are the gabo-coder skill,
// whose review type is the deterministic gate, so it adds no rubric.
const (
	catalogDir   = ".gabo/skills/"
	coderProfile = "coder"
	coderSkill   = "gabo-coder"
	gateReview   = "gabo-reviewer"
)

// workerLine starts the PR body line that names the task's worker profile.
const workerLine = "worker profile:"

// workerName is the profile name rule of `gabo worker add`, with a length
// limit. The PR body is text of the PR author: only a value that matches it
// reaches a path or an output.
var workerName = regexp.MustCompile(`\A[a-z][a-z0-9-]{0,63}\z`)

// Worker is the worker profile the PR body names (S7, D5). Note is why it was
// not used; Profile and Review are empty then.
type Worker struct {
	Profile string
	Review  string
	Note    string
}

// rubric is the review skill the worker adds, "" when it adds none.
func (w Worker) rubric() string {
	if w.Review == gateReview {
		return ""
	}
	return w.Review
}

// readWorker resolves the worker profile line of body against the catalog of
// the base commit, never the head. It never fails: a line it cannot use leaves
// the review as it is without one, with the reason in Note.
func (r Reader) readWorker(baseCommit, body string) Worker {
	name, note := workerNameOf(body)
	if note != "" {
		return Worker{Note: note}
	}
	raw, err := r.Repo.File(baseCommit, catalogDir+catalog.AgentsFile)
	if err != nil {
		return Worker{Note: "the worker profiles cannot be read on the base"}
	}
	var agents struct {
		Agents []struct {
			ID      string `yaml:"id"`
			Profile string `yaml:"profile"`
		} `yaml:"agents"`
	}
	if err := yaml.Unmarshal(raw, &agents); err != nil {
		return Worker{Note: "the worker profiles cannot be read on the base"}
	}
	skill := ""
	for _, a := range agents.Agents {
		switch {
		case a.Profile == name:
			skill = catalog.ProfilePrefix + name
		case name == coderProfile && a.Profile == "" && (a.ID == "gabo-worker-coder" || a.ID == "gabo-coder"):
			skill = coderSkill
		}
	}
	if skill == "" {
		return Worker{Note: name + " is not a worker profile on the base"}
	}
	doc, err := r.Repo.File(baseCommit, catalogDir+skill+"/SKILL.md")
	if err != nil {
		return Worker{Note: "the review type of " + name + " cannot be read on the base"}
	}
	review := reviewTypeOf(string(doc))
	if review == "" {
		return Worker{Note: "the review type of " + name + " cannot be read on the base"}
	}
	return Worker{Profile: name, Review: review}
}

// workerNameOf returns the one profile name the body states, or why there is none.
func workerNameOf(body string) (name, note string) {
	values := lineValues(body, workerLine)
	switch {
	case len(values) == 0:
		return "", "no worker profile line in the PR body"
	case len(values) > 1:
		return "", "the PR body has conflicting worker profile lines"
	case !workerName.MatchString(values[0]):
		return "", "the worker profile name is not valid"
	}
	return values[0], ""
}

// reviewTypeOf returns the review skill the profile skill declares, or "" when
// it declares none, several, or one the reviewer does not know.
func reviewTypeOf(skill string) string {
	values := lineValues(skill, "Review type:")
	if len(values) != 1 {
		return ""
	}
	if values[0] == gateReview {
		return gateReview
	}
	for _, known := range rubricSkills {
		if values[0] == known {
			return known
		}
	}
	return ""
}

// lineValues returns the distinct values of the lines of text that start with
// label, without the blanks around them.
func lineValues(text, label string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		v, ok := strings.CutPrefix(strings.TrimSuffix(line, "\r"), label)
		if !ok {
			continue
		}
		if v = strings.Trim(v, " \t"); !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}
