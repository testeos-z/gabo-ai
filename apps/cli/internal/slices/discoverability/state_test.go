package discoverability

import (
	"errors"
	"testing"
)

func TestNextQuestionAsksBothPartsWhenBothAreUnanswered(t *testing.T) {
	t.Parallel()
	q, ok := NextQuestion(State{})
	if !ok || q != (Question{Star: true, Badge: true}) {
		t.Fatalf("NextQuestion(unanswered) = %+v, %v; want both parts", q, ok)
	}
}

func TestNextQuestionCoversOnlyTheAbsentPart(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		state State
		want  Question
	}{
		{"star absent", State{Badge: Yes}, Question{Star: true}},
		{"badge absent", State{Star: No}, Question{Badge: true}},
	}
	for _, c := range cases {
		q, ok := NextQuestion(c.state)
		if !ok || q != c.want {
			t.Errorf("%s: NextQuestion(%+v) = %+v, %v; want %+v", c.name, c.state, q, ok, c.want)
		}
	}
}

func TestNextQuestionIsSilentWhenEveryPartIsAnswered(t *testing.T) {
	t.Parallel()
	for _, s := range []State{{Yes, Yes}, {Yes, No}, {No, Yes}, {No, No}} {
		if q, ok := NextQuestion(s); ok {
			t.Errorf("NextQuestion(%+v) asked %+v; want no question", s, q)
		}
	}
}

func TestBlankReplyIsYesForEveryAskedPart(t *testing.T) {
	t.Parallel()
	got, err := State{}.Apply(Question{Star: true, Badge: true}, "")
	if err != nil || got != (State{Star: Yes, Badge: Yes}) {
		t.Fatalf("Apply(blank) = %+v, %v; want both yes", got, err)
	}
}

func TestReplyYesAndNoAreTrimmedAndCaseInsensitive(t *testing.T) {
	t.Parallel()
	for _, reply := range []string{"y", "Y", " yes ", "YES"} {
		got, err := State{}.Apply(Question{Star: true}, reply)
		if err != nil || got.Star != Yes {
			t.Errorf("Apply(%q) = %+v, %v; want star yes", reply, got, err)
		}
	}
	for _, reply := range []string{"n", "No", " NO "} {
		got, err := State{}.Apply(Question{Badge: true}, reply)
		if err != nil || got.Badge != No {
			t.Errorf("Apply(%q) = %+v, %v; want badge no", reply, got, err)
		}
	}
}

func TestInvalidReplyIsRejectedAndLeavesStateUnchanged(t *testing.T) {
	t.Parallel()
	s := State{}
	got, err := s.Apply(Question{Star: true, Badge: true}, "maybe")
	if !errors.Is(err, ErrInvalidReply) {
		t.Fatalf("Apply(maybe) error = %v; want ErrInvalidReply", err)
	}
	if got != s {
		t.Fatalf("Apply(maybe) changed state to %+v; want %+v", got, s)
	}
}

func TestApplyNeverTouchesAnsweredOrUnaskedParts(t *testing.T) {
	t.Parallel()
	got, err := State{Star: No}.Apply(Question{Star: true, Badge: true}, "yes")
	if err != nil || got != (State{Star: No, Badge: Yes}) {
		t.Errorf("answered star overwritten: got %+v, %v; want star no, badge yes", got, err)
	}
	got, err = State{Badge: No}.Apply(Question{Star: true}, "yes")
	if err != nil || got != (State{Star: Yes, Badge: No}) {
		t.Errorf("unasked badge touched: got %+v, %v; want star yes, badge no", got, err)
	}
}

func TestRecordedAnswerNeverRepeatsTheQuestion(t *testing.T) {
	t.Parallel()
	s, err := State{}.Apply(Question{Star: true, Badge: true}, "n")
	if err != nil {
		t.Fatalf("Apply(n) error = %v", err)
	}
	if q, ok := NextQuestion(s); ok {
		t.Fatalf("after a recorded no, NextQuestion asked %+v; want none", q)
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
