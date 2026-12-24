package initcmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	projectconfig "github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// noConfigLine is printed instead of the engine step when the project has
// no gabo.yaml yet (intent 0006 S10, D8).
const noConfigLine = "engine integration: no gabo.yaml yet; after your agent writes it, run gabo init again"

// ErrEngineFailures makes init exit 1 after the report when gabo.yaml cannot
// give the engine set or an engine line is a ✗ (intent 0006 S5, S10, D10).
// The catalog and reviewer work of the same run is kept.
var ErrEngineFailures = errors.New("engine integration failed; fix the ✗ lines above and run gabo init again")

// engineFiles is the one project file init writes per full-tier engine
// (S2, S3, S7); OpenCode's config is found by loadOpencodeConfigs.
var engineFiles = map[string]string{
	engineconfig.Claude: engineconfig.ClaudeSettings,
	engineconfig.Codex:  engineconfig.CodexConfigPath,
	engineconfig.Pi:     engineconfig.PiSettings,
}

// piListDeadline bounds `pi list` (intent 0016 PD3).
var piListDeadline = 5 * time.Second

// engineSet reads the engine set and the assistant engines from the
// runtimes mapping of gabo.yaml (S1; intent 0010 D1): the set is
// engineconfig.Engines of the roles (intent 0013 S2) in the fixed order of
// engineconfig.Set. runtimes.assistant is one engine or a list; every
// listed engine is an assistant engine whose main-session key gabo writes
// (intent 0013 S3). It needs only YAML and that mapping, not a fully valid
// config.
func engineSet(b []byte) ([]string, []string, error) {
	var doc struct {
		Runtimes yaml.Node `yaml:"runtimes"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, nil, fmt.Errorf("cannot be read as YAML (%v)", err)
	}
	if doc.Runtimes.Kind != yaml.MappingNode {
		return nil, nil, errors.New("has no runtimes mapping")
	}
	var rt struct {
		Coder     string                    `yaml:"coder"`
		Reviewer  string                    `yaml:"reviewer"`
		Assistant projectconfig.RuntimeList `yaml:"assistant"`
	}
	if err := doc.Runtimes.Decode(&rt); err != nil {
		return nil, nil, fmt.Errorf("runtimes cannot be read (%v)", err)
	}
	var assistants []string
	for _, a := range rt.Assistant {
		assistants = append(assistants, strings.TrimSpace(string(a)))
	}
	return engineconfig.Set(engineconfig.Engines(rt.Coder, rt.Reviewer, assistants)...), assistants, nil
}

// configMode returns the mode key of gabo.yaml (intent 0023 S5, D4); empty
// when the key is absent or not a string, which writes no guardrails file.
// engineSet has already read the YAML.
func configMode(b []byte) string {
	var doc struct {
		Mode string `yaml:"mode"`
	}
	_ = yaml.Unmarshal(b, &doc)
	return strings.TrimSpace(doc.Mode)
}

// engineStep runs each engine's rule in set order and writes each changed
// engine file. A refused or failed engine gets its ✗ line and the next
// engine still runs (S5, D10). Then it removes the gabo main-session value
// from the file of each engine outside the set (intent 0010 S4, D2); a
// listed assistant engine is always in the set, so its value stays (intent
// 0013 D7). It reads and writes only project files.
func (u *UseCase) engineStep(set, assistants []string, mode, version string) engineconfig.Report {
	var report engineconfig.Report
	for _, engine := range set {
		report.Sections = append(report.Sections, u.integrateEngine(engine, assistants, mode, version))
	}
	report.Sections = append(report.Sections, u.removeMainSession(set, assistants, version)...)
	return report
}

func (u *UseCase) integrateEngine(engine string, assistants []string, mode, version string) engineconfig.Section {
	in := engineconfig.Input{Files: map[string][]byte{}, Version: version, Assistants: assistants, Mode: mode}
	file, owns := engineFiles[engine]
	fail := func(reason string) engineconfig.Section {
		return engineconfig.Section{Engine: engine, Lines: []string{engineconfig.FailurePrefix + " " + file + ": " + reason}}
	}
	if owns {
		if reason := u.refuseEngineFile(file); reason != "" {
			return fail(reason)
		}
		b, err := u.store.ReadFile(u.path(file))
		switch {
		case err == nil:
			in.Files[file] = b
		case !errors.Is(err, fs.ErrNotExist):
			return fail(fmt.Sprintf("cannot read it (%v); fix it and run gabo init again", err))
		}
	}
	if engine == engineconfig.Pi {
		in.PiPackage, in.PiProbeFailed, in.PiUnconfirmed = u.piPackage()
	}
	if engine == engineconfig.Claude {
		// The rule only needs to know whether the main session's agent is built (S8).
		if _, err := u.store.Lstat(u.path(engineconfig.ClaudeAgentFile)); err == nil {
			in.Files[engineconfig.ClaudeAgentFile] = nil
		}
	}
	var writable []string // the already checked files this engine may write
	if owns {
		writable = []string{file}
	}
	if engine == engineconfig.Opencode {
		in.OpencodeGuardCurrent = u.guardCopy()
		if mode, err := u.store.Lstat(u.path(engineconfig.OpencodeStageGate)); err == nil {
			// A link is never read: it may lead out of the project. The empty
			// stand-in is no copy gabo wrote, so the rule keeps it and blocks the entry.
			if mode&fs.ModeSymlink != 0 {
				in.Files[engineconfig.OpencodeStageGate] = []byte{}
			} else if b, err := u.store.ReadFile(u.path(engineconfig.OpencodeStageGate)); err == nil {
				in.Files[engineconfig.OpencodeStageGate] = b
			}
		}
		if _, err := u.store.Lstat(u.path(engineconfig.OpencodeAgentFile)); err == nil {
			in.Files[engineconfig.OpencodeAgentFile] = nil
		}
		var reason string
		if writable, file, reason = u.loadOpencodeConfigs(&in, assistants); reason != "" {
			return fail(reason)
		}
	}
	var guard engineconfig.Result
	var guardWritable []string
	if engine == engineconfig.Pi {
		guard, guardWritable = u.guardrailsStep(&in)
	}
	report, writes := engineconfig.Integrate([]string{engine}, in)
	section := report.Sections[0]
	section.Lines = append(section.Lines, guard.Section.Lines...)
	for path, b := range guard.Writes {
		writes[path] = b
	}
	writable = append(writable, guardWritable...)
	if _, ok := writes[engineconfig.OpencodeStageGate]; ok {
		writable = append(writable, engineconfig.OpencodeStageGate)
	}
	// Removals come before any write: a copy that stays would load with the
	// entry the same run writes, so a failed removal writes nothing here (D24).
	var failed, done []string
	for _, p := range report.Removals {
		if err := u.removeFile(p); err != nil {
			failed = append(failed, engineconfig.FailurePrefix+" "+p+": cannot remove it ("+err.Error()+"); fix it and run gabo init again")
			continue
		}
		done = append(done, "removed "+p+": an untouched copy of the stage gate")
	}
	if len(failed) > 0 {
		// Nothing of the engine is written, so its write lines would claim a
		// change that did not happen: the section keeps only the failures.
		return engineconfig.Section{Engine: engine, Lines: failed}
	}
	section.Lines = append(section.Lines, done...)
	section.Lines = append(section.Lines, u.writeEngineFiles(writes, writable)...)
	return section
}

// guardCatalogPath is the stage-gate copy in the catalog, relative to CatalogDir.
const guardCatalogPath = "gabo-runtime-opencode/plugins/gabo-stage-gate.js"

// guardCopy returns the stage-gate copy the catalog of this binary holds, or nil.
func (u *UseCase) guardCopy() []byte {
	i := slices.IndexFunc(u.files, func(f File) bool { return f.Path == guardCatalogPath })
	if i < 0 {
		return nil
	}
	return u.files[i].Data
}

// removeFile deletes the project file name and checks that it is gone (S12).
func (u *UseCase) removeFile(name string) error {
	p := u.path(name)
	if err := u.store.RemoveAll(p); err != nil {
		return err
	}
	if _, err := u.store.Lstat(p); !errors.Is(err, fs.ErrNotExist) {
		if err == nil {
			return errors.New("it is still there")
		}
		return err
	}
	return nil
}

// guardrailsStep runs the S5 rule of intent 0023 for pi in gabo.yaml mode
// auto (D4): it reads the guardrails file into in, unless its directory or
// the file is refused, and returns the rule's result with the files it may
// write. Any other mode reads and refuses nothing, so it writes nothing and
// prints nothing.
func (u *UseCase) guardrailsStep(in *engineconfig.Input) (engineconfig.Result, []string) {
	if in.Mode != engineconfig.ModeAuto {
		return engineconfig.Result{}, nil
	}
	file := engineconfig.GuardrailsFile
	if reason := u.refuseEngineFile(file); reason != "" {
		return engineconfig.Result{Section: engineconfig.Section{Lines: []string{engineconfig.FailurePrefix + " " + file + ": " + reason}}}, nil
	}
	b, err := u.store.ReadFile(u.path(file))
	switch {
	case err == nil:
		in.Files[file] = b
	case !errors.Is(err, fs.ErrNotExist):
		line := fmt.Sprintf("%s %s: cannot read it (%v); fix it and run gabo init again", engineconfig.FailurePrefix, file, err)
		return engineconfig.Result{Section: engineconfig.Section{Lines: []string{line}}}, nil
	}
	return engineconfig.Guardrails(*in), []string{file}
}

// piPackage runs the subagent-package check of intent 0016 S1 and D1: `pi
// list` under piListDeadline, then gentle-shell on PATH, which counts only
// when `pi list` ran and exited 0 (S1). It reports found, and separately
// whether the probe itself failed: a `pi list` that is missing, fails or
// outlives the deadline, or a missing probe, is a probe failure (issue
// #905), not a confirmed absence, gentle-shell or not. An exit-0 run that
// names a package gabo does not recognize is unconfirmed, not refused
// (intent 0045 S3, D3). Only an exit-0 run with none of these is genuinely
// missing.
func (u *UseCase) piPackage() (found, probeFailed, unconfirmed bool) {
	if u.s.Pi == nil {
		return false, true, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), piListDeadline)
	defer cancel()
	out, ok := u.s.Pi.PiList(ctx)
	if !ok {
		return false, true, false
	}
	if engineconfig.PiListNamesPackage(out) || u.s.Pi.GentleShellOnPath() {
		return true, false, false
	}
	if engineconfig.PiListNamesUnrecognizedPackage(out) {
		return false, false, true
	}
	return false, false, false
}

// loadOpencodeConfigs reads the OpenCode configs the rule may change
// (intent 0010 S2, S4; intent 0015 S8): with OpenCode a listed assistant
// engine, the first existing one (else the new .opencode/opencode.json),
// which must not be refused, since it gets default_agent; with OpenCode not
// listed in a non-empty runtimes.assistant, every existing one that is not
// refused, for the default_agent removal (intent 0013 D7). gabo never reads
// or writes experimental.subagent_depth. It returns the files that may be
// written, in lookup order, or the refused or unreadable file and why.
func (u *UseCase) loadOpencodeConfigs(in *engineconfig.Input, assistants []string) ([]string, string, string) {
	target := engineconfig.OpencodeNewConfig
	for _, p := range engineconfig.OpencodeConfigs {
		if _, err := u.store.Lstat(u.path(p)); err == nil || u.refuseEngineFile(p) != "" {
			target = p
			break
		}
	}
	if reason := u.refuseEngineFile(target); reason != "" {
		return nil, target, reason
	}
	b, err := u.store.ReadFile(u.path(target))
	switch {
	case err == nil:
		in.Files[target] = b
	case !errors.Is(err, fs.ErrNotExist):
		return nil, target, fmt.Sprintf("cannot read it (%v); fix it and run gabo init again", err)
	}
	// The target holds the credential deny rules in every case (intent 0028
	// S8); with OpenCode not listed, the other configs also lose gabo's
	// default_agent value (intent 0013 D7).
	writable := []string{target}
	if engineconfig.Unlisted(assistants, engineconfig.Opencode) {
		for _, p := range u.readRemovable(in, engineconfig.OpencodeConfigs) {
			if p != target {
				writable = append(writable, p)
			}
		}
	}
	return writable, "", ""
}

// readRemovable reads each of files that is not refused into in and returns
// those it read. A missing, refused or unreadable file is skipped: gabo init
// only clears its own value from them.
func (u *UseCase) readRemovable(in *engineconfig.Input, files []string) []string {
	var read []string
	for _, file := range files {
		if u.refuseEngineFile(file) != "" {
			continue
		}
		if b, err := u.store.ReadFile(u.path(file)); err == nil {
			in.Files[file] = b
			read = append(read, file)
		}
	}
	return read
}

// writeEngineFiles writes each changed file that is in writable, in
// writable order, and returns a ✗ line for each failed write.
func (u *UseCase) writeEngineFiles(writes map[string][]byte, writable []string) []string {
	var lines []string
	for _, file := range writable {
		data, ok := writes[file]
		if !ok {
			continue
		}
		if err := u.store.WriteFile(u.path(file), data); err != nil {
			lines = append(lines, engineconfig.FailurePrefix+" "+file+": cannot write it ("+err.Error()+"); fix it and run gabo init again")
		}
	}
	return lines
}

// removeMainSession reads the files of each engine outside set that has a
// main-session removal and writes the files the removal changes. gabo init
// no longer integrates those engines, so a refused, missing or unreadable
// file is left alone without a line; only a failed write is a ✗ line.
func (u *UseCase) removeMainSession(set, assistants []string, version string) []engineconfig.Section {
	in := engineconfig.Input{Files: map[string][]byte{}, Version: version, Assistants: assistants}
	read := map[string][]string{}
	for _, engine := range engineconfig.Set(engineconfig.Claude, engineconfig.Codex, engineconfig.Opencode, engineconfig.Pi) {
		if engineconfig.Removable(engine) && !slices.Contains(set, engine) {
			read[engine] = u.readRemovable(&in, engineconfig.RemovalFiles(engine))
		}
	}
	report, writes := engineconfig.Remove(set, in)
	for i, section := range report.Sections {
		report.Sections[i].Lines = append(section.Lines, u.writeEngineFiles(writes, read[section.Engine])...)
	}
	return report.Sections
}

// refuseEngineFile returns why file must not be written: its engine
// directory or the file is a symlink or of the wrong kind (S5). Empty means
// the file may be read and written.
func (u *UseCase) refuseEngineFile(file string) string {
	checks := []struct {
		rel string
		dir bool
	}{{path.Dir(file), true}, {file, false}}
	if checks[0].rel == "." { // a file at the project root has no engine directory
		checks = checks[1:]
	}
	for _, p := range checks {
		mode, err := u.store.Lstat(u.path(p.rel))
		name := p.rel
		if !p.dir {
			name = "it"
		}
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return ""
		case err != nil:
			return fmt.Sprintf("cannot stat %s (%v); fix it and run gabo init again", p.rel, err)
		case mode&fs.ModeSymlink != 0:
			return name + " is a symlink; gabo init writes only inside the project, so replace it with a real " + kind(p.dir) + " and run gabo init again"
		case p.dir && !mode.IsDir():
			return name + " is not a directory; move it away and run gabo init again"
		case !p.dir && !mode.IsRegular():
			return "not a regular file; move it away and run gabo init again"
		}
	}
	return ""
}

func kind(dir bool) string {
	if dir {
		return "directory"
	}
	return "file"
}
