package discoverability

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/testeos-z/gabo-ai/apps/cli/internal/slices/discoverability/discoverabilitytest"
)

const starEndpoint = "/user/starred/testeos-z/gabo-ai"

func TestYesStarsRepositoryOnce(t *testing.T) {
	t.Parallel()
	gh := &discoverabilitytest.Runner{Stdout: "{}"}
	var out bytes.Buffer
	if !Star(context.Background(), gh, Yes, &out) {
		t.Fatalf("Star(yes) = false; want true")
	}
	calls := gh.Calls()
	want := []string{"api", "-X", "PUT", starEndpoint}
	if len(calls) != 1 || strings.Join(calls[0], " ") != strings.Join(want, " ") {
		t.Fatalf("gh calls = %v; want exactly one call %v", calls, want)
	}
	if !strings.Contains(out.String(), "starred testeos-z/gabo-ai") {
		t.Errorf("output %q does not report the star", out.String())
	}
}

func TestYesFailurePrintsWhatHappenedAndKeepsYes(t *testing.T) {
	t.Parallel()
	gh := &discoverabilitytest.Runner{Err: errors.New("HTTP 403: forbidden")}
	var out bytes.Buffer
	if Star(context.Background(), gh, Yes, &out) {
		t.Fatalf("Star(yes) with failing gh = true; want false")
	}
	if len(gh.Calls()) != 1 {
		t.Fatalf("gh calls = %d; want 1", len(gh.Calls()))
	}
	for _, part := range []string{"HTTP 403", "https://github.com/testeos-z/gabo-ai", "gh auth login"} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("output %q misses %q", out.String(), part)
		}
	}
}

func TestNoNeverCallsGh(t *testing.T) {
	t.Parallel()
	gh := &discoverabilitytest.Runner{}
	var out bytes.Buffer
	if Star(context.Background(), gh, No, &out) {
		t.Fatalf("Star(no) = true; want false")
	}
	if len(gh.Calls()) != 0 || out.Len() != 0 {
		t.Fatalf("Star(no) calls = %v, output = %q; want none", gh.Calls(), out.String())
	}
}

func TestUnansweredNeverCallsGh(t *testing.T) {
	t.Parallel()
	gh := &discoverabilitytest.Runner{}
	var out bytes.Buffer
	if Star(context.Background(), gh, Unanswered, &out) {
		t.Fatalf("Star(unanswered) = true; want false")
	}
	if len(gh.Calls()) != 0 || out.Len() != 0 {
		t.Fatalf("Star(unanswered) calls = %v, output = %q; want none", gh.Calls(), out.String())
	}
}

func TestYesWithoutUsableGhPrintsLink(t *testing.T) {
	t.Parallel()
	gh := &discoverabilitytest.Runner{Err: errors.New("exec: \"gh\": executable file not found")}
	var out bytes.Buffer
	if Star(context.Background(), gh, Yes, &out) {
		t.Fatalf("Star(yes) without gh = true; want false")
	}
	if !strings.Contains(out.String(), "https://github.com/testeos-z/gabo-ai") {
		t.Errorf("output %q does not print the repository link", out.String())
	}
}
