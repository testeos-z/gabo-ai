// Package discoverability asks once whether to star the repository and add
// the project badge (intent 0037 S8, D1, D2). The state machine is pure; the
// ports for gh and the repository host live in ports.go.
package discoverability

import (
	"errors"
	"strings"
)

// Answer is one recorded answer.
type Answer string

// Answer values.
const (
	Unanswered Answer = ""
	Yes        Answer = "yes"
	No         Answer = "no"
)

// Where the answers are stored (D2): the person answer in the user layer, the
// project answer in gabo.yaml.
const (
	StarKey  = "discoverability.star"
	BadgeKey = "discoverability.badge"
)

// ErrInvalidReply is returned for a reply that is neither yes, no nor blank.
var ErrInvalidReply = errors.New("reply must be yes, no or Enter")

// State holds the two recorded answers.
type State struct {
	Star  Answer
	Badge Answer
}

// Question is the one combined question; each field says whether that part is
// asked. Both parts share one reply.
type Question struct {
	Star  bool
	Badge bool
}

// NextQuestion returns the question to ask and false when nothing is asked.
// Only absent answers are asked.
func NextQuestion(s State) (Question, bool) {
	q := Question{Star: s.Star == Unanswered, Badge: s.Badge == Unanswered}
	return q, q.Star || q.Badge
}

// Apply records reply for the asked parts that are still unanswered. A blank
// reply is yes. Any other reply that is not yes or no returns ErrInvalidReply
// and the state is unchanged.
func (s State) Apply(q Question, reply string) (State, error) {
	var answer Answer
	switch strings.ToLower(strings.TrimSpace(reply)) {
	case "", "y", "yes":
		answer = Yes
	case "n", "no":
		answer = No
	default:
		return s, ErrInvalidReply
	}
	if q.Star && s.Star == Unanswered {
		s.Star = answer
	}
	if q.Badge && s.Badge == Unanswered {
		s.Badge = answer
	}
	return s, nil
}
