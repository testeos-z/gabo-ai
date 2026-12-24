package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/kernel"
)

// Layer names, lowest to highest precedence. LayerFlag is the single file
// given with --config, which replaces the layered lookup. There is no system
// layer: no file under /etc is ever read (T006).
const (
	LayerUser    = "user"
	LayerProject = "project"
	// LayerLocal is gabo.local.yaml at the project root, the project-local
	// user layer and the top one (intent 0034 D1).
	LayerLocal = "local"
	LayerFlag  = "flag"
)

// ProjectFile is the project layer's file name at the project root.
const ProjectFile = "gabo.yaml"

// LocalFile is the project-local user layer's file name at the project root;
// it is gitignored and never committed (intent 0034 D1).
const LocalFile = "gabo.local.yaml"

// Names from before the gabo-ai rename (TRD D26): never read, only reported.
const (
	formerProjectFile = "gbai.yaml"
	formerDir         = "gbai"
	userDir           = "gabo"
)

// FormerName is a config location from before the gabo-ai rename: Probe is
// the file whose presence shows the former name is still in use, From is
// what to rename and To its new name.
type FormerName struct {
	Probe string
	From  string
	To    string
}

// FormerNames returns the former user dir and project file locations that
// resolve, in the order of LayerPaths. The former user dir is probed through
// each file gabo keeps there: the user config and the reviewer's secrets
// file (reviewer.env).
func FormerNames(getenv func(string) string, projectRoot string) []FormerName {
	var out []FormerName
	if base := userBase(getenv); base != "" {
		from := path.Join(base, formerDir)
		for _, f := range []string{"config.yaml", "reviewer.env"} {
			out = append(out, FormerName{Probe: path.Join(from, f), From: from, To: path.Join(base, userDir)})
		}
	}
	if projectRoot != "" {
		from := path.Join(projectRoot, formerProjectFile)
		out = append(out, FormerName{Probe: from, From: from, To: path.Join(projectRoot, ProjectFile)})
	}
	return out
}

// Layer is one config file in the resolution order. An empty Path means the
// location could not be resolved (for example no HOME) and is skipped.
type Layer struct {
	Name  string
	Path  string
	Found bool
	// Version is the file's schema version; 0 when the file has none.
	Version int
}

// Resolution is the merged and validated config together with the
// layers it was looked up in.
type Resolution struct {
	Layers []Layer
	Config Config
	// Warnings are non-fatal problems, such as a personal key set in the
	// project file and ignored.
	Warnings []string
	// Settings is the effective value and source layer of every class B and
	// C key (intent 0034 S11), set whenever layers were read.
	Settings []Setting

	// docs are the layer documents after the class, personal and limit rules,
	// indexed like Layers; the role resolver reads them (see roleresolve.go).
	docs []map[string]any
}

// FileError is a config problem in one file: File is its path, or "merged
// from <paths>" for the merged result. Err holds one "<key path>: <reason>"
// line per problem (or the R12 "✗ <key> missing" lines). Read errors are
// never a FileError.
type FileError struct {
	File string
	Err  error
}

func (e *FileError) Error() string { return "config " + e.File + ": " + e.Err.Error() }

func (e *FileError) Unwrap() error { return e.Err }

// Reader reads a file; a missing file is reported with an error matching
// fs.ErrNotExist (kernel.FileSystem satisfies it).
type Reader interface {
	ReadFile(name string) ([]byte, error)
}

// LayerPaths returns the user, project and project-local layers in precedence
// order.
func LayerPaths(getenv func(string) string, projectRoot string) []Layer {
	project, local := "", ""
	if projectRoot != "" {
		project = path.Join(projectRoot, ProjectFile)
		local = path.Join(projectRoot, LocalFile)
	}
	return []Layer{
		{Name: LayerUser, Path: UserPath(getenv)},
		{Name: LayerProject, Path: project},
		{Name: LayerLocal, Path: local},
	}
}

// UserPath is $XDG_CONFIG_HOME/gabo/config.yaml, else ~/.config/gabo/config.yaml;
// relative values are ignored, as the XDG spec requires. Empty when neither resolves.
func UserPath(getenv func(string) string) string {
	if base := userBase(getenv); base != "" {
		return path.Join(base, userDir, "config.yaml")
	}
	return ""
}

// userBase is $XDG_CONFIG_HOME, else ~/.config; empty when neither is absolute.
func userBase(getenv func(string) string) string {
	if xdg := getenv("XDG_CONFIG_HOME"); path.IsAbs(xdg) {
		return xdg
	}
	if home := getenv("HOME"); path.IsAbs(home) {
		return path.Join(home, ".config")
	}
	return ""
}

