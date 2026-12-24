package check

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/fstest"
)

// Intent 0047 S31: the notice names both versions and the one command.
func TestSessionNotice(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		proj    fstest.MapFS
		version string
		want    string
	}{
		"older project": {withStamp(intentWith(""), "0.30.0\n"), "0.32.0", "gabo notice: this project is on gabo 0.30.0 and the installed gabo is 0.32.0; run: gabo init"},
		"older binary":  {withStamp(intentWith(""), "0.32.0\n"), "v0.30.0", "gabo notice: this project is on gabo 0.32.0 and the installed gabo is 0.30.0; run: gabo update"},
		"equal":         {withStamp(intentWith(""), "v0.32.0\n"), "0.32.0", ""},
		"no stamp":      {intentWith(""), "0.32.0", ""},
		"odd stamp":     {withStamp(intentWith(""), "dev\n"), "0.32.0", ""},
		"dev binary":    {withStamp(intentWith(""), "0.30.0\n"), "dev", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			uc := NewUseCase(tt.proj, failingReader{}, goodUser(), Settings{Root: preRoot, Version: tt.version})
			got, ok := uc.SessionNotice()
			if got != tt.want || ok != (tt.want != "") {
				t.Fatalf("SessionNotice = %q, %v; want %q", got, ok, tt.want)
			}
			// The hook mode prints it and never fails.
			cmd := NewCommand(func(context.Context) (*UseCase, error) { return uc, nil })
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetArgs([]string{"--session-start"})
			want := tt.want
			if want != "" {
				want += "\n"
			}
			if err := cmd.Execute(); err != nil || out.String() != want {
				t.Fatalf("check --session-start = %q, %v; want %q", out.String(), err, want)
			}
		})
	}
}

func TestSessionStartNeverBlocks(t *testing.T) {
	t.Parallel()
	cmd := NewCommand(func(context.Context) (*UseCase, error) { return nil, errors.New("no project") })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--session-start"})
	if err := cmd.Execute(); err != nil || out.Len() != 0 {
		t.Fatalf("output %q, err %v; want silence", out.String(), err)
	}
	cmd.SetArgs([]string{"--session-start", "x"})
	var exit *ExitError
	if err := cmd.Execute(); !errors.As(err, &exit) || exit.Code != ExitUsage {
		t.Fatalf("an argument = %v, want a usage error", err)
	}
}

// Pi shows one version notice: the one of the binary, or the one of the
// package when the binary matches the project.
func TestJudgeFactsShowsOneVersionNotice(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		version, pkg string
		want         []Notification
	}{
		"binary differs": {"0.32.0", "0.32.0", []Notification{{Level: LevelInfo, Text: "gabo notice: this project is on gabo 0.30.0 and the installed gabo is 0.32.0; run: gabo init"}}},
		"package only":   {"0.30.0", "0.32.0", []Notification{{Level: LevelInfo, Text: "The gabo Pi package is 0.32.0 but this project's .gabo/VERSION is 0.30.0; next: run gabo init with the gabo CLI 0.32.0 to update the project's catalog."}}},
		"all equal":      {"0.30.0", "0.30.0", []Notification{}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			uc := NewUseCase(withStamp(intentWith(""), "0.30.0\n"), failingReader{}, goodUser(), Settings{Root: preRoot, Version: tt.version})
			got := uc.JudgeFacts(Facts{Event: EventSessionStart, Engine: "pi", Tools: []string{"subagent_run"}, PackageVersion: tt.pkg})
			if g, w := mustJSON(t, got.Notify), mustJSON(t, tt.want); g != w {
				t.Fatalf("notify = %s, want %s", g, w)
			}
		})
	}
}
