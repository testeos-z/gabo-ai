package workers

import (
	"context"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentspec"
)

// designRowID is the built-in profile row whose tools a new profile row copies.
const designRowID = "gabo-worker-design"

// profileName is a lowercase name that fits a skill and an agent id.
var profileName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// Profile is one worker profile row of agents.yaml.
type Profile struct {
	Profile string
	ID      string
	Skills  []string
}

// Change is the agents.yaml row a command changed, and the open-wave note.
type Change struct {
	ID   string
	Note string
}

// UseCase lists, adds and removes worker profile rows of agents.yaml. The
// agent files of every engine stay as they are: gabo-setup rebuilds them.
type UseCase struct {
	cat   Catalog
	waves OpenWaves
}

// NewUseCase wires the catalog and the open-wave port.
func NewUseCase(cat Catalog, waves OpenWaves) *UseCase {
	return &UseCase{cat: cat, waves: waves}
}

// List returns the profile rows in spec order.
func (u *UseCase) List(context.Context) ([]Profile, error) {
	spec, err := u.spec()
	if err != nil {
		return nil, err
	}
	var out []Profile
	for _, a := range spec.Agents {
		if a.Profile != "" {
			out = append(out, Profile{Profile: a.Profile, ID: a.ID, Skills: a.Skills})
		}
	}
	return out, nil
}

// Add appends the row of a profile whose skill gabo-profile-<profile> is in the
// catalog, after the last profile row. It writes nothing when the name is bad,
// the row exists, the skill is missing or the edited file does not validate.
func (u *UseCase) Add(_ context.Context, profile string) (Change, error) {
	if !profileName.MatchString(profile) {
		return Change{}, fmt.Errorf("profile name %q: use lowercase letters, digits and hyphens, starting with a letter", profile)
	}
	id := "gabo-worker-" + profile
	spec, err := u.spec()
	if err != nil {
		return Change{}, err
	}
	for _, a := range spec.Agents {
		if a.ID == id || a.Profile == profile {
			return Change{}, fmt.Errorf("profile %q already has the row %s", profile, a.ID)
		}
	}
	skill := "gabo-profile-" + profile
	if _, err := fs.Stat(u.cat.FS(), skill+"/SKILL.md"); err != nil {
		return Change{}, fmt.Errorf("no catalog skill %s: a new profile needs its skill first (gabo-workers propose, with the owner's approval)", skill)
	}
	tools, err := profileTools(spec)
	if err != nil {
		return Change{}, err
	}
	lines, err := u.lines()
	if err != nil {
		return Change{}, err
	}
	at := insertAt(lines)
	edited := append(append(append([]string{}, lines[:at]...), profileRow(profile, tools)...), lines[at:]...)
	return u.commit(edited, Change{ID: id})
}

// profileTools returns the tools of the built-in design profile row, the model
// every added profile row copies, so an added worker can change files as the
// built-in ones do.
func profileTools(spec agentspec.Spec) ([]string, error) {
	for _, a := range spec.Agents {
		if a.ID == designRowID {
			return a.Tools, nil
		}
	}
	return nil, fmt.Errorf("no %s row in agents.yaml to take the profile tools from", designRowID)
}

// Remove deletes the row of a profile. It is refused, and writes nothing, when
// the open-wave port reports a task of an open wave that uses the profile.
func (u *UseCase) Remove(ctx context.Context, profile string) (Change, error) {
	spec, err := u.spec()
	if err != nil {
		return Change{}, err
	}
	id := ""
	for _, a := range spec.Agents {
		if a.Profile == profile {
			id = a.ID
		}
	}
	if id == "" {
		return Change{}, fmt.Errorf("no profile row %q in agents.yaml", profile)
	}
	use, err := u.waves.Usage(ctx, profile)
	if err != nil {
		return Change{}, fmt.Errorf("open-wave check for %q: %w", profile, err)
	}
	if use.Known && len(use.Tasks) > 0 {
		return Change{}, fmt.Errorf("profile %q is used by open wave task(s) %s; remove it after they close", profile, strings.Join(use.Tasks, ", "))
	}
	note := "open-wave use: none"
	if !use.Known {
		note = "open-wave use: " + use.Note
	}
	lines, err := u.lines()
	if err != nil {
		return Change{}, err
	}
	i := indexOfRow(lines, id)
	if i < 0 {
		return Change{}, fmt.Errorf("row %s not found in agents.yaml", id)
	}
	end := rowSpan(lines, i)
	edited := append(append([]string{}, lines[:i]...), lines[end:]...)
	return u.commit(edited, Change{ID: id, Note: note})
}

func (u *UseCase) spec() (agentspec.Spec, error) {
	spec, err := agentspec.Load(u.cat.FS())
	if err != nil {
		return agentspec.Spec{}, fmt.Errorf("read the catalog: %w", err)
	}
	return spec, nil
}

func (u *UseCase) lines() ([]string, error) {
	data, err := u.cat.ReadAgents()
	if err != nil {
		return nil, fmt.Errorf("read agents.yaml: %w", err)
	}
	return strings.Split(string(data), "\n"), nil
}

// commit validates the edited file through the spec loader before it writes.
func (u *UseCase) commit(lines []string, ch Change) (Change, error) {
	data := []byte(strings.Join(lines, "\n"))
	root, err := overlay(u.cat.FS(), agentspec.File, data)
	if err != nil {
		return Change{}, err
	}
	if _, err := agentspec.Load(root); err != nil {
		return Change{}, fmt.Errorf("agents.yaml after the change does not validate, nothing written: %w", err)
	}
	if err := u.cat.WriteAgents(data); err != nil {
		return Change{}, fmt.Errorf("write agents.yaml: %w", err)
	}
	return ch, nil
}
