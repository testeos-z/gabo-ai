package adapters

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// pageSize is how many messages one session.message.list page holds in the
// fake engine; the probe asks for messagePage and follows the cursor.
var pageSize = 100

// page answers one session.message.list call: msgs is newest first, as
// OpenCode lists them; limit and cursor come from the call's parameters.
func page(t *testing.T, msgs []any, args []string, size int) []byte {
	t.Helper()
	start := 0
	limit := size
	for i, a := range args {
		if a != "--param" || i+1 >= len(args) {
			continue
		}
		k, v, _ := strings.Cut(args[i+1], "=")
		switch k {
		case "limit":
			if n, err := strconv.Atoi(v); err == nil && n < limit {
				limit = n
			}
		case "cursor":
			start, _ = strconv.Atoi(strings.TrimPrefix(v, "off:"))
		}
	}
	end := min(start+limit, len(msgs))
	var next any
	if end < len(msgs) {
		next = "off:" + strconv.Itoa(end)
	}
	return jsonl(t, m{"data": msgs[start:end], "cursor": m{"previous": nil, "next": next}})
}

// fixture reads a file of testdata/opencode.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "opencode", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// realOpts is how the recorded OpenCode 2.6.6 output answers the probe.
type realOpts struct {
	run     []byte        // the run stream
	size    int           // messages per page
	waitLag time.Duration // how long the wait call takes before it returns
	waitErr error         // the error the wait call returns, if any
}

// realRunner answers the OpenCode calls with the fixtures; its Calls record
// every operation, so a test can count the reads.
func realRunner(t *testing.T, o realOpts) *kerneltest.Runner {
	t.Helper()
	var fx struct {
		Data []any `json:"data"`
	}
	if err := json.Unmarshal(fixture(t, "messages-settled.json"), &fx); err != nil {
		t.Fatal(err)
	}
	return &kerneltest.Runner{Handle: func(c kernel.Command) (kernel.Result, error) {
		switch op := strings.Join(c.Args[:min(2, len(c.Args))], " "); {
		case slices.Equal(c.Args, []string{"--version"}):
			return ok([]byte("opencode v2.6.6\n"))
		case c.Args[0] == "run":
			return ok(o.run)
		case op == "api experimental.session.wait":
			time.Sleep(o.waitLag)
			if o.waitErr != nil {
				return kernel.Result{ExitCode: 1}, o.waitErr
			}
			return ok(nil)
		case op == "api session.message.list":
			return ok(page(t, fx.Data, c.Args, o.size))
		}
		t.Fatalf("unexpected call %q", c.Args)
		return kernel.Result{}, nil
	}}
}

// operations counts the OpenCode operations a probe made, by name.
func operations(r *kerneltest.Runner) map[string]int {
	n := map[string]int{}
	for _, c := range r.Calls {
		if len(c.Command.Args) > 1 && c.Command.Args[0] == "api" {
			n[c.Command.Args[1]]++
		}
	}
	return n
}

func TestOpenCodeModelAndAnswerComeFromAssistantMessages(t *testing.T) {
	d := opencode{cli{realRunner(t, realOpts{size: 100}), "opencode"}}
	model, err := d.model(context.Background(), t.TempDir(), "ses_child_fx")
	if err != nil || model != "prov/big" {
		t.Fatalf("model = %q, %v; want prov/big (the assistant message's model, not the session record's)", model, err)
	}
	answer, err := d.answer(context.Background(), t.TempDir(), "ses_child_fx")
	if err != nil || answer != "OK" {
		t.Fatalf("answer = %q, %v; want OK", answer, err)
	}
}

func TestOpenCodeFollowsMessagePages(t *testing.T) {
	// One message per page: the assistant answer sits on the second page.
	d := opencode{cli{realRunner(t, realOpts{size: 1}), "opencode"}}
	answer, err := d.answer(context.Background(), t.TempDir(), "ses_child_fx")
	if err != nil || answer != "OK" {
		t.Fatalf("answer = %q, %v; want OK from a later page", answer, err)
	}
}

