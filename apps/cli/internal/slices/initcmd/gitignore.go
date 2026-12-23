package initcmd

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// Project-local layer file that must never be committed (intent 0034 S6).
const (
	gitignoreFile  = ".gitignore"
	localLayerFile = "gabo.local.yaml"
)

// ensureGitignore makes sure .gitignore lists gabo.local.yaml. It appends one
// line when the entry is missing, keeps every existing byte, and reports
// whether it wrote.
func (u *UseCase) ensureGitignore() (bool, error) {
	return u.addGitignoreLine(localLayerFile)
}

// addGitignoreLine makes sure .gitignore lists entry (with or without a
// leading slash). It appends one line when the entry is missing, keeps every
// existing byte, and reports whether it wrote.
func (u *UseCase) addGitignoreLine(entry string) (bool, error) {
	if mode, err := u.store.Lstat(u.path(gitignoreFile)); err == nil {
		if mode&fs.ModeSymlink != 0 {
			return false, fmt.Errorf("%s is a symlink; init writes only inside the project, so replace it with a real file and rerun gabo init", gitignoreFile)
		}
		if !mode.IsRegular() {
			return false, fmt.Errorf("%s is not a regular file; move it away and rerun gabo init", gitignoreFile)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("stat %s: %w", gitignoreFile, err)
	}
	b, err := u.store.ReadFile(u.path(gitignoreFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("read %s: %w", gitignoreFile, err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if t := strings.TrimSpace(line); t == entry || t == "/"+entry {
			return false, nil
		}
	}
	out := string(b)
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	out += entry + "\n"
	if err := u.store.WriteFile(u.path(gitignoreFile), []byte(out)); err != nil {
		return false, fmt.Errorf("write %s: %w", gitignoreFile, err)
	}
	back, err := u.store.ReadFile(u.path(gitignoreFile))
	if err != nil {
		return false, fmt.Errorf("read back %s: %w", gitignoreFile, err)
	}
	if string(back) != out {
		return false, fmt.Errorf("read back %s: it does not hold the %s line that was written", gitignoreFile, entry)
	}
	return true, nil
}

// AddGitignoreLine makes sure the .gitignore of the project at dir lists entry
// (intent 0047 S15, the backup folder). It is the same write init makes.
func AddGitignoreLine(store Store, dir, entry string) (bool, error) {
	return (&UseCase{store: store, s: Settings{ProjectDir: dir}}).addGitignoreLine(entry)
}
