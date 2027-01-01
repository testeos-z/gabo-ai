package read

import (
	"context"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// ErrRefused is returned for a file that gabo read does not open.
var ErrRefused = errors.New("gabo read refuses this file")

// ErrNotOpen is an approval of a document that the person has not opened at this version.
var ErrNotOpen = errors.New("document is not open at this version")

// ErrProofNotOpen and ErrProofChanged are a plan whose proof document is not open, or has changed since
// it was opened; the message names the proof document, so the person opens the right one.
var (
	ErrProofNotOpen = errors.New("proof document is not open at this version")
	ErrProofChanged = errors.New("proof document changed since it was opened")
)

var documentNames = map[string]bool{"intent.md": true, "spec.md": true, "plan.md": true, "proof.md": true}

// IntentDocument is one of the four documents of an intent folder.
type IntentDocument struct {
	Name     string // intent.md, spec.md, plan.md or proof.md
	Path     string // the real path, symbolic links followed
	Relative string // docs/product/intents/<folder>/<Name>
}

// CheckDocument accepts only intent.md, spec.md, plan.md or proof.md of a folder directly
// under docs/product/intents, inside the project root. real is the resolved path.
func CheckDocument(root, real string) (IntentDocument, error) {
	rel, err := filepath.Rel(root, real)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return IntentDocument{}, refuse(real, "it is outside the repository")
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 5 || parts[0] != "docs" || parts[1] != "product" || parts[2] != "intents" || !documentNames[parts[4]] {
		return IntentDocument{}, refuse(real, "only intent.md, spec.md, plan.md and proof.md of an intent folder are read")
	}
	return IntentDocument{Name: parts[4], Path: real, Relative: filepath.ToSlash(rel)}, nil
}

func refuse(path, reason string) error {
	return fmt.Errorf("%w: %s: %s", ErrRefused, path, reason)
}

// StatusOf is the approval state the page shows (intent 0049 S18). Only a spec or a plan can be
// approved, and the button is the one criterion of WaitsForApproval: a status that waits and names
// no partial acceptance. A document without a status row has no button.
func StatusOf(name, text string) Status {
	if name != "spec.md" && name != "plan.md" {
		return StatusReadOnly
	}
	value, ok := statusValue(text)
	switch {
	case !ok:
		return StatusReadOnly
	case strings.HasPrefix(value, acceptedWord):
		return StatusAccepted
	case PartlyAccepted(value):
		return StatusPartial
	case WaitsForApproval(value):
		return StatusWaiting
	}
	return StatusReadOnly
}

// statusValue is the value of the first row whose first cell is "status".
func statusValue(text string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) >= 2 && strings.EqualFold(strings.TrimSpace(cells[0]), "status") {
			return strings.TrimSpace(cells[1]), true
		}
	}
	return "", false
}

// TranslationFile is one --translation of a request: a language tag and the file of its text.
type TranslationFile struct {
	Tag  string
	Path string
}

// Request is one call of gabo read.
type Request struct {
	Document     string
	Chat         bool
	Translations []TranslationFile
	CloseAfter   time.Duration
}

// Opened is the result of an open. The document goes to the chat (Chat holds its text), or it
// is on a page (Server and Link), or neither when the page could not be reached. Notes give the
// reasons and the next step for the person.
type Opened struct {
	Place  string
	Link   string
	Chat   string
	Notes  []string
	Server Server
}

// Approved is one approval that was written: the files, the name and date it carries, and its channel.
type Approved struct {
	Files   []ApprovedFile
	Name    string
	Date    string
	Channel Channel
}

// UseCase is gabo read: it opens one document, approves it or ends its pages (TRD 9.4, intent 0049 S16 to S19).
type UseCase struct {
	Files    Files
	Settings Settings
	Pages    Pages
	Opener   Opener
	// Store writes the approvals; Now gives the date of an approval (nil is the system clock).
	Store DocumentStore
	Now   func() time.Time
}

