package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const runtimeBuilder = "gabo-runtime-builder/SKILL.md"

func runtimeBuilderDoc(t *testing.T) string {
	t.Helper()
	b, err := content.ReadFile(runtimeBuilder)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func mustContain(t *testing.T, doc string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", runtimeBuilder, s)
		}
	}
}

// The builder researches from verified sources only (PRD R35): official docs
// first, rechecked against the installed version and its CLI help, a cited
// source and version for every fact, one concrete question when unclear, and
// doc links asked for when it has no web access or documentation MCP.
func TestRuntimeBuilderResearchesVerifiedSources(t *testing.T) {
	t.Parallel()
	mustContain(t, runtimeBuilderDoc(t),
		"official documentation first", "`<engine> --version`", "`<engine> --help`",
		"source URL and the version", "one concrete question",
		"no web access and no documentation MCP", "ask the owner for the documentation links",
		"never from memory",
	)
}

// An engine without subagents and skills, or an equivalent, is refused with
// the UX_UI section 4 message, and the engine is never installed or upgraded.
func TestRuntimeBuilderRefusesUnsupportedEngines(t *testing.T) {
	t.Parallel()
	mustContain(t, runtimeBuilderDoc(t),
		"✗ cannot add a runtime for <engine>",
		"why: it has no subagent and skill support, or an equivalent",
		"next: use Claude Code, Pi or another engine with subagents and skills",
		"Never install or upgrade the engine",
	)
}

// The builder proves the build before it saves the skill: probe agent, then
// the spec agents, then gabo check, and only then the runtime skill, written
// outside the catalog copy so gabo init never removes it, with its agent_dir.
func TestRuntimeBuilderBuildsBeforeItWrites(t *testing.T) {
	t.Parallel()
	doc := runtimeBuilderDoc(t)
	mustContain(t, doc,
		"`.gabo/runtimes/gabo-runtime-<engine>/SKILL.md`", "`metadata.agent_dir`",
		"`gabo init` never removes it", "Never place `gabo-reviewer` in the project",
		"`gabo-runtime-claude`", "`gabo-runtime-pi`", "`gabo agents build --engine <engine>`",
	)
	_, steps, ok := strings.Cut(doc, "## Build Steps")
	if !ok {
		t.Fatalf("%s: no ## Build Steps section", runtimeBuilder)
	}
	steps, _, _ = strings.Cut(steps, "\n## ")
	last := -1
	for _, s := range []string{"**Build.**", "**Probe.**", "**Check.**", "**Write the runtime skill.**"} {
		i := strings.Index(steps, s)
		if i < 0 {
			t.Errorf("## Build Steps: missing step %s", s)
			continue
		}
		if i < last {
			t.Errorf("## Build Steps: step %s out of order", s)
		}
		last = i
	}
}

// engineConfigRule is the narrowed engine-config rule every runtime skill
// carries (intent 0004 S8, D7, section 5): gabo writes only the engine keys it
// needs to operate, at project level only, merged, reported and verified by
// gabo check, and never the user's global engine config.
var engineConfigRule = []string{
	"gabo writes only the engine keys it needs to operate",
	"at project level only",
	"merged with the existing project config",
	"reports what it wrote",
	"verified by `gabo check`",
	"never the user's global engine config",
}

// assertEngineConfigRule checks that doc carries the narrowed rule and none
// of the retired blanket bans.
func assertEngineConfigRule(t *testing.T, name, doc string, retired ...string) {
	t.Helper()
	for _, s := range engineConfigRule {
		if !strings.Contains(doc, s) {
			t.Errorf("%s: missing %q", name, s)
		}
	}
	for _, s := range retired {
		if strings.Contains(doc, s) {
			t.Errorf("%s: still carries the retired rule %q", name, s)
		}
	}
}

// A runtime skill the builder writes declares where its agent files keep
// their skill list and name, in the forms gabo check reads (intent 0008 D1).
func TestRuntimeBuilderTeachesAgentPlaces(t *testing.T) {
	t.Parallel()
	doc := runtimeBuilderDoc(t)
	_, shape, ok := strings.Cut(doc, "## Runtime Skill Shape")
	if !ok {
		t.Fatalf("%s: no ## Runtime Skill Shape section", runtimeBuilder)
	}
	shape, _, _ = strings.Cut(shape, "\n## ")
	mustContain(t, shape, "`metadata.agent_skills`", "`metadata.agent_name`",
		"`frontmatter:<key>`", "`toml:<key>`", "`line:<prefix>`")
}

// Spec 0009 D5 and S7: a new runtime skill declares its main-session entry in
// metadata.main_session, as the four shipped runtime skills do, or reports
// that its engine has none (a flexible-tier engine then gets one warning).
func TestRuntimeBuilderTeachesTheMainSessionMetadata(t *testing.T) {
	t.Parallel()
	mustContain(t, runtimeBuilderDoc(t),
		"`metadata.main_session`",
		"`kind: agent` with `config` and `key`",
		"`kind: block` with `files`",
		"report that `<engine>` has no main-session entry",
	)
}

// runtimeBuilderLine returns the first line of the builder skill that holds
// marker, or fails the test.
func runtimeBuilderLine(t *testing.T, marker string) string {
	t.Helper()
	for _, l := range strings.Split(runtimeBuilderDoc(t), "\n") {
		if strings.Contains(l, marker) {
			return l
		}
	}
	t.Fatalf("%s: no line holds %q", runtimeBuilder, marker)
	return ""
}

