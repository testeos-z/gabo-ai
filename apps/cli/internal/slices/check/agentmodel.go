package check

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// piSubagentsFile is the Pi package's profile file: gabo writes the team model
// of each agent into its model_profiles (intent 0047 S9).
const piSubagentsFile = ".pi/subagents.json"

// readProbe returns the last engines probe (intent 0047 S14). A missing file is
// no probe; a malformed one is one failed line and no probe.
func (u *UseCase) readProbe(r *Report) engineconfig.Results {
	b, err := fs.ReadFile(u.project, engineconfig.ResultsPath)
	if errors.Is(err, fs.ErrNotExist) {
		return engineconfig.Results{}
	}
	var res engineconfig.Results
	if err == nil {
		err = json.Unmarshal(b, &res)
	}
	if err != nil {
		r.fail("✗ "+engineconfig.ResultsPath+": "+err.Error(), "next: gabo engines probe")
		return engineconfig.Results{}
	}
	return res
}

// expectedFileModel is the model an agent file of engine carries in a build of
// the resolver (intent 0047 S6, S8, D5, D13). Claude reads inherit: a tier
// reaches it at launch. OpenCode carries the team model, provider-qualified,
// only where the probe recorded no per-launch model channel. Codex and Pi carry
// none: Pi's model is in .pi/subagents.json. Only the project config is
// resolved, so a user-layer value never reaches the expectation.
func expectedFileModel(res config.Resolution, probe engineconfig.Results, engine, id string) string {
	switch engine {
	case "claude":
		return "inherit"
	case "opencode":
		if e, _ := probe.Engine(engine); e.Checks.LaunchModelChannel != engineconfig.Fail {
			return ""
		}
		m := res.ResolveTeamAgent(id, engine).Model
		if m == config.TierSession || !strings.Contains(m, "/") {
			return ""
		}
		return m
	}
	return ""
}

// checkAgentModel fails an agent file whose model key differs from the value
// the resolver gives it (intent 0047 S8, S16). A file with no key reads "".
// Pi's agent file has no native key row, so its model key is "model": a Pi
// file must carry none either.
func (u *UseCase) checkAgentModel(r *Report, res config.Resolution, probe engineconfig.Results, rt, id, file string) error {
	if rt == "pi" {
		// A Pi model is local state, whichever tool wrote it (intent 0047 S9,
		// owner answer L8): no Pi agent file's model is compared.
		return nil
	}
	keys, ok := config.NativeKeysFor(rt)
	if !ok || path.Ext(file) != agentFileExt(rt) {
		return nil
	}
	b, err := fs.ReadFile(u.project, file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	key := keys.ModelKey
	if key == "" {
		key = "model"
	}
	have := agentModelValue(rt, b, key)
	want := expectedFileModel(res, probe, rt, id)
	if have != want {
		r.failAt(Finding{Engine: rt, Piece: file, Class: "model"}, fmt.Sprintf("✗ %s model differs from gabo.yaml; next: gabo agents build", file),
			fmt.Sprintf("why: %s has %s, the resolver gives %s", file, modelOrNone(have), modelOrNone(want)))
	}
	return nil
}

// checkPiSubagents judges .pi/subagents.json model_profiles against the team
// config (intent 0047 S9, S16, owner answer L8). A model there is local state:
// it is kept on purpose, so a difference from the team config never fails the
// check. It prints one informational line for Pi and the exit code is kept. A
// file that cannot be read as JSON still fails. Keys that are not agent ids
// are never compared.
func (u *UseCase) checkPiSubagents(r *Report, res config.Resolution, ids []string) error {
	profiles := map[string]json.RawMessage{}
	b, err := fs.ReadFile(u.project, piSubagentsFile)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return fmt.Errorf("read %s: %w", piSubagentsFile, err)
	default:
		var top struct {
			ModelProfiles map[string]json.RawMessage `json:"model_profiles"`
		}
		if err := json.Unmarshal(b, &top); err != nil {
			r.fail("✗ "+piSubagentsFile+": "+err.Error(), "next: fix the file, then gabo agents build")
			return nil
		}
		profiles = top.ModelProfiles
	}
	differs := false
	for _, id := range ids {
		want := res.ResolveTeamAgent(id, "pi").Model
		if want == config.TierSession {
			want = ""
		}
		raw, has := profiles[id]
		var entry struct {
			Model string `json:"model"`
		}
		if has {
			_ = json.Unmarshal(raw, &entry)
		}
		if has == (want != "") && (!has || entry.Model == want) {
			continue
		}
		differs = true
		break
	}
	if differs {
		r.warnAt(Finding{Engine: "pi", Piece: piSubagentsFile, Class: "model"},
			"pi: "+piSubagentsFile+" differs from the team models of gabo.yaml; a local model is kept")
	}
	return nil
}

func modelOrNone(s string) string {
	if s == "" {
		return "no model"
	}
	return s
}

// agentFileExt is the extension of an engine's agent file: TOML for Codex,
// Markdown for the others. A file of another extension is no agent file of the
// engine, so its model is not read.
func agentFileExt(engine string) string {
	if engine == "codex" {
		return ".toml"
	}
	return ".md"
}

// agentModelValue reads the model an agent file of engine carries under key:
// a top-level TOML string for Codex, a frontmatter scalar for the others.
func agentModelValue(engine string, b []byte, key string) string {
	if engine == "codex" {
		return strings.TrimSpace(tomlString(b, key))
	}
	switch v := frontmatterValue(b, key).(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(v)
	default:
		return fmt.Sprint(v)
	}
}

// checkModelKeys fails a team value no engine accepts (intent 0035 A1.2,
// A1.4): effort.claude.<role> outside the Claude vocabulary, and a bare
// models.opencode.<role> with no provider from the value or from
// provider.opencode.<role>, which OpenCode drops silently. It also fails a
// models.tiers.claude value of any layer that is no alias (intent 0047 S8, D13).
func (u *UseCase) checkModelKeys(r *Report, res config.Resolution) {
	for _, e := range res.ClaudeTierErrors() {
		r.fail("✗ "+e.Error(), "next: fix or remove the key in the config file that sets it")
	}
	var reported []string
	once := func(key string) bool {
		if slices.Contains(reported, key) {
			return false
		}
		reported = append(reported, key)
		return true
	}
	for _, role := range config.ModelRoles {
		if e := res.TeamRoleValue(config.KindEffort, "claude", role); e.Value != "" &&
			!slices.Contains(config.ClaudeEfforts, e.Value) && once(e.Key) {
			r.fail(fmt.Sprintf("✗ %s: %q is not one of %s", e.Key, e.Value, strings.Join(config.ClaudeEfforts, ", ")),
				NextFixConfig)
		}
		m := res.TeamRoleValue(config.KindModels, "opencode", role)
		if m.Value == "" || strings.Contains(m.Value, "/") {
			continue
		}
		if p := res.TeamRoleValue(config.KindProvider, "opencode", role); p.Value == "" && once(m.Key+" "+role) {
			r.fail(fmt.Sprintf("✗ %s: %q has no provider, and OpenCode drops an agent file whose model has none", m.Key, m.Value),
				"next: write provider/model, or set provider.opencode."+role+", then rerun gabo check")
		}
	}
}