// Open serves one document and opens it in the chosen place, or gives it to the chat.
func (u UseCase) Open(ctx context.Context, req Request) (Opened, error) {
	doc, err := u.document(ctx, req.Document)
	if err != nil {
		return Opened{}, err
	}
	raw, err := u.Files.ReadFile(doc.Path)
	if err != nil {
		return Opened{}, err
	}
	text := string(raw)
	reading, err := u.Settings.Reading(ctx)
	if err != nil {
		return Opened{}, err
	}
	switch {
	case req.Chat || reading.Place == "chat":
		return u.chatOpened(doc, text, reading.Place, req, ""), nil
	case u.Settings.Remote():
		return u.chatOpened(doc, text, reading.Place, req, "this session is remote: no page is opened, the document goes to the chat"), nil
	}

	translations, err := u.translations(req.Translations)
	if err != nil {
		return Opened{}, err
	}
	page := NewPage(doc.Relative, text, translations, StatusOf(doc.Name, text))
	page.Approval = u.approvalOf(ctx, doc, page.Status, page.Version)
	switch {
	case page.Status == StatusPartial:
		page.ApprovalNote = "Accepted in part: the rest is accepted in the chat."
	case page.Approval == nil:
		page.ApprovalNote = "Read only. This document does not wait for approval."
	}
	out := Opened{Place: reading.Place}
	for _, r := range page.Refused {
		out.Notes = append(out.Notes, fmt.Sprintf("translation %s is not offered: %s", r.Tag, r.Reason))
	}
	srv, err := u.Pages.Serve(page, doc.Path, req.CloseAfter)
	if err != nil {
		return Opened{}, err
	}
	out.Server, out.Link = srv, srv.URL()

	switch reading.Place {
	case "":
		out.Notes = append(out.Notes, "reading.place is not set: give the link, and ask the person where to read documents")
	case "link":
	case "browser":
		if err := u.Opener.Open(out.Link); err != nil {
			out.Notes = append(out.Notes, fmt.Sprintf("the browser did not open the page (%v): open the link %s yourself", err, out.Link))
		}
	default:
		out.Notes = append(out.Notes, fmt.Sprintf("the tool %s opens the link with its open page adapter", reading.Place))
	}
	return out, nil
}

// chatOpened gives the document to the chat and keeps its version open there, so that
// gabo read --approve can answer for it. The page options have no page to act on here, so
// each one is named in a note rather than dropped without a word.
func (u UseCase) chatOpened(doc IntentDocument, text, place string, req Request, reason string) Opened {
	out := Opened{Place: place, Chat: text}
	if err := u.Pages.RecordChat(doc.Path, VersionOf(text)); err != nil {
		out.Notes = append(out.Notes, "the chat could not keep the document open for an approval: "+err.Error())
	}
	if reason != "" {
		out.Notes = append(out.Notes, reason)
	}
	for _, t := range req.Translations {
		out.Notes = append(out.Notes, fmt.Sprintf("translation %s is not offered: the document goes to the chat, which has no page", t.Tag))
	}
	if req.CloseAfter > 0 {
		out.Notes = append(out.Notes, "--close-after does not apply: the chat has no page")
	}
	return out
}

// approvalOf gives a page its approval when the document waits for the person's approval (intent
// 0049 S18): a spec, or a plan. Whether it can be written is asked again at each request, so a proof
// document opened after the plan enables the button. A document that does not wait has none.
func (u UseCase) approvalOf(ctx context.Context, doc IntentDocument, status Status, shown Version) *PageApproval {
	switch status {
	case StatusReadOnly, StatusAccepted, StatusPartial:
		return nil
	}
	name, err := u.Settings.Name(ctx)
	noName := err != nil || strings.TrimSpace(name) == ""
	return &PageApproval{
		Name: name,
		Ready: func() string {
			if noName {
				return "No name to approve with: set alias in your user file, or git config user.name."
			}
			if u.changedSince(doc, shown) {
				return "Not approved. The document changed after you opened it. Ask gabo to open it again: gabo opens the current text."
			}
			if doc.Name == "plan.md" {
				switch err := u.proofOpen(doc); {
				case errors.Is(err, ErrChanged):
					return "Not approved. The document proof.md changed after you opened it. Ask gabo to open it again: gabo opens the current text."
				case err != nil:
					return "Open the proof document too, then approve: ask gabo to open it."
				}
			}
			return ""
		},
		Approve: func(v Version) (Approved, error) {
			return u.approve(context.Background(), doc, v, ChannelPage)
		},
	}
}

// changedSince reports whether the file on disk is no longer the text the page shows (intent 0049 S18).
func (u UseCase) changedSince(doc IntentDocument, shown Version) bool {
	raw, err := u.Files.ReadFile(doc.Path)
	return err == nil && VersionOf(string(raw)) != shown
}

// ApproveChat is the chat answer of gabo read --approve (intent 0049 S18): it writes the approval of
// a document that is open in the chat at the version on disk, with the channel chat.
func (u UseCase) ApproveChat(ctx context.Context, file string) (Approved, error) {
	doc, err := u.document(ctx, file)
	if err != nil {
		return Approved{}, err
	}
	raw, err := u.Files.ReadFile(doc.Path)
	if err != nil {
		return Approved{}, err
	}
	approved, err := u.approve(ctx, doc, VersionOf(string(raw)), ChannelChat)
	if err != nil {
		return Approved{}, err
	}
	// An approval ends the document's open copies, as it ends a page. A record that cannot be removed
	// expires after 12 hours, so the error does not undo the approval that was written.
	_, _ = u.Pages.CloseDocument(doc.Path)
	return approved, nil
}

