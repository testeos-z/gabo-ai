package outcome

import (
	"regexp"
	"strings"
)

// NoRunRecord is the sources line of an outcome whose run recorded no paths or URLs (0041/S4):
// the run record is not read by gabo outcome new.
const NoRunRecord = "not run: no run record"

// Apply channels of a role value, as gabo config show prints them.
const (
	channelAgentFile = "agent file"
	channelLaunch    = "launch"
)

// Facts are what the composition root reads for the fields the worker cannot know (0041/S4, D8).
type Facts struct {
	Engine  string // the engine of the run; "" when none is named
	Model   string // the value of models.<engine>.coder from gabo config show
	Channel string // how that value is applied: agent file, launch or not applied: <reason>
	Skill   string // the text of the gabo-coder skill file; "" when it cannot be read
	TraceID string // a new id for this run
}

// Run is the prefilled part of the outcome skeleton.
type Run struct {
	Task          string // the eval case id of an eval run; "" for a task issue (its T# comes from the title)
	TraceID       string
	Author        string
	Model         string
	PromptVersion string
	Cost          string
	Sources       []string
	ReviewStatus  string
}

// RunOf fills each field from its source, or from its named fallback, never empty (0041/S4):
// author and model name the engine (model reads default when the engine does not apply
// the configured value, unknown when no engine is named); cost is unknown and sources
// read NoRunRecord because no engine report or run record is read here; review_status is not run.
func RunOf(f Facts) Run {
	r := Run{
		TraceID:       orUnknown(f.TraceID),
		Author:        "unknown",
		Model:         "unknown",
		PromptVersion: orUnknown(SkillVersion(f.Skill)),
		Cost:          "unknown",
		Sources:       []string{NoRunRecord},
		ReviewStatus:  "not run",
	}
	if f.Engine != "" {
		r.Author = "gabo-worker-coder (" + f.Engine + ")"
		r.Model = "default"
		if f.Model != "" && (f.Channel == channelAgentFile || f.Channel == channelLaunch) {
			r.Model = f.Model
		}
	}
	return r
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}

var versionLine = regexp.MustCompile(`(?m)^\s+version:\s*"?([^"\s]+)"?\s*$`)

// SkillVersion returns metadata.version from the frontmatter of a skill file, or "" when it has none.
func SkillVersion(skill string) string {
	front := skill
	if rest, ok := strings.CutPrefix(skill, "---\n"); ok {
		if i := strings.Index(rest, "\n---"); i >= 0 {
			front = rest[:i]
		}
	}
	m := versionLine.FindStringSubmatch(front)
	if m == nil {
		return ""
	}
	return m[1]
}
