package update

import "context"

// Latest reads the version of the latest published CLI release, x.y.z.
type Latest interface {
	Latest(ctx context.Context) (string, error)
}

// Updater replaces the running gabo with want, a newer release than have. It
// is the self-update of selfupdate; updated is false when nothing changed and
// lines say why, and a failure line starts with selfupdate.FailedPrefix.
type Updater interface {
	Update(ctx context.Context, want, have string) (lines []string, updated bool, err error)
	// AssumeYes replaces the terminal question of Update, and nothing else.
	AssumeYes()
}

// Init is the project of the current directory and the run of gabo init in
// it. Restart replaces the process with the installed gabo running gabo init;
// it returns only on failure, so the exit code is that of gabo init.
type Init interface {
	// InProject reports whether the project of the current directory holds
	// .gabo/VERSION or the project config, the project being the git top level
	// as in gabo init (or the directory outside a repository). It writes nothing.
	InProject(ctx context.Context) bool
	Restart(ctx context.Context) error
}
