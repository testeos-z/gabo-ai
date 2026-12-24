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

// AnswerAllowed reports whether the star question may be asked: a terminal on
// stdin, CI unset and no --yes (intent 0037 S8, S11). Every other run counts as
// no answer.
func AnswerAllowed(tty bool, ci string, yes bool) bool {
	return tty && ci == "" && !yes
}

// Discovery asks the star question once and adds the project badge by default
// (intent 0037 S8 to S11, amended by issue #1584). The star answer is stored in
// the user layer; the badge answer is only read from gabo.yaml (D2).
// Interactive false means no star answer: nothing is asked, recorded or
// starred. The badge does not depend on it: only CI, a recorded no or a missing
// repository name or integration branch keeps the pull request from opening.
type Discovery struct {
	Store       Store
	ProjectDir  string
	UserConfig  string // the user layer file; empty when HOME does not resolve
	Interactive bool
	CI          bool // CI is set: no badge pull request
	In          *bufio.Reader
	Out         io.Writer
	GH          discoverability.GHRunner
	Host        discoverability.HostRunner
}

// Run asks the star question when it is still unanswered, then opens the badge
// pull request. It returns the lines to print after the question. An error of
// the star part does not stop the badge part.
func (d *Discovery) Run(ctx context.Context) ([]string, error) {
	// Without gabo.yaml both wait: the setup prompt of a fresh project stays the
	// last output (D25), and the next run after gabo.yaml does them.
	project, err := d.Store.ReadFile(d.projectFile())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	lines, err := d.star(ctx)
	return append(lines, d.badge(ctx, project)...), err
}

// star asks the star question, records the reply and stars on a yes.
func (d *Discovery) star(ctx context.Context) ([]string, error) {
	if d.UserConfig == "" {
		return nil, nil
	}
	recorded, err := d.starAnswer()
	if err != nil || !discoverability.AskStar(recorded) {
		return nil, err
	}
	if !d.Interactive {
		return []string{"star question not asked: no terminal answer (run gabo init at a terminal to answer it)"}, nil
	}
	fmt.Fprint(d.Out, "Star "+discoverability.RepositoryName+" with gh? [Y/n] ")
	line, err := d.In.ReadString('\n')
	if err != nil && line == "" {
		return []string{"no answer read: nothing recorded"}, nil
	}
	answer, err := discoverability.ParseReply(line)
	if err != nil {
		return []string{"reply must be yes, no or Enter: nothing recorded, the question is asked again on the next run"}, nil
	}
	if err := recordKey(d.Store, d.UserConfig, "discoverability", "star", string(answer)); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	discoverability.Star(ctx, d.GH, answer, &buf)
	if buf.Len() == 0 {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n"), nil
}

// starAnswer reads the recorded star answer from the user layer.
func (d *Discovery) starAnswer() (discoverability.Answer, error) {
	b, err := d.Store.ReadFile(d.UserConfig)
	if errors.Is(err, fs.ErrNotExist) {
		return discoverability.Unanswered, nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", d.UserConfig, err)
	}
	var u struct {
		Discoverability gcfg.Discoverability `yaml:"discoverability"`
	}
	if err := yaml.Unmarshal(b, &u); err != nil {
		return "", fmt.Errorf("read %s: %w", d.UserConfig, err)
	}
	return discoverability.Answer(u.Discoverability.Star), nil
}

// badge opens the badge pull request of the project whose gabo.yaml is given,
// without a question. It never fails the run: a failed call prints the line to
// add by hand.
func (d *Discovery) badge(ctx context.Context, project []byte) []string {
	if d.CI {
		return nil
	}
	var p struct {
		Repo            gcfg.Repo            `yaml:"repo"`
		Discoverability gcfg.Discoverability `yaml:"discoverability"`
	}
	if err := yaml.Unmarshal(project, &p); err != nil {
		return []string{fmt.Sprintf("badge pull request: nothing opened, %s does not parse: %v", ConfigFile, err)}
	}
	if p.Repo.Name == "" || p.Repo.IntegrationBranch == "" {
		return nil
	}
	answer := discoverability.Answer(p.Discoverability.Badge)
	if readme, err := d.Store.ReadFile(filepath.Join(d.ProjectDir, "README.md")); err == nil && discoverability.BadgeWanted(answer) {
		if _, missing := discoverability.InsertBadge(string(readme)); !missing {
			return badgeLines(discoverability.BadgeResult{Outcome: discoverability.BadgeAlreadyInReadme})
		}
	}
	res := discoverability.ProposeBadge(ctx, answer,
		discoverability.BadgeRequest{Repo: p.Repo.Name, Base: p.Repo.IntegrationBranch}, d.Host)
	if res.Outcome == discoverability.BadgeOtherRepo {
		return []string{fmt.Sprintf("badge pull request: nothing opened, repo.name in %s is %s but this clone is of %s", ConfigFile, p.Repo.Name, res.Remote)}
	}
	return badgeLines(res)
}

func badgeLines(res discoverability.BadgeResult) []string {
	switch res.Outcome {
	case discoverability.BadgeOpened:
		return []string{
			"opened the badge pull request: " + res.PRURL,
			"to refuse or remove the badge, close it or set `" + discoverability.BadgeOptOut + "` in " + ConfigFile,
		}
	case discoverability.BadgeAlreadyProposed:
		return []string{"badge pull request already exists (open, merged or closed): nothing opened"}
	case discoverability.BadgeAlreadyInReadme:
		return []string{"README already has the badge: nothing opened"}
	case discoverability.BadgeFailed:
		return []string{fmt.Sprintf("could not open the badge pull request: %v", res.Err), "add this line to README.md yourself:", res.Text}
	}
	return nil
}

func (d *Discovery) projectFile() string { return filepath.Join(d.ProjectDir, ConfigFile) }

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
