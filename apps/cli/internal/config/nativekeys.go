package config

import (
	"fmt"
	"regexp"
	"strings"
)

// NativeKeys is one engine's row of the native-key table (intent 0035 S4, S5,
// S12, D3): the key its agent file reads the model from, the key it reads the
// effort from, and the channel a launch can carry a model through.
type NativeKeys struct {
	// ModelKey is the key of the agent file that names the model.
	ModelKey string
	// EffortKey is the key of the agent file that names the effort.
	EffortKey string
	// LaunchChannel names the per-launch model channel, "" when the engine
	// has none (S5: then a user value is ignored with a warning).
	LaunchChannel string
}

// nativeKeys is the one table of native keys and launch channels. A row is
// added by the task that probed its engine and cites that probe in the
// engine's runtime skill: no row is written without one (S12).
var nativeKeys = map[string]NativeKeys{
	// Claude Code 2.1.336, probes.md section Claude rows a to c: frontmatter
	// model and effort; the Agent tool takes a model alias, never a full ID.
	"claude": {ModelKey: "model", EffortKey: "effort", LaunchChannel: "Agent tool model parameter (alias only)"},
	// codex-cli 0.173.0, probes.md section Codex rows a to c: agent TOML model
	// and model_reasoning_effort; a launch takes codex exec -m and -c.
	"codex": {ModelKey: "model", EffortKey: "model_reasoning_effort", LaunchChannel: "codex exec -m <model>; -c model_reasoning_effort=<value>"},
	// OpenCode v2.4.4, probes.md section OpenCode rows a to c: frontmatter model
	// is provider/model with an optional #variant; effort is that variant, so
	// no effort key; opencode run --model takes the same value.
	"opencode": {ModelKey: "model", EffortKey: "", LaunchChannel: "opencode run --model provider/model#variant"},
	// Pi 1.8.0 with gentle-pi 5.1.0, probes.md section Pi rows a and b: the
	// package reads a frontmatter model and thinking, and subagent_run takes
	// no model; gabo uses neither (owner decision on #976, option B, intent
	// 0035 S6, D5): the row is empty, nothing is written and no launch
	// carries a model, so the owner sets it in the Pi profile.
	"pi": {},
}

// NativeKeysFor returns the row of an engine, and false when its probe task has
// not filled one or the engine is unknown.
func NativeKeysFor(engine string) (NativeKeys, bool) {
	k, ok := nativeKeys[engine]
	return k, ok
}

// agentRole maps an agent id of agents.yaml (gabo-<role>) to its role in
// ModelRoles; the pseudo-role default and the reviewer, a script skill with no
// agent file (intent 0035 D9), are not agents.
// agentRoleAliases are the agent ids that do not follow gabo-<role>: the code
// worker and its alias for one minor release (intent 0041 S9, D3) take the
// coder role.
var agentRoleAliases = map[string]string{"gabo-worker-coder": "coder", "gabo-coder": "coder"}

// agentAliases are the spec agents that are an alias of another spec agent
// for one minor release (intent 0041 S9): gabo-coder resolves to
// gabo-worker-coder. While an alias exists here, its tier follows its
// target's unless models.agents names the alias itself (intent 0047 T12,
// carried from T5).
var agentAliases = map[string]string{"gabo-coder": "gabo-worker-coder"}

func agentRole(id string) (string, bool) {
	if role, ok := agentRoleAliases[id]; ok {
		return role, true
	}
	role, ok := strings.CutPrefix(id, "gabo-")
	if !ok || role == "default" || role == "reviewer" {
		return "", false
	}
	for _, r := range ModelRoles {
		if r == role {
			return role, true
		}
	}
	return "", false
}

// TeamModelSetting returns the native model key and the team value a runtime
// writes into the agent file of agentID for engine (intent 0035 S4, D3). The
// team value is the project layer's (gabo.yaml) alone, resolved as the role
// resolver does inside one layer, so a user or project-local value never
// reaches a committed file. ok is false, and nothing is written, when the
// engine has no row, the id is no agent, or the team value is unset.
func (r Resolution) TeamModelSetting(engine, agentID string) (key, value string, ok bool) {
	return r.teamSetting(KindModels, engine, agentID)
}

