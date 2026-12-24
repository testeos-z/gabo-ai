package initcmd

import (
	"fmt"
	"io/fs"
	"time"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agentslock"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild"
)

// backupStamp names the backup folder of a run; backupIgnore is its .gitignore
// line (intent 0047 S15). Both are the build's (agentsbuild).
const (
	backupStamp  = agentsbuild.BackupStamp
	backupIgnore = agentsbuild.BackupIgnore
)

// Agents is the agent step of init (intent 0047 S15, D10): it renders the
// agent files of runtimes before the engine step, so the lock migration
// applies to them. A nil Agents in Settings skips the step.
type Agents struct {
	// Tree is the project. It must not follow a link out of the project.
	Tree fs.FS
	// Out writes the project and Lock records the agent files.
	Out       agentsbuild.Writer
	Lock      agentslock.Store
	Renderers []agentsbuild.Renderer
	// ReplacePrelock is init --replace-prelock.
	ReplacePrelock bool
	// Now stamps the backup folder; nil means time.Now.
	Now func() time.Time
}

// agentsStep is what the agent step adds to the init output.
type agentsStep struct {
	// Lines are the "!" warnings and the failure line, in order.
	Lines []string
	// Kept counts the agent files left unchanged.
	Kept int
	// Failed is true when the step could not write the agent files; Err is why.
	Failed bool
	Err    error
	// Blocked is true when an edited or pre-lock file was kept: the run exits 1 (D16).
	Blocked bool
	// Left are the agent files and links left unchanged, for the lists of S29.
	Left []agentsbuild.Left
}

// agentStep renders the agent files and applies the lock migration (S15). A
// failure is one ✗ line; the engine step still runs after it.
func (u *UseCase) agentStep(version string) agentsStep {
	a := u.s.Agents
	if a == nil {
		return agentsStep{}
	}
	// A gabo.yaml or recipe that does not build leaves the agent files as they
	// are and warns; the engine step is lenient about a partial config too.
	notBuilt := func(err error) agentsStep {
		return agentsStep{Lines: []string{"! agents: not built: " + err.Error() + "; fix it and run gabo init again"}}
	}
	// A write that fails is an engine-style failure, like the engine files.
	fail := func(err error) agentsStep {
		return agentsStep{Failed: true, Err: fmt.Errorf("agents: %w", err), Lines: []string{engineconfig.FailurePrefix + " agents: " + err.Error() + "; fix it and run gabo init again"}}
	}
	in, err := agentsbuild.Load(a.Tree, a.Renderers, version)
	if err != nil {
		return notBuilt(err)
	}
	set, err := agentsbuild.Compute(in, "")
	if err != nil {
		return notBuilt(err)
	}
	stamp := u.stamp()
	m := agentsbuild.Migrate(in, set, agentsbuild.MigrateOptions{ReplacePrelock: a.ReplacePrelock, Stamp: stamp})
	if len(m.Backup) > 0 {
		if _, err := agentsbuild.Backup(a.Out, stamp, m.Backup); err != nil {
			return fail(err)
		}
		if _, err := u.addGitignoreLine(backupIgnore); err != nil {
			return fail(err)
		}
	}
	if err := agentsbuild.Apply(a.Out, a.Lock, m.Set); err != nil {
		return fail(err)
	}
	var lines []string
	for _, n := range m.Set.Notes {
		lines = append(lines, "! "+n)
	}
	return agentsStep{Lines: lines, Kept: len(m.Kept), Blocked: len(m.Blocking) > 0, Left: m.Set.Left}
}

// stamp is the time of the run as the backup folders are named.
func (u *UseCase) stamp() string {
	now := time.Now
	if u.s.Agents != nil && u.s.Agents.Now != nil {
		now = u.s.Agents.Now
	}
	return now().UTC().Format(backupStamp)
}

// keptLine closes the output of an init that kept agent files (intent 0047 S15).
func keptLine(n int) string {
	return fmt.Sprintf("agents: kept %d agent file(s) unchanged; read the ! lines above", n)
}

// SetReplacePrelock sets init --replace-prelock for the agent step (intent 0047 S15).
func (u *UseCase) SetReplacePrelock(on bool) {
	if u.s.Agents != nil {
		u.s.Agents.ReplacePrelock = on
	}
}
