package main

import (
	"bufio"
	"context"
	"errors"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read"
	readadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/read/adapters"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/agents"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel/osfs"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/knownprojects"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/setupprompt"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/skills"
	buildadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/agentsbuild/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check/adapters/basecommit"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check/adapters/gitindex"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check/adapters/outcomefile"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/check/adapters/prbase"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/configshow"
	discoveryadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/discoverability/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd"
	initadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/initcmd/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/update"
	updateadapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/update/adapters"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/workers"
	workeradapters "github.com/testeos-z/gabo-ai/apps/cli/internal/slices/workers/adapters"
)

// reviewerSkillDir is the user-level location of the gabo-reviewer skill
// (TRD 9.4): ${XDG_DATA_HOME:-~/.local/share}/gabo/skills/gabo-reviewer. A
// relative XDG_DATA_HOME is ignored, as the XDG spec requires.
func reviewerSkillDir(getenv func(string) string) (string, error) {
	data := getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home := getenv("HOME")
		if !filepath.IsAbs(home) {
			return "", errors.New("reviewer skill dir: set XDG_DATA_HOME or HOME to an absolute path")
		}
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "gabo", "skills", "gabo-reviewer"), nil
}

// initFactory builds the init run lazily, so help and usage errors never
// touch the filesystem. The project is the git top-level of the working
// directory, or the directory itself.
func initFactory(runner kernel.Runner, version string, upd updateDeps) initcmd.Factory {
	return func(ctx context.Context) (*initcmd.Init, error) {
		wd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		dir, err := reviewerSkillDir(os.Getenv)
		if err != nil {
			return nil, err
		}
		// skills.Files excludes gabo-reviewer, which never enters the repository (D20).
		embedded, err := skills.Files()
		if err != nil {
			return nil, err
		}
		reviewer, err := skills.ReviewerFiles()
		if err != nil {
			return nil, err
		}
		prompts, err := agents.Files()
		if err != nil {
			return nil, err
		}
		project := config.ProjectRoot(ctx, runner, wd)
		var updater initcmd.Updater
		if upd.binary != nil {
			updater = selfupdate.NewUseCase(upd.releases, upd.binary,
				adapters.Console{In: bufio.NewReader(upd.in), Out: upd.out},
				selfupdate.Settings{
					BaseURL: upd.baseURL, PublicKey: upd.publicKey,
					GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
					Interactive: upd.interactive,
					CI:          upd.getenv("CI") != "",
					OptOut:      upd.getenv(selfupdate.OptOutEnv) != "",
					Args:        upd.args,
				})
		}
		// One reader for both questions, so the second reads the next line.
		in := bufio.NewReader(upd.in)
		interactive := initcmd.AnswerAllowed(upd.interactive, os.Getenv("CI"), false)
		discovery := &initcmd.Discovery{
			Store: osfs.FS{}, ProjectDir: project,
			UserConfig:  config.UserPath(os.Getenv),
			Interactive: interactive,
			CI:          os.Getenv("CI") != "",
			In:          in,
			GH:          discoveryadapters.GH{Runner: runner, Dir: project},
			Host:        discoveryadapters.GH{Runner: runner, Dir: project},
		}
		// The agent step reads the project through a root, so a link inside it
		// never leads out of the project (intent 0047 S15).
		tree, err := os.OpenRoot(project)
		if err != nil {
			return nil, err
		}
		return &initcmd.Init{
			Updater: updater,
			Remember: func(project string) error {
				store, err := knownprojects.Default(os.Getenv)
				if err != nil {
					return err
				}
				return store.Record(project, time.Now())
			},
			Status:    statusTable{factory: statusFactory(runner, version, os.Getenv, os.Getwd, os.UserHomeDir)},
			Discovery: discovery,
			MergeDelete: &initcmd.MergeDelete{
				Store: osfs.FS{}, ProjectDir: project, Interactive: interactive, In: in,
				GH: discoveryadapters.GH{Runner: runner, Dir: project},
			},
			Reviewer: initcmd.NewReviewer(osfs.FS{}, toFiles(reviewer, "gabo-reviewer/"), initcmd.ReviewerSettings{
				Dir: dir, ProjectDir: project, Version: version,
			}),
			Catalog: initcmd.NewUseCase(osfs.FS{}, toFiles(embedded, ""), initcmd.Settings{
				ProjectDir: project, Version: version, SetupPrompt: setupprompt.Text,
				Pi: piProbe{project: project}, Prompts: prompts,
				Links: initadapters.UserLinks{}, ReviewerDir: dir, Getenv: os.Getenv,
				// Every project file of the run is written, or none (intent 0047 S28).
				Begin: func() initcmd.Unit { return initadapters.NewUnit(project, tree) },
				Agents: &initcmd.Agents{
					Tree: tree.FS(), Out: buildadapters.Disk{Root: project},
					Lock: buildadapters.NewLock(project), Renderers: buildadapters.Renderers(),
				},
			}),
		}, nil
	}
}

