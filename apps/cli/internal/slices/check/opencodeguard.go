package check

import (
	"io/fs"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/engineconfig"
)

// opencodeGuardLine returns the failure of a project in which the OpenCode
// stage-gate copy and a gabo plugins entry both load the stage gate (intent
// 0047 S23 d, D24), or "" when they do not. It only reads: gabo init removes an
// untouched copy, and an edited copy is the owner's to delete.
func opencodeGuardLine(project fs.FS) string {
	if _, err := fs.Stat(project, engineconfig.OpencodeStageGate); err != nil {
		return ""
	}
	for _, file := range engineconfig.OpencodeConfigs {
		b, err := fs.ReadFile(project, file)
		if err != nil || !engineconfig.HasOpencodeEntry(b) {
			continue
		}
		return engineconfig.FailurePrefix + " " + engineconfig.OpencodeStageGate + " and the plugins entry of " + file +
			" both load the stage gate; run gabo init, or delete the copy by hand when you edited it"
	}
	return ""
}
