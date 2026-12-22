package skills

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// Canonical prompt texts that replace a per-engine or per-agent difference of
// the spec 0047 section 0.2 inventory.
const (
	canonicalSkills        = "Skills: before any other work, load every skill your agent file names, unless your engine has already loaded them.\n\n" // P1
	canonicalID            = "the agent named in your agent file"
	canonicalRole          = ": your role is the one your agent file states. "
	canonicalEngine        = "engine <engine>` instead, where `<engine>` is your engine, as stated in your agent file."                                                      // P2
	canonicalReviewCommand = "gabo reviewer head <n> <sha>"                                                                                                                  // T20 (intent 0047 S11)
	canonicalTurns         = "Turn limit: read `wave.max_coder_turns` in `gabo.yaml` yourself; when it is set to <n>, stop at <n> turns and report STOPPED at turn limit.\n" // P6
	codexLaunch            = "You launch no agent except the fresh-context verifier below: you run"                                                                          // P5
	codexVerifierLead      = "- Before you open the PR, run the fresh-context verifier"                                                                                      // P5
)

var promptEngines = []string{"claude", "codex", "opencode", "pi"}

// reviewerScripts are the reviewer paths each runtime skill fills today (P3).
var reviewerScripts = map[string]struct{ path, doc string }{
	"claude":   {"${CLAUDE_CONFIG_DIR:-$HOME/.claude}/skills/gabo-reviewer/scripts/reviewer.sh", "gabo-runtime-claude/SKILL.md"},
	"codex":    {"$HOME/.agents/skills/gabo-reviewer/scripts/reviewer.sh", "gabo-runtime-codex/SKILL.md"},
	"opencode": {"${XDG_DATA_HOME:-$HOME/.local/share}/gabo/skills/gabo-reviewer/scripts/reviewer.sh", "gabo-runtime-opencode/references/build-steps.md"},
	"pi":       {"${GENTLE_PI_AGENT_HOME:-${PI_CODING_AGENT_DIR:-$HOME/.pi/agent}}/skills/gabo-reviewer/scripts/reviewer.sh", "gabo-runtime-pi/SKILL.md"},
}

type promptRow struct{ id, role, template, prompt string }

func promptRows(t *testing.T) []promptRow {
	t.Helper()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	var rows []promptRow
	for _, a := range spec.Agents {
		rows = append(rows, promptRow{a.ID, a.Role, a.Template, a.Prompt()})
	}
	m := spec.MainSession
	if m == nil {
		t.Fatal("no main_session entry")
	}
	return append(rows, promptRow{m.ID, m.Role, m.Template, m.Prompt()})
}

// TestCanonicalPromptForEveryRow: each agents.yaml row and the main session
// has exactly one embedded canonical prompt, every embedded prompt belongs to
// a row, and none holds a slot (intent 0047 S1, D11).
func TestCanonicalPromptForEveryRow(t *testing.T) {
	t.Parallel()
	spec, err := agentspec.Load(Catalog())
	if err != nil {
		t.Fatal(err)
	}
	if got := agentspec.CheckPrompts(agents.FS(), spec); len(got) != 0 {
		t.Fatalf("CheckPrompts on the embedded prompts = %+v", got)
	}
	used := map[string]bool{}
	for _, r := range promptRows(t) {
		used[r.prompt] = true
	}
	files, err := agents.Files()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !used[f.Path] {
			t.Errorf("%s/%s: no agents.yaml row uses it", agentspec.PromptsDir, f.Path)
		}
		if strings.Contains(string(f.Data), "{{") {
			t.Errorf("%s/%s: slot left in canonical prompt", agentspec.PromptsDir, f.Path)
		}
		_, notes := agents.Split(string(f.Data))
		for e := range notes {
			if !slices.Contains(promptEngines, e) {
				t.Errorf("%s: engine notes for unknown engine %q", f.Path, e)
			}
		}
	}
	if strings.HasPrefix(agentspec.PromptsDir, ".agents") {
		t.Fatalf("PromptsDir %q is discovered by Pi as agents", agentspec.PromptsDir)
	}
}

// TestCanonicalPromptEqualsTodaysRenderedBody is the S17 byte comparison:
// for every row and engine, the canonical prompt with that engine's notes
// applied equals the template as the runtime skill renders it today, once
// P1 (skills line), P2 (engine word), P3 (reviewer path: since intent 0047 T20
// the coder names `gabo reviewer head`, and its notes hold no path), P6
// (unset turn limit line), P7 (stamp lines) and the identity (carried by the
// agent file pointer) are taken out on both sides.
func TestCanonicalPromptEqualsTodaysRenderedBody(t *testing.T) {
	t.Parallel()
	docs := embeddedByPath(t)
	for e, r := range reviewerScripts {
		if !strings.Contains(docs[r.doc], "`"+r.path+"`") {
			t.Fatalf("%s: reviewer path of %s not in %s", e, r.path, r.doc)
		}
	}
	for _, r := range promptRows(t) {
		tpl := docs[path.Join(agentspec.Dir, r.template)]
		b, err := fs.ReadFile(agents.FS(), r.prompt)
		if err != nil {
			t.Fatalf("%s: %v", r.id, err)
		}
		for _, e := range promptEngines {
			want := renderToday(t, docs, tpl, r, e)
			got := applyCanonical(t, string(b), r, e)
			if got != want {
				t.Errorf("%s on %s: canonical prompt differs from today's rendered body\n--- canonical\n%s\n--- today\n%s", r.id, e, got, want)
			}
		}
	}
}

