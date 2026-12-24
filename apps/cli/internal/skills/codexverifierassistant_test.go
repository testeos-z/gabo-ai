package skills

import (
)

// Intent 0039 S6, S8, D4 (plan T6): on Codex the assistant alone launches the
// read-only fresh-context verifier as a direct child and relays its result to
// the coder. The five surfaces (the Codex coder template variant, the coder
// skill, the assistant skill, the wave instructions and the Codex runtime
// skill) say so the same way, and the assistant closes the verifier thread or
// names the runtime limitation in the wave report.
const (
	verifierAloneLaunch = "the assistant alone launches the read-only fresh-context verifier"
	verifierDirectChild = "as a direct child of the assistant"
	verifierLimitLine   = "runtime limitation: verifier thread not closable"
)