// updateUseCase wires gabo update (#1440): the latest CLI release from the
// GitHub release list, and the self-update of init run standalone, with the
// same opt-outs, terminal and CI rules. have is the running version.
func updateUseCase(runner kernel.Runner, have string, upd updateDeps) *update.UseCase {
	var updater update.Updater
	if upd.binary != nil {
		updater = selfupdate.NewUseCase(upd.releases, upd.binary,
			adapters.Console{In: bufio.NewReader(upd.in), Out: upd.out},
			selfupdate.Settings{
				BaseURL: upd.baseURL, PublicKey: upd.publicKey,
				GOOS: runtime.GOOS, GOARCH: runtime.GOARCH,
				Interactive: upd.interactive,
				CI:          upd.getenv("CI") != "",
				OptOut:      upd.getenv(selfupdate.OptOutEnv) != "",
				Args:        upd.args,
				Standalone:  true,
			})
	}
	latest := updateadapters.GitHubLatest{Releases: upd.releases, URL: updateadapters.ReleasesURL}
	project := updateadapters.Init{Binary: upd.binary, Dir: os.Getwd, Runner: runner}
	return update.NewUseCase(latest, updater, have).WithInit(project).
		WithProjects(updateadapters.Projects{Getenv: upd.getenv, Dir: os.Getwd, Runner: runner})
}

// checkFactory builds the check run lazily. The project is the git top-level
// of the working directory, or the directory itself; GABO_UPGRADE_PR=1 (set
// by the reviewer scripts and CI on an upgrade PR) validates only the config.
// With CI set the user-level reviewer link is not checked.
func checkFactory(runner kernel.Runner, version string, getenv func(string) string, getwd func() (string, error)) check.Factory {
	return func(ctx context.Context) (*check.UseCase, error) {
		wd, err := getwd()
		if err != nil {
			return nil, err
		}
		embedded, err := skills.Files()
		if err != nil {
			return nil, err
		}
		project := config.ProjectRoot(ctx, runner, wd)
		// An unknown reviewer dir is reported by the check, not here.
		reviewerDir, _ := reviewerSkillDir(getenv)
		return check.NewUseCase(os.DirFS(project), osfs.FS{}, osfs.FS{}, check.Settings{
			Version:      version,
			Catalog:      toFiles(embedded, ""),
			Layers:       config.LayerPaths(getenv, project),
			UpgradePR:    getenv("GABO_UPGRADE_PR") == "1",
			Former:       config.FormerNames(getenv, project),
			Getenv:       getenv,
			ReviewerDir:  reviewerDir,
			Root:         project,
			Resolve:      filepath.EvalSymlinks,
			Readlink:     readlink,
			WorkDir:      wd,
			FoldCase:     foldsCase(project),
			CI:           getenv("CI") != "",
			OutcomePath:  getenv(check.EnvOutcomePath),
			Outcomes:     outcomefile.File{},
			PullRequests: prbase.GH{Runner: runner, Dir: project},
			Base:         basecommit.Git{Runner: runner, Dir: project},
			Index:        gitindex.Git{Runner: runner, Dir: project},
			Task:         getenv(check.EnvTask),
			Engine:       getenv(check.EnvEngine),
			Session:      getenv(check.EnvSession),
		}), nil
	}
}

// configLoader reads the three layers of the project at the working directory
// for `gabo config show`. It reads files only.
func configLoader(runner kernel.Runner, getenv func(string) string, getwd func() (string, error)) configshow.Loader {
	return func(ctx context.Context) (config.Resolution, error) {
		wd, err := getwd()
		if err != nil {
			return config.Resolution{}, err
		}
		return config.LoadLayers(osfs.FS{}, config.LayerPaths(getenv, config.ProjectRoot(ctx, runner, wd)))
	}
}

