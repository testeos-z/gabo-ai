package check

import "testing"

// The gabo_facts payloads the Pi extension sends (packages/pi/extensions/gabo.ts,
// sessionFacts and the tool_call facts; packages/pi/test/tool-call.test.ts).
// They pin the contract facts.go keeps (intent 0038 S6): the same stdin gives
// the same exit code, stdout and stderr, with and without the optional fields.
func TestFactsContractPiPayloads(t *testing.T) {
	t.Parallel()
	refusal := mustJSON(t, SubagentRefusal)
	tests := []struct {
		name, stdin, out string
		code             int
	}{
		{
			name:  "session_start with package_version and no subagent tool",
			stdin: `{"gabo_facts":1,"event":"session_start","engine":"pi","tools":["read","bash","edit","write"],"package_version":"0.5.0"}`,
			out:   `{"notify":[{"level":"warning","text":` + refusal + `}],"block":null}` + "\n",
		},
		{
			name:  "session_start without optional fields",
			stdin: `{"gabo_facts":1,"event":"session_start","engine":"pi","tools":["read"]}`,
			out:   `{"notify":[{"level":"warning","text":` + refusal + `}],"block":null}` + "\n",
		},
		{
			name:  "session_start with subagent_run",
			stdin: `{"gabo_facts":1,"event":"session_start","engine":"pi","tools":["read","subagent_run"],"package_version":"0.5.0"}`,
			out:   `{"notify":[],"block":null}` + "\n",
		},
		{
			name:  "tool_call write to .pi/agents with no subagent tool",
			stdin: `{"gabo_facts":1,"event":"tool_call","engine":"pi","tools":["read","bash","edit","write"],"package_version":"0.5.0","target_paths":[".pi/agents/gabo-coder.md"]}`,
			out:   `{"notify":[],"block":{"reason":` + refusal + `}}` + "\n",
			code:  ExitFailed,
		},
		{
			name:  "tool_call on README.md without package_version",
			stdin: `{"gabo_facts":1,"event":"tool_call","engine":"pi","tools":["read","bash","edit","write"],"target_paths":["README.md"]}`,
			out:   `{"notify":[],"block":null}` + "\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out, errOut, code := runFacts(t, preFactory, tt.stdin)
			if code != tt.code || out != tt.out || errOut != "" {
				t.Fatalf("exit %d, stdout %q, stderr %q; want exit %d, stdout %q, no stderr", code, out, errOut, tt.code, tt.out)
			}
		})
	}
}
