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
}
