package reviewplan

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/proofdoc"
)

// Statuses of a scripted row of the base proof.md (intent 0048 S8).
const (
	StatusRuns          = "runs"
	StatusNew           = "new"
	StatusNotConfigured = "not configured"
	StatusMissingScript = "missing script"
	// StatusAgent marks a close row an agent or the owner does: the final run reads it, not the reviewer.
	StatusAgent = "agent"
)

// ErrBadIntent is returned for an intent name that is not NNNN-slug.
var ErrBadIntent = errors.New("intent must be NNNN-slug")

// ErrUnreadable is returned when the base proof.md, checked against the base spec.md,
// has a problem: the plan refuses it and names each problem (intent 0048 S12).
var ErrUnreadable = errors.New("proof.md cannot be read without doubt")

// intentsDir and scriptsDir are where an intent's proof.md and the base copy
// of a check script live; a script is read at the base commit only.
const (
	intentsDir = "docs/product/intents/"
	scriptsDir = ".gabo/review/checks/"
)

var (
	// intentRE is the intent folder name, the same names merge-head.sh accepts for an intent branch.
	intentRE = regexp.MustCompile(`^[0-9]{4}-[A-Za-z0-9._-]+$`)
	markerRE = regexp.MustCompile(`^(.*?)\s*\((new|reused)\)$`)
)

// IntentRow is one scripted row of the base proof.md and what runs it. A close row
// an agent or the owner does has Who set and Status StatusAgent.
type IntentRow struct {
	ID     string
	When   string
	Check  string
	Script bool
	New    bool
	Status string
	Runs   string
	Who    string
	// Timeout is the limit in seconds of the entry that runs the row; 0 for the review.checks default.
	Timeout int
}

// IntentResult is the scripted rows of one intent at the base commit.
type IntentResult struct {
	Intent     string
	Base       string
	Head       string
	BaseCommit string
	HeadCommit string
	Rows       []IntentRow
	Problems   []string
	// ProvenNotJudged is set when proof.md has proven lines: the plan does not read
	// the rows of other intents they name, gabo check judges them.
	ProvenNotJudged bool
}

// Failing counts the rows that fail the plan (S8): a pr row that no entry runs,
// and a row whose script is missing. A close row that no entry runs is printed
// as not configured but does not fail, and a new close script is not failing.
func (r IntentResult) Failing() int {
	n := 0
	for _, row := range r.Rows {
		if row.Status == StatusMissingScript || (row.Status == StatusNotConfigured && row.When == "pr") {
			n++
		}
	}
	return n
}

// ReadIntent reads proof.md of intent at base, checks it against the base spec.md
// (the same problems gabo check names), and for each scripted row prints the
// review.checks entry or the profile check that runs it (intent 0048 S8). A
// document with a problem returns ErrUnreadable and its problems, and no row.
// The policy and the scripts are the base commit's; the head only has to
// resolve. It runs nothing.
func (r Reader) ReadIntent(base, head, intent string) (IntentResult, error) {
	if !intentRE.MatchString(intent) {
		return IntentResult{}, fmt.Errorf("%w: %q", ErrBadIntent, intent)
	}
	baseCommit, err := r.Repo.Commit(base)
	if err != nil {
		return IntentResult{}, err
	}
	headCommit, err := r.Repo.Commit(head)
	if err != nil {
		return IntentResult{}, err
	}
	raw, err := r.Repo.File(baseCommit, "gabo.yaml")
	if err != nil {
		return IntentResult{}, fmt.Errorf("read gabo.yaml at %s: %w", base, err)
	}
	cfg, err := config.Parse(raw)
	if err != nil {
		return IntentResult{}, fmt.Errorf("policy at %s: %w", base, err)
	}
	proof, err := r.Repo.File(baseCommit, intentsDir+intent+"/proof.md")
	if err != nil {
		return IntentResult{}, fmt.Errorf("read proof.md of intent %s at %s: %w", intent, base, err)
	}
	res := IntentResult{Intent: intent, Base: base, Head: head, BaseCommit: baseCommit, HeadCommit: headCommit, ProvenNotJudged: proofdoc.HasProven(proof)}
	spec, err := r.Repo.File(baseCommit, intentsDir+intent+"/spec.md")
	if err != nil {
		res.Problems = []string{"no spec.md of intent " + intent + " at " + base + " to check proof.md against"}
	} else {
		res.Problems = proofdoc.CheckWith(spec, proof, intentNumber(intent), nil)
	}
	if len(res.Problems) > 0 {
		return res, fmt.Errorf("%w: proof.md of intent %s at %s has %d problem(s):\n  %s",
			ErrUnreadable, intent, base, len(res.Problems), strings.Join(res.Problems, "\n  "))
	}
	rows, _ := proofdoc.ReadProof(proof)
	present := map[string]bool{}
	scriptPresent := func(name string) bool {
		if _, done := present[name]; !done {
			_, err := r.Repo.File(baseCommit, scriptsDir+name)
			present[name] = err == nil
		}
		return present[name]
	}
	for _, row := range rows {
		if row["who"] != "script" {
			if row["when"] == "close" {
				res.Rows = append(res.Rows, IntentRow{ID: row["id"], When: "close", Check: row["check"], Who: row["who"], Status: StatusAgent})
			}
			continue
		}
		res.Rows = append(res.Rows, intentRowOf(row, cfg.Review.Checks, cfg.Review.Profiles, scriptPresent))
	}
	return res, nil
}

