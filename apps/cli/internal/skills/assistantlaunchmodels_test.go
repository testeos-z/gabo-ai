package skills

import "testing"

// Intent 0047 S7, D5 (plan T19): the assistant launches a replacement gabo-coder
// itself, so it resolves that launch's model with `gabo models resolve` as the
// cycle does, and it reads no model from gabo.yaml.
func TestAssistantResolvesTheModelBeforeACoderLaunch(t *testing.T) {
	t.Parallel()
	doc := readCatalog(t, "gabo-assistant/SKILL.md")
	requireIn(t, "gabo-assistant", doc, []string{
		"run `gabo models resolve <id> --engine <e> [--tier <t>]` from the main checkout",
		"`<model> launch` passes the model through the engine's launch channel",
		"`session`, `<model> file` and `not applied: <reason>` launch with no override",
		"You never read the models of `gabo.yaml` yourself",
	})
}
