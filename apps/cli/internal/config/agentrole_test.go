package config

import "testing"

// Intent 0041 D3 (T15): the coder worker and its alias map to the coder model
// role, so models.<engine>.coder still reaches the agent files.
func TestAgentRoleOfTheCoderWorker(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]string{"gabo-worker-coder": "coder", "gabo-coder": "coder", "gabo-pm": "pm"} {
		got, ok := agentRole(id)
		if !ok || got != want {
			t.Errorf("agentRole(%q) = %q, %v; want %q, true", id, got, ok, want)
		}
	}
}
