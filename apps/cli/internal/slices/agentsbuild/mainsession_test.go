package agentsbuild_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/agentsbuildtest"
)

// mainBlock is the block the build writes for the specYAML main session
// (id gabo-assistant, role "Talks to the owner."): the opening scope and
// session-engine lines of intent 0013 S16 kept, then one pointer to the
// canonical prompt (intent 0047 S3, F5).
const mainBlock = "<!-- GABO_ASSISTANT_START -->\n" +
	"Scope: this block applies only to the owner's interactive main session. A session started with a role prompt (any gabo agent, a reviewer prompt) or run headless (`codex exec`, `pi --print`) ignores this block and keeps its role.\n" +
	"Session engine: loaded by Codex, this session's engine is `codex`; loaded by Pi, it is `pi`.\n" +
	"\n" +
	"You are gabo-assistant (Talks to the owner.). Before any other step, read and follow .gabo/agents/gabo-assistant.md.\n" +
	"<!-- GABO_ASSISTANT_END -->\n"

const oldBlock = "<!-- GABO_ASSISTANT_START -->\nold text\n<!-- GABO_ASSISTANT_END -->\n"

// blockRenderers returns the fake Codex and Pi renderers with the
// instructions-file order of their runtime skills (metadata.main_session
// files of gabo-runtime-codex and gabo-runtime-pi).
func blockRenderers() []agentsbuild.Renderer {
	codex := agentsbuildtest.NewRenderer("codex")
	codex.Traits.MainSessionFiles = []string{"AGENTS.override.md", "AGENTS.md"}
	pi := agentsbuildtest.NewRenderer("pi")
	pi.Traits.MainSessionFiles = []string{"AGENTS.override.md", "AGENTS.md", "CLAUDE.md"}
	return []agentsbuild.Renderer{codex, pi}
}

func sharedFiles(set agentsbuild.Set) []agentsbuild.File {
	var out []agentsbuild.File
	for _, f := range set.Files {
		if f.Shared {
			out = append(out, f)
		}
	}
	return out
}

// Both block engines in one build produce exactly one instructions file
// with one lock row (agent gabo-assistant); only the bytes between the
// markers change.
func TestMainSessionBlockSharedByBothEngines(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{
		"gabo.yaml":                      gaboYAML("codex", "[codex, pi]", ""),
		"AGENTS.md":                      "# Project\n\n" + oldBlock + "user tail\n",
		"CLAUDE.md":                      "# Claude\n\n" + oldBlock,
		".gabo/agents/gabo-assistant.md": "RULE assistant.\n",
	})
	set := build(t, p, "", blockRenderers()...)
	shared := sharedFiles(set)
	if len(shared) != 1 || shared[0].Path != "AGENTS.md" || !slices.Contains(p.Writes, "AGENTS.md") {
		t.Fatalf("shared files = %+v, writes = %v", shared, p.Writes)
	}
	if len(shared[0].Entries) != 1 || shared[0].Entries[0].Agent != "gabo-assistant" ||
		string(shared[0].Entries[0].Data) != mainBlock {
		t.Fatalf("entries = %+v", shared[0].Entries)
	}
	if got, want := content(p, "AGENTS.md"), "# Project\n\n"+strings.TrimSuffix(mainBlock, "\n")+"\nuser tail\n"; got != want {
		t.Fatalf("AGENTS.md =\n%s\nwant\n%s", got, want)
	}
	if got := content(p, "CLAUDE.md"); got != "# Claude\n\n"+oldBlock {
		t.Fatalf("CLAUDE.md changed:\n%s", got)
	}
	r := rows(t, p)["AGENTS.md#gabo-assistant"]
	if r.Engine != "codex" || r.SHA256 != agentslock.Hash([]byte(mainBlock)) || r.BodyMode != "" {
		t.Fatalf("lock row = %+v", r)
	}
	if len(mainBlock) > 2048 {
		t.Fatalf("block is %d bytes, want at most 2048", len(mainBlock))
	}
}

