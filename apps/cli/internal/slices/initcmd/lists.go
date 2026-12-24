package initcmd

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	gaboconfig "github.com/testeos-z/gabo-ai/apps/cli/internal/config"
)

// lists are the three lists of a run before its first write (intent 0047
// S29): what it regenerates, what it keeps, and what needs a decision. full
// names every file; otherwise the files of one folder share a line.
func (p *prepared) lists(full bool) ([]string, error) {
	changes, err := p.unit.Changes()
	if err != nil {
		return nil, err
	}
	var kept, decide []string
	for _, l := range p.run.left {
		line := l.Path + ": " + l.Why
		if l.Prelock {
			decide = append(decide, line)
		} else {
			kept = append(kept, line)
		}
	}
	announced, err := p.announced()
	if err != nil {
		return nil, err
	}
	slices.Sort(kept)
	slices.Sort(decide)
	decide = append(decide, announced...)

	out := section(nil, "regenerates", len(changes), changeLines(changes, full))
	out = section(out, "keeps", len(kept), kept)
	return section(out, "needs your decision", len(decide), decide), nil
}

// section adds one list to out.
func section(out []string, title string, n int, lines []string) []string {
	if n == 0 {
		return append(out, title+": nothing")
	}
	out = append(out, fmt.Sprintf("%s (%d):", title, n))
	for _, l := range lines {
		out = append(out, "  "+l)
	}
	return out
}

// folderOf is the folder a change is grouped by: the first two elements of its
// path, or the path itself when it has no more.
func folderOf(p string) string {
	parts := strings.SplitN(p, "/", 3)
	if len(parts) < 3 {
		return p
	}
	return parts[0] + "/" + parts[1]
}

// changeLines prints the changes, which are sorted by path.
func changeLines(changes []Change, full bool) []string {
	var out []string
	for len(changes) > 0 {
		folder, n := folderOf(changes[0].Path), 1
		for !full && n < len(changes) && folderOf(changes[n].Path) == folder {
			n++
		}
		if n == 1 {
			out = append(out, string(changes[0].Verb)+" "+changes[0].Path)
		} else {
			count := map[Verb]int{}
			for _, c := range changes[:n] {
				count[c.Verb]++
			}
			var parts []string
			for _, v := range []Verb{Create, Replace, Remove} {
				if count[v] > 0 {
					parts = append(parts, fmt.Sprintf("%s %d", v, count[v]))
				}
			}
			out = append(out, folder+"/: "+strings.Join(parts, ", "))
		}
		changes = changes[n:]
	}
	return out
}

// announced are the lines of the new configuration keys this project has not
// set. A project with no gabo.yaml gets them from its setup instead, and a
// file that cannot be read is reported by the run itself.
func (p *prepared) announced() ([]string, error) {
	b, err := p.unit.ReadFile(p.u.path(ConfigFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	list, err := gaboconfig.PendingAnnouncements(b)
	if err != nil {
		return nil, nil // the run reads the same file and reports it
	}
	var out []string
	for _, a := range list {
		out = append(out, fmt.Sprintf("%s %s is not set. Proposed: %s. Why: %s. Ask your agent to run gabo-setup; it writes a value only after you accept",
			ConfigFile, a.Key, a.Value, a.Reason))
	}
	return out, nil
}
