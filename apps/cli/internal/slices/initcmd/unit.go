package initcmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// unitRun is what a run inside a Unit leaves for the steps around it.
type unitRun struct {
	// left are the agent files and links the run leaves unchanged.
	left []agentsbuild.Left
	// links are the engines whose user-level reviewer link is still to write.
	links []string
}

// prepared is the project part of init before its first write.
type prepared struct {
	u    *UseCase
	unit Unit // nil when the run has no unit: finish then does all of it
	run  *unitRun
	// lines and err are the result of the run: err is nil or ErrEngineFailures.
	lines []string
	err   error
}

// prepare runs the project part of init, the catalog and the .gitignore line,
// inside one unit (intent 0047 S28, D20). It writes nothing. A refused engine
// file or a kept agent file is a finding of a run that did finish, so its
// other files are written later.
func (u *UseCase) prepare(ctx context.Context) (*prepared, error) {
	p := &prepared{u: u}
	if u.s.Begin == nil {
		return p, nil
	}
	p.unit, p.run = u.s.Begin(), &unitRun{}
	in := u.within(p.unit)
	in.run = p.run
	p.lines, p.err = in.runProject(ctx)
	if p.err != nil && !errors.Is(p.err, ErrEngineFailures) {
		return nil, unchanged(p.err)
	}
	return p, nil
}

// finish writes the prepared changes, all or none, then the user-level links,
// and returns the lines of the run.
func (p *prepared) finish(ctx context.Context) ([]string, error) {
	if p.unit == nil {
		return p.u.runProject(ctx)
	}
	notes, err := p.unit.Commit(p.u.stamp())
	if err != nil {
		// The lines of the run would claim changes that were taken back.
		if len(notes) > 0 {
			return notes, fmt.Errorf("gabo init failed (%w) and could not restore every file; the lines above name each one", err)
		}
		return nil, unchanged(err)
	}
	links, failed := p.u.reviewerLinkStep(p.run.links)
	lines, err := append(append(p.lines, notes...), links...), p.err
	if failed && err == nil {
		err = ErrEngineFailures
	}
	return lines, err
}

// preview is `gabo init --dry-run`: the lists of the run, then each failure it
// would report. It writes nothing.
func (u *UseCase) preview(ctx context.Context) (Output, error) {
	p, err := u.prepare(ctx)
	if err != nil {
		return Output{}, err
	}
	if p.unit == nil {
		return Output{}, errors.New("this gabo cannot preview a run")
	}
	lines, err := p.lists(true)
	if err != nil {
		return Output{}, unchanged(err)
	}
	for _, l := range p.lines {
		if strings.HasPrefix(strings.TrimSpace(l), engineconfig.FailurePrefix) {
			lines = append(lines, l)
		}
	}
	return Output{Lines: append(lines, "dry run: no file changed")}, nil
}

// unchanged is the error of a run that left the project as it was.
func unchanged(err error) error {
	return fmt.Errorf("gabo init changed no project file: %w; fix it and run gabo init again", err)
}

// runProject runs the catalog step and adds the .gitignore line, which comes
// before the catalog lines: those end with the next step or the setup prompt.
func (u *UseCase) runProject(ctx context.Context) ([]string, error) {
	cat, err := u.Run(ctx)
	if err != nil && !errors.Is(err, ErrEngineFailures) {
		return cat.Lines, err
	}
	added, gerr := u.ensureGitignore()
	if gerr != nil {
		return cat.Lines, errors.Join(err, gerr)
	}
	var lines []string
	if added {
		lines = append(lines, "added "+localLayerFile+" to "+gitignoreFile+": it holds per-user settings and is never committed")
	}
	return append(lines, cat.Lines...), err
}

// within returns u with every project read and write going through unit.
func (u *UseCase) within(unit Unit) *UseCase {
	in := *u
	in.store = unit
	if u.s.Agents != nil {
		a := *u.s.Agents
		a.Tree, a.Out, a.Lock = unit.Tree(), unit, unit.Lock()
		in.s.Agents = &a
	}
	return &in
}