// Each block engine alone, and both together, write the identical block
// bytes into the one instructions file they share; a build for one engine
// never alters the other files of the order.
func TestMainSessionBlockEachEngineAlone(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		assistant string
		coder     string
		only      string
		files     map[string]string
		wantPath  string
	}{
		{"codex alone creates AGENTS.md", "codex", "codex", "", nil, "AGENTS.md"},
		{"pi alone creates AGENTS.md", "pi", "pi", "", nil, "AGENTS.md"},
		{"pi alone uses an existing CLAUDE.md", "pi", "pi", "", map[string]string{"CLAUDE.md": "# Claude\n"}, "CLAUDE.md"},
		{"codex alone ignores CLAUDE.md and creates AGENTS.md", "codex", "codex", "codex", map[string]string{"CLAUDE.md": "# Claude\n\n" + oldBlock}, "AGENTS.md"},
		{"both ignore CLAUDE.md alone and create AGENTS.md", "[codex, pi]", "codex", "", map[string]string{"CLAUDE.md": "# Claude\n\n" + oldBlock}, "AGENTS.md"},
		{"override wins for both", "[codex, pi]", "codex", "", map[string]string{"AGENTS.override.md": "# Local\n", "AGENTS.md": "# Project\n\n" + oldBlock}, "AGENTS.override.md"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{"gabo.yaml": gaboYAML(tc.coder, tc.assistant, "")}
			for k, v := range tc.files {
				files[k] = v
			}
			p := project(files)
			set := build(t, p, tc.only, blockRenderers()...)
			shared := sharedFiles(set)
			if len(shared) != 1 || shared[0].Path != tc.wantPath {
				t.Fatalf("shared = %+v, writes = %v", shared, p.Writes)
			}
			if len(shared[0].Entries) != 1 || string(shared[0].Entries[0].Data) != mainBlock {
				t.Fatalf("entries = %+v", shared[0].Entries)
			}
			if n := strings.Count(content(p, tc.wantPath), "<!-- GABO_ASSISTANT_START -->"); n != 1 {
				t.Fatalf("%s holds %d blocks", tc.wantPath, n)
			}
			for path, before := range tc.files {
				if path == "gabo.yaml" || path == tc.wantPath {
					continue
				}
				if content(p, path) != before {
					t.Fatalf("%s changed:\n%s", path, content(p, path))
				}
				if slices.Contains(p.Writes, path) {
					t.Fatalf("%s was written", path)
				}
			}
			if _, ok := rows(t, p)[tc.wantPath+"#gabo-assistant"]; !ok {
				t.Fatalf("no lock row for %s: %v", tc.wantPath, rows(t, p))
			}
			// A repeat build is byte-identical (markers are replaced in place).
			before := content(p, tc.wantPath)
			build(t, p, tc.only, blockRenderers()...)
			if content(p, tc.wantPath) != before {
				t.Fatal("second build changed the block file")
			}
		})
	}
}

func TestMainSessionBlockAppendsAfterOneBlankLine(t *testing.T) {
	t.Parallel()
	for name, doc := range map[string]string{
		"with newline":    "# Mine\n",
		"without newline": "# Mine",
		"blank separated": "# Mine\n\n",
		"empty":           "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := project(map[string]string{
				"gabo.yaml": gaboYAML("codex", "codex", ""),
				"AGENTS.md": doc,
			})
			build(t, p, "", blockRenderers()...)
			want := mainBlock
			if doc != "" {
				want = strings.TrimRight(doc, "\n") + "\n\n" + mainBlock
			}
			if got := content(p, "AGENTS.md"); got != want {
				t.Fatalf("AGENTS.md =\n%q\nwant\n%q", got, want)
			}
		})
	}
}

func TestMainSessionBlockRefusesBrokenMarkersBeforeAnyWrite(t *testing.T) {
	t.Parallel()
	for name, doc := range map[string]string{
		"duplicated": oldBlock + "\n" + oldBlock,
		"partial":    "<!-- GABO_ASSISTANT_START -->\nno end\n",
		"reversed":   "<!-- GABO_ASSISTANT_END -->\n<!-- GABO_ASSISTANT_START -->\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			p := project(map[string]string{
				"gabo.yaml": gaboYAML("codex", "codex", ""),
				"AGENTS.md": doc,
			})
			lock := &kerneltest.AgentsLock{}
			_, err := agentsbuild.NewUseCase(p.Tree, p, lock, blockRenderers(), "1").Run("")
			if err == nil || !strings.Contains(err.Error(), "AGENTS.md") {
				t.Fatalf("Run error = %v", err)
			}
			if len(p.Writes) != 0 || lock.Saves != 0 {
				t.Fatalf("wrote %v, lock saves %d", p.Writes, lock.Saves)
			}
		})
	}
}

// No block engine listed as assistant writes an AGENTS.md block, and a build
// never writes a settings key (intent 0010 stays with gabo init). CLAUDE.md
// is the links step's file (intent 0047 T13), not the block's, so it is not
// checked here.
func TestMainSessionBlockOnlyForAListedBlockEngine(t *testing.T) {
	t.Parallel()
	p := project(map[string]string{"gabo.yaml": gaboYAML("claude", "claude", "")})
	renderers := append(blockRenderers(), fakes()[2]) // claude fake, main-session file
	set := build(t, p, "", renderers...)
	if shared := sharedFiles(set); len(shared) != 0 {
		t.Fatalf("shared = %+v", shared)
	}
	for _, w := range p.Writes {
		if strings.Contains(w, "settings") || w == "AGENTS.md" {
			t.Fatalf("wrote %s", w)
		}
	}
}

// The main-session file of a file engine (OpenCode here) is rendered like
// any agent: its body is the one pointer line of S3.
func TestMainSessionFilePointsToTheCanonicalPrompt(t *testing.T) {
	t.Parallel()
	oc := agentsbuildtest.NewRenderer("opencode")
	oc.Traits.MainSessionFile = true
	p := project(map[string]string{"gabo.yaml": gaboYAML("opencode", "opencode", "")})
	build(t, p, "", oc)
	got := content(p, ".opencode/agents/gabo-assistant.md")
	want := "You are gabo-assistant (Talks to the owner.). Engine: opencode. Before any other step, read and follow " +
		".gabo/agents/gabo-assistant.md, including its \"Engine notes: opencode\" section. Skills: gabo-cycle.\n"
	if !strings.HasSuffix(got, want) {
		t.Fatalf("assistant file =\n%s\nwant suffix\n%s", got, want)
	}
}
