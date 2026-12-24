// Package agentsbuild renders every engine's agent files from the one recipe:
// agents.yaml, the canonical prompts and the team layer of gabo.yaml (intent
// 0047 S2, S3, D1, D2, D12).
//
// The steps are separate so other slices can use them without cobra: Load
// reads the project, Compute returns the complete Set and writes nothing, and
// Apply writes a Set, the lock last.
package agentsbuild

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/catalog"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

const (
	configFile = "gabo.yaml"
	skillsDir  = ".gabo/skills"
)

// Inputs is everything a build depends on: equal Inputs give an equal Set.
type Inputs struct {
	Spec agentspec.Spec
	// Prompts maps agentspec.Agent.Prompt to the canonical prompt.
	Prompts map[string]string
	// RecipeHash covers agents.yaml and the prompts it uses.
	RecipeHash string
	// Team is gabo.yaml alone: a user layer never reaches a file (S8).
	Team  config.Resolution
	Probe engineconfig.Results
	Lock  []agentslock.Row
	// Current holds the locked paths, the renderers' SharedFiles and the agent
	// paths a build renders that exist.
	Current map[string]Node
	// Unreadable holds the rendered-only paths that exist but cannot be read
	// (for example a link out of the project); only Migrate reads it.
	Unreadable map[string]error
	Renderers  []Renderer
	// Version is the gabo version the lock records.
	Version string
}

// File is one file of a build.
type File struct {
	Path   string // slash-separated, relative to the project root
	Engine string
	Agent  string // empty for a shared file
	Data   []byte
	Link   string // symlink target; set instead of Data
	Mode   agentslock.BodyMode
	// Shared marks a file with user content; Entries are its gabo parts.
	Shared  bool
	Entries []Entry
	// Canonical is what the lock hashes when it differs from Data: set by
	// Migrate for a file that keeps its local lines (intent 0047 S9), which
	// stay in Data and out of the hash.
	Canonical []byte
}

// lockData is the content the lock hashes for f: Canonical when set, else Data.
func (f File) lockData() []byte {
	if f.Canonical != nil {
		return f.Canonical
	}
	return f.Data
}

// Left is one path a build leaves as it is.
type Left struct {
	Path, Why string
	// Prelock marks a file built before agents.lock: it waits for the user's
	// decision (--replace-prelock).
	Prelock bool
}

// Set is the complete result of a build, not yet written.
type Set struct {
	// Files are sorted by path. A caller may drop one before Apply: its
	// previous lock rows then stay.
	Files []File
	// Notes are lines for the user, printed as "! <note>".
	Notes []string
	// Removals are the leftover gabo links Apply deletes, sorted: each has a
	// lock row whose hash its bytes still match and leads inside the project
	// (S23). Their previous lock rows are already out of Previous.
	Removals []string
	// Edited are the paths of Files whose content on disk differs from its
	// row in the last lock, sorted. Shared files are left out: users edit them.
	Edited []string
	// Left are the paths gabo would own and leaves as they are, each with its
	// reason; every one has its line in Notes.
	Left []Left
	// Blocking are the paths a migration kept that make the run fail (D16):
	// they are named again here so the caller can exit 1 after the lock.
	Blocking []string
	// Previous are the rows of the last lock, without those of the built
	// engines whose path is gone.
	Previous   []agentslock.Row
	Version    string
	RecipeHash string
}

