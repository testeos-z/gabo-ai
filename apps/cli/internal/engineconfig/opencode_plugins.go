package engineconfig

import (
	"encoding/json"
	"slices"
	"strings"
)

// OpencodePackage is the npm package of the OpenCode stage-gate plugin,
// published with each release (intent 0038 S13, D9). gabo writes its entry
// from this constant, never from packages/opencode/package.json.
const OpencodePackage = "@gabo-ai/opencode"

// opencodePluginsKey is the OpenCode config key that lists plugins.
const opencodePluginsKey = "plugins"

// noPluginCopyNothing is the copy line when no config write happened; the
// plugins entry removes it when it writes.
const noPluginCopyNothing = "no " + OpencodeStageGate + " yet; nothing written"

// opencodeCopyStep is the step while the file copy is in place: the copy
// and the package must not both load, so gabo writes no entry (intent 0038
// Q6).
const opencodeCopyStep = "delete " + OpencodeStageGate + " and run gabo init again to use the " + OpencodePackage + " package entry"

// opencodePlugins adds the OpenCode plugins entry of OpencodePackage to the
// config that res writes or the project holds (intent 0038 S13, D9). It
// runs after the main-session and deny-rule merges, so the entry lands in
// the same file and the same write. A failure of those merges writes
// nothing more. The entry is written from in.Version (x.y.z, as the Pi
// entry), a development build writes nothing and prints the manual step,
// and an existing file copy of the stage gate blocks the entry.
func opencodePlugins(in Input, res Result) Result {
	if len(res.Section.Lines) > 0 && strings.HasPrefix(res.Section.Lines[0], FailurePrefix) {
		return res
	}
	file := opencodeConfig(in)
	if _, copied := in.Files[OpencodeStageGate]; copied {
		res.Section.Lines = append(res.Section.Lines, "no "+OpencodePackage+" plugins entry: "+OpencodeStageGate+" is in place and both would load the stage gate")
		res.Section.Steps = append(res.Section.Steps, opencodeCopyStep)
		return res
	}
	version := strings.TrimPrefix(in.Version, "v")
	if !isRelease(version) {
		res.Section.Lines = append(res.Section.Lines, "opencode: development build "+in.Version+"; no published "+OpencodePackage+" to pin; nothing written")
		res.Section.Steps = append(res.Section.Steps, `add "`+OpencodePackage+`@<version>" to `+opencodePluginsKey+` in `+file+` by hand, with <version> a released gabo version`)
		return res
	}
	want := OpencodePackage + "@" + version

	src, exists := res.Writes[file]
	if !exists {
		src, exists = in.Files[file]
	}
	if !exists {
		out := renderJSON(jsonObj{{opencodePluginsKey, []any{want}}}, "", "  ", true) + "\n"
		return opencodePluginWrote(res, file, []byte(out), "added "+opencodePluginsKey+" entry "+want)
	}
	top, reason := opencodeTop(src)
	if reason != "" {
		return Result{Section: Section{Lines: []string{opencodeFailure(file, reason)}}}
	}
	m, found := top.member(src, opencodePluginsKey)
	if !found {
		out := insertMember(src, top, jsonKV{opencodePluginsKey, []any{want}}, indentUnit(src, top))
		return opencodePluginWrote(res, file, out, "added "+opencodePluginsKey+" entry "+want)
	}
	if src[m.valStart] != '[' {
		return Result{Section: Section{Lines: []string{opencodeFailure(file, opencodePluginsKey+" is not an array")}}}
	}
	list := scanContainer(src, m.valStart)
	for _, it := range list.items {
		var name string
		if json.Unmarshal(src[it.start:it.end], &name) != nil || !namesOpencodePackage(name) {
			continue
		}
		if name == want {
			res.Section.Lines = slices.DeleteFunc(res.Section.Lines, func(l string) bool { return l == "unchanged "+file })
			res.Section.Lines = append(res.Section.Lines, "unchanged "+file+": "+opencodePluginsKey+" entry "+want+" present")
			res.Section.Steps = slices.DeleteFunc(res.Section.Steps, func(s string) bool { return s == opencodeStep })
			return res
		}
		out := splice(src, it.start, it.end, quoteJSON(want))
		return opencodePluginWrote(res, file, out, "updated "+opencodePluginsKey+" entry "+name+" to "+want)
	}
	out := list.insert(src, quoteJSON(want))
	return opencodePluginWrote(res, file, out, "added "+opencodePluginsKey+" entry "+want)
}

// opencodePluginWrote records the new bytes of file and its line, and drops
// the file-copy step: the entry now delivers the plugin.
func opencodePluginWrote(res Result, file string, out []byte, change string) Result {
	if res.Writes == nil {
		res.Writes = map[string][]byte{}
	}
	res.Writes[file] = out
	// The copy line of opencodeSettingsRule claims nothing is written; the
	// entry is the write it did not know about.
	res.Section.Lines = slices.DeleteFunc(res.Section.Lines, func(l string) bool { return l == noPluginCopyNothing })
	res.Section.Lines = append(res.Section.Lines, "wrote "+file+": "+change)
	res.Section.Steps = slices.DeleteFunc(res.Section.Steps, func(s string) bool { return s == opencodeStep })
	return res
}

// namesOpencodePackage reports whether a plugin name is OpencodePackage,
// with or without a version.
func namesOpencodePackage(name string) bool {
	rest, ok := strings.CutPrefix(name, OpencodePackage)
	return ok && (rest == "" || strings.HasPrefix(rest, "@"))
}