// approve writes the approval of a document as the person read it: the version is the one shown.
func (u UseCase) approve(ctx context.Context, doc IntentDocument, version Version, channel Channel) (Approved, error) {
	if u.Store == nil {
		return Approved{}, errors.New("gabo read has no document store for approvals")
	}
	name, err := u.Settings.Name(ctx)
	if err != nil {
		return Approved{}, err
	}
	if strings.TrimSpace(name) == "" {
		return Approved{}, fmt.Errorf("%w: no name to approve with", ErrRequest)
	}
	docs, err := u.approvalDocuments(doc, version)
	if err != nil {
		return Approved{}, err
	}
	date := u.now().Local().Format("2006-01-02")
	files, err := Approve(u.Store, ApproveRequest{Documents: docs, Name: name, Date: date, Channel: channel})
	if err != nil {
		return Approved{}, err
	}
	return Approved{Files: files, Name: name, Date: date, Channel: channel}, nil
}

// approvalDocuments lists what one approval writes: a spec alone, or a plan with its proof document,
// which must be open too at the version on disk. Each document must be open at the version read.
func (u UseCase) approvalDocuments(doc IntentDocument, version Version) ([]OpenedVersion, error) {
	if err := u.openAt(doc.Path, version); err != nil {
		return nil, err
	}
	switch doc.Name {
	case "spec.md":
		return []OpenedVersion{{Path: doc.Relative, Version: version}}, nil
	case "plan.md":
		proof := filepath.Join(filepath.Dir(doc.Path), "proof.md")
		raw, err := u.Files.ReadFile(proof)
		if err != nil {
			return nil, fmt.Errorf("proof document: %w", err)
		}
		proofVersion := VersionOf(string(raw))
		if err := u.openAt(proof, proofVersion); err != nil {
			if errors.Is(err, ErrChanged) {
				return nil, fmt.Errorf("%w: %w", ErrProofChanged, err)
			}
			return nil, fmt.Errorf("%w: %w", ErrProofNotOpen, err)
		}
		return []OpenedVersion{
			{Path: doc.Relative, Version: version},
			{Path: path.Join(path.Dir(doc.Relative), "proof.md"), Version: proofVersion},
		}, nil
	}
	return nil, ErrNotWaiting
}

// proofOpen reports whether the proof document of a plan is open at the version on disk.
func (u UseCase) proofOpen(doc IntentDocument) error {
	proof := filepath.Join(filepath.Dir(doc.Path), "proof.md")
	raw, err := u.Files.ReadFile(proof)
	if err != nil {
		return err
	}
	return u.openAt(proof, VersionOf(string(raw)))
}

// openAt checks that a document is open at this version, as a live page or a chat record. A
// document that is open only at another version has changed since the person opened it.
func (u UseCase) openAt(document string, version Version) error {
	open, err := u.Pages.OpenVersions(document)
	if err != nil {
		return err
	}
	if len(open) == 0 {
		return ErrNotOpen
	}
	for _, v := range open {
		if v == version {
			return nil
		}
	}
	return ErrChanged
}

func (u UseCase) now() time.Time {
	if u.Now != nil {
		return u.Now()
	}
	return time.Now()
}

// Close ends the live pages of one document and returns how many it ended.
func (u UseCase) Close(ctx context.Context, file string) (int, error) {
	doc, err := u.document(ctx, file)
	if err != nil {
		return 0, err
	}
	return u.Pages.CloseDocument(doc.Path)
}

func (u UseCase) document(ctx context.Context, file string) (IntentDocument, error) {
	root, err := u.Files.Root(ctx)
	if err != nil {
		return IntentDocument{}, err
	}
	real, err := u.Files.Resolve(file)
	if err != nil {
		return IntentDocument{}, err
	}
	return CheckDocument(root, real)
}

func (u UseCase) translations(files []TranslationFile) ([]Translation, error) {
	out := make([]Translation, 0, len(files))
	for _, f := range files {
		raw, err := u.Files.ReadFile(f.Path)
		if err != nil {
			return nil, fmt.Errorf("translation %s: %w", f.Tag, err)
		}
		out = append(out, Translation{Tag: f.Tag, Text: string(raw)})
	}
	return out, nil
}
