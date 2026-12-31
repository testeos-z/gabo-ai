package read

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// ErrRefused is returned for a file that gabo read does not open.
var ErrRefused = errors.New("gabo read refuses this file")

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

// StatusOf is the approval state the page shows. A spec or a plan waits until its status
// row says Accepted; an intent and a proof document have no approval of their own.
func StatusOf(name, text string) Status {
	if name != "spec.md" && name != "plan.md" {
		return StatusReadOnly
	}
	if statusRowAccepted(text) {
		return StatusAccepted
	}
	return StatusWaiting
}

// statusRowAccepted reports whether the first table row whose cell is "status" says Accepted.
func statusRowAccepted(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) >= 2 && strings.EqualFold(strings.TrimSpace(cells[0]), "status") {
			return strings.HasPrefix(strings.TrimSpace(cells[1]), "Accepted")
		}
	}
	return false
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

// UseCase is gabo read: it opens one document or ends its pages (TRD 9.4, intent 0049 S16 to S19).
type UseCase struct {
	Files    Files
	Settings Settings
	Pages    Pages
	Opener   Opener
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
		return chatOpened(reading.Place, text, req, ""), nil
	case u.Settings.Remote():
		return chatOpened(reading.Place, text, req, "this session is remote: no page is opened, the document goes to the chat"), nil
	}

	translations, err := u.translations(req.Translations)
	if err != nil {
		return Opened{}, err
	}
	page := NewPage(doc.Relative, text, translations, StatusOf(doc.Name, text))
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

// chatOpened gives the document to the chat. The page options have no page to act on here, so
// each one is named in a note rather than dropped without a word.
func chatOpened(place, text string, req Request, reason string) Opened {
	out := Opened{Place: place, Chat: text}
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

// Close ends the live pages of one document and returns how many it ended.
func (u UseCase) Close(ctx context.Context, path string) (int, error) {
	doc, err := u.document(ctx, path)
	if err != nil {
		return 0, err
	}
	return u.Pages.CloseDocument(doc.Path)
}

func (u UseCase) document(ctx context.Context, path string) (IntentDocument, error) {
	root, err := u.Files.Root(ctx)
	if err != nil {
		return IntentDocument{}, err
	}
	real, err := u.Files.Resolve(path)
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
