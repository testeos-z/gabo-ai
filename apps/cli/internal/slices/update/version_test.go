package update

import "testing"

func TestParseVersionAcceptsReleaseForms(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{"1.2.3": "1.2.3", "v0.20.0": "0.20.0"} {
		v, ok := parseVersion(in)
		if !ok || v.String() != want {
			t.Errorf("parseVersion(%q) = %v, %v; want %s, true", in, v, ok, want)
		}
	}
	for _, in := range []string{"dev", "", "1.2", "1.2.3-rc1", "1.2.3+dirty", "v0.0.0-20261218-abcdef", "1.2.3.4"} {
		if _, ok := parseVersion(in); ok {
			t.Errorf("parseVersion(%q) accepted a non-release version", in)
		}
	}
}

func TestLatestCLIReleaseIsTheHighestCLITag(t *testing.T) {
	t.Parallel()
	tags := []string{"apps/cli/v0.18.0", "apps/cli/v0.9.9", "apps/cli/v0.20.0", "v9.0.0", "apps/other/v9.0.0", "apps/cli/v1.0.0-rc1", "apps/cli/vbad"}
	got, ok := LatestCLIRelease(tags)
	if !ok || got != "0.20.0" {
		t.Fatalf("LatestCLIRelease() = %q, %v; want 0.20.0, true", got, ok)
	}
}

func TestLatestCLIReleaseNoneWithoutCLITag(t *testing.T) {
	t.Parallel()
	if got, ok := LatestCLIRelease([]string{"v9.0.0", "apps/other/v1.0.0"}); ok {
		t.Fatalf("LatestCLIRelease() = %q, true; want no release", got)
	}
}