// Rows returns the lock after the build: the rows of Files, and the previous
// rows of every other path.
func (s Set) Rows() []agentslock.Row {
	var rows []agentslock.Row
	for _, r := range s.Previous {
		if !slices.ContainsFunc(s.Files, func(f File) bool { return f.Path == r.Path }) {
			rows = append(rows, r)
		}
	}
	for _, f := range s.Files {
		row := agentslock.Row{Path: f.Path, Engine: f.Engine, Agent: f.Agent, GaboVersion: s.Version, RecipeHash: s.RecipeHash, BodyMode: f.Mode}
		if f.Shared {
			for _, e := range f.Entries {
				row.Agent, row.SHA256 = e.Agent, agentslock.Hash(e.Data)
				rows = append(rows, row)
			}
			continue
		}
		// The lock hashes the canonical bytes, the same basis check compares
		// with (S9): a local line is never part of it.
		canon, _ := Node{Data: f.lockData(), Link: f.Link}.canonical(f.Engine)
		row.SHA256 = canon.hash()
		rows = append(rows, row)
	}
	return rows
}

// Load reads the Inputs from a project tree. The tree is read only.
func Load(tree fs.FS, renderers []Renderer, version string) (Inputs, error) {
	in := Inputs{Renderers: renderers, Version: version, Prompts: map[string]string{}, Current: map[string]Node{}, Unreadable: map[string]error{}}
	ro := readOnly{tree}
	var err error
	if in.Team, err = config.LoadFile(ro, configFile); err != nil {
		return Inputs{}, err
	}
	if in.Probe, _, err = enginesprobe.Read(ro, ""); err != nil {
		return Inputs{}, err
	}
	if in.Lock, err = agentslock.NewFileStore(ro, "").Load(); err != nil {
		return Inputs{}, err
	}
	if err := in.loadRecipe(tree); err != nil {
		return Inputs{}, err
	}
	var paths []string
	for _, r := range in.Lock {
		paths = append(paths, r.Path)
	}
	for _, r := range renderers {
		paths = append(paths, r.Engine().SharedFiles...)
		paths = append(paths, r.Engine().MainSessionFiles...)
	}

	// The links step also reads every link path it may write or remove: the
	// desired links of the engines in runtimes, and every entry of the
	// managed skill dirs, so a leftover gabo link is seen even with no row.
	for _, c := range desiredLinks(in.engines(), unionSkills(catalogSkills(in.Spec), mainSessionSkills(in.Spec), slotLinkNames(in)), true) {
		paths = append(paths, c.Path)
	}
	for _, dir := range managedSkillDirs {
		entries, err := fs.ReadDir(tree, dir)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return Inputs{}, err
		}
		for _, e := range entries {
			paths = append(paths, path.Join(dir, e.Name()))
		}
	}
	seen := map[string]bool{}
	for _, p := range paths {
		if seen[p] {
			continue
		}
		seen[p] = true
		n, err := readNode(tree, p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return Inputs{}, err
		}
		in.Current[p] = n
	}
	// A path only a build renders is read too (intent 0047 S15). One that
	// cannot be read is recorded, not fatal: Migrate keeps it, and a build that
	// does not migrate never reads Unreadable, so it behaves as before.
	// The former agent files are read here too, so Migrate can remove the
	// untouched ones (intent 0047 S23 e); one behind a link is recorded, not fatal.
	for _, p := range append(in.renderedPaths(), formerAgentPaths...) {
		if _, ok := in.Current[p]; ok {
			continue
		}
		n, err := readNode(tree, p)
		switch {
		case errors.Is(err, fs.ErrNotExist):
		case err != nil:
			in.Unreadable[p] = err
		default:
			in.Current[p] = n
		}
	}
	return in, nil
}

// renderedPaths are the agent paths a build of every engine in runtimes would
// render, so Load reads each one that exists and Migrate sees it (intent 0047
// S15). It renders nothing.
func (in Inputs) renderedPaths() []string {
	var out []string
	for _, name := range in.engines() {
		i := slices.IndexFunc(in.Renderers, func(r Renderer) bool { return r.Engine().Name == name })
		if i < 0 {
			continue
		}
		e := in.Renderers[i].Engine()
		for _, a := range in.agents(e) {
			if a.ID == path.Base(a.ID) {
				out = append(out, e.AgentDir+"/"+a.ID+e.Ext)
			}
		}
	}
	return out
}

