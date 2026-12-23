// Package status is `gabo status` (intent 0047 S20, D14-D17): the read-only
// state of every engine in use and of the project pieces. The file results are
// the findings of gabo check, copied in by the composition root, so gabo status
// holds no rule of its own; the loading column comes only from the probe file.
//
// The package is pure: it does no I/O. It imports no cobra and no slice that
// does; the command and the reading of the project live in other files.
package status

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/manifest"
)

// Schema is the version of the --json object (S20).
const Schema = 1

// Finding is one finding of gabo check, as the composition root copies it
// (check.Finding, intent 0047 S20). Text may still carry its "; next:" step;
// the report prints the step once, on its own line.
type Finding struct {
	Engine string
	Piece  string
	Class  string
	Result string
	Text   string
	Next   string
}

// Input is everything gabo status reads, read-only, gathered by the caller.
type Input struct {
	// Config is the merged project config (gabo.yaml and its layers).
	Config config.Config
	// Spec is the embedded agent spec and Catalog the catalog skill names; the
	// manifest is computed from them (D17).
	Spec    agentspec.Spec
	Catalog []string
	// Engines are the renderers the binary registers.
	Engines []manifest.Engine
	// Findings are the findings of gabo check on the project.
	Findings []Finding
	// Exists reports whether a project-relative path exists (a link counts).
	Exists func(path string) bool
	// Judged is check's own flag: true only when check judged the agents, links
	// and settings (a valid project config). Without it no such cell is ok.
	Judged bool
	// Versions holds the installed version of each engine; an engine with no
	// version, or none listed, is not installed on this machine.
	Versions map[string]string
	// Probe is the last probe result of the project, read only when ProbeFound.
	Probe      engineconfig.Results
	ProbeFound bool
}

// Agents counts the agent files of one engine (S20).
type Agents struct {
	Present  int `json:"present"`
	Expected int `json:"expected"`
	// The class counts and Stale are nil (JSON null, text "not judged") when
	// gabo check did not judge the project (S20). Stale is also nil without a
	// valid catalog stamp, and judges only files with no lock row.
	Edited    *int `json:"edited"`
	PreLock   *int `json:"pre_lock"`
	Missing   *int `json:"missing"`
	Orphan    *int `json:"orphan"`
	NoRow     *int `json:"no_row"`
	Model     *int `json:"model"`
	Stale     *int `json:"stale"`
	Unstamped *int `json:"unstamped"`
	Invalid   *int `json:"invalid"`
}

// Row is one engine in use. Each cell is "ok", a count of failing findings,
// or a fact; Loads comes only from the probe (D15).
type Row struct {
	Engine   string `json:"engine"`
	Agents   Agents `json:"agents"`
	Links    string `json:"links"`
	Settings string `json:"settings"`
	Guard    string `json:"guard"`
	Version  string `json:"version"`
	Loads    string `json:"loads"`
}

// Problem is one failure or warning, with exactly one next step. Engine is
// empty for a project piece no engine owns.
type Problem struct {
	Engine string `json:"engine"`
	Piece  string `json:"piece"`
	Result string `json:"result"`
	Text   string `json:"text"`
	Next   string `json:"next"`
}

// Count is present out of expected.
type Count struct {
	Present  int `json:"present"`
	Expected int `json:"expected"`
}

// Report is the state of the project. Failed (exit 1) is true when a problem
// is a failure; warnings never change the exit code (D16).
type Report struct {
	Schema   int       `json:"schema"`
	Engines  []Row     `json:"engines"`
	Catalog  Count     `json:"catalog"`
	Problems []Problem `json:"problems"`
}

