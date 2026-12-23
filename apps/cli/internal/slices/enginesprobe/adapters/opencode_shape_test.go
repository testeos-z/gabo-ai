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

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/enginesprobe"
)

// pageSize is how many messages one session.message.list page holds in the
// fake engine; the probe asks for pageLimit and follows the cursor.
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

// realRunner answers the OpenCode calls with the recorded fixtures: run prints
// the run-subagent stream; every session's messages are the given page
// fixture, cut into pages of size messages (cursor and limit honored).
func realRunner(t *testing.T, run []byte, messages []byte, size int) *kerneltest.Runner {
	t.Helper()
	var fx struct {
		Data []any `json:"data"`
	}
	if err := json.Unmarshal(messages, &fx); err != nil {
		t.Fatal(err)
	}
	all := fx.Data
	return &kerneltest.Runner{Handle: func(c kernel.Command) (kernel.Result, error) {
		switch {
		case slices.Equal(c.Args, []string{"--version"}):
			return ok([]byte("opencode v2.6.6\n"))
		case c.Args[0] == "run":
			return ok(run)
		case strings.Join(c.Args[:min(2, len(c.Args))], " ") == "api session.message.list":
			return ok(page(t, all, c.Args, size))
		}
		t.Fatalf("unexpected call %q", c.Args)
		return kernel.Result{}, nil
	}}
}

func TestOpenCodeModelAndAnswerComeFromAssistantMessages(t *testing.T) {
	d := opencode{cli{realRunner(t, nil, fixture(t, "messages-settled.json"), 100), "opencode"}}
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
	d := opencode{cli{realRunner(t, nil, fixture(t, "messages-settled.json"), 1), "opencode"}}
	answer, err := d.answer(context.Background(), t.TempDir(), "ses_child_fx")
	if err != nil || answer != "OK" {
		t.Fatalf("answer = %q, %v; want OK from a later page", answer, err)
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

func TestOpenCodeRunSubagentEventNamesItsChildSession(t *testing.T) {
	r := realRunner(t, fixture(t, "run-subagent.jsonl"), fixture(t, "messages-settled.json"), 100)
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
	if l.agent != agentInherit || l.model != "prov/big" || l.text != "OK" || l.running {
		t.Fatalf("launch = %+v; want agent %s on prov/big answering OK, settled", l, agentInherit)
	}
}

func TestOpenCodeReportsASubagentStillRunning(t *testing.T) {
	// The parent ends while its subagent is still working: the answer is not
	// there yet, and the check says so instead of reading it as "no text".
	old := childWait
	childWait = 0
	t.Cleanup(func() { childWait = old })
	r := realRunner(t, fixture(t, "run-subagent.jsonl"), fixture(t, "messages-running.json"), 100)
	d := opencode{cli{r, "opencode"}}
	e := evidence{same: equal}
	if _, err := d.session(context.Background(), t.TempDir(), &e, "prompt"); err != nil {
		t.Fatal(err)
	}
	if len(e.launches) != 1 || !e.launches[0].running {
		t.Fatalf("launches = %+v; want the launch marked running", e.launches)
	}
	if _, end := e.launched(agentInherit); end != enginesprobe.NotRun(reasonRunning) {
		t.Fatalf("launched status = %q; want %q", end, enginesprobe.NotRun(reasonRunning))
	}
}
