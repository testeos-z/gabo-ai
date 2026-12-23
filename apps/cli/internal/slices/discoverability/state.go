// Package discoverability asks once whether to star the repository and adds
// the project badge by default (intent 0037 S8, S10, amended by issue #1584).
// The answers are pure; the ports for gh and the repository host live in
// ports.go.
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
// project answer in gabo.yaml. gabo init records only the star answer; the
// badge key is written by hand, and gabo init only reads it.
const (
	StarKey  = "discoverability.star"
	BadgeKey = "discoverability.badge"
)

// ErrInvalidReply is returned for a reply that is neither yes, no nor blank.
var ErrInvalidReply = errors.New("reply must be yes, no or Enter")

// AskStar reports whether the star question is asked: only while no answer is
// recorded.
func AskStar(recorded Answer) bool { return recorded == Unanswered }

// BadgeWanted reports whether the project takes the badge: always, unless the
// recorded answer is no.
func BadgeWanted(recorded Answer) bool { return recorded != No }

// ParseReply reads the reply to the star question. A blank reply is yes. Any
// other reply that is not yes or no returns ErrInvalidReply.
func ParseReply(reply string) (Answer, error) {
	switch strings.ToLower(strings.TrimSpace(reply)) {
	case "", "y", "yes":
		return Yes, nil
	case "n", "no":
		return No, nil
	}
	return Unanswered, ErrInvalidReply
}
