// Package adapters holds the driven adapter of the update slice: the latest
// CLI release read from the GitHub release list.
package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/selfupdate"
	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/update"
)

// ReleasesURL lists the newest 100 releases of the repository, drafts and
// pre-releases included (filtered by GitHubLatest).
const ReleasesURL = "https://api.github.com/repos/testeos-z/gabo-ai/releases?per_page=100"

var _ update.Latest = GitHubLatest{}

// GitHubLatest reads the latest published CLI release from the release list
// at URL, downloaded through the selfupdate release port.
type GitHubLatest struct {
	Releases selfupdate.Releases
	URL      string
}

type release struct {
	TagName    string `json:"tag_name"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
}

// Latest returns x.y.z of the highest published apps/cli release.
func (g GitHubLatest) Latest(ctx context.Context) (string, error) {
	if g.Releases == nil {
		return "", errors.New("list releases: no download adapter")
	}
	body, err := g.Releases.Get(ctx, g.URL)
	if err != nil {
		return "", fmt.Errorf("list releases: %w", err)
	}
	var list []release
	if err := json.Unmarshal(body, &list); err != nil {
		return "", fmt.Errorf("list releases: %w", err)
	}
	tags := make([]string, 0, len(list))
	for _, r := range list {
		if !r.Draft && !r.Prerelease {
			tags = append(tags, r.TagName)
		}
	}
	latest, ok := update.LatestCLIRelease(tags)
	if !ok {
		return "", errors.New("no published apps/cli release in the release list")
	}
	return latest, nil
}
