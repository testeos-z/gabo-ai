package config

import (
	"slices"
	"strings"
)

// RoleRow is one row of `gabo config show` for an engine-keyed role value
// (intent 0035 S11, D7, D9): the dotted key, its effective value, the layer
// that set it and how the value is applied.
type RoleRow struct {
	Key     string
	Value   string
	Source  string
	Channel string
}

// Apply channels of a role value.
const (
	ChannelAgentFile = "agent file"
	ChannelLaunch    = "launch"
)

// ClaudeAliases are the model aliases the Claude Agent tool takes; a full model
// ID is not one (spec A1.2).
var ClaudeAliases = []string{"sonnet", "opus", "haiku", "fable"}

// ParseRoleKey splits a key of the form <models|effort|provider>.<engine>.<role>.
func ParseRoleKey(key string) (kind RoleKind, engine, role string, ok bool) {
	p := strings.Split(key, ".")
	if len(p) != 3 {
		return "", "", "", false
	}
	kind = RoleKind(p[0])
	if !slices.Contains(roleKinds, kind) || !slices.Contains(ModelEngines, p[1]) || !slices.Contains(ModelRoles, p[2]) {
		return "", "", "", false
	}
	return kind, p[1], p[2], true
}

// RoleRow returns the row of one (kind, engine, role): the effective value and
// source of the resolver and the channel that applies it. An unset value has an
// empty channel.
func (r Resolution) RoleRow(kind RoleKind, engine, role string) RoleRow {
	v := r.ResolveRole(kind, engine, role)
	row := RoleRow{Key: string(kind) + "." + engine + "." + role, Value: v.Value, Source: v.Source}
	if v.Value != "" {
		row.Channel = r.roleChannel(kind, engine, role, v)
	}
	return row
}

// RoleRows lists the row of every (kind, engine, role) that has a value, in the
// order models, effort, provider, then engine and role order. The pseudo-role
// default is not listed: its value shows in the rows of the roles it backs.
func (r Resolution) RoleRows() []RoleRow {
	var out []RoleRow
	for _, kind := range roleKinds {
		for _, engine := range ModelEngines {
			for _, role := range ModelRoles {
				if role == "default" {
					continue
				}
				if row := r.RoleRow(kind, engine, role); row.Value != "" {
					out = append(out, row)
				}
			}
		}
	}
	return out
}

// roleChannel says how a value reaches the engine (intent 0035 S5, S6, D7, D9,
// A1): a team value is written to the agent file, a user-layer value is carried
// by the per-launch channel, and the rest is "not applied" with the reason.
func (r Resolution) roleChannel(kind RoleKind, engine, role string, v RoleValue) string {
	switch {
	case role == "reviewer":
		return "not applied: no reviewer agent"
	case role == "default":
		return "not applied: fallback for the roles with no value of their own"
	case engine == "pi":
		return "not applied: set it in your Pi profile"
	}
	user := v.Source == SourceLocal || v.Source == SourceUser
	switch kind {
	case KindModels:
		if engine == "opencode" && !strings.Contains(v.Value, "/") && r.ResolveRole(KindProvider, engine, role).Value == "" {
			return "not applied: no provider for the model name"
		}
		return r.applyChannel(engine, role, v.Value, kind, user)
	case KindEffort:
		switch engine {
		case "claude":
			if !user {
				return "not applied: a team effort is not written to the Claude agent file"
			}
		case "opencode":
			m := r.ResolveRole(KindModels, engine, role).Value
			switch {
			case m == "":
				return "not applied: no model value to carry the #variant"
			case strings.Contains(m, "#"):
				return "not applied: the model value already carries a #variant"
			}
			c := r.applyChannel(engine, role, v.Value, kind, user)
			if strings.HasPrefix(c, "not applied") {
				return c
			}
			return c + " (#variant of the model value)"
		}
		return r.applyChannel(engine, role, v.Value, kind, user)
	default:
		if engine != "opencode" {
			return "not applied: provider is read only by opencode"
		}
		return r.applyChannel(engine, role, v.Value, kind, user)
	}
}

func (r Resolution) applyChannel(engine, role, value string, kind RoleKind, user bool) string {
	if !user {
		return ChannelAgentFile
	}
	switch engine {
	case "claude":
		if kind == KindModels && !slices.Contains(ClaudeAliases, value) {
			return "not applied at launch: alias only"
		}
	case "opencode":
		// gabo builds every OpenCode agent as a subagent except the main
		// session's assistant (primary): --model reaches primary agents only.
		if role != "assistant" {
			return "not applied at launch: subagent-mode agent"
		}
	}
	return ChannelLaunch
}
