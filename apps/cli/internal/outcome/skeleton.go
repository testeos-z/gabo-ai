package outcome

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// NoTaskIssue is the contract line of an outcome whose task issue cannot be read.
const NoTaskIssue = "not run: no task issue"

// Commit is one commit of the task branch, from git log.
type Commit struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
}

// Check is one review.checks command run in the worktree, with its output and exit code.
type Check struct {
	Command string `json:"command"`
	Exit    int    `json:"exit"`
	Output  string `json:"output"`
	// Reused is set when the result was proven on this commit and not run again (S14).
	Reused *Reuse `json:"reused,omitempty"`
}

// IssueReader reads the task issue: its title and body.
type IssueReader interface {
	Issue(number string) (title, body string, err error)
}

// CommitReader lists the commits of the branch after base, oldest first.
type CommitReader interface {
	Commits(base string) ([]Commit, error)
}

// Entry is one check of the final report: a review.checks command or a check of the review plan.
// Script marks a script check, whose Command reads "script <name> [args]" and runs from its base
// copy (the port decides how). NotRun is the plan's reason for an entry the plan does not run.
// Timeout is the script's timeout in seconds, 0 when absent.
type Entry struct {
	Command string
	Script  bool
	Timeout int
	NotRun  string
}

// CheckRunner runs one check entry.
type CheckRunner interface {
	Run(entry Entry) (Check, error)
}

// Ports are the reads Gather makes; the composition root wires them to gh, git and the checks.
type Ports struct {
	Issues  IssueReader
	Commits CommitReader
	Checks  CheckRunner
}

var (
	specID    = regexp.MustCompile(`\bS([0-9]+)\b`)
	specRefs  = regexp.MustCompile(`(?m)^.*\bSpec refs:(.*)$`)
	titleTask = regexp.MustCompile(`^(?:I[0-9]+/)?(T[0-9]+)\b`)
)

// SpecIDs returns the S# ids a task issue body links, once each, in numeric
// order. When the body has a "Spec refs:" line (the tasks adapter's issue
// form), only that line links; otherwise every S# of the body does.
func SpecIDs(body string) []string {
	text := body
	if m := specRefs.FindStringSubmatch(body); m != nil {
		text = m[1]
	}
	var nums []int
	for _, m := range specID.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(m[1])
		if err == nil && !slices.Contains(nums, n) {
			nums = append(nums, n)
		}
	}
	slices.Sort(nums)
	ids := make([]string, 0, len(nums))
	for _, n := range nums {
		ids = append(ids, "S"+strconv.Itoa(n))
	}
	return ids
}

// TaskID returns the T# id of a task issue title such as "I0040/T44: ...", or "".
func TaskID(title string) string {
	if m := titleTask.FindStringSubmatch(strings.TrimSpace(title)); m != nil {
		return m[1]
	}
	return ""
}

// specSlot is one spec entry the model fills: the id is prefilled, the status is not.
type specSlot struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// skeleton is the outcome object in schema field order. Empty strings and an
// empty sources list are the slots the model writes; they fail validation
// until filled, so an unfilled skeleton never passes as an outcome.
type skeleton struct {
	Status        string     `json:"status"`
	Task          string     `json:"task"`
	PR            any        `json:"pr"`
	HeadSHA       any        `json:"head_sha"`
	Checks        []Check    `json:"checks"`
	TraceID       string     `json:"trace_id"`
	Sources       []string   `json:"sources"`
	PromptVersion string     `json:"prompt_version"`
	Model         string     `json:"model"`
	Cost          string     `json:"cost"`
	Author        string     `json:"author"`
	ReviewStatus  string     `json:"review_status"`
	ODD           string     `json:"odd"`
	Spec          []specSlot `json:"spec"`
	Contract      string     `json:"contract"`
	Tests         string     `json:"tests"`
	Integration   string     `json:"integration"`
	Commits       any        `json:"commits"`
	Verifier      string     `json:"verifier"`
	RDD           string     `json:"rdd"`
}

// Gather builds the outcome skeleton with no run facts: the run fields stay empty slots.
func Gather(issue string, p Ports, base string, commands []string) ([]byte, error) {
	return GatherRun(issue, p, base, commands, Run{})
}

// GatherRun builds the outcome skeleton for one task issue, as TOON (0041/S1): every required field,
// with the spec slots, commits and checks prefilled from the issue, git log
// and review.checks. An unreadable issue sets contract to NoTaskIssue and
// leaves no spec slot; an unreadable git log sets commits to "not run: ...".
func GatherRun(issue string, p Ports, base string, commands []string, run Run) ([]byte, error) {
	entries := make([]Entry, 0, len(commands))
	for _, c := range commands {
		entries = append(entries, Entry{Command: c})
	}
	return GatherPlanned(issue, p, base, entries, run)
}

// GatherPlanned is GatherRun for the checks of a review plan (0049 S14): an entry the plan does
// not run reads "not run: <reason>" with exit -1 and is never started; every other entry is run.
func GatherPlanned(issue string, p Ports, base string, entries []Entry, run Run) ([]byte, error) {
	s := skeleton{Sources: []string{}, Spec: []specSlot{}, Checks: []Check{}}
	s.TraceID, s.Author, s.Model, s.PromptVersion = run.TraceID, run.Author, run.Model, run.PromptVersion
	s.Cost, s.ReviewStatus = run.Cost, run.ReviewStatus
	if run.Sources != nil {
		s.Sources = run.Sources
	}
	title, body, err := p.Issues.Issue(issue)
	if err != nil {
		s.Contract = NoTaskIssue
	} else {
		s.Task = TaskID(title)
		for _, id := range SpecIDs(body) {
			s.Spec = append(s.Spec, specSlot{ID: id, Status: ""})
		}
	}
	if run.Task != "" {
		s.Task = run.Task
	}
	commits, err := p.Commits.Commits(base)
	switch {
	case err != nil:
		s.Commits = "not run: git log " + base + "..HEAD: " + oneLine(err.Error())
	case commits == nil:
		s.Commits = []Commit{}
	default:
		s.Commits = commits
	}
	for _, e := range entries {
		if e.NotRun != "" {
			s.Checks = append(s.Checks, Check{Command: e.Command, Exit: -1, Output: "not run: " + e.NotRun})
			continue
		}
		ch, err := p.Checks.Run(e)
		if err != nil {
			ch = Check{Command: e.Command, Exit: -1, Output: "not run: " + oneLine(err.Error())}
		}
		s.Checks = append(s.Checks, ch)
	}
	j, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encode skeleton: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(j, &m); err != nil {
		return nil, fmt.Errorf("encode skeleton: %w", err)
	}
	b, err := EncodeTOON(m)
	if err != nil {
		return nil, fmt.Errorf("encode skeleton: %w", err)
	}
	return append(b, '\n'), nil
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
