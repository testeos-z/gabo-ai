package modelsresolve

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// baseConfig holds the keys a project file must have.
const baseConfig = `version: 1
repo:
  name: o/r
  integration_branch: dev
runtimes:
  coder: codex
  reviewer: codex
  assistant: codex
parallelism: 3
review:
  checks: ["true"]
  human_only_paths: [.github/]
`

type files map[string]string

func (f files) ReadFile(name string) ([]byte, error) {
	if s, ok := f[name]; ok {
		return []byte(s), nil
	}
	return nil, fs.ErrNotExist
}

// fakeSources is the in-memory Sources of the use-case tests.
type fakeSources struct {
	team, user string
	probe      enginesprobe.Status // check (c) of OpenCode; "" is no probe
	probeErr   error
	configErr  error
}

func (f fakeSources) Config(context.Context) (config.Resolution, error) {
	if f.configErr != nil {
		return config.Resolution{}, f.configErr
	}
	r := files{"/p/gabo.yaml": baseConfig + f.team}
	if f.user != "" {
		r["/p/gabo.local.yaml"] = f.user
	}
	return config.LoadLayers(r, []config.Layer{
		{Name: config.LayerProject, Path: "/p/gabo.yaml"},
		{Name: config.LayerLocal, Path: "/p/gabo.local.yaml"},
	})
}

func (fakeSources) AgentIDs(context.Context) ([]string, error) {
	return []string{"gabo-pm", "gabo-worker-coder", "gabo-coder", "gabo-worker-docs", "gabo-assistant"}, nil
}

func (f fakeSources) Probe(context.Context) (enginesprobe.Results, error) {
	if f.probeErr != nil || f.probe == "" {
		return enginesprobe.Results{}, f.probeErr
	}
	return enginesprobe.Results{Engines: map[string]enginesprobe.EngineResult{
		"opencode": {Version: "1", Checks: enginesprobe.Checks{LaunchModelChannel: f.probe}},
	}}, nil
}