func isCoder(tpl string) bool { return strings.Contains(tpl, "{{reviewer_script}}") }

// renderToday fills tpl the way the runtime skill of engine e does today,
// without the stamp lines (P7) and with the turn limit unset (P6).
func renderToday(t *testing.T, docs map[string]string, tpl string, r promptRow, e string) string {
	t.Helper()
	const stamps = "gabo-version: {{gabo_version}}\ngabo-engine: {{engine}}\n\n"
	body, ok := strings.CutPrefix(tpl, stamps)
	if !ok {
		t.Fatalf("%s: template does not start with the stamp lines", r.id)
	}
	if isCoder(tpl) && e == "codex" {
		codex := docs["gabo-runtime-codex/SKILL.md"]
		body = strings.Replace(body, codexLaunch, fenced(t, codex, "codex-coder-launch"), 1)
		body = replaceLine(t, body, codexVerifierLead, fenced(t, codex, "codex-coder-verifier"))
	}
	if isCoder(tpl) {
		// T20 (intent 0047 S11): the review command is `gabo reviewer head`, with no bash and no script path.
		body = strings.NewReplacer(
			"one command through `bash`,", "one command,",
			`bash "{{reviewer_script}}" head`, "gabo reviewer head",
		).Replace(body)
	}
	body = strings.NewReplacer(
		"{{turn_limit_line}}\n", "",
		"{{id}}", r.id, "{{role}}", r.role, "{{engine}}", e,
		"{{methodology}}", "gabo-methodology", "{{adapter:tasks}}", "gabo-tasks",
		"{{adapter:repository_host}}", "gabo-repository-host", "{{adapter:memory}}", "gabo-memory",
		"{{reviewer_script}}", reviewerScripts[e].path,
	).Replace(body)
	if isCoder(tpl) && e == "opencode" {
		body = indentedText(t, docs["gabo-runtime-opencode/references/build-steps.md"]) + "\n\n" + body
	}
	return body
}

// applyCanonical reads a canonical prompt as the agent on engine e does: its
// common text with the identity of its row and the notes of e applied.
func applyCanonical(t *testing.T, prompt string, r promptRow, e string) string {
	t.Helper()
	common, notes := agents.Split(prompt)
	body, ok := strings.CutPrefix(common, canonicalSkills)
	if !ok {
		t.Fatalf("%s: canonical prompt does not start with the Skills line", r.id)
	}
	body = strings.NewReplacer(canonicalID, r.id, canonicalRole, ": "+r.role+" ",
		canonicalEngine, "engine "+e+"` instead.", canonicalTurns, "").Replace(body)
	n, has := notes[e]
	if has && strings.Contains(n, "/scripts/") {
		t.Fatalf("%s: engine notes of %s still hold a reviewer script path", r.id, e)
	}
	if !strings.Contains(body, canonicalReviewCommand) {
		if has {
			t.Fatalf("%s: engine notes without a review command", r.id)
		}
		return body
	}
	texts := fencedTexts(n)
	switch e {
	case "codex":
		if len(texts) != 2 {
			t.Fatalf("%s: codex notes hold %d text blocks, want 2", r.id, len(texts))
		}
		body = strings.Replace(body, codexLaunch, texts[0], 1)
		body = replaceLine(t, body, codexVerifierLead, texts[1])
	case "opencode":
		if len(texts) != 1 {
			t.Fatalf("%s: opencode notes hold %d text blocks, want 1", r.id, len(texts))
		}
		body = texts[0] + "\n\n" + body
	default:
		if len(texts) != 0 {
			t.Fatalf("%s: %s notes hold text blocks", r.id, e)
		}
	}
	return body
}

// fenced returns the body of the fenced block with the given info string.
func fenced(t *testing.T, doc, info string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "```"+info+"\n")
	if !ok {
		t.Fatalf("no fenced block %s", info)
	}
	text, _, _ := strings.Cut(rest, "\n```")
	return text
}

// fencedTexts returns the bodies of the ```text blocks of doc, in order.
func fencedTexts(doc string) []string {
	var out []string
	for {
		_, rest, ok := strings.Cut(doc, "```text\n")
		if !ok {
			return out
		}
		text, after, _ := strings.Cut(rest, "\n```")
		out, doc = append(out, text), after
	}
}

// indentedText returns the one indented ```text block of the OpenCode build
// steps (the P4 paragraph), dedented.
func indentedText(t *testing.T, doc string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "     ```text\n")
	if !ok {
		t.Fatal("no indented text block in the OpenCode build steps")
	}
	text, _, _ := strings.Cut(rest, "\n     ```")
	return strings.TrimSpace(text)
}

// replaceLine replaces the whole line that starts with lead.
func replaceLine(t *testing.T, body, lead, with string) string {
	t.Helper()
	i := strings.Index(body, "\n"+lead)
	if i < 0 {
		t.Fatalf("no line starts with %q", lead)
	}
	end := strings.IndexByte(body[i+1:], '\n')
	if end < 0 {
		return body[:i+1] + with
	}
	return body[:i+1] + with + body[i+1+end:]
}
