package adapters

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/reviewermodel"
)

// OwnerDefault reads only the "model" setting of the owner's global OpenCode
// config: <config dir>/opencode/opencode.jsonc, else opencode.json (the first one
// that exists). The rest of that file is never loaded into the reviewer.
type OwnerDefault struct {
	// Dir returns the config home (XDG_CONFIG_HOME or ~/.config).
	Dir func() (string, error)
}

// Model returns the owner's default model, "" when none is set.
func (d OwnerDefault) Model() (string, error) {
	if d.Dir == nil {
		return "", nil
	}
	dir, err := d.Dir()
	if err != nil {
		return "", err
	}
	for _, name := range []string{"opencode.jsonc", "opencode.json"} {
		path := filepath.Join(dir, "opencode", name)
		raw, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		model, err := reviewermodel.DefaultModelOf(raw)
		if err != nil {
			return "", fmt.Errorf("%s: cannot read the model setting: %w", path, err)
		}
		// Like the shell resolve_opencode_model: an empty or invalid model falls through to the next file.
		if reviewermodel.ValidModel(model) {
			return model, nil
		}
	}
	return "", nil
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
