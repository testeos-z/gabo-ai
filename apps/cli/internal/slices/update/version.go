package update

import (
	"fmt"
	"strconv"
	"strings"
)

// cliTagPrefix names the release tags of the CLI module: apps/cli/vX.Y.Z.
const cliTagPrefix = "apps/cli/v"

// version is a release x.y.z.
type version [3]int

// parseVersion accepts x.y.z with an optional v; pre-releases, build metadata
// and pseudo-versions are not releases and report false.
func parseVersion(s string) (version, bool) {
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if len(parts) != 3 {
		return version{}, false
	}
	var v version
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || strconv.Itoa(n) != p {
			return version{}, false
		}
		v[i] = n
	}
	return v, true
}

// compare returns -1, 0 or 1 as v is older than, equal to or newer than o.
func (v version) compare(o version) int {
	for i := range v {
		if v[i] != o[i] {
			if v[i] < o[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func (v version) String() string { return fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) }

// LatestCLIRelease returns the highest x.y.z among the apps/cli/vX.Y.Z tags,
// ignoring every other tag and any tag that is not a release.
func LatestCLIRelease(tags []string) (string, bool) {
	var best version
	found := false
	for _, tag := range tags {
		rest, ok := strings.CutPrefix(tag, cliTagPrefix)
		if !ok {
			continue
		}
		v, ok := parseVersion(rest)
		if !ok {
			continue
		}
		if !found || v.compare(best) > 0 {
			best, found = v, true
		}
	}
	if !found {
		return "", false
	}
	return best.String(), true
}
