package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/kerneltest"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/outcome"
)

// S27 point 2: the outcome keeps a bounded tail of each check's output, so a
// secret printed early in a check never reaches the outcome object.
func checkRunWithStdout(stdout string) (string, error) {
	runner := &kerneltest.Runner{Handle: func(kernel.Command) (kernel.Result, error) {
		return kernel.Result{Stdout: []byte(stdout)}, nil
	}}
	c, err := checkRun{runner: runner, ctx: context.Background(), dir: "."}.Run(outcome.Entry{Command: "go test ./..."})
	return c.Output, err
}

func TestCheckOutputDropsEarlyLinesAndKeepsTheTail(t *testing.T) {
	var b strings.Builder
	b.WriteString("TOKEN=early-secret\n")
	for i := range 200 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	out, err := checkRunWithStdout(b.String())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "TOKEN=early-secret") {
		t.Errorf("an early line of a check was kept: %q", out)
	}
	if !strings.Contains(out, "line 199\n") {
		t.Errorf("the last line of a check was dropped: %q", out)
	}
	if len(out) > 4096 {
		t.Errorf("check output is %d bytes, want at most 4096", len(out))
	}
}

func TestCheckOutputKeepsExactlyTwentyLines(t *testing.T) {
	var b strings.Builder
	for i := range 20 {
		fmt.Fprintf(&b, "line %d\n", i)
	}
	out, err := checkRunWithStdout(b.String())
	if err != nil {
		t.Fatal(err)
	}
	if out != b.String() {
		t.Errorf("twenty lines came back changed (%d bytes, want %d): %q", len(out), b.Len(), out)
	}
}

func TestCheckOutputCapsOneHugeLine(t *testing.T) {
	out, err := checkRunWithStdout(strings.Repeat("x", 1<<20) + "END\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) > 4096 {
		t.Errorf("one huge line gave %d bytes, want at most 4096", len(out))
	}
	if !strings.HasSuffix(out, "END\n") {
		t.Errorf("the tail of the huge line was dropped: %q", out[len(out)-min(len(out), 40):])
	}
}
