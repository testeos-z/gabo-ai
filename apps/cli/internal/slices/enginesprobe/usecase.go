// Package enginesprobe is the engine conformance probe (intent 0047 S14,
// D12): it checks each installed engine in a scratch project under the user's
// home and records the results in .gabo/engines.probe.json, which the agent
// renderer and `gabo models resolve` read. The file is committed team data.
package enginesprobe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
)

// ResultsPath is the probe results file, relative to the project root.
const ResultsPath = ".gabo/engines.probe.json"

// Status is the result of one check: pass, fail or "not run: <reason>".
type Status string

const (
	Pass Status = "pass"
	Fail Status = "fail"

	notRunPrefix = "not run: "
)

// NotRun returns the status of a check that did not run, with its reason.
func NotRun(reason string) Status { return Status(notRunPrefix + reason) }

// Reason returns the reason of a not-run status, or "" for pass and fail.
func (s Status) Reason() string {
	r, ok := strings.CutPrefix(string(s), notRunPrefix)
	if !ok {
		return ""
	}
	return r
}

func (s Status) valid() bool { return s == Pass || s == Fail || s.Reason() != "" }

// Checks holds the four S14 checks of one engine.
type Checks struct {
	// SymlinkedAgent is check (a): a symlinked agent file loads.
	SymlinkedAgent Status `json:"symlinked_agent"`
	// NoModelInherits is check (b): an agent with no model inherits the session model.
	NoModelInherits Status `json:"no_model_inherits"`
	// LaunchModelChannel is check (c): the per-launch model channel exists for subagents.
	LaunchModelChannel Status `json:"launch_model_channel"`
	// PointerCanary is check (d): a thin-pointer agent reads its canonical prompt.
	PointerCanary Status `json:"pointer_canary"`
}

func allNotRun(reason string) Checks {
	s := NotRun(reason)
	return Checks{s, s, s, s}
}

func (c Checks) normalized() Checks {
	for _, p := range []*Status{&c.SymlinkedAgent, &c.NoModelInherits, &c.LaunchModelChannel, &c.PointerCanary} {
		if !p.valid() {
			*p = NotRun("not reported")
		}
	}
	return c
}

func (c Checks) line() string {
	return fmt.Sprintf("symlinked_agent %s, no_model_inherits %s, launch_model_channel %s, pointer_canary %s",
		c.SymlinkedAgent, c.NoModelInherits, c.LaunchModelChannel, c.PointerCanary)
}

// EngineResult is the last probe result of one engine.
type EngineResult struct {
	Version string `json:"version"`
	Checks  Checks `json:"checks"`
}

// Results is the content of .gabo/engines.probe.json.
type Results struct {
	Engines map[string]EngineResult `json:"engines"`
}

// Engine returns the last result of one engine; ok is false when it was never probed.
func (r Results) Engine(name string) (EngineResult, bool) {
	e, ok := r.Engines[name]
	return e, ok
}

// Read returns the last probe results of the project. A missing file is "no
// probe": found is false and err is nil. A malformed file is an error naming it.
func Read(fsys kernel.FileSystem, project string) (res Results, found bool, err error) {
	b, err := fsys.ReadFile(filepath.Join(project, ResultsPath))
	if errors.Is(err, fs.ErrNotExist) {
		return Results{}, false, nil
	}
	if err != nil {
		return Results{}, false, fmt.Errorf("read %s: %w", ResultsPath, err)
	}
	if err := json.Unmarshal(b, &res); err != nil {
		return Results{}, false, fmt.Errorf("parse %s: %w", ResultsPath, err)
	}
	return res, true, nil
}

// Options locate the project and the user's home.
type Options struct {
	Project string // project root holding .gabo/
	Home    string // the user's home; scratch projects live under it
	TempDir string // the system temp dir; a home under it is refused
}

// UseCase runs the probe.
type UseCase struct {
	fs      kernel.FileSystem
	scratch Scratch
	drivers []Driver
	opts    Options
}

