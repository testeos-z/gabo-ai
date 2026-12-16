package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check"
)

// runFacts reads what gabo outcome new knows about the run (0041/S4, D8): the engine
// (--engine, else GABO_ENGINE), models.<engine>.coder from the layered config, the
// gabo-coder skill of the project and a new trace id.
func runFacts(res config.Resolution, root, engine string) (outcome.Facts, error) {
	if engine == "" {
		engine = os.Getenv(check.EnvEngine)
	}
	id := make([]byte, 16)
	if _, err := rand.Read(id); err != nil {
		return outcome.Facts{}, fmt.Errorf("trace id: %w", err)
	}
	f := outcome.Facts{Engine: engine, TraceID: hex.EncodeToString(id)}
	if skill, err := os.ReadFile(path.Join(root, ".gabo/skills/gabo-coder/SKILL.md")); err == nil {
		f.Skill = string(skill)
	}
	if engine != "" {
		row := res.RoleRow(config.KindModels, engine, "coder")
		f.Model, f.Channel = row.Value, row.Channel
	}
	return f, nil
}
