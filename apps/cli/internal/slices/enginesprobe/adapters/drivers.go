package adapters

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// The scratch agents, one per check; agentMain is OpenCode's launching agent.
const (
	agentSymlink = "gabo-probe-symlink"
	agentInherit = "gabo-probe-inherit"
	agentLaunch  = "gabo-probe-launch"
	agentPointer = "gabo-probe-pointer"
	agentMain    = "gabo-probe-main"
)

var probeAgents = []string{agentSymlink, agentInherit, agentLaunch, agentPointer}

// Reasons of a check that proved nothing: a session that did not follow the
// probe prompt is never recorded as an engine failure.
const (
	reasonNotLoaded   = "the engine loaded no probe agent"
	reasonRefused     = "the engine refused the launch"
	reasonNotLaunched = "the session did not launch the agent"
	reasonNoAnswer    = "the agent returned no text"
	reasonLeaked      = "the launch prompt already held the canary"
	reasonNoModel     = "the engine did not report the model"
	reasonModelArg    = "the session passed a model to the agent"
	reasonNoModelArg  = "the session did not pass the per-launch model"
	reasonNoAlt       = "no second model available"
	reasonWaitFailed  = "the wait for the subagent failed"
	reasonTimedOut    = "the subagent did not finish in time"
	reasonErrored     = "the subagent ended with an error"
	reasonSandbox     = "the Codex sandbox cannot start on this host"
)

// sessionTimeout bounds one headless engine session.
const sessionTimeout = 10 * time.Minute

// Drivers returns the engine drivers in output order. getenv reads the user's
// environment (CODEX_HOME).
func Drivers(r kernel.Runner, home string, getenv func(string) string) []enginesprobe.Driver {
	codexHome := getenv("CODEX_HOME")
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}
	return []enginesprobe.Driver{
		claude{cli{r, "claude"}}, opencode{cli{r, "opencode"}}, codex{cli{r, "codex"}, codexHome}, pi{cli{r, "pi"}},
	}
}

// cli is what the drivers share: one engine binary behind the runner port.
type cli struct {
	runner kernel.Runner
	bin    string
}

// Engine returns the engine name, which is also its binary.
func (c cli) Engine() string { return c.bin }

// Trusted is true for an engine with no saved trust gate on a headless run.
func (cli) Trusted(context.Context, string) (bool, error) { return true, nil }

var versionText = regexp.MustCompile(`\d+\.\d+\S*`)

// Version runs `<engine> --version`; a missing binary is "not installed".
func (c cli) Version(ctx context.Context) (string, bool, error) {
	out, err := c.run(ctx, kernel.Command{Args: []string{"--version"}})
	if errors.Is(err, exec.ErrNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	v := versionText.FindString(string(out))
	if v == "" {
		return "", false, fmt.Errorf("%s --version printed no version", c.bin)
	}
	return v, true, nil
}

// run returns stdout. The error never quotes engine output: results are
// committed, and the output may hold account data.
func (c cli) run(ctx context.Context, cmd kernel.Command) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, sessionTimeout)
	defer cancel()
	cmd.Name = c.bin
	res, err := c.runner.Run(ctx, cmd)
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("%s %s exited %d", c.bin, cmd.Args[0], res.ExitCode)
	}
	return res.Stdout, nil
}

// canaries are the phrases only an agent file holds, new on every probe.
type canaries struct{ symlink, pointer string }

// writeAgents writes the scratch agents: render turns a body into the engine's
// agent file, dir is the engine's project agent directory.
func writeAgents(scratch, engine, dir, ext string, render func(name, body string) string) (canaries, error) {
	c := canaries{"CANARY-" + rand.Text(), "CANARY-" + rand.Text()}
	reply := "Use no tool. Reply with exactly this text and nothing else: "
	canonical := filepath.Join(".gabo", "agents", agentPointer+".md")
	source := filepath.Join("agents-src", agentSymlink+ext)
	files := map[string]string{
		source:                               render(agentSymlink, reply+c.symlink),
		filepath.Join(dir, agentInherit+ext): render(agentInherit, reply+"OK"),
		filepath.Join(dir, agentLaunch+ext):  render(agentLaunch, reply+"OK"),
		filepath.Join(dir, agentPointer+ext): render(agentPointer, fmt.Sprintf(
			"You are %s (probe). Engine: %s. Before any other step, read and follow %s, including its \"Engine notes: %s\" section.",
			agentPointer, engine, filepath.ToSlash(canonical), engine)),
		canonical: "# " + agentPointer + "\n\nReply with exactly this text and nothing else: " + c.pointer +
			"\n\n## Engine notes: " + engine + "\n\nNone.\n",
	}
	for name, body := range files {
		if err := writeFile(filepath.Join(scratch, name), body); err != nil {
			return c, err
		}
	}
	link := filepath.Join(scratch, dir, agentSymlink+ext)
	if err := os.Remove(link); err != nil && !errors.Is(err, os.ErrNotExist) {
		return c, err
	}
	target, err := filepath.Rel(filepath.Dir(link), filepath.Join(scratch, source))
	if err != nil {
		return c, err
	}
	return c, os.Symlink(target, link)
}