// run executes `models resolve` and returns stdout and stderr.
func run(t *testing.T, src Sources, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := NewCommand(NewUseCase(src))
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs(append([]string{"resolve"}, args...))
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

const (
	noPi       = "not applied: pi has no per-launch model channel\n"
	noOpenCode = "not applied: opencode has no per-launch model channel\n"
	deprecated = "! models.<engine>.<role> is deprecated; use models.agents and models.tiers\n"
)

// S7, S8, D5: the golden stdout and stderr of the command.
func TestResolveGolden(t *testing.T) {
	t.Parallel()
	const (
		fastPM  = "  agents: {gabo-pm: fast}\n"
		tiersOC = "  tiers: {opencode: {fast: p/small, deep: p/big}}\n"
		tiersPi = "  tiers: {pi: {fast: p/small, deep: p/big}}\n"
	)
	for _, tc := range []struct {
		name           string
		src            fakeSources
		args           string
		stdout, stderr string
	}{
		{"tier on codex", fakeSources{team: "models:\n  tiers: {codex: {deep: gpt-x}}\n"},
			"gabo-pm --engine codex --tier deep", "gpt-x launch\n", ""},
		{"tier wins over models.agents", fakeSources{team: "models:\n  tiers: {codex: {fast: s, deep: gpt-x}}\n" + fastPM},
			"gabo-pm --engine codex --tier deep", "gpt-x launch\n", ""},
		{"tier wins over a deprecated role model", fakeSources{team: "models:\n  tiers: {codex: {deep: gpt-x}}\n  codex: {pm: old}\n"},
			"gabo-pm --engine codex --tier deep", "gpt-x launch\n", deprecated},
		{"tier session wins", fakeSources{team: "models:\n  tiers: {codex: {fast: s}}\n" + fastPM},
			"gabo-pm --engine codex --tier session", "session\n", ""},
		{"models.agents", fakeSources{team: "models:\n  tiers: {codex: {fast: s}}\n" + fastPM},
			"gabo-pm --engine codex", "s launch\n", ""},
		{"no models key", fakeSources{}, "gabo-pm --engine claude", "session\n", ""},
		{"main session id", fakeSources{}, "gabo-assistant --engine claude", "session\n", ""},
		{"unmapped tier", fakeSources{team: "models:\n" + fastPM},
			"gabo-pm --engine codex", "session\n", "! tier fast unmapped on codex\n"},
		{"unmapped on-demand tier", fakeSources{},
			"gabo-pm --engine codex --tier deep", "session\n", "! tier deep unmapped on codex\n"},
		{"deprecated role model", fakeSources{team: "models:\n  codex: {pm: old}\n"},
			"gabo-pm --engine codex", "old launch\n", deprecated},

		// Intent 0047 T12/T19: the gabo-coder alias follows gabo-worker-coder
		// unless models.agents names the alias itself.
		{"alias follows its target", fakeSources{team: "models:\n  tiers: {codex: {deep: gpt-x}}\n  agents: {gabo-worker-coder: deep}\n"},
			"gabo-coder --engine codex", "gpt-x launch\n", ""},
		{"alias own entry wins", fakeSources{team: "models:\n  tiers: {codex: {fast: s, deep: gpt-x}}\n  agents: {gabo-worker-coder: deep, gabo-coder: fast}\n"},
			"gabo-coder --engine codex", "s launch\n", ""},
		{"alias session entry wins", fakeSources{team: "models:\n  tiers: {codex: {deep: gpt-x}}\n  agents: {gabo-worker-coder: deep, gabo-coder: session}\n"},
			"gabo-coder --engine codex", "session\n", ""},
		{"alias with on-demand tier", fakeSources{team: "models:\n  tiers: {codex: {fast: s, deep: gpt-x}}\n  agents: {gabo-worker-coder: fast}\n"},
			"gabo-coder --engine codex --tier deep", "gpt-x launch\n", ""},

		{"claude alias", fakeSources{team: "models:\n  tiers: {claude: {fast: haiku}}\n" + fastPM},
			"gabo-pm --engine claude", "haiku launch\n", ""},
		{"claude inherit is session", fakeSources{team: "models:\n  tiers: {claude: {fast: inherit}}\n" + fastPM},
			"gabo-pm --engine claude", "session\n", ""},
		{"claude full model id", fakeSources{team: "models:\n  tiers: {claude: {fast: claude-haiku-x}}\n" + fastPM},
			"gabo-pm --engine claude", "not applied: claude launches take aliases only, not claude-haiku-x\n", ""},
		{"claude deprecated alias outside the tier list", fakeSources{team: "models:\n  claude: {pm: fable}\n"},
			"gabo-pm --engine claude", "fable launch\n", deprecated},

		{"pi with a tier", fakeSources{}, "gabo-pm --engine pi --tier deep", noPi, ""},
		{"pi with a mapped tier", fakeSources{team: "models:\n" + tiersPi}, "gabo-pm --engine pi --tier deep", noPi, ""},
		{"pi team tier", fakeSources{team: "models:\n" + tiersPi + fastPM}, "gabo-pm --engine pi", "p/small file\n", ""},
		{"pi session", fakeSources{}, "gabo-pm --engine pi", "session\n", ""},
		{"pi tier session over a team model", fakeSources{team: "models:\n" + tiersPi + fastPM},
			"gabo-pm --engine pi --tier session", noPi, ""},
		{"pi user layer", fakeSources{team: "models:\n" + tiersPi + fastPM, user: "models:\n  agents: {gabo-pm: deep}\n"},
			"gabo-pm --engine pi", noPi, ""},
		{"pi user session over a team model", fakeSources{team: "models:\n" + tiersPi + fastPM, user: "models:\n  agents: {gabo-pm: session}\n"},
			"gabo-pm --engine pi", noPi, ""},

		{"opencode without a probe", fakeSources{team: "models:\n" + tiersOC + fastPM},
			"gabo-pm --engine opencode", "p/small launch\n", ""},
		{"opencode probe pass", fakeSources{team: "models:\n" + tiersOC + fastPM, probe: enginesprobe.Pass},
			"gabo-pm --engine opencode --tier deep", "p/big launch\n", ""},
		{"opencode probe not run", fakeSources{team: "models:\n" + tiersOC + fastPM, probe: enginesprobe.NotRun("por conectar")},
			"gabo-pm --engine opencode", "p/small launch\n", ""},
		{"opencode probe fail", fakeSources{team: "models:\n" + tiersOC + fastPM, probe: enginesprobe.Fail},
			"gabo-pm --engine opencode", "p/small file\n", ""},
		{"opencode probe fail with a tier", fakeSources{team: "models:\n" + tiersOC + fastPM, probe: enginesprobe.Fail},
			"gabo-pm --engine opencode --tier deep", noOpenCode, ""},
		{"opencode probe fail with a user layer", fakeSources{team: "models:\n" + tiersOC + fastPM,
			user: "models:\n  tiers: {opencode: {fast: p/mine}}\n", probe: enginesprobe.Fail},
			"gabo-pm --engine opencode", noOpenCode, ""},
		{"opencode model without a provider", fakeSources{team: "models:\n  tiers: {opencode: {fast: small}}\n" + fastPM},
			"gabo-pm --engine opencode", "not applied: opencode model small names no provider\n", ""},

		{"user layer applies at launch", fakeSources{team: "models:\n  tiers: {codex: {fast: s, deep: gpt-x}}\n" + fastPM,
			user: "models:\n  agents: {gabo-pm: deep}\n"},
			"gabo-pm --engine codex", "gpt-x launch\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stdout, stderr, err := run(t, tc.src, strings.Fields(tc.args)...)
			if err != nil {
				t.Fatalf("models resolve %s: error = %v, want exit 0", tc.args, err)
			}
			if stdout != tc.stdout || stderr != tc.stderr {
				t.Errorf("models resolve %s:\nstdout %q, want %q\nstderr %q, want %q", tc.args, stdout, tc.stdout, stderr, tc.stderr)
			}
		})
	}
}

