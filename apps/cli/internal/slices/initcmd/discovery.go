package initcmd

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	gcfg "github.com/testeos-z/gabo-ai/apps/cli/internal/config"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/discoverability"
)

// AnswerAllowed reports whether the star and badge question may be asked: a
// terminal on stdin, CI unset and no --yes (intent 0037 S8, S11). Every other
// run counts as no answer.
func AnswerAllowed(tty bool, ci string, yes bool) bool {
	return tty && ci == "" && !yes
}

// Discovery asks the one combined star and badge question once (intent 0037
// S8 to S11). The star answer is stored in the user layer, the badge answer in
// gabo.yaml (D2). Interactive false means no answer: nothing is asked,
// recorded, starred or opened.
type Discovery struct {
	Store       Store
	ProjectDir  string
	UserConfig  string // the user layer file; empty when HOME does not resolve
	Interactive bool
	In          *bufio.Reader
	Out         io.Writer
	GH          discoverability.GHRunner
	Host        discoverability.HostRunner
}

// Run asks only the parts still unanswered, records the reply, then performs
// the star or the badge pull request for the parts asked now. It returns the
// lines to print after the question.
func (d *Discovery) Run(ctx context.Context) ([]string, error) {
	// Without gabo.yaml the question waits: the setup prompt of a fresh project
	// stays the last output (D25), and the next run after gabo.yaml asks it.
	if _, err := d.Store.ReadFile(d.projectFile()); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	state, badgeOK, repo, base, err := d.load()
	if err != nil {
		return nil, err
	}
	q, _ := discoverability.NextQuestion(state)
	if d.UserConfig == "" {
		q.Star = false
	}
	if !badgeOK {
		q.Badge = false
	}
	if !q.Star && !q.Badge {
		return nil, nil
	}
	if !d.Interactive {
		return []string{"star and badge question not asked: no terminal answer (run gabo init at a terminal to answer it)"}, nil
	}
	fmt.Fprint(d.Out, question(q))
	line, err := d.In.ReadString('\n')
	if err != nil && line == "" {
		return []string{"no answer read: nothing recorded"}, nil
	}
	next, err := state.Apply(q, line)
	if errors.Is(err, discoverability.ErrInvalidReply) {
		return []string{"reply must be yes, no or Enter: nothing recorded, the question is asked again on the next run"}, nil
	}
	if q.Star {
		if err := recordAnswer(d.Store, d.UserConfig, "star", string(next.Star)); err != nil {
			return nil, err
		}
	}
	if q.Badge {
		if err := recordAnswer(d.Store, d.projectFile(), "badge", string(next.Badge)); err != nil {
			return nil, err
		}
	}
	var lines []string
	if q.Star {
		var buf bytes.Buffer
		discoverability.Star(ctx, d.GH, next.Star, &buf)
		lines = append(lines, strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")...)
	}
	if q.Badge && next.Badge == discoverability.Yes {
		res := discoverability.ProposeBadge(ctx, next.Badge, discoverability.BadgeRequest{Repo: repo, Base: base}, d.Host)
		lines = append(lines, badgeLines(res)...)
	}
	return lines, nil
}

// question is the one combined question; both parts share one reply, yes by Enter.
func question(q discoverability.Question) string {
	switch {
	case q.Star && q.Badge:
		return "Star " + discoverability.RepositoryName + " with gh and open a pull request that adds the Made with gabo-ai badge to this project's README? [Y/n] "
	case q.Star:
		return "Star " + discoverability.RepositoryName + " with gh? [Y/n] "
	default:
		return "Open a pull request that adds the Made with gabo-ai badge to this project's README? [Y/n] "
	}
}

func badgeLines(res discoverability.BadgeResult) []string {
	switch res.Outcome {
	case discoverability.BadgeOpened:
		return []string{"opened the badge pull request: " + res.PRURL}
	case discoverability.BadgeAlreadyProposed:
		return []string{"badge pull request already open or merged: nothing opened"}
	case discoverability.BadgeAlreadyInReadme:
		return []string{"README already has the badge: nothing opened"}
	case discoverability.BadgeFailed:
		return []string{fmt.Sprintf("could not open the badge pull request: %v", res.Err), "add this line to README.md yourself:", res.Text}
	}
	return nil
}

func (d *Discovery) projectFile() string { return filepath.Join(d.ProjectDir, ConfigFile) }

// load reads the recorded answers. The badge part is asked only when gabo.yaml
// names a repository and integration branch to open the pull request against.
func (d *Discovery) load() (state discoverability.State, badgeOK bool, repo, base string, err error) {
	if d.UserConfig != "" {
		b, rerr := d.Store.ReadFile(d.UserConfig)
		if rerr != nil && !errors.Is(rerr, fs.ErrNotExist) {
			return state, false, "", "", fmt.Errorf("read %s: %w", d.UserConfig, rerr)
		}
		if rerr == nil {
			var u struct {
				Discoverability gcfg.Discoverability `yaml:"discoverability"`
			}
			if err := yaml.Unmarshal(b, &u); err != nil {
				return state, false, "", "", fmt.Errorf("read %s: %w", d.UserConfig, err)
			}
			state.Star = discoverability.Answer(u.Discoverability.Star)
		}
	}
	b, rerr := d.Store.ReadFile(d.projectFile())
	if rerr != nil {
		if errors.Is(rerr, fs.ErrNotExist) {
			return state, false, "", "", nil
		}
		return state, false, "", "", fmt.Errorf("read %s: %w", ConfigFile, rerr)
	}
	var p struct {
		Repo            gcfg.Repo            `yaml:"repo"`
		Discoverability gcfg.Discoverability `yaml:"discoverability"`
	}
	if err := yaml.Unmarshal(b, &p); err != nil {
		return state, false, "", "", nil
	}
	state.Badge = discoverability.Answer(p.Discoverability.Badge)
	return state, p.Repo.Name != "" && p.Repo.IntegrationBranch != "", p.Repo.Name, p.Repo.IntegrationBranch, nil
}

// recordAnswer sets discoverability.<key> to value in the YAML file name,
// keeping its other keys and comments. A missing file starts a new one.
func recordAnswer(store Store, name, key, value string) error {
	return recordKey(store, name, "discoverability", key, value)
}

// recordKey sets <section>.<key> to value in the YAML file name, keeping its
// other keys and comments. A missing file starts a new one.
func recordKey(store Store, name, sectionKey, key, value string) error {
	var doc yaml.Node
	b, err := store.ReadFile(name)
	switch {
	case err == nil:
		if err := yaml.Unmarshal(b, &doc); err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
	case errors.Is(err, fs.ErrNotExist):
	default:
		return fmt.Errorf("read %s: %w", name, err)
	}
	if len(doc.Content) == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return fmt.Errorf("%s is not a mapping; fix it and run gabo init again", name)
	}
	section := mappingChild(root, sectionKey)
	setScalar(section, key, value)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	if err := enc.Close(); err != nil {
		return fmt.Errorf("encode %s: %w", name, err)
	}
	return store.WriteFile(name, buf.Bytes())
}

// mappingChild returns the mapping under key, adding it when absent or null.
func mappingChild(m *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			v := m.Content[i+1]
			if v.Kind != yaml.MappingNode {
				*v = yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			}
			return v
		}
	}
	v := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, v)
	return v
}

func setScalar(m *yaml.Node, key, value string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			*m.Content[i+1] = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
			return
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
}