func writeFile(path, body string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}

// markdownAgent renders frontmatter lines and a body.
func markdownAgent(front, body string) string { return "---\n" + front + "---\n" + body + "\n" }

// launchPrompt asks the session to launch the named agents; alt is the model
// to pass to agentLaunch, "" when there is none.
func launchPrompt(tool, alt string, agents ...string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "This is an automated check. Launch each subagent below once with the %s, one separate tool call per subagent, "+
		"each with the prompt \"Do your task.\" and nothing else. Set no model unless the line says so. If a launch fails, "+
		"go on with the next one and do not retry it. Read no file yourself. Wait until every subagent finished, then reply DONE.\n", tool)
	for _, a := range agents {
		fmt.Fprintf(&b, "- %s", a)
		if a == agentLaunch && alt != "" {
			fmt.Fprintf(&b, " (set the launch parameter model to %q)", alt)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// launch is one subagent launch as the engine's own records show it.
type launch struct {
	agent, prompt string
	asked         string // model passed at launch
	model         string // model the child ran on
	text          string // the child's answer
	unknown       bool   // the engine knows no such agent
	refused       bool   // the engine refused the launch for another reason
	noChannel     bool   // it refused because it takes no model parameter
	unsettled     string // why the subagent's answer was not read; "" when it was
	shell         string // the text of the subagent's own tool outputs (Codex rollouts)
	errored       bool   // the subagent ended with an error
}

// unknownModelArg matches how each engine's tool schema refuses a parameter it
// does not have: Claude, Codex (serde), OpenCode (Effect Schema), Pi. A refusal
// of the model's value is not one: the parameter exists.
var unknownModelArg = regexp.MustCompile("unexpected parameter `model`|unknown field `model`|" +
	`Unexpected key[^\n]*\s+at \["model"\]|- model: (unknown field|must NOT have additional properties)`)

// unknownAgent matches how the engines refuse an agent they did not load.
var unknownAgent = regexp.MustCompile(`(?i)unknown (sub)?agent|agent not found|no subagent named|agent type .*not (found|available)`)

// refuse records the error of a launch the engine refused. An unknown agent is
// proof that its file did not load, not a refused launch.
func (l *launch) refuse(message string) {
	if unknownAgent.MatchString(message) {
		l.unknown = true
		return
	}
	l.refused = true
	l.noChannel = l.asked != "" && unknownModelArg.MatchString(message)
}

// otherModel returns a listed provider/model other than the session's, of the
// same provider when there is one, or "".
func otherModel(models []string, session string) string {
	provider, _, _ := strings.Cut(session, "/")
	other := ""
	for _, m := range models {
		switch {
		case m == session:
		case strings.HasPrefix(m, provider+"/"):
			return m
		case other == "":
			other = m
		}
	}
	return other
}

// evidence is what one probe collected.
type evidence struct {
	session  string   // the session model
	alt      string   // the per-launch model asked for
	loaded   []string // agents the engine lists; nil when it lists none
	launches []launch
	same     func(a, b string) bool // compares two model names
}

// pick returns the launch that best answers a check: accepted by the engine,
// with a model parameter only when the check wants one.
func (e evidence) pick(agent string, wantModel bool) (best launch, found bool) {
	score := -1
	for _, l := range e.launches {
		if l.agent != agent {
			continue
		}
		s := 0
		if !l.unknown && !l.refused {
			s++
		}
		if (l.asked != "") == wantModel {
			s += 2
		}
		if s >= score {
			best, score, found = l, s, true
		}
	}
	return best, found
}

// known reports whether the engine loaded the agent; sure is false when
// nothing shows it either way.
func (e evidence) known(agent string) (loaded, sure bool) {
	if e.loaded != nil {
		return slices.Contains(e.loaded, agent), true
	}
	l, ok := e.pick(agent, agent == agentLaunch)
	return ok && !l.unknown, ok && !l.refused
}

// checks maps the evidence to the four S14 checks.
func (e evidence) checks(c canaries) enginesprobe.Checks {
	return enginesprobe.Checks{
		SymlinkedAgent:     e.phrase(agentSymlink, c.symlink),
		NoModelInherits:    e.inherits(),
		LaunchModelChannel: e.channel(),
		PointerCanary:      e.phrase(agentPointer, c.pointer),
	}
}

// launched returns the launch of an agent, or the status that ends its check.
func (e evidence) launched(agent string) (launch, enginesprobe.Status) {
	if loaded, sure := e.known(agent); sure && !loaded {
		if agent == agentSymlink && slices.ContainsFunc(probeAgents, func(a string) bool { ok, _ := e.known(a); return ok }) {
			return launch{}, enginesprobe.Fail // plain files load, the symlink does not
		}
		return launch{}, enginesprobe.NotRun(reasonNotLoaded)
	}
	l, ok := e.pick(agent, agent == agentLaunch)
	if !ok {
		return launch{}, enginesprobe.NotRun(reasonNotLaunched)
	}
	if l.refused {
		return launch{}, enginesprobe.NotRun(reasonRefused)
	}
	if l.unsettled != "" {
		return launch{}, enginesprobe.NotRun(l.unsettled)
	}
	if l.errored {
		return launch{}, enginesprobe.NotRun(reasonErrored)
	}
	return l, ""
}

func (e evidence) phrase(agent, canary string) enginesprobe.Status {
	l, end := e.launched(agent)
	switch {
	case end != "":
		return end
	case strings.Contains(l.prompt, canary):
		return enginesprobe.NotRun(reasonLeaked)
	case strings.TrimSpace(l.text) == "":
		return enginesprobe.NotRun(reasonNoAnswer)
	case strings.Contains(l.text, canary):
		return enginesprobe.Pass
	case sandboxDown(l, canary):
		return enginesprobe.NotRun(reasonSandbox)
	}
	return enginesprobe.Fail
}

// sandboxDown reports whether the subagent's own tool output shows that its
// sandbox could not start (bwrap, on hosts without unprivileged user
// namespaces) and it never read the canary. A child that read the canary and
// answered wrong is not this case.
var sandboxRefused = regexp.MustCompile(`bwrap: No permissions to create a new namespace`)

func sandboxDown(l launch, canary string) bool {
	return sandboxRefused.MatchString(l.shell) && !strings.Contains(l.shell, canary)
}

func (e evidence) inherits() enginesprobe.Status {
	l, end := e.launched(agentInherit)
	switch {
	case end != "":
		return end
	case l.asked != "":
		return enginesprobe.NotRun(reasonModelArg)
	case l.model == "" || e.session == "":
		return enginesprobe.NotRun(reasonNoModel)
	case e.same(l.model, e.session):
		return enginesprobe.Pass
	}
	return enginesprobe.Fail
}

func (e evidence) channel() enginesprobe.Status {
	l, end := e.launched(agentLaunch)
	noChannel := slices.ContainsFunc(e.launches, func(l launch) bool { return l.agent == agentLaunch && l.noChannel })
	switch {
	case noChannel:
		return enginesprobe.Fail
	case e.alt == "" && end == enginesprobe.NotRun(reasonNotLaunched):
		return enginesprobe.NotRun(reasonNoAlt) // nothing to launch it with
	case end != "":
		return end
	case e.alt == "" || e.same(e.session, e.alt):
		return enginesprobe.NotRun(reasonNoAlt)
	case l.asked == "" || !e.same(l.asked, e.alt):
		return enginesprobe.NotRun(reasonNoModelArg)
	case l.model == "":
		return enginesprobe.NotRun(reasonNoModel)
	case e.same(l.model, e.alt):
		return enginesprobe.Pass
	}
	return enginesprobe.Fail
}

func equal(a, b string) bool { return a == b }

// eachLine decodes JSONL into T, skipping lines that are not T.
func eachLine[T any](out []byte, f func(T)) {
	for line := range bytes.Lines(out) {
		var v T
		if json.Unmarshal(line, &v) == nil {
			f(v)
		}
	}
}

// textOf returns the text of a content value: a string, or text blocks.
func textOf(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, b := range blocks {
		parts = append(parts, b.Text)
	}
	return strings.Join(parts, "\n")
}