func TestResolveRefusesUnknownNames(t *testing.T) {
	t.Parallel()
	for args, want := range map[string]string{
		"gabo-nobody --engine claude":           "gabo-nobody",
		"gabo-pm --engine gemini":               "gemini",
		"gabo-pm --engine pi --tier ultra":      "ultra",
		"gabo-pm":                               "engine",
		"--engine claude":                       "arg",
		"gabo-pm gabo-assistant --engine codex": "arg",
	} {
		stdout, _, err := run(t, fakeSources{}, strings.Fields(args)...)
		if err == nil || !strings.Contains(err.Error(), want) || stdout != "" {
			t.Errorf("models resolve %s: stdout %q, error %v; want an error naming %s", args, stdout, err, want)
		}
	}
}

// A project with no config file reads every agent as session; any other config
// error fails, and the probe file is read only for OpenCode.
func TestResolveSourceErrors(t *testing.T) {
	t.Parallel()
	if stdout, _, err := run(t, fakeSources{configErr: config.ErrNoConfig}, "gabo-pm", "--engine", "codex"); err != nil || stdout != "session\n" {
		t.Errorf("no config: stdout %q, error %v; want session", stdout, err)
	}
	boom := errors.New("boom")
	if _, _, err := run(t, fakeSources{configErr: boom}, "gabo-pm", "--engine", "codex"); !errors.Is(err, boom) {
		t.Errorf("config error = %v, want boom", err)
	}
	if _, _, err := run(t, fakeSources{probeErr: boom}, "gabo-pm", "--engine", "opencode"); !errors.Is(err, boom) {
		t.Errorf("opencode probe error = %v, want boom", err)
	}
	if stdout, _, err := run(t, fakeSources{probeErr: boom}, "gabo-pm", "--engine", "claude"); err != nil || stdout != "session\n" {
		t.Errorf("claude with a bad probe file: stdout %q, error %v; want session", stdout, err)
	}
}