// Build computes the report of one project from its Input.
func Build(in Input) Report {
	rt := in.Config.Runtimes
	assistants := make([]string, len(rt.Assistant))
	for i, a := range rt.Assistant {
		assistants[i] = string(a)
	}
	inUse := engineconfig.Set(engineconfig.Engines(string(rt.Coder), string(rt.Reviewer), assistants)...)
	m := manifest.Compute(manifest.Input{Config: in.Config, Spec: in.Spec, Catalog: in.Catalog, Engines: in.Engines})

	byPath := map[string][]manifest.Piece{}
	r := Report{Schema: Schema}
	rows := make([]*Row, 0, len(inUse))
	index := map[string]*Row{}
	counts := map[string]*cellCounts{}
	for _, e := range inUse {
		row := &Row{Engine: e}
		rows = append(rows, row)
		index[e] = row
		counts[e] = &cellCounts{}
	}
	for _, p := range m.Pieces {
		byPath[p.Path] = append(byPath[p.Path], p)
		switch p.Kind {
		case manifest.KindCatalogSkill:
			r.Catalog.Expected++
			if in.Exists(p.Path) {
				r.Catalog.Present++
			}
		case manifest.KindAgentFile, manifest.KindMainSessionFile:
			if row := index[p.Engine]; row != nil {
				row.Agents.Expected++
				if in.Exists(p.Path) {
					row.Agents.Present++
				}
			}
		}
	}

	for _, f := range in.Findings {
		p := Problem{Piece: f.Piece, Result: f.Result, Text: stripNext(f.Text), Next: f.Next}
		if p.Next == "" {
			p.Next = "next: gabo check"
		}
		// One finding is one problem: a piece several engines read names all of
		// them in the problem and counts once in each of their rows (S20).
		owners := attribute(f, byPath, inUse, in.Engines)
		p.Engine = strings.Join(owners, ", ")
		// A failure of an engine must reach a cell. A class status does not
		// count is named in the problem, so it never drops silently (S20).
		if f.Result == "fail" {
			for _, e := range owners {
				if !counts[e].add(f.Class) {
					p.Next = fmt.Sprintf("next: gabo status has no cell for class %q; report it as a gabo bug", f.Class)
				}
			}
		}
		r.Problems = append(r.Problems, p)
	}

	// Nothing check did not judge reads as ok or 0 (S20): the project-wide
	// judgement is check's own flag, and stale also needs a valid stamp, which
	// check reports with its "not-compared" finding.
	stampJudged := !slices.ContainsFunc(in.Findings, func(f Finding) bool { return f.Class == "not-compared" })
	judged := in.Judged
	for _, row := range rows {
		c := counts[row.Engine]
		if judged {
			row.Agents.Edited = ptr(c.edited)
			row.Agents.PreLock = ptr(c.preLock)
			row.Agents.Missing = ptr(c.missing)
			row.Agents.Orphan = ptr(c.orphan)
			row.Agents.NoRow = ptr(c.noRow)
			row.Agents.Model = ptr(c.model)
			row.Links = cell(c.links)
			row.Settings = cell(c.settings)
		} else {
			row.Links = notJudged
			row.Settings = notJudged
		}
		if judged && stampJudged {
			row.Agents.Stale = ptr(c.stale)
		}
		if judged {
			row.Agents.Unstamped = ptr(c.unstamped)
			row.Agents.Invalid = ptr(c.invalid)
		}
		row.Guard = guardCell(row.Engine, m)
		if c.guard > 0 {
			row.Guard = fmt.Sprintf("%d failing", c.guard)
		}
		row.Version = versionOf(row.Engine, in)
		row.Loads = loads(row.Engine, row.Version, in)
		if row.Version == notInstalled {
			r.Problems = append(r.Problems, Problem{Engine: row.Engine, Result: "warn",
				Text: "! not installed on this machine",
				Next: "next: install " + row.Engine + " on this machine, or gabo status shows its loads as not run"})
		}
		r.Engines = append(r.Engines, *row)
	}
	return r
}

// Failed reports whether a problem is a failure, which makes the exit code 1.
func (r Report) Failed() bool {
	for _, p := range r.Problems {
		if p.Result == "fail" {
			return true
		}
	}
	return false
}

// JSON returns the report as one indented JSON object (S20).
func (r Report) JSON() ([]byte, error) {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Text returns the printed state: one table row per engine, the project
// catalog, the problems each with its next line, and the stale footnote.
func (r Report) Text() string {
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "engine\tagents\tlinks\tsettings\tguard\tversion\tloads")
	for _, row := range r.Engines {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", row.Engine, agentsCell(row.Agents), row.Links, row.Settings, row.Guard, row.Version, row.Loads)
	}
	_ = tw.Flush()
	fmt.Fprintf(&b, "catalog: %d/%d skills present\n", r.Catalog.Present, r.Catalog.Expected)
	fmt.Fprintln(&b, "stale: agent files built with another gabo version; not judged without a valid catalog stamp, and a locked file is judged by its hash")
	for _, p := range r.Problems {
		if p.Engine != "" {
			fmt.Fprintf(&b, "%s: %s\n", p.Engine, p.Text)
		} else {
			fmt.Fprintln(&b, p.Text)
		}
		fmt.Fprintf(&b, "  %s\n", p.Next)
	}
	return b.String()
}

// notInstalled is the version cell of an engine with no installed version.
const notInstalled = "not installed"

// CountedClasses are the finding classes gabo status counts in a cell (S20).
// check.Classes must be a subset: a test in cmd/gabo fails otherwise.
var CountedClasses = []string{
	"edited", "pre-lock", "missing", "orphan", "no-row", "model", "stale",
	"unstamped", "not-compared", "invalid", "link", "settings", "main-session",
	"guard",
}

// cellCounts counts the failing findings of one engine by class.
type cellCounts struct {
	edited, preLock, missing, orphan, noRow, model, stale, unstamped, invalid int
	links, settings, guard                                                    int
}

