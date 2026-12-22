// Package modelsresolve is the `gabo models resolve` slice (intent 0047 S7,
// S8, D5): the model to pass when an agent is launched on an engine, and how it
// is applied. Launch comes first; the engine's own file carries the team model
// only where the engine has no per-launch channel. It never writes a file.
package modelsresolve

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// Request names the agent, the engine and the optional on-demand tier.
type Request struct {
	ID     string
	Engine string
	// Tier wins over models.agents; "" reads the config.
	Tier string
}

// Channels a resolved model is applied through.
const (
	ChannelLaunch = "launch"
	ChannelFile   = "file"
)

// Result is the model of one launch.
type Result struct {
	// Model is the model name, or config.TierSession.
	Model string
	// Channel is ChannelLaunch or ChannelFile, "" for a session model.
	Channel string
	// NotApplied is the reason no model can be applied, "" otherwise.
	NotApplied string
	// Warnings are the config warnings and the resolver's own.
	Warnings []string
}

// Line is the one output line of the result.
func (r Result) Line() string {
	switch {
	case r.NotApplied != "":
		return "not applied: " + r.NotApplied
	case r.Channel == "":
		return r.Model
	}
	return r.Model + " " + r.Channel
}

// UseCase resolves the model of an agent launch.
type UseCase struct{ src Sources }

// NewUseCase returns a resolver over the given sources.
func NewUseCase(src Sources) *UseCase { return &UseCase{src: src} }

// Resolve returns the model of req and how it is applied. An unknown engine,
// tier or agent id is an error; a model that cannot be applied is a result.
func (u *UseCase) Resolve(ctx context.Context, req Request) (Result, error) {
	if !slices.Contains(config.ModelEngines, req.Engine) {
		return Result{}, fmt.Errorf("models resolve: unknown engine %q; want one of %s", req.Engine, strings.Join(config.ModelEngines, ", "))
	}
	if req.Tier != "" && req.Tier != config.TierSession && !slices.Contains(config.ModelTiers, req.Tier) {
		return Result{}, fmt.Errorf("models resolve: unknown tier %q; want one of %s, %s", req.Tier, strings.Join(config.ModelTiers, ", "), config.TierSession)
	}
	ids, err := u.src.AgentIDs(ctx)
	if err != nil {
		return Result{}, err
	}
	if !slices.Contains(ids, req.ID) {
		return Result{}, fmt.Errorf("models resolve: unknown agent %q; want one of %s", req.ID, strings.Join(ids, ", "))
	}
	cfg, err := u.src.Config(ctx)
	if err != nil && !errors.Is(err, config.ErrNoConfig) {
		return Result{}, err
	}
	hasLaunch, err := u.launchChannel(ctx, req.Engine)
	if err != nil {
		return Result{}, err
	}
	var res Result
	if hasLaunch {
		res = atLaunch(cfg, req)
	} else {
		res = inFile(cfg, req)
	}
	res.Warnings = append(slices.Clone(cfg.Warnings), res.Warnings...)
	return res, nil
}

// launchChannel reports whether a subagent launch on engine can carry a model.
// Pi has no such channel. OpenCode has one unless its probe recorded a failed
// check (c); with no result the launch comes first, as in the renderer.
func (u *UseCase) launchChannel(ctx context.Context, engine string) (bool, error) {
	switch engine {
	case "pi":
		return false, nil
	case "opencode":
		probe, err := u.src.Probe(ctx)
		if err != nil {
			return false, err
		}
		last, _ := probe.Engine(engine)
		return last.Checks.LaunchModelChannel != enginesprobe.Fail, nil
	}
	return true, nil
}

// atLaunch resolves the model from every layer and passes it at launch.
func atLaunch(cfg config.Resolution, req Request) Result {
	var t config.TierResolution
	if req.Tier != "" {
		t = cfg.Config.Models.ResolveTier(req.Tier, req.Engine)
	} else {
		t = cfg.ResolveAgent(req.ID, req.Engine)
	}
	return applied(t, req.Engine, ChannelLaunch)
}

// inFile resolves an engine whose file is the only channel: the file carries
// the team model, so an on-demand tier or a user-layer value that asks for
// anything else is not applied.
func inFile(cfg config.Resolution, req Request) Result {
	team := cfg.ResolveTeamAgent(req.ID, req.Engine)
	want := cfg.ResolveAgent(req.ID, req.Engine)
	if req.Tier != "" {
		// Only session, the absence of an override, can hold without a channel.
		want = config.TierResolution{Model: config.TierSession}
	}
	if (req.Tier != "" && req.Tier != config.TierSession) || want.Model != team.Model {
		return Result{NotApplied: req.Engine + " has no per-launch model channel"}
	}
	return applied(want, req.Engine, ChannelFile)
}

// applied turns a resolved model into a result, refusing a model the engine
// cannot take. inherit is the Claude spelling of session.
func applied(t config.TierResolution, engine, channel string) Result {
	res := Result{Model: t.Model, Channel: channel}
	if t.Warning != "" {
		res.Warnings = []string{t.Warning}
	}
	switch {
	case t.Model == config.TierSession || (engine == "claude" && t.Model == "inherit"):
		res.Model, res.Channel = config.TierSession, ""
	case engine == "claude" && !claudeAlias(t):
		return Result{NotApplied: "claude launches take aliases only, not " + t.Model, Warnings: res.Warnings}
	case engine == "opencode" && !strings.Contains(t.Model, "/"):
		// OpenCode drops an agent whose model has no provider (intent 0035).
		return Result{NotApplied: "opencode model " + t.Model + " names no provider", Warnings: res.Warnings}
	}
	return res
}

// claudeAlias reports whether a Claude launch takes the model: a tier value is
// one of D13's aliases, a deprecated role value any alias of intent 0035.
func claudeAlias(t config.TierResolution) bool {
	if t.Tier != "" {
		return slices.Contains(config.ClaudeTierAliases, t.Model)
	}
	return slices.Contains(config.ClaudeAliases, t.Model)
}