// foldsCase reports whether the filesystem at dir ignores case: dir with
// its last letter's case swapped names the same directory. A dir without
// letters cannot be spelled in another case and reports false.
func foldsCase(dir string) bool {
	swapped := swapLastLetterCase(dir)
	if swapped == dir {
		return false
	}
	a, err := os.Stat(dir)
	if err != nil {
		return false
	}
	b, err := os.Stat(swapped)
	return err == nil && os.SameFile(a, b)
}

// swapLastLetterCase returns s with the case of its last cased letter
// swapped.
func swapLastLetterCase(s string) string {
	r := []rune(s)
	for i := len(r) - 1; i >= 0; i-- {
		if up, low := unicode.ToUpper(r[i]), unicode.ToLower(r[i]); up != low {
			if r[i] == up {
				r[i] = low
			} else {
				r[i] = up
			}
			return string(r)
		}
	}
	return s
}

// readlink reports whether p is a symlink and its target as stored.
func readlink(p string) (string, bool, error) {
	info, err := os.Lstat(p)
	if err != nil || info.Mode()&fs.ModeSymlink == 0 {
		return "", false, err
	}
	target, err := os.Readlink(p)
	return target, err == nil, err
}

// toFiles converts embedded files, trimming prefix from each path.
func toFiles(embedded []skills.File, prefix string) []initcmd.File {
	files := make([]initcmd.File, 0, len(embedded))
	for _, f := range embedded {
		files = append(files, initcmd.File{Path: strings.TrimPrefix(f.Path, prefix), Data: f.Data})
	}
	return files
}

// piProbe is the os/exec adapter of initcmd.PiProbe (intent 0016 S1, D1). It
// runs `pi list` in the project, read-only, and looks gentle-shell up on PATH;
// it writes nothing.
type piProbe struct{ project string }

// PiList runs `pi list`; ok is false when pi is not on PATH, exits non-zero
// or ctx ends first.
func (p piProbe) PiList(ctx context.Context) ([]byte, bool) {
	bin, err := exec.LookPath("pi")
	if err != nil {
		return nil, false
	}
	cmd := exec.CommandContext(ctx, bin, "list")
	cmd.Dir = p.project
	cmd.WaitDelay = time.Second // a grandchild that keeps stdout open cannot hold init
	out, err := cmd.Output()
	if err != nil {
		return nil, false
	}
	return out, true
}

// GentleShellOnPath reports whether the gentle-shell launcher is on PATH.
func (piProbe) GentleShellOnPath() bool {
	_, err := exec.LookPath("gentle-shell")
	return err == nil
}

// workerFactory builds the worker run lazily: the catalog is the project's
// .gabo/skills copy, and no open-wave connector is wired yet (por conectar).
func workerFactory(runner kernel.Runner, getwd func() (string, error)) workers.Factory {
	return func(ctx context.Context) (*workers.UseCase, error) {
		wd, err := getwd()
		if err != nil {
			return nil, err
		}
		project := config.ProjectRoot(ctx, runner, wd)
		cat := workeradapters.Catalog{Root: filepath.Join(project, initcmd.CatalogDir)}
		return workers.NewUseCase(cat, workeradapters.Unconnected{}), nil
	}
}

// readUseCase wires gabo read (TRD 9.4, intent 0049 S16 to S19): the files, the reading
// settings, the browser opener and the page server, each a driven adapter of the slice.
func readUseCase(runner kernel.Runner, getenv func(string) string, getwd func() (string, error)) read.UseCase {
	files := readadapters.Files{Runner: runner, Getwd: getwd}
	return read.UseCase{
		Files:    files,
		Settings: readadapters.Settings{Runner: runner, Getenv: getenv, Getwd: getwd},
		Pages:    readadapters.Pages{ScratchRoot: readScratchRoot(getenv)},
		Opener:   readadapters.Browser{GOOS: runtime.GOOS},
		Store:    readadapters.Documents{Files: files},
	}
}

// readScratchRoot is the folder of the reading pages' run folders and temporary copies:
// the user state folder, never a repository.
func readScratchRoot(getenv func(string) string) string {
	if state := getenv("XDG_STATE_HOME"); filepath.IsAbs(state) {
		return filepath.Join(state, "gabo", "read")
	}
	home := getenv("HOME")
	if !filepath.IsAbs(home) {
		// No absolute home: no scratch folder at all, so no page address or copy lands in a relative path.
		return ""
	}
	return filepath.Join(home, ".local", "state", "gabo", "read")
}
