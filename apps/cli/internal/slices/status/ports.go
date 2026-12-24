package status

import "context"

// Source reads the facts of one project, read-only: the merged config, the
// findings of gabo check, the probe file, the installed engine versions and
// whether the expected paths exist. The composition root supplies it; a
// Source never writes.
type Source interface {
	Read(ctx context.Context) (Input, error)
}

// UseCase runs the status of one project.
type UseCase struct {
	src Source
}

// NewUseCase returns the status use case over the given source.
func NewUseCase(src Source) *UseCase { return &UseCase{src: src} }

// Run reads the project and builds its report. A read error is returned as
// is; the report of a readable project is never an error.
func (u *UseCase) Run(ctx context.Context) (Report, error) {
	in, err := u.src.Read(ctx)
	if err != nil {
		return Report{}, err
	}
	return Build(in), nil
}
