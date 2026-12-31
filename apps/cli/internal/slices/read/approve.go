package read

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"
)

// Channel is how the person gave the approval.
type Channel string

const (
	// ChannelPage is an approval pressed on the reading page.
	ChannelPage Channel = "page"
	// ChannelChat is an explicit answer in the chat while the document was open.
	ChannelChat Channel = "chat"
)

// Version is the SHA-256 of the exact bytes of a document, in lowercase hex.
type Version string

// VersionOf returns the version of a document text.
func VersionOf(text string) Version {
	sum := sha256.Sum256([]byte(text))
	return Version(hex.EncodeToString(sum[:]))
}

// OpenedVersion names a document and the version the person read.
type OpenedVersion struct {
	Path    string
	Version Version
}

// ApproveRequest is one approval: a spec alone, or a plan with its proof document.
type ApproveRequest struct {
	Documents []OpenedVersion
	Name      string
	Date      string // YYYY-MM-DD, UTC
	Channel   Channel
}

// ApprovedFile is one document an approval wrote, with its new version.
type ApprovedFile struct {
	Path    string
	Version Version
}

var (
	// ErrRequest is an approval request that names no approvable set of documents or has a bad name, date or channel.
	ErrRequest = errors.New("invalid approval request")
	// ErrNotWaiting is a document whose status is not exactly Draft: an accepted, superseded or partly accepted one.
	ErrNotWaiting = errors.New("document does not wait for approval")
	// ErrChanged is a document whose text is not the one the person opened.
	ErrChanged = errors.New("document changed since it was opened")
	// ErrUnknownTable is a document without the status field or the acceptance record of the expected form.
	ErrUnknownTable = errors.New("acceptance record not found in the expected form")
)

const (
	acceptanceHeader = "accepted by|date|notes"
	draftStatus      = "Draft"
	acceptedStatus   = "Accepted"
	partialPrefix    = "Draft (partly accepted: "
)

// isPartial reports whether a status is a spec accepted only in part, written
// "Draft (partly accepted: <what is left>)". The page has no button for it; the chat accepts what is left.
func isPartial(status string) bool {
	return strings.HasPrefix(status, partialPrefix) && strings.HasSuffix(status, ")") && len(status) > len(partialPrefix)+1
}

// Approve writes one approval: a spec, or a plan together with its proof document.
// Every document is checked before any is written, and a failed write restores the
// ones already written. Nothing is committed, pushed or merged.
func Approve(store DocumentStore, req ApproveRequest) ([]ApprovedFile, error) {
	if err := checkRequest(req); err != nil {
		return nil, err
	}
	docs := make([]DocFile, len(req.Documents))
	for i, o := range req.Documents {
		doc, err := store.Load(o.Path)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", o.Path, err)
		}
		if VersionOf(doc.Text) != o.Version {
			return nil, fmt.Errorf("%s: %w", o.Path, ErrChanged)
		}
		doc.Path = o.Path
		docs[i] = doc
	}
	texts := make([]string, len(docs))
	for i, doc := range docs {
		text, err := acceptText(doc.Text, req)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", doc.Path, err)
		}
		texts[i] = text
	}
	var done []int
	for i, doc := range docs {
		if err := store.Save(doc.Path, VersionOf(doc.Text), texts[i]); err != nil {
			return nil, restore(store, docs, texts, done, err)
		}
		done = append(done, i)
	}
	written := make([]ApprovedFile, len(docs))
	for i, doc := range docs {
		written[i] = ApprovedFile{Path: doc.Path, Version: VersionOf(texts[i])}
	}
	return written, nil
}

// checkRequest accepts one spec, or one plan with its proof document in the same folder.
func checkRequest(req ApproveRequest) error {
	name := strings.TrimSpace(req.Name)
	if !filledName(name) || strings.ContainsAny(req.Name, "|\r\n") {
		return fmt.Errorf("%w: the name must be a filled cell of one line without a pipe", ErrRequest)
	}
	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		return fmt.Errorf("%w: the date must be YYYY-MM-DD", ErrRequest)
	}
	if req.Channel != ChannelPage && req.Channel != ChannelChat {
		return fmt.Errorf("%w: the channel must be page or chat", ErrRequest)
	}
	switch len(req.Documents) {
	case 1:
		if path.Base(req.Documents[0].Path) != "spec.md" {
			return fmt.Errorf("%w: one document is approved alone only when it is a spec.md", ErrRequest)
		}
	case 2:
		a, b := req.Documents[0].Path, req.Documents[1].Path
		names := []string{path.Base(a), path.Base(b)}
		if path.Dir(a) != path.Dir(b) || !(names[0] == "plan.md" && names[1] == "proof.md" || names[0] == "proof.md" && names[1] == "plan.md") {
			return fmt.Errorf("%w: a plan is approved together with proof.md of the same folder", ErrRequest)
		}
	default:
		return fmt.Errorf("%w: name one spec, or one plan and its proof document", ErrRequest)
	}
	return nil
}

// filledName is the test gabo check applies to an accepted row: not empty, a dash or a <placeholder>.
func filledName(name string) bool {
	return name != "" && name != "—" && name != "-" && !(strings.HasPrefix(name, "<") && strings.HasSuffix(name, ">"))
}

