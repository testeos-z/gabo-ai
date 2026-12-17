package engineconfig

import (
	"slices"
	"strings"
)

// GuardrailsFile is the project file that turns on gentle-pi's autonomous
// mode (intent 0023 S5, D4). It is project config: committed, so it applies
// to every developer's Pi in the repository.
const GuardrailsFile = ".pi/gentle-ai/runtime-guardrails.json"

// ModeAuto is the gabo.yaml mode in which no person answers questions (PRD
// R15). Only this mode writes the guardrails file (D4).
const ModeAuto = "auto"

// guardKey is the one key gabo writes into the guardrails file.
const guardKey = "autonomousMode"

// guardBoolReason is the failure reason of an autonomousMode that is neither
// a JSON true nor a JSON false (intent 0023 S5, owner decision on #617).
const guardBoolReason = guardKey + " must be true or false"

// guardWrote is the report line of a written guardrails file. It names the
// file as project config and the environment variable as the per-session
// alternative (S5, D4).
const guardWrote = "wrote " + GuardrailsFile + ": autonomousMode true (mode auto; the Pi package that gives subagents does not ask before git push, so an unattended wave does not stop at push; the file is project config, commit it or set GENTLE_PI_AUTONOMOUS_MODE=1 for the session instead)"

// Guardrails is the S5 rule (PD8). In mode auto it makes GuardrailsFile hold
// autonomousMode true: a missing file becomes exactly that one key, and an
// existing file keeps every other byte and key. An existing autonomousMode of
// either boolean is kept as the owner left it; any other value (a string,
// null) is left unchanged and gets one failure line. An existing file that is
// not a JSON object is left unchanged and gets one failure line. Any other mode
// writes nothing and prints nothing. The rule is pure: the caller reads the
// file into Input.Files and writes the result. It never depends on
// Input.Version, so a development build writes the file too.
func Guardrails(in Input) Result {
	if in.Mode != ModeAuto {
		return Result{}
	}
	data, ok := in.Files[GuardrailsFile]
	if !ok {
		return guardWriteResult([]byte("{\"" + guardKey + "\": true}\n"))
	}
	if err := checkJSON(data); err != nil {
		return guardFail("invalid JSON (" + err.Error() + ")")
	}
	obj, ok := scanTopObject(data)
	if !ok {
		return guardFail("not a JSON object")
	}
	m, found := obj.member(guardKey)
	if !found {
		return guardWriteResult(obj.insert(data, "\""+guardKey+"\": true"))
	}
	switch value := strings.TrimSpace(string(data[m.start:m.end])); value {
	case "true":
		return Result{Section: Section{Lines: []string{"unchanged " + GuardrailsFile + ": " + guardKey + " true already set"}}}
	case "false":
		return Result{Section: Section{Lines: []string{"kept " + GuardrailsFile + ": " + guardKey + " false by the user's choice"}}}
	}
	return guardFail(guardBoolReason)
}

// guardWriteResult is the result of writing the guardrails file b.
func guardWriteResult(b []byte) Result {
	return Result{
		Section: Section{Lines: []string{guardWrote}},
		Writes:  map[string][]byte{GuardrailsFile: b},
	}
}

// guardFail is the failure line of the guardrails file, in the style of the
// .pi/settings.json failure (S5).
func guardFail(reason string) Result {
	return Result{Section: Section{Lines: []string{FailurePrefix + " " + GuardrailsFile + ": " + reason + "; fix it and run gabo init again"}}}
}

// guardCheckLine is the gabo check warning while the guardrails file does not
// turn autonomous mode on (intent 0023 S6). The report adds its "! " prefix.
const guardCheckLine = GuardrailsFile + ": autonomousMode is not true (mode auto with pi); the Pi package that gives subagents asks before git push, so coders stop at push in an unattended wave unless GENTLE_PI_AUTONOMOUS_MODE=1 is set; next: run gabo init"

// GuardrailsChecked reports whether gabo check reads the guardrails file: only
// in mode auto with pi in set (S6). Any other project reads nothing.
func GuardrailsChecked(mode string, set []string) bool {
	return mode == ModeAuto && slices.Contains(set, Pi)
}

// GuardrailsCheck is the read rule of gabo check for the guardrails file (S6,
// PD8). Where GuardrailsChecked holds, a missing file or one whose
// autonomousMode is not true returns the warning line, and a file that is not
// valid JSON returns the failure line; otherwise both are empty. It reads
// Input.Files only and writes nothing; it shares the JSON scan with
// Guardrails, so check and init agree on what autonomousMode true means.
func GuardrailsCheck(set []string, in Input) (warning, failure string) {
	if !GuardrailsChecked(in.Mode, set) {
		return "", ""
	}
	data, ok := in.Files[GuardrailsFile]
	if !ok {
		return guardCheckLine, ""
	}
	if err := checkJSON(data); err != nil {
		return "", FailurePrefix + " " + GuardrailsFile + ": invalid JSON (" + err.Error() + ")"
	}
	if obj, ok := scanTopObject(data); ok {
		if m, found := obj.member(guardKey); found {
			switch strings.TrimSpace(string(data[m.start:m.end])) {
			case "true":
				return "", ""
			case "false":
				return guardCheckLine, ""
			default:
				return "", FailurePrefix + " " + GuardrailsFile + ": " + guardBoolReason
			}
		}
	}
	return guardCheckLine, ""
}
