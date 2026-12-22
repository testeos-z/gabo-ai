package agentsbuild

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// The markers around the scoped main-session block (spec 0009 S3), and its
// size ceiling (intent 0013 S16; intent 0047 T14).
const (
	assistantStart   = "<!-- GABO_ASSISTANT_START -->"
	assistantEnd     = "<!-- GABO_ASSISTANT_END -->"
	maxBlockBytes    = 2048
	blockCreateFile  = "AGENTS.md"
	blockScopeLine   = "Scope: this block applies only to the owner's interactive main session. A session started with a role prompt (any gabo agent, a reviewer prompt) or run headless (`codex exec`, `pi --print`) ignores this block and keeps its role."
	blockEngineLine  = "Session engine: loaded by Codex, this session's engine is `codex`; loaded by Pi, it is `pi`."
)

// MainSessionBlock returns the scoped block for a main session with no
// agent file (Codex and Pi, spec F5): the scope paragraph and the
// session-engine line of intent 0013 S16 kept verbatim, then one pointer
// to the canonical prompt (intent 0047 S3). It names no engine, so Codex
// and Pi share the identical bytes in the one instructions file they both
// read. The block ends in a newline.
func MainSessionBlock(m agentspec.MainSessionEntry) []byte {
	return []byte(fmt.Sprintf("%s\n%s\n%s\n\nYou are %s (%s). Before any other step, read and follow %s/%s.\n%s\n",
		assistantStart, blockScopeLine, blockEngineLine,
		m.ID, m.Role, agentspec.PromptsDir, m.Prompt(), assistantEnd))
}

// mainSessionBlock adds the one shared block file of the build set: the
// engines of engines that are listed in runtimes.assistant and declare
// MainSessionFiles contribute one order, and the file is the first of the
// common order that exists (created as AGENTS.md when none does). One
// file and one lock row (agent m.ID) result, whichever of those engines
// the build covers — a --engine subset never removes or alters another
// engine's instructions files. The settings keys stay with gabo init
// (intent 0010): this step writes no settings file.
func (s *Set) mainSessionBlock(in Inputs, engines []string) error {
	m := in.Spec.MainSession
	if m == nil {
		return nil
	}
	block := MainSessionBlock(*m)
	if len(block) > maxBlockBytes {
		return fmt.Errorf("main-session block is %d bytes, want at most %d", len(block), maxBlockBytes)
	}
	type blockEngine struct {
		name  string
		files []string
	}
	var owners []blockEngine
	for _, name := range engines {
		if !slices.Contains(in.assistants(), name) {
			continue
		}
		i := slices.IndexFunc(in.Renderers, func(r Renderer) bool { return r.Engine().Name == name })
		if i < 0 {
			continue // reported as por conectar by the caller loop
		}
		if files := in.Renderers[i].Engine().MainSessionFiles; len(files) > 0 {
			owners = append(owners, blockEngine{name, files})
		}
	}
	if len(owners) == 0 {
		return nil
	}
	// The shared file must be one every owner reads: the common files of
	// their orders, in the first owner's order (Codex before Pi in the
	// fixed engine order). No common file falls back to that order.
	order := slices.Clone(owners[0].files)
	for _, o := range owners[1:] {
		order = slices.DeleteFunc(order, func(p string) bool { return !slices.Contains(o.files, p) })
	}
	if len(order) == 0 {
		order = owners[0].files
	}
	target := ""
	for _, p := range order {
		if _, ok := in.Current[p]; ok {
			target = p
			break
		}
	}
	if target == "" {
		target = blockCreateFile
		if !slices.Contains(order, target) {
			target = order[0]
		}
	}
	if node := in.Current[target]; node.Link != "" {
		return fmt.Errorf("%s: is a symlink; the main-session block is not written through it", target)
	}
	data, err := spliceMainSessionBlock(in.Current[target].Data, block)
	if err != nil {
		return fmt.Errorf("%s: %w", target, err)
	}
	s.Files = append(s.Files, File{
		Path:    target,
		Engine:  owners[0].name,
		Data:    data,
		Shared:  true,
		Entries: []Entry{{Agent: m.ID, Data: block}},
	})
	return nil
}

// spliceMainSessionBlock puts block into doc replacing only the bytes
// from the start marker to the end marker, markers included in the new
// block and every other byte kept. Without markers the block is appended
// after one blank line. Partial or duplicated markers are an error, so a
// build never guesses inside a user's file.
func spliceMainSessionBlock(doc, block []byte) ([]byte, error) {
	starts, ends := bytes.Count(doc, []byte(assistantStart)), bytes.Count(doc, []byte(assistantEnd))
	switch {
	case starts == 0 && ends == 0:
		if len(doc) == 0 {
			return slices.Clone(block), nil
		}
		return slices.Concat(bytes.TrimRight(doc, "\n"), []byte("\n\n"), block), nil
	case starts == 1 && ends == 1:
		si := bytes.Index(doc, []byte(assistantStart))
		ei := bytes.Index(doc, []byte(assistantEnd))
		if ei < si {
			return nil, fmt.Errorf("the %s marker comes before %s", assistantEnd, assistantStart)
		}
		var out []byte
		out = append(out, doc[:si]...)
		out = append(out, bytes.TrimSuffix(block, []byte("\n"))...)
		out = append(out, doc[ei+len(assistantEnd):]...)
		return out, nil
	default:
		return nil, fmt.Errorf("duplicated or partial GABO_ASSISTANT markers")
	}
}