// intentRowOf judges one scripted row: it runs when a configured entry with its
// words exists (and, for a script, its file is at the base). A script with no
// file at the base is missing, unless it is a named close script marked new. Any
// other row that no entry runs is not configured.
func intentRowOf(row map[string]string, checks []string, profiles []config.Profile, scriptPresent func(string) bool) IntentRow {
	check, script, isNew := checkCell(row["check"])
	out := IntentRow{ID: row["id"], When: row["when"], Check: check, Script: script, New: isNew}
	entry := config.CheckEntry{Command: check}
	if script {
		entry = config.CheckEntry{Script: &check}
	}
	runs, limit := runsBy(entry, checks, profiles)
	named := script && config.ValidScriptName(entry.ScriptName())
	exists := named && scriptPresent(entry.ScriptName())
	switch {
	case runs != "" && (!script || exists):
		out.Status, out.Runs, out.Timeout = StatusRuns, runs, limit
	case named && isNew && !exists && out.When == "close":
		out.Status, out.Runs = StatusNew, runs
	case script && !exists:
		out.Status, out.Runs = StatusMissingScript, runs
	default:
		out.Status = StatusNotConfigured
	}
	return out
}

// checkCell splits a proof check cell into its command or script text, whether
// it names a script (the "script:" prefix) and whether it is marked new. A
// reused marker is not new.
func checkCell(cell string) (check string, script, isNew bool) {
	s := strings.Trim(strings.TrimSpace(cell), "` ")
	if m := markerRE.FindStringSubmatch(s); m != nil {
		s, isNew = strings.Trim(strings.TrimSpace(m[1]), "` "), m[2] == "new"
	}
	if rest, ok := strings.CutPrefix(s, "script:"); ok {
		return strings.TrimSpace(rest), true, isNew
	}
	return s, false, isNew
}

// runsBy names where entry runs, and the timeout of the entry that runs it: a profile script
// entry's own limit in seconds, 0 when it has none. It is review.checks first, then the first
// profile whose checks hold it; "" when none does.
func runsBy(entry config.CheckEntry, checks []string, profiles []config.Profile) (string, int) {
	key := checkKey(entry)
	if key == "" {
		return "", 0
	}
	for _, c := range checks {
		if checkKey(config.CheckEntry{Command: c}) == key {
			return "review.checks", 0
		}
	}
	for _, p := range profiles {
		if p.Checks == nil {
			continue
		}
		for _, e := range *p.Checks {
			if checkKey(e) == key {
				limit := 0
				if e.Timeout != nil {
					limit = *e.Timeout
				}
				return "profile " + p.Name, limit
			}
		}
	}
	return "", 0
}

// intentNumber returns the four-digit number that starts an intent folder name.
func intentNumber(intent string) string {
	if len(intent) < 4 {
		return ""
	}
	return intent[:4]
}