// restore writes back the original text of the documents already written and reports the failure.
func restore(store DocumentStore, docs []DocFile, texts []string, done []int, cause error) error {
	var stuck []string
	for _, i := range done {
		if err := store.Save(docs[i].Path, VersionOf(texts[i]), docs[i].Text); err != nil {
			stuck = append(stuck, docs[i].Path)
		}
	}
	if len(stuck) > 0 {
		return fmt.Errorf("write failed: %w; restoring %s failed too, check them by hand", cause, strings.Join(stuck, ", "))
	}
	return fmt.Errorf("write failed, the documents already written were restored: %w", cause)
}

// acceptText returns the text with the approval: the status cell reads Accepted and
// one row is added after the last row of the acceptance record. Every other byte,
// line ending and a missing final newline included, stays as it was.
func acceptText(text string, req ApproveRequest) (string, error) {
	lines := strings.SplitAfter(text, "\n")
	fenced := fenceMask(lines)
	statusAt, value, err := statusRow(lines, fenced)
	if err != nil {
		return "", err
	}
	partial := isPartial(value)
	if value != draftStatus && !partial {
		return "", fmt.Errorf("status is %q: %w", value, ErrNotWaiting)
	}
	if partial && req.Channel == ChannelPage {
		return "", fmt.Errorf("accepted only in part: the rest is accepted in the chat: %w", ErrNotWaiting)
	}
	sepAt, end, err := acceptanceTable(lines, fenced)
	if err != nil {
		return "", err
	}
	last, placeholder := sepAt, -1
	for j := sepAt + 1; j < end && !fenced[j] && isRow(lines[j]); j++ {
		if cells, ok := cellsOf(lines[j]); ok && len(cells) > 0 && strings.HasPrefix(cells[0], "<") && placeholder < 0 {
			placeholder = j
		}
		last = j
	}
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	row := fmt.Sprintf("| %s | %s | channel: %s |", strings.TrimSpace(req.Name), req.Date, req.Channel)

	var b strings.Builder
	for i, line := range lines {
		body := strings.TrimRight(line, "\r\n")
		term := line[len(body):]
		if i == statusAt {
			body = setStatus(body, acceptedStatus)
		}
		if i == placeholder {
			body = row
		}
		b.WriteString(body)
		b.WriteString(term)
		if i == last && placeholder < 0 {
			if term == "" {
				b.WriteString(eol)
				b.WriteString(row)
			} else {
				b.WriteString(row)
				b.WriteString(term)
			}
		}
	}
	return b.String(), nil
}

// fenceMask marks the lines of fenced code blocks, fences included, with the reader of extract.go.
func fenceMask(lines []string) []bool {
	mask := make([]bool, len(lines))
	marker := ""
	for i, line := range lines {
		if marker == "" {
			if m, _, ok := openFence(line); ok {
				marker = m
				mask[i] = true
			}
			continue
		}
		mask[i] = true
		if closesFence(line, marker) {
			marker = ""
		}
	}
	return mask
}

// statusRow finds the one row "| status | value |" outside code and returns its line and value.
func statusRow(lines []string, fenced []bool) (int, string, error) {
	found, count, value := -1, 0, ""
	for i, line := range lines {
		if fenced[i] {
			continue
		}
		cells, ok := cellsOf(line)
		if !ok || len(cells) != 2 || cells[0] != "status" {
			continue
		}
		found, value = i, cells[1]
		count++
	}
	if count != 1 {
		return -1, "", fmt.Errorf("%d status fields found: %w", count, ErrUnknownTable)
	}
	return found, value, nil
}

// acceptanceTable finds the one "## 7. Acceptance" or "## Acceptance" section and its
// table with the exact header. It returns the separator line and the end of the section.
func acceptanceTable(lines []string, fenced []bool) (int, int, error) {
	heading, count := -1, 0
	for i, line := range lines {
		if fenced[i] {
			continue
		}
		if t := strings.TrimSpace(line); t == "## 7. Acceptance" || t == "## Acceptance" {
			heading = i
			count++
		}
	}
	if count != 1 {
		return -1, -1, fmt.Errorf("%d acceptance sections found: %w", count, ErrUnknownTable)
	}
	end := len(lines)
	for i := heading + 1; i < len(lines); i++ {
		if fenced[i] {
			continue
		}
		if t := strings.TrimLeft(lines[i], " "); strings.HasPrefix(t, "# ") || strings.HasPrefix(t, "## ") {
			end = i
			break
		}
	}
	for i := heading + 1; i+1 < end; i++ {
		if fenced[i] || fenced[i+1] {
			continue
		}
		cells, ok := cellsOf(lines[i])
		if !ok || strings.Join(cells, "|") != acceptanceHeader {
			continue
		}
		if separatorPattern.MatchString(strings.TrimSpace(lines[i+1])) {
			return i + 1, end, nil
		}
	}
	return -1, -1, fmt.Errorf("no table with the header \"| accepted by | date | notes |\": %w", ErrUnknownTable)
}

// cellsOf splits a table row into its trimmed cells.
func cellsOf(line string) ([]string, bool) {
	t := strings.TrimSpace(line)
	if len(t) < 2 || !strings.HasPrefix(t, "|") || !strings.HasSuffix(t, "|") {
		return nil, false
	}
	parts := strings.Split(t[1:len(t)-1], "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts, true
}

// isRow reports whether a line is a table row.
func isRow(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "|")
}

// setStatus replaces the value of a status row, keeping the spaces around it.
func setStatus(body, value string) string {
	parts := strings.Split(body, "|")
	cell := parts[2]
	lead := cell[:len(cell)-len(strings.TrimLeft(cell, " \t"))]
	trail := cell[len(strings.TrimRight(cell, " \t")):]
	parts[2] = lead + value + trail
	return strings.Join(parts, "|")
}