// NewUseCase returns a probe over the given engine drivers, in output order.
func NewUseCase(fsys kernel.FileSystem, scratch Scratch, drivers []Driver, opts Options) *UseCase {
	return &UseCase{fs: fsys, scratch: scratch, drivers: drivers, opts: opts}
}

// ScratchDir returns the scratch project of one engine under home.
func ScratchDir(home, engine string) string {
	return filepath.Join(home, ".local", "share", "gabo", "probe", engine)
}

// Run probes every engine, or only the one named, writes the merged results
// (other engines keep their last result) and returns one line per probed
// engine. A check that fails or does not run is a result, not an error.
func (u *UseCase) Run(ctx context.Context, only string) ([]string, error) {
	drivers, err := u.selected(only)
	if err != nil {
		return nil, err
	}
	if err := u.checkHome(); err != nil {
		return nil, err
	}
	res, _, err := Read(u.fs, u.opts.Project)
	if err != nil {
		return nil, err
	}
	if res.Engines == nil {
		res.Engines = map[string]EngineResult{}
	}
	var lines []string
	for _, d := range drivers {
		r, line, err := u.probe(ctx, d)
		if err != nil {
			return nil, err
		}
		res.Engines[d.Engine()] = r
		lines = append(lines, line)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(res); err != nil {
		return nil, err
	}
	if err := u.fs.WriteFile(filepath.Join(u.opts.Project, ResultsPath), buf.Bytes()); err != nil {
		return nil, fmt.Errorf("write %s: %w", ResultsPath, err)
	}
	return lines, nil
}

func (u *UseCase) probe(ctx context.Context, d Driver) (EngineResult, string, error) {
	name := d.Engine()
	notRun := func(version, reason string) (EngineResult, string, error) {
		return EngineResult{Version: version, Checks: allNotRun(reason)}, name + ": not run: " + reason, nil
	}
	version, ok, err := d.Version(ctx)
	if errors.Is(err, ErrUnconnected) {
		return notRun("", "por conectar")
	}
	if err != nil {
		return notRun("", "probe error: "+err.Error())
	}
	if !ok {
		return notRun("", "not installed")
	}
	dir := ScratchDir(u.opts.Home, name)
	if err := u.scratch.Prepare(dir); err != nil {
		return EngineResult{}, "", fmt.Errorf("prepare scratch project %s: %w", dir, err)
	}
	trusted, err := d.Trusted(ctx, dir)
	if err != nil {
		return notRun(version, "probe error: "+err.Error())
	}
	if !trusted {
		return notRun(version, "trust "+dir+" first")
	}
	checks, err := d.Probe(ctx, dir)
	if err != nil {
		return notRun(version, "probe error: "+err.Error())
	}
	checks = checks.normalized()
	return EngineResult{Version: version, Checks: checks}, name + " " + version + ": " + checks.line(), nil
}

func (u *UseCase) selected(only string) ([]Driver, error) {
	if only == "" {
		return u.drivers, nil
	}
	names := make([]string, 0, len(u.drivers))
	for _, d := range u.drivers {
		if d.Engine() == only {
			return []Driver{d}, nil
		}
		names = append(names, d.Engine())
	}
	return nil, fmt.Errorf("unknown engine %q; known engines: %s", only, strings.Join(names, ", "))
}

// checkHome refuses a scratch location outside a real home: the scratch
// project lives under the user's home, never under the temp dir.
func (u *UseCase) checkHome() error {
	h := filepath.Clean(u.opts.Home)
	if u.opts.Home == "" || !filepath.IsAbs(h) {
		return fmt.Errorf("no absolute home directory for the scratch project (got %q)", u.opts.Home)
	}
	if t := u.opts.TempDir; t != "" {
		t = filepath.Clean(t)
		if h == t || strings.HasPrefix(h, t+string(filepath.Separator)) {
			return fmt.Errorf("home %s is under the temp dir %s; the scratch project must live under the user's home", h, t)
		}
	}
	return nil
}