// TeamEffortSetting is TeamModelSetting for the effort: the native effort key
// of the engine and the team value of effort.<engine>.<role> then
// effort.<engine>.default (intent 0035 S4, D3).
func (r Resolution) TeamEffortSetting(engine, agentID string) (key, value string, ok bool) {
	return r.teamSetting(KindEffort, engine, agentID)
}

// ClaudeEfforts is the vocabulary of the Claude subagent frontmatter effort key
// (probes.md section Claude row c, spec A1.2).
var ClaudeEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// TeamRoleValue is the value of kind for (engine, role) in the team layer
// alone, with the dotted key that set it (intent 0035 S9: drift and the
// validity of a team value never read a user layer).
func (r Resolution) TeamRoleValue(kind RoleKind, engine, role string) RoleValue {
	return r.resolveRole(kind, engine, role, true)
}

func (r Resolution) teamSetting(kind RoleKind, engine, agentID string) (key, value string, ok bool) {
	keys, has := NativeKeysFor(engine)
	role, isAgent := agentRole(agentID)
	if !has || !isAgent || keys.ModelKey == "" {
		return "", "", false
	}
	v := r.resolveRole(kind, engine, role, true)
	if v.Value == "" {
		return "", "", false
	}
	if kind == KindEffort {
		// An engine with no effort key (OpenCode folds it into the model
		// variant) writes no separate effort line.
		if keys.EffortKey == "" {
			return "", "", false
		}
		return keys.EffortKey, v.Value, true
	}
	if engine == "opencode" {
		value, ok := r.opencodeModel(role, v.Value, true)
		if !ok {
			return "", "", false
		}
		return keys.ModelKey, value, true
	}
	return keys.ModelKey, v.Value, true
}

// opencodeModel builds the OpenCode model value of a role, from the team layer
// alone with teamOnly (T3 probe, Implications for T11): a model with no provider (no "/") is
// joined from provider.opencode.<role> then its default, and with none set
// nothing is written, since OpenCode drops an agent whose model has no
// provider; effort.opencode.<role> is appended as #<effort> unless the model
// already carries a variant.
func (r Resolution) opencodeModel(role, model string, teamOnly bool) (string, bool) {
	if !strings.Contains(model, "/") {
		p := r.resolveRole(KindProvider, "opencode", role, teamOnly)
		if p.Value == "" {
			return "", false
		}
		model = p.Value + "/" + model
	}
	if !strings.Contains(model, "#") {
		if e := r.resolveRole(KindEffort, "opencode", role, teamOnly); e.Value != "" {
			model += "#" + e.Value
		}
	}
	return model, true
}

// plainScalar matches a value a YAML plain scalar holds as written; a # after
// the first character is no comment (OpenCode's provider/model#variant).
var plainScalar = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/@#-]*$`)

// FrontmatterLine returns "key: value" for an agent file frontmatter, with the
// value single-quoted (quotes doubled) when it is not a plain scalar.
func FrontmatterLine(key, value string) string {
	if plainScalar.MatchString(value) {
		return key + ": " + value
	}
	return key + ": '" + strings.ReplaceAll(value, "'", "''") + "'"
}

// TOMLLine returns key = "value" for an agent file in TOML, the value written
// as a basic string: backslash, quote and control characters escaped.
func TOMLLine(key, value string) string {
	var b strings.Builder
	for _, c := range value {
		switch {
		case c == '\\':
			b.WriteString(`\\`)
		case c == '"':
			b.WriteString(`\"`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\r':
			b.WriteString(`\r`)
		case c < 0x20 || c == 0x7f:
			fmt.Fprintf(&b, `\u%04X`, c)
		default:
			b.WriteRune(c)
		}
	}
	return key + ` = "` + b.String() + `"`
}