func (in *Inputs) loadRecipe(tree fs.FS) error {
	root, err := fs.Sub(tree, skillsDir)
	if err != nil {
		return err
	}
	if in.Spec, err = agentspec.Load(root); err != nil {
		return err
	}
	prompts, err := fs.Sub(tree, agentspec.PromptsDir)
	if err != nil {
		return err
	}
	var errs []error
	for _, p := range agentspec.CheckPrompts(prompts, in.Spec) {
		errs = append(errs, fmt.Errorf("%s/%s: %s", agentspec.PromptsDir, p.File, p.Problem))
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	names := make([]string, 0, len(in.Spec.Agents)+1)
	for _, a := range in.Spec.Agents {
		names = append(names, a.Prompt())
	}
	if m := in.Spec.MainSession; m != nil {
		names = append(names, m.Prompt())
	}
	b, err := fs.ReadFile(root, agentspec.File)
	if err != nil {
		return err
	}
	recipe := []catalog.File{{Path: agentspec.File, Data: b}}
	for _, name := range names {
		if _, ok := in.Prompts[name]; ok {
			continue
		}
		b, err := fs.ReadFile(prompts, name)
		if err != nil {
			return err
		}
		in.Prompts[name] = string(b)
		recipe = append(recipe, catalog.File{Path: agentspec.PromptsDir + "/" + name, Data: b})
	}
	in.RecipeHash = catalog.Digest(recipe)
	return nil
}

// Compute returns the files of every engine in runtimes, or of the engine
// only when it is set. It is pure: no I/O, and equal Inputs give an equal Set.
func Compute(in Inputs, only string) (Set, error) {
	set := Set{Version: in.Version, RecipeHash: in.RecipeHash}
	set.note(in.Team.Warnings...)
	for _, r := range in.Lock {
		_, exists := in.Current[r.Path]
		if exists || (only != "" && r.Engine != only) {
			set.Previous = append(set.Previous, r)
		}
	}
	engines := in.engines()
	if only != "" {
		if !slices.Contains(engines, only) {
			return Set{}, fmt.Errorf("engine %q is not in runtimes of %s (%s)", only, configFile, strings.Join(engines, ", "))
		}
		engines = []string{only}
	}
	var enginesBuilt []string
	for _, name := range engines {
		i := slices.IndexFunc(in.Renderers, func(r Renderer) bool { return r.Engine().Name == name })
		if i < 0 {
			set.note(name + ": renderer por conectar; its files were not built")
			continue
		}
		enginesBuilt = append(enginesBuilt, name)
		if err := set.render(in, in.Renderers[i]); err != nil {
			return Set{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	// One shared main-session block file for every block engine of the
	// build set (Codex and Pi share it), never one file per renderer.
	if err := set.mainSessionBlock(in, engines); err != nil {
		return Set{}, err
	}
	// The links step: skill links and CLAUDE.md for the built engines, and
	// the leftover gabo links to remove (S4, S13). It runs only for engines
	// with a renderer, like their files.
	set.links(in, in.engines(), enginesBuilt, only)
	slices.SortFunc(set.Files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	for i := 1; i < len(set.Files); i++ {
		if a, b := set.Files[i-1], set.Files[i]; a.Path == b.Path {
			return Set{}, fmt.Errorf("%s: rendered twice (%s, %s)", a.Path, a.Engine, b.Engine)
		}
	}
	for _, r := range set.Previous {
		cur, _ := in.Current[r.Path].canonical(r.Engine)
		if cur.hash() != r.SHA256 && slices.ContainsFunc(set.Files, func(f File) bool { return f.Path == r.Path && !f.Shared }) {
			set.Edited = append(set.Edited, r.Path)
		}
	}
	// The lock refuses a path outside the project before any file is written.
	if _, err := agentslock.Encode(set.Rows()); err != nil {
		return Set{}, err
	}
	return set, nil
}

// render adds the files of one engine to the set.
func (s *Set) render(in Inputs, r Renderer) error {
	e := r.Engine()
	list := in.agents(e)
	if in.mode(e.Name) == agentslock.Inline {
		s.note(e.Name + ": canary failed; prompts rendered inline")
	}
	for _, a := range list {
		if a.Model.Warning != "" {
			s.note(a.Model.Warning)
		}
		if a.ID != path.Base(a.ID) {
			return fmt.Errorf("agent id %q is not a file name", a.ID)
		}
		data, notes, err := r.Render(a)
		if err != nil {
			return fmt.Errorf("%s: %w", a.ID, err)
		}
		s.note(notes...)
		s.Files = append(s.Files, File{Path: e.AgentDir + "/" + a.ID + e.Ext, Engine: e.Name, Agent: a.ID, Data: data, Mode: a.Mode})
	}
	sr, ok := r.(SharedRenderer)
	if !ok {
		return nil
	}
	current := map[string]Node{}
	for _, p := range e.SharedFiles {
		if n, ok := in.Current[p]; ok {
			current[p] = n
		}
	}
	files, notes, err := sr.RenderShared(list, current, in.Lock)
	if err != nil {
		return err
	}
	s.note(notes...)
	for _, f := range files {
		if !slices.Contains(e.SharedFiles, f.Path) {
			return fmt.Errorf("shared file %q is not declared", f.Path)
		}
		s.Files = append(s.Files, File{Path: f.Path, Engine: e.Name, Data: f.Data, Shared: true, Entries: f.Entries})
	}
	return nil
}

// note adds each line once.
// leave records a path the build does not touch, with its line.
func (s *Set) leave(l Left) {
	s.note(l.Path + " " + l.Why)
	if !slices.ContainsFunc(s.Left, func(o Left) bool { return o.Path == l.Path }) {
		s.Left = append(s.Left, l)
	}
}

func (s *Set) note(lines ...string) {
	for _, l := range lines {
		if !slices.Contains(s.Notes, l) {
			s.Notes = append(s.Notes, l)
		}
	}
}

// engines returns the engines of runtimes in the fixed order.
func (in Inputs) engines() []string {
	rt := in.Team.Config.Runtimes
	return engineconfig.Set(engineconfig.Engines(string(rt.Coder), string(rt.Reviewer), in.assistants())...)
}

func (in Inputs) assistants() []string {
	list := in.Team.Config.Runtimes.Assistant
	out := make([]string, len(list))
	for i, rt := range list {
		out[i] = string(rt)
	}
	return out
}

// mode is Inline only for an engine whose recorded canary failed (D12).
func (in Inputs) mode(engine string) agentslock.BodyMode {
	if r, ok := in.Probe.Engine(engine); ok && r.Checks.PointerCanary == engineconfig.Fail {
		return agentslock.Inline
	}
	return agentslock.Pointer
}

// agents returns the agents of one engine in spec order, bodies included.
func (in Inputs) agents(e Engine) []Agent {
	var out []Agent
	add := func(a Agent, prompt string) {
		text := in.Prompts[prompt]
		a.Skills = in.skills(a.Skills, text)
		a.Mode = in.mode(e.Name)
		a.Model = in.Team.ResolveAgent(a.ID, e.Name)
		if r, ok := in.Probe.Engine(e.Name); ok {
			a.LaunchChannel = r.Checks.LaunchModelChannel
		}
		if a.Mode == agentslock.Inline {
			a.Body = InlineBody(text, e.Name)
		} else {
			a.Body = pointerBody(a, e, prompt)
		}
		out = append(out, a)
	}
	for _, a := range in.Spec.Agents {
		add(Agent{ID: a.ID, Role: a.Role, Skills: a.Skills, Tools: a.Tools}, a.Prompt())
	}
	if m := in.Spec.MainSession; m != nil && e.MainSessionFile && slices.Contains(in.assistants(), e.Name) {
		add(Agent{ID: m.ID, Role: m.Role, Skills: m.Skills, Main: true}, m.Prompt())
	}
	return out
}

// skills adds to the row's skills the fixed-name link gabo-<slot> of each
// slot the prompt names, in prompt order. A slot whose adapter is no skill
// folder has no such link.
func (in Inputs) skills(row []string, prompt string) []string {
	common, _ := agents.Split(prompt)
	at := func(name string) int { return strings.Index(common, "`"+name+"`") }
	var linked []string
	for _, slot := range config.SlotNames {
		name := "gabo-" + strings.ReplaceAll(slot, "_", "-")
		if path.Base(in.Team.Config.Slots[slot].Adapter) == "SKILL.md" && at(name) >= 0 && !slices.Contains(row, name) {
			linked = append(linked, name)
		}
	}
	slices.SortFunc(linked, func(a, b string) int { return at(a) - at(b) })
	return slices.Concat(row, linked)
}

// pointerBody is the one line of S3. An engine that cannot preload skills from
// the header gets them at the end of the line (D3).
func pointerBody(a Agent, e Engine, prompt string) string {
	line := fmt.Sprintf("You are %s (%s). Engine: %s. Before any other step, read and follow %s/%s, including its %q section.",
		a.ID, a.Role, e.Name, agentspec.PromptsDir, prompt, "Engine notes: "+e.Name)
	if !e.SkillsInHeader && len(a.Skills) > 0 {
		line += " Skills: " + strings.Join(a.Skills, ", ") + "."
	}
	return line + "\n"
}

// InlineBody returns the common text of a canonical prompt and the engine
// notes section of engine, byte for byte, without the other engines' notes.
func InlineBody(prompt, engine string) string {
	common, notes := agents.Split(prompt)
	body, ok := notes[engine]
	if !ok {
		return common
	}
	return common + "\n" + agents.NotesHeading + engine + "\n\n" + body
}

// Apply writes the files of set, removes its leftover pieces, then writes the
// lock. Each write is read back and each removal checked (S12), and the lock
// is read back after it is saved; a mismatch is an error naming the path. A
// failed write, removal or read-back leaves the lock as it was. An empty set
// writes and removes nothing.
func Apply(w Writer, lock agentslock.Store, set Set) error {
	if len(set.Files) == 0 && len(set.Removals) == 0 {
		return nil
	}
	rows := set.Rows()
	want, err := agentslock.Encode(rows)
	if err != nil {
		return err
	}
	// The caller passes the files the migration allows (Migrate): an edited or
	// pre-lock file is never in set.Files, so it is never replaced here.
	for _, f := range set.Files {
		var err error
		if f.Link != "" {
			err = w.Link(f.Path, f.Link)
		} else {
			err = w.Write(f.Path, f.Data)
		}
		if err != nil {
			return fmt.Errorf("write %s: %w", f.Path, err)
		}
		if err := readBack(w, f.Path, Node{Data: f.Data, Link: f.Link}); err != nil {
			return err
		}
	}
	for _, p := range set.Removals {
		if err := w.Remove(p); err != nil {
			return fmt.Errorf("remove %s: %w", p, err)
		}
		if _, err := w.Read(p); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				return fmt.Errorf("read back removal of %s: the entry is still there", p)
			}
			return fmt.Errorf("read back removal of %s: %w", p, err)
		}
	}
	if err := lock.Save(rows); err != nil {
		return err
	}
	back, err := lock.Load()
	if err != nil {
		return fmt.Errorf("read back %s: %w", agentslock.Path, err)
	}
	if got, err := agentslock.Encode(back); err != nil || !bytes.Equal(got, want) {
		return fmt.Errorf("read back %s: the rows differ from those written", agentslock.Path)
	}
	return nil
}

// readBack checks that path holds what was written: the same bytes, or a
// link to the same target (S12).
func readBack(w Writer, path string, want Node) error {
	got, err := w.Read(path)
	if err != nil {
		return fmt.Errorf("read back %s: %w", path, err)
	}
	if got.Dir || (got.Link != "") != (want.Link != "") || got.hash() != want.hash() {
		return fmt.Errorf("read back %s: it does not hold what was written", path)
	}
	return nil
}

// BackupIgnore is the .gitignore line of the backup folders (intent 0047 S15).
const BackupIgnore = ".gabo/backup/"

// BackupStamp names a backup folder of one run, as the wave ids do.
const BackupStamp = "20060102T150405Z"

// BackupFolder is the backup folder of a run, for the help text.
const BackupFolder = ".gabo/backup/agents-<timestamp>/"

// Options are the choices of a build over existing agent files (intent 0047
// S15, D18). The zero value keeps every edited or pre-lock file.
type Options struct {
	// ReplacePrelock replaces a stamped file with no lock row, after a backup.
	ReplacePrelock bool
	// Ignore adds one .gitignore entry; it is called once when a backup is made.
	Ignore func(entry string) error
	// Now stamps the backup folder; nil means time.Now.
	Now func() time.Time
}

// UseCase is a whole build over one project.
type UseCase struct {
	tree      fs.FS
	out       Writer
	lock      agentslock.Store
	renderers []Renderer
	version   string
	opt       Options
}

// NewUseCase returns a build that reads tree and writes through out and lock,
// all three on the same project.
func NewUseCase(tree fs.FS, out Writer, lock agentslock.Store, renderers []Renderer, version string) *UseCase {
	return &UseCase{tree: tree, out: out, lock: lock, renderers: renderers, version: version}
}

// WithOptions returns the use case with the given options.
func (u *UseCase) WithOptions(o Options) *UseCase {
	u.opt = o
	return u
}

// SetReplacePrelock sets agents build --replace-prelock (S15).
func (u *UseCase) SetReplacePrelock(on bool) { u.opt.ReplacePrelock = on }

// Run loads, computes and migrates the build (Migrate), writes the backups of
// the pre-lock files it replaces, applies the rest and returns what it wrote.
func (u *UseCase) Run(only string) (Set, error) {
	in, err := Load(u.tree, u.renderers, u.version)
	if err != nil {
		return Set{}, err
	}
	set, err := Compute(in, only)
	if err != nil {
		return Set{}, err
	}
	now := u.opt.Now
	if now == nil {
		now = time.Now
	}
	stamp := now().UTC().Format(BackupStamp)
	m := Migrate(in, set, MigrateOptions{ReplacePrelock: u.opt.ReplacePrelock, Stamp: stamp})
	if len(m.Backup) > 0 {
		if _, err := Backup(u.out, stamp, m.Backup); err != nil {
			return Set{}, err
		}
		if u.opt.Ignore != nil {
			if err := u.opt.Ignore(BackupIgnore); err != nil {
				return Set{}, err
			}
		}
	}
	return m.Set, Apply(u.out, u.lock, m.Set)
}

// readOnly is a project tree as a kernel.FileSystem that refuses writes.
type readOnly struct{ tree fs.FS }

func (r readOnly) ReadFile(name string) ([]byte, error) { return fs.ReadFile(r.tree, name) }

func (r readOnly) WriteFile(name string, _ []byte) error {
	return &fs.PathError{Op: "write", Path: name, Err: fs.ErrPermission}
}

// readNode reads what path holds without following a final symlink.
func readNode(tree fs.FS, name string) (Node, error) {
	info, err := fs.Lstat(tree, name)
	if err != nil {
		return Node{}, err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		target, err := fs.ReadLink(tree, name)
		return Node{Link: target}, err
	}
	if info.IsDir() {
		return Node{Dir: true}, nil
	}
	data, err := fs.ReadFile(tree, name)
	return Node{Data: data}, err
}
