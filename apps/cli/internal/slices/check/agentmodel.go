package check

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// checkAgentModel fails an agent file whose model setting differs from the team
// value of its (engine, role) in gabo.yaml (intent 0035 S9, T13). The native
// key and the value come from the one table and resolver the runtimes build
// with (config.TeamModelSetting); a user-layer value is never compared, and an
// engine with no row (Pi) has no key to compare. An unset team value equals a
// file with no key.
func (u *UseCase) checkAgentModel(r *Report, res config.Resolution, rt, id, file string) error {
	keys, ok := config.NativeKeysFor(rt)
	if !ok {
		return nil
	}
	b, err := fs.ReadFile(u.project, file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	_, want, _ := res.TeamModelSetting(rt, id)
	have := agentModelValue(rt, b, keys.ModelKey)
	if have != want {
		r.fail("✗ agent "+id+" model differs from gabo.yaml; next: rebuild the agents",
			fmt.Sprintf("why: %s has %s, gabo.yaml has %s", file, modelOrNone(have), modelOrNone(want)))
	}
	return nil
}

func modelOrNone(s string) string {
	if s == "" {
		return "no model"
	}
	return s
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
