package config

import (
	"slices"
	"strings"
)

// KeyClass is who owns a config key (intent 0034 S1).
type KeyClass string

// Key classes.
const (
	// ClassTeamLocked (A): the project file wins; user layers are ignored.
	ClassTeamLocked KeyClass = "A"
	// ClassTeamDefault (B): the project proposes, the user layers override.
	ClassTeamDefault KeyClass = "B"
	// ClassPersonal (C): user layers only; the project file is ignored.
	ClassPersonal KeyClass = "C"
)

// KeyClassEntry assigns a class to one key path, or, with a trailing ".*",
// to that key and everything below it.
type KeyClassEntry struct {
	Key   string
	Class KeyClass
}

// KeyClasses is the one key-class table. The schemas mirror it with an
// x-gabo-class annotation (TestKeyClassTableIsMirroredInSchemas). The
// engine-keyed role keys of models, effort and provider (intent 0035 S2) are
// added to the static entries below.
var KeyClasses = append(baseKeyClasses, engineRoleKeyClasses()...)

// engineRoleKeyClasses lists models, effort and provider for every engine and
// role: plan-reviewer and reviewer are class A, the other roles and default
// class B (intent 0035 D2).
func engineRoleKeyClasses() []KeyClassEntry {
	var out []KeyClassEntry
	for _, key := range []string{"models", "effort", "provider"} {
		for _, e := range ModelEngines {
			for _, r := range ModelRoles {
				class := ClassTeamDefault
				if slices.Contains(teamLockedRoles, r) {
					class = ClassTeamLocked
				}
				out = append(out, KeyClassEntry{key + "." + e + "." + r, class})
			}
		}
	}
	return out
}

// isEngineRoleKey reports a models, effort or provider key of the form
// <key>.<engine>.<role>.
func isEngineRoleKey(key string) bool {
	parts := strings.Split(key, ".")
	return len(parts) == 3 && slices.Contains([]string{"models", "effort", "provider"}, parts[0]) &&
		slices.Contains(ModelEngines, parts[1])
}

var baseKeyClasses = []KeyClassEntry{
	// A: team-locked. version, worktree.*, wave.* and slots.notifications
	// are not in the spec key map; they are team-owned shared policy.
	{"version", ClassTeamLocked},
	{"mode", ClassTeamLocked},
	{"repo.*", ClassTeamLocked},
	{"coder.*", ClassTeamLocked},
	{"review.*", ClassTeamLocked},
	{"worktree.*", ClassTeamLocked},
	{"reviewer.*", ClassTeamLocked},
	{"plan_change.*", ClassTeamLocked},
	{"wave.*", ClassTeamLocked},
	{"eval.*", ClassTeamLocked},
	{"locks.*", ClassTeamLocked},
	{"developers.*", ClassTeamLocked},
	{"runtimes.reviewer", ClassTeamLocked},
	{"slots.tasks", ClassTeamLocked},
	{"slots.repository_host", ClassTeamLocked},
	{"slots.memory", ClassTeamLocked},
	{"slots.methodology", ClassTeamLocked},
	{"slots.reviewer_placement", ClassTeamLocked},
	{"slots.notifications", ClassTeamLocked},
	{"models.reviewer", ClassTeamLocked},
	{"effort.reviewer", ClassTeamLocked},
	{"provider.reviewer", ClassTeamLocked},
	{"limits.*", ClassTeamLocked},
	{"limits.allowed_models", ClassTeamLocked},
	// Intent 0037 D2: the project answer to the badge question, decided once for the team.
	{"discoverability.badge", ClassTeamLocked},
	// B: team-default, user-overridable.
	{"runtimes.assistant", ClassTeamDefault},
	{"runtimes.coder", ClassTeamDefault},
	{"models.assistant", ClassTeamDefault},
	{"models.coder", ClassTeamDefault},
	// Intent 0047 S5, D4 (plan resolved decision 4): a user layer may pick
	// other tiers; they apply at launch only, never in a file.
	{"models.tiers.*", ClassTeamDefault},
	{"models.agents.*", ClassTeamDefault},
	{"effort.assistant", ClassTeamDefault},
	{"effort.coder", ClassTeamDefault},
	{"provider.assistant", ClassTeamDefault},
	{"provider.coder", ClassTeamDefault},
	{"parallelism", ClassTeamDefault},
	{"slots.agent_host", ClassTeamDefault},
	{"slots.direct_sessions", ClassTeamDefault},
	// C: personal; the order is the order of PersonalKeys.
	{"alias", ClassPersonal},
	{"interaction_level", ClassPersonal},
	{"tone", ClassPersonal},
	{"language", ClassPersonal},
	{"conventions", ClassPersonal},
	// Intent 0037 D2: the person's answer to the star question, in the user layer.
	{"discoverability.star", ClassPersonal},
	// Intent 0049 S16: the reading languages and place, asked once and kept in the user file.
	{"reading.languages", ClassPersonal},
	{"reading.place", ClassPersonal},
}

// ClassOf returns the class of a dotted key path, and false when the table
// does not know the key. The most specific entry wins: an exact key before
// a "<prefix>.*" entry, a longer prefix before a shorter one.
func ClassOf(key string) (KeyClass, bool) {
	best, bestLen := KeyClass(""), -1
	for _, e := range KeyClasses {
		n := -1
		switch prefix, wild := strings.CutSuffix(e.Key, ".*"); {
		case e.Key == key:
			n = len(e.Key) + 1
		case wild && (key == prefix || strings.HasPrefix(key, prefix+".")):
			n = len(prefix)
		}
		if n > bestLen {
			best, bestLen = e.Class, n
		}
	}
	return best, bestLen >= 0
}

// keysOfClass lists the exact keys of one class, in table order.
func keysOfClass(c KeyClass) []string {
	var out []string
	for _, e := range KeyClasses {
		if e.Class == c && !strings.HasSuffix(e.Key, ".*") {
			out = append(out, e.Key)
		}
	}
	return out
}