// ProjectRoot is the git top-level of cwd, or cwd itself when cwd is not in a
// git repository, git cannot run or runner is nil.
func ProjectRoot(ctx context.Context, runner kernel.Runner, cwd string) string {
	if runner == nil {
		return cwd
	}
	res, err := runner.Run(ctx, kernel.Command{Name: "git", Args: []string{"rev-parse", "--show-toplevel"}, Dir: cwd})
	if err != nil || res.ExitCode != 0 {
		return cwd
	}
	top := strings.TrimSpace(string(res.Stdout))
	if !path.IsAbs(top) || strings.ContainsAny(top, "\n\r") {
		return cwd
	}
	return top
}

// LoadFile loads exactly one file (--config): no layering.
func LoadFile(r Reader, name string) (Resolution, error) {
	res := Resolution{Layers: []Layer{{Name: LayerFlag, Path: name}}}
	b, err := r.ReadFile(name)
	if err != nil {
		return res, fmt.Errorf("read config: %w", err)
	}
	res.Layers[0].Found = true
	cfg, err := Parse(b)
	if err == nil {
		// The Go errors come first: they carry the R12 "✗ <key> missing" form.
		err = ValidateSchema(SchemaLayer, b)
	}
	if err != nil {
		return res, fmt.Errorf("config %s: %w", name, err)
	}
	res.Layers[0].Version = cfg.Version
	res.Config = cfg
	// One file is one layer: the role resolver and the scalar-form warnings read it.
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err == nil {
		res.docs = []map[string]any{doc}
		res.Warnings = append(res.Warnings, scalarWarnings(res, doc, name)...)
		res.Warnings = append(res.Warnings, roleModelWarnings(res.docs)...)
	}
	return res, nil
}

// ErrNoConfig is returned by LoadLayers when no layer file exists. A caller
// that accepts a missing file (the shell hook mode, intent 0028 PD2) reads
// every key as its default; any other error still fails.
var ErrNoConfig = errors.New("no config file found")

// LoadLayers reads every existing layer in order and merges them: a higher
// layer overrides a lower one field by field (see Merge). Missing files are
// skipped; unknown keys and an unsupported version fail per file, and
// version is kept out of the merged document. Validation runs once on the
// merged result; no layer value is filled in. Every layer is also validated
// against its JSON Schema before the merge. Layers are returned with Found set, even on error.
func LoadLayers(r Reader, layers []Layer) (Resolution, error) {
	res := Resolution{Layers: append([]Layer(nil), layers...)}
	docs := make([]map[string]any, len(res.Layers))
	var used []string
	for i, l := range res.Layers {
		if l.Path == "" {
			continue
		}
		b, err := r.ReadFile(l.Path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return res, fmt.Errorf("read config %s: %w", l.Path, err)
		}
		res.Layers[i].Found = true
		doc, version, err := decodeLayer(b)
		if err != nil {
			return res, &FileError{File: l.Path, Err: err}
		}
		res.Layers[i].Version = version
		if version < 0 || version > MaxVersion {
			return res, &FileError{File: l.Path, Err: fmt.Errorf("version: must be between 0 and %d, got %d", MaxVersion, version)}
		}
		if l.Name == LayerProject {
			res.Warnings = append(res.Warnings, dropPersonalKeys(doc, l.Path)...)
		}
		// The switches live in gabo.yaml only (intent 0028 decision 9): a user
		// config that sets locks is refused, not merged into every project.
		if _, ok := doc["locks"]; ok && (l.Name == LayerUser || l.Name == LayerLocal) {
			return res, &FileError{File: l.Path, Err: errors.New("locks: only gabo.yaml may set it; remove the block from the user config")}
		}
		// Engine names get their own lines first, as in Parse (intent 0017
		// S3, S6), so gabo check prints the same refusal for a bad name.
		if err := layerRuntimeNames(doc); err != nil {
			return res, &FileError{File: l.Path, Err: err}
		}
		// Each layer is checked against its schema on its own, so a bad
		// value fails in the file that holds it even when a higher layer
		// overrides it. Personal keys are already gone from the project layer.
		if err := validateLayer(l.Name, doc); err != nil {
			return res, &FileError{File: l.Path, Err: err}
		}
		// version describes one file, not the merged document.
		delete(doc, "version")
		if l.Name == LayerUser || l.Name == LayerLocal {
			// Class A belongs to the team: ignored here with a warning, and an
			// unset value never overrides a lower layer (intent 0034 S2, S5).
			res.Warnings = append(res.Warnings, dropTeamLockedKeys(doc, l.Path)...)
			pruneUnset(doc)
		}
		docs[i] = doc
		used = append(used, l.Path)
	}
	// Team limits come from the project layer and bind the two user layers.
	var limits Limits
	for i, l := range res.Layers {
		if l.Name == LayerProject && l.Found {
			limits = projectLimits(docs[i])
		}
	}
	for _, i := range mergeOrder(res.Layers) {
		if l := res.Layers[i]; l.Found && (l.Name == LayerUser || l.Name == LayerLocal) {
			res.Warnings = append(res.Warnings, applyLimits(docs[i], limits, l.Path)...)
		}
	}
	// The model limit reads the engine each role runs on, so it runs after the
	// engine limit above has dropped what it forbids (intent 0035 S7).
	roleEngines := scalarRoleEngines(res.Layers, docs)
	for _, i := range mergeOrder(res.Layers) {
		if l := res.Layers[i]; l.Found && (l.Name == LayerUser || l.Name == LayerLocal) {
			res.Warnings = append(res.Warnings, applyModelLimits(docs[i], limits, roleEngines, l.Path)...)
		}
	}
	// Merge lowest first: project, global user file, project-local file.
	var merged map[string]any
	for _, i := range mergeOrder(res.Layers) {
		if res.Layers[i].Found {
			merged = Merge(merged, docs[i])
		}
	}
	res.Settings = effectiveSettings(res.Layers, docs)
	res.docs = docs
	if len(used) == 0 {
		var looked []string
		for _, l := range res.Layers {
			if l.Path != "" {
				looked = append(looked, l.Path)
			}
		}
		return res, fmt.Errorf("%w (looked in %s); create one or pass --config <file>", ErrNoConfig, strings.Join(looked, ", "))
	}
	b, err := yaml.Marshal(merged)
	if err != nil {
		return res, fmt.Errorf("encode merged config: %w", err)
	}
	cfg, err := Parse(b)
	if err == nil {
		// The Go errors come first, as in LoadFile; by the parity test the
		// schema agrees, and this keeps the merged result schema-checked too.
		err = validateValue(SchemaFile, merged)
	}
	if err != nil {
		return res, &FileError{File: "merged from " + strings.Join(used, ", "), Err: err}
	}
	res.Config = cfg
	// The 0034 scalar role keys are shorthand for the role's engine (intent 0035 S14).
	for _, i := range mergeOrder(res.Layers) {
		if res.Layers[i].Found {
			res.Warnings = append(res.Warnings, scalarWarnings(res, docs[i], res.Layers[i].Path)...)
		}
	}
	res.Warnings = append(res.Warnings, roleModelWarnings(docs)...)
	return res, nil
}