// add counts one failing finding of class in its cell. It reports false for a
// class that has no cell.
func (c *cellCounts) add(class string) bool {
	switch class {
	case "edited":
		c.edited++
	case "pre-lock":
		c.preLock++
	case "missing":
		c.missing++
	case "orphan":
		c.orphan++
	case "no-row":
		c.noRow++
	case "model":
		c.model++
	case "stale":
		c.stale++
	case "unstamped":
		c.unstamped++
	case "invalid":
		c.invalid++
	case "not-compared":
		// Reads the stale cell as not judged (see stampJudged), not a count.
	case "link":
		c.links++
	case "settings", "main-session":
		c.settings++
	case "guard":
		c.guard++
	default:
		return false
	}
	return true
}

// attribute returns the engines in use a finding belongs to: the engine it
// names, or the engines that own or read its piece. A finding no engine
// owns is a project problem and returns none.
func attribute(f Finding, byPath map[string][]manifest.Piece, inUse []string, engines []manifest.Engine) []string {
	var out []string
	add := func(e string) {
		if slices.Contains(inUse, e) && !slices.Contains(out, e) {
			out = append(out, e)
		}
	}
	if f.Engine != "" {
		add(f.Engine)
		return out
	}
	for _, p := range byPath[f.Piece] {
		if p.Engine != "shared" {
			add(p.Engine)
			continue
		}
		for _, e := range readers(p, engines) {
			add(e)
		}
	}
	return out
}

// readers are the engines that read a shared piece: the engines of a shared
// skill directory, or the engines whose instructions file order holds the
// shared block.
func readers(p manifest.Piece, engines []manifest.Engine) []string {
	var out []string
	if p.Kind == manifest.KindMainSessionBlock {
		for _, e := range engines {
			if len(e.MainSessionFiles) > 0 {
				out = append(out, e.Name)
			}
		}
		return out
	}
	if strings.HasPrefix(p.Path, ".agents/skills/") {
		for _, e := range engines {
			if e.Name == engineconfig.Codex || e.Name == engineconfig.Opencode || e.Name == engineconfig.Pi {
				out = append(out, e.Name)
			}
		}
	}
	return out
}

// notJudged is the cell of a judgement check did not run (S20).
const notJudged = "not judged"

// ptr returns a pointer to n, for a count that is known.
func ptr(n int) *int { return &n }

// cell is "ok" or a count of failing findings.
func cell(n int) string {
	if n == 0 {
		return "ok"
	}
	return fmt.Sprintf("%d failing", n)
}

// guardCell reports the OpenCode stage-gate copy. gabo check does not judge
// it yet (intent 0047 T30), so the cell says so; other engines have none.
func guardCell(engine string, m manifest.Manifest) string {
	for _, p := range m.Pieces {
		if p.Kind == manifest.KindOpenCodeGuard && p.Engine == engine {
			return "not judged"
		}
	}
	return "-"
}

// versionOf is the installed version of an engine, or notInstalled.
func versionOf(engine string, in Input) string {
	if v := in.Versions[engine]; v != "" {
		return v
	}
	return notInstalled
}

// loads is the live-loading result of an engine: only the probe file speaks
// for it (D15). A probe of another engine version reads "not run for <version>".
func loads(engine, version string, in Input) string {
	if !in.ProbeFound {
		return "not run: no probe"
	}
	res, ok := in.Probe.Engine(engine)
	if !ok {
		return "not run: not probed"
	}
	if version == notInstalled {
		return "not run: not installed"
	}
	if res.Version != version {
		return "not run for " + version
	}
	statuses := []engineconfig.Status{res.Checks.SymlinkedAgent, res.Checks.NoModelInherits, res.Checks.LaunchModelChannel, res.Checks.PointerCanary}
	for _, s := range statuses {
		if s == engineconfig.Fail {
			return "fail"
		}
	}
	for _, s := range statuses {
		if reason := s.Reason(); reason != "" {
			return "not run: " + reason
		}
	}
	return "pass"
}

// stripNext removes an inline "; next: ..." step from a finding's text; the
// step is printed on its own line.
func stripNext(text string) string {
	if i := strings.Index(text, "; next: "); i >= 0 {
		return text[:i]
	}
	return text
}

// agentsCell is present/expected, then each nonzero failing class.
func agentsCell(a Agents) string {
	s := fmt.Sprintf("%d/%d", a.Present, a.Expected)
	var parts []string
	if a.Missing == nil {
		// check did not judge the project: the counts are not known.
		return s + " (not judged)"
	}
	switch {
	case a.Stale == nil:
		parts = append(parts, "stale not judged")
	case *a.Stale > 0:
		parts = append(parts, fmt.Sprintf("stale %d", *a.Stale))
	}
	for _, p := range []struct {
		name string
		n    *int
	}{{"edited", a.Edited}, {"pre-lock", a.PreLock}, {"missing", a.Missing}, {"orphan", a.Orphan}, {"no-row", a.NoRow}, {"model", a.Model}, {"unstamped", a.Unstamped}, {"invalid", a.Invalid}} {
		if *p.n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", p.name, *p.n))
		}
	}
	if len(parts) > 0 {
		s += " (" + strings.Join(parts, ", ") + ")"
	}
	return s
}