func TestOpenCodeRunSubagentEventNamesItsChildSession(t *testing.T) {
	r := realRunner(t, realOpts{run: fixture(t, "run-subagent.jsonl"), size: 100})
	d := opencode{cli{r, "opencode"}}
	e := evidence{same: equal}
	id, err := d.session(context.Background(), t.TempDir(), &e, "prompt")
	if err != nil || id != "ses_parent_fx" {
		t.Fatalf("session = %q, %v; want ses_parent_fx", id, err)
	}
	if len(e.launches) != 1 {
		t.Fatalf("launches = %+v; want one", e.launches)
	}
	l := e.launches[0]
	if l.agent != agentInherit || l.model != "prov/big" || l.text != "OK" || l.unsettled != "" {
		t.Fatalf("launch = %+v; want agent %s on prov/big answering OK, settled", l, agentInherit)
	}
}

func TestOpenCodeWaitsOnceThenReadsOnce(t *testing.T) {
	// The probe waits for a child with one blocking call, then reads its
	// messages once: no sleep-and-check loop (docs/cloud-agent-flow.md, rule 1).
	r := realRunner(t, realOpts{run: fixture(t, "run-subagent.jsonl"), size: 100})
	d := opencode{cli{r, "opencode"}}
	e := evidence{same: equal}
	if _, err := d.session(context.Background(), t.TempDir(), &e, "prompt"); err != nil {
		t.Fatal(err)
	}
	n := operations(r)
	if n["experimental.session.wait"] != 1 || n["session.message.list"] != 1 {
		t.Fatalf("operations = %v; want one wait and one message read for the child", n)
	}
}

func TestOpenCodeReportsAFailedWaitAsNotRun(t *testing.T) {
	r := realRunner(t, realOpts{run: fixture(t, "run-subagent.jsonl"), waitErr: errWait{}, size: 100})
	d := opencode{cli{r, "opencode"}}
	e := evidence{same: equal}
	if _, err := d.session(context.Background(), t.TempDir(), &e, "prompt"); err != nil {
		t.Fatal(err)
	}
	if _, end := e.launched(agentInherit); end != enginesprobe.NotRun(reasonWaitFailed) {
		t.Fatalf("launched status = %q; want %q", end, enginesprobe.NotRun(reasonWaitFailed))
	}
	if n := operations(r); n["session.message.list"] != 0 {
		t.Fatalf("operations = %v; a child that did not finish is not read", n)
	}
}

func TestOpenCodeReportsATimedOutWaitAsNotRun(t *testing.T) {
	// The wait returns after the budget: the child is not read and the check
	// says the subagent did not finish in time.
	old := childWait
	childWait = 5 * time.Millisecond
	t.Cleanup(func() { childWait = old })
	r := realRunner(t, realOpts{run: fixture(t, "run-subagent.jsonl"), waitLag: 50 * time.Millisecond, size: 100})
	d := opencode{cli{r, "opencode"}}
	e := evidence{same: equal}
	if _, err := d.session(context.Background(), t.TempDir(), &e, "prompt"); err != nil {
		t.Fatal(err)
	}
	if _, end := e.launched(agentInherit); end != enginesprobe.NotRun(reasonTimedOut) {
		t.Fatalf("launched status = %q; want %q", end, enginesprobe.NotRun(reasonTimedOut))
	}
	if n := operations(r); n["session.message.list"] != 0 {
		t.Fatalf("operations = %v; a child that timed out is not read", n)
	}
}

func TestOpenCodeFailedChildIsNotAnAnswer(t *testing.T) {
	// A launch that ended in error (OpenCode 2.6.6 with an invalid provider key)
	// names a model it never ran on: it must not count as a launch on that model.
	msgs := []ocMessage{
		{Type: "idle"},
		{Type: "assistant", Finish: "error", Model: struct {
			ID       string `json:"id"`
			Provider string `json:"providerID"`
		}{"claude-fable-5", "anthropic"}},
		{Type: "user"},
	}
	if !failed(msgs) {
		t.Fatal("an assistant message that ended in error is a failed child")
	}
	if failed(msgs[:1]) || failed(nil) {
		t.Fatal("no assistant message is not a failure")
	}
}

// errWait is the error of a wait call that failed on the engine's side.
type errWait struct{}

func (errWait) Error() string { return "exit 1" }

func TestOpenCodeErroredLaunchIsNotRun(t *testing.T) {
	e := evidence{same: equal, launches: []launch{{agent: agentInherit, errored: true}}}
	if _, end := e.launched(agentInherit); end != enginesprobe.NotRun(reasonErrored) {
		t.Fatalf("launched status = %q; want %q", end, enginesprobe.NotRun(reasonErrored))
	}
}