// layerRuntimeNames runs the engine-name rules of runtimes on one layer. The
// names need no other key, so a layer can be judged alone. An absent or null
// value is not a name (missing keys are judged on the merged result), and a
// shape the decoder refuses is left to the schema line.
func layerRuntimeNames(doc map[string]any) error {
	raw, ok := doc["runtimes"]
	if !ok || raw == nil {
		return nil
	}
	b, err := yaml.Marshal(raw)
	if err != nil {
		return nil
	}
	var rt Runtimes
	if err := yaml.Unmarshal(b, &rt); err != nil {
		return nil
	}
	var errs []error
	for _, e := range (Config{Runtimes: rt}).runtimeNameErrors() {
		errs = append(errs, fmt.Errorf("%s: %s", e.field, e.msg))
	}
	return errors.Join(errs...)
}

// validateLayer validates one decoded layer: the two user files (global and
// project-local) against the user schema, any other layer against the layer
// schema. Required keys are left to
// the merged result.
func validateLayer(name string, doc map[string]any) error {
	if doc == nil {
		return nil
	}
	if name == LayerUser || name == LayerLocal {
		return validateValue(SchemaUser, doc)
	}
	return validateValue(SchemaLayer, doc)
}

// decodeLayer checks a layer's keys against Config (unknown keys fail) and
// returns it as a generic mapping with its schema version. An empty document
// is an empty layer of version 0.
func decodeLayer(b []byte) (map[string]any, int, error) {
	if err := formerCloudKeyErrors(b); err != nil {
		return nil, 0, err
	}
	var probe Config
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&probe); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("decode yaml: %w", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, 0, fmt.Errorf("decode yaml: %w", err)
	}
	return doc, probe.Version, nil
}

// Merge returns lower overridden by higher: mappings present in both merge
// key by key; any other value in higher (scalar, list or null) replaces the
// lower one; a key absent in higher keeps the lower value. Inputs are not
// modified.
func Merge(lower, higher map[string]any) map[string]any {
	out := make(map[string]any, len(lower)+len(higher))
	for k, v := range lower {
		out[k] = v
	}
	for k, hv := range higher {
		lm, lok := out[k].(map[string]any)
		hm, hok := hv.(map[string]any)
		if lok && hok {
			out[k] = Merge(lm, hm)
			continue
		}
		out[k] = hv
	}
	return out
}
