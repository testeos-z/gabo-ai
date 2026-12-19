package adapters

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

// OwnerDefault reads only the "model" setting of the owner's global OpenCode
// config. The rest of that file is never loaded into the reviewer.
type OwnerDefault struct {
	Path func() (string, error)
}

// Model returns the owner's default model, "" when none is set.
func (d OwnerDefault) Model() (string, error) {
	if d.Path == nil {
		return "", nil
	}
	path, err := d.Path()
	if err != nil {
		return "", err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	model, err := reviewermodel.DefaultModelOf(raw)
	if err != nil {
		return "", fmt.Errorf("%s: cannot read the model setting: %w", path, err)
	}
	return model, nil
}

// EffectiveEnv is the reviewer's model as the reviewer sees it: its own setting, else the owner default.
type EffectiveEnv struct {
	Env   EnvFile
	Owner OwnerDefault
}

// Model returns the reviewer setting, falling back to the owner default.
func (e EffectiveEnv) Model(ctx context.Context) (string, error) {
	m, err := e.Env.Model(ctx)
	if err != nil || m != "" {
		return m, err
	}
	return e.Owner.Model()
}

// SetModel writes the reviewer setting.
func (e EffectiveEnv) SetModel(ctx context.Context, model string) error {
	return e.Env.SetModel(ctx, model)
}

var _ reviewermodel.Env = EffectiveEnv{}
