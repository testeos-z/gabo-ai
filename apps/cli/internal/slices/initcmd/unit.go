package initcmd

import (
	"context"
	"errors"
	"fmt"
)

// runUnit runs the project part of init, the catalog and the .gitignore line,
// as one unit (intent 0047 S28, D20): a run that cannot finish changes no
// project file. A refused engine file or a kept agent file is a finding of a
// run that did finish, so its other files are written. It returns the lines of
// the run.
func (u *UseCase) runUnit(ctx context.Context) ([]string, error) {
	if u.s.Begin == nil {
		return u.runProject(ctx)
	}
	unit := u.s.Begin()
	lines, err := u.within(unit).runProject(ctx)
	if err != nil && !errors.Is(err, ErrEngineFailures) {
		return nil, unchanged(err)
	}
	notes, cerr := unit.Commit(u.stamp())
	if cerr != nil {
		// The lines of the run would claim changes that were taken back.
		if len(notes) > 0 {
			return notes, fmt.Errorf("gabo init failed (%w) and could not restore every file; the lines above name each one", cerr)
		}
		return nil, unchanged(cerr)
	}
	return append(lines, notes...), err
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
	in.store, in.staged = unit, true
	if u.s.Agents != nil {
		a := *u.s.Agents
		a.Tree, a.Out, a.Lock = unit.Tree(), unit, unit.Lock()
		in.s.Agents = &a
	}
	return &in
}
