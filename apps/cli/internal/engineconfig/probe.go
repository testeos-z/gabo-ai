package engineconfig

import (
	"fmt"
	"strings"
)

// The engines probe results (intent 0047 S14, D12): the pure types of
// .gabo/engines.probe.json. The probe itself and its file I/O live in
// internal/slices/enginesprobe; the agent renderer and the check read the
// results through these types, so neither imports the probe's command.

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

// AllNotRun is the result of an engine whose probe did not run.
func AllNotRun(reason string) Checks {
	s := NotRun(reason)
	return Checks{s, s, s, s}
}

// Normalized replaces each missing or unknown status with a not-run one.
func (c Checks) Normalized() Checks {
	for _, p := range []*Status{&c.SymlinkedAgent, &c.NoModelInherits, &c.LaunchModelChannel, &c.PointerCanary} {
		if !p.valid() {
			*p = NotRun("not reported")
		}
	}
	return c
}

// Line is the one-line summary of the checks the probe prints.
func (c Checks) Line() string {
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
