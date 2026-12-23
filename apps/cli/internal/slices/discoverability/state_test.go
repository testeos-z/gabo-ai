package discoverability

import (
	"errors"
	"testing"
)

func TestStarIsAskedOnlyWhenUnanswered(t *testing.T) {
	t.Parallel()
	for answer, want := range map[Answer]bool{Unanswered: true, Yes: false, No: false} {
		if got := AskStar(answer); got != want {
			t.Errorf("AskStar(%q) = %v; want %v", answer, got, want)
		}
	}
}

// Issue #1584: the badge is on by default; only a recorded no turns it off.
func TestBadgeIsWantedUnlessTheAnswerIsNo(t *testing.T) {
	t.Parallel()
	for answer, want := range map[Answer]bool{Unanswered: true, Yes: true, No: false} {
		if got := BadgeWanted(answer); got != want {
			t.Errorf("BadgeWanted(%q) = %v; want %v", answer, got, want)
		}
	}
}

func TestBlankReplyIsYes(t *testing.T) {
	t.Parallel()
	if got, err := ParseReply("\n"); err != nil || got != Yes {
		t.Fatalf("ParseReply(blank) = %q, %v; want yes", got, err)
	}
}

func TestReplyYesAndNoAreTrimmedAndCaseInsensitive(t *testing.T) {
	t.Parallel()
	for reply, want := range map[string]Answer{
		"y": Yes, "Y": Yes, " yes ": Yes, "YES": Yes,
		"n": No, "No": No, " NO ": No,
	} {
		if got, err := ParseReply(reply); err != nil || got != want {
			t.Errorf("ParseReply(%q) = %q, %v; want %q", reply, got, err, want)
		}
	}
}

func TestInvalidReplyIsRejected(t *testing.T) {
	t.Parallel()
	if got, err := ParseReply("maybe"); !errors.Is(err, ErrInvalidReply) || got != Unanswered {
		t.Fatalf("ParseReply(maybe) = %q, %v; want unanswered and ErrInvalidReply", got, err)
	}
}

func TestAnswersAreStoredInTheDecidedKeys(t *testing.T) {
	t.Parallel()
	if StarKey != "discoverability.star" {
		t.Errorf("StarKey = %q; want discoverability.star (user layer, D2)", StarKey)
	}
	if BadgeKey != "discoverability.badge" {
		t.Errorf("BadgeKey = %q; want discoverability.badge (gabo.yaml, D2)", BadgeKey)
	}
}