// intent 0015 S6, D7: how the main session launches an agent is an engine
// fact for the refusal and the probe, not a capability row.
func TestRuntimeBuilderKeepsLaunchOutOfTheCapabilities(t *testing.T) {
	t.Parallel()
	doc := runtimeBuilderDoc(t)
	mustContainIn(t, runtimeBuilder, doc,
		"how the main session launches an agent",
		"no capability row (intent 0015 D7)",
	)
	mustLackIn(t, runtimeBuilder, doc, "the `subagents` row and the probe")
}

// intent 0017 S1, S2, PD2 (plan T3): step 7 names the engine pattern, stops
// only on the three rejections gabo check gives a builder engine (the name,
// the role and the skill), and runs gabo check for every other failure as
// before. It no longer says the installed gabo accepts only the runtimes its
// message lists.
func TestRuntimeBuilderStopsOnlyOnTheThreeRejections(t *testing.T) {
	t.Parallel()
	step5 := runtimeBuilderLine(t, "5. **Check.**")
	mustContainIn(t, runtimeBuilder+" step 5", step5,
		"`^[a-z][a-z0-9-]*$`",
		"lower case letters, digits and `-`, starting with a letter",
		"the same name as in `gabo.yaml` and in `gabo-runtime-<engine>`",
		"rejects the name as malformed",
		"rejects the role (`runtimes.reviewer` accepts only `claude`, `codex`, `pi` and `opencode`)",
		"rejects the skill (its message names `gabo-runtime-<engine>`)",
		"fix every failure this change caused and rerun until it passes",
	)
	mustLackIn(t, runtimeBuilder+" step 5", step5,
		"the installed gabo accepts only the runtimes its message lists")
}

// readRepoDoc returns a file of the repository, relative to its root.
func readRepoDoc(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// lineStartingWith returns the first line of doc that starts with prefix,
// or fails the test.
func lineStartingWith(t *testing.T, name, doc, prefix string) string {
	t.Helper()
	for _, l := range strings.Split(doc, "\n") {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	t.Fatalf("%s: no line starts with %q", name, prefix)
	return ""
}

// intent 0017 S1, S3, PD6 (plan T3): the user docs say a builder engine is
// accepted without a release. runtimes.coder and runtimes.assistant accept any
// engine name of the pattern that has a valid runtime skill, runtimes.reviewer
// accepts only the four engines, and no user doc still defers the flexible tier
// to intent 0005.
func TestUserDocsSayBuilderEnginesAreAccepted(t *testing.T) {
	t.Parallel()
	compat := readRepoDoc(t, "docs/compatibility.md")
	_, accepted, ok := strings.Cut(compat, "- **Accepted engine names.**")
	if !ok {
		t.Fatal("docs/compatibility.md: no Accepted engine names bullet")
	}
	accepted, _, _ = strings.Cut(accepted, "\n- **")
	mustContainIn(t, "docs/compatibility.md Accepted engine names", accepted,
		"`^[a-z][a-z0-9-]*$`",
		"`runtimes.coder` and `runtimes.assistant` also accept any other engine name of the pattern", "that has a valid runtime skill in `.gabo/skills/` or `.gabo/runtimes/`",
		"with no Go change and no gabo-ai release",
		"`runtimes.reviewer` accepts only `claude`, `codex`, `pi` and `opencode`",
		"`✗ runtime <engine> has no runtime skill gabo-runtime-<engine>`",
	)
	mustLackIn(t, "docs/compatibility.md Accepted engine names", accepted, "I0005", "(#176)")

	flexible := lineStartingWith(t, "docs/compatibility.md", compat, "- **Flexible**:")
	mustContainIn(t, "docs/compatibility.md Flexible bullet", flexible,
		"`gabo.yaml` accepts its name in `runtimes.coder` and `runtimes.assistant` once its runtime skill exists",
		"and not in `runtimes.reviewer`")
	mustLackIn(t, "docs/compatibility.md Flexible bullet", flexible, "does not accept such an engine name yet")

	row := lineStartingWith(t, "docs/compatibility.md", compat, "| any other engine | flexible |")
	mustContainIn(t, "docs/compatibility.md engine table row", row, "| any other engine | flexible | yes | yes | no |")
	mustLackIn(t, "docs/compatibility.md engine table row", row, "planned")

	readme := readRepoDoc(t, "README.md")
	rrow := lineStartingWith(t, "README.md", readme, "| any other engine | flexible |")
	mustContainIn(t, "README.md engine table row", rrow,
		"`gabo.yaml` accepts its name in `runtimes.coder` and `runtimes.assistant` once `gabo-runtime-builder` has written its runtime skill",
		"`runtimes.reviewer` takes only the four")
	mustLackIn(t, "README.md engine table row", rrow, "planned", "I0005")

	bullet := lineStartingWith(t, "README.md", readme, "- **Flexible tier.**")
	mustContainIn(t, "README.md Flexible tier bullet", bullet,
		"without a Go change or a release",
		"`gabo.yaml` accepts its name in `runtimes.coder` and `runtimes.assistant` once its runtime skill exists",
		"`runtimes.reviewer` accepts only the four")
	mustLackIn(t, "README.md Flexible tier bullet", bullet, "I0005", "planned")
}
