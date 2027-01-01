package read

import (
	"html"
	"net/url"
	"strings"
)

// Status is the approval state of a document, as the reading page shows it.
type Status int

const (
	// StatusReadOnly is a document with no approval to give: an intent or an accepted spec.
	StatusReadOnly Status = iota
	// StatusWaiting is a document that waits for the owner's approval.
	StatusWaiting
	// StatusAccepted is a document whose approval is already written.
	StatusAccepted
	// StatusPartial is a spec accepted only in part: the rest is accepted in the chat.
	StatusPartial
)

var statusLabels = map[Status]string{
	StatusReadOnly: "Read only",
	StatusWaiting:  "Waiting for approval",
	StatusAccepted: "Read only",
	StatusPartial:  "Partly accepted",
}

// Translation is one translated text of a document, by its BCP 47 tag.
type Translation struct {
	Tag  string
	Text string
}

// Refusal is a translation that is not offered, with the reason from Compare.
type Refusal struct {
	Tag    string
	Reason string
}

// Page is one document on the reading page: the original and the accepted translations.
type Page struct {
	Document string
	Original string
	Offered  []Translation
	Refused  []Refusal
	Status   Status
	// Version is the version of the original: an approval belongs to it.
	Version Version
	// Approval is the approval button; nil when the page has none to give.
	Approval *PageApproval
	// ApprovalNote says why the page has no button, for the person.
	ApprovalNote string
}

// PageApproval is the approval of a page: the name it shows, and the approval it writes once the
// person confirms, for the version the page shows. Ready is asked at each request: it is "" while
// the approval can be written now, else the reason for the person (a plan whose proof is not open).
type PageApproval struct {
	Name    string
	Ready   func() string
	Approve func(Version) (Approved, error)
}

// languageNames gives a tag its name in its own language and in English.
var languageNames = map[string][2]string{
	"en": {"English", "English"},
	"es": {"Español", "Spanish"},
	"fr": {"Français", "French"},
	"de": {"Deutsch", "German"},
	"it": {"Italiano", "Italian"},
	"pt": {"Português", "Portuguese"},
}

// languageName looks a BCP 47 tag up by its primary language subtag, so es-MX is Spanish.
func languageName(tag string) (own, english string) {
	base := strings.ToLower(strings.SplitN(tag, "-", 2)[0])
	if names, ok := languageNames[base]; ok {
		return names[0], names[1]
	}
	return tag, tag
}

// navName is the label of a language in the list: its name, and the tag when the tag
// is a variant, so es-MX and es-ES are told apart.
func navName(tag string) string {
	base := strings.ToLower(strings.SplitN(tag, "-", 2)[0])
	own, _ := languageName(tag)
	if _, known := languageNames[base]; !known || strings.EqualFold(tag, base) {
		return own
	}
	return own + " (" + tag + ")"
}

// NewPage compares each translation with the original and keeps the accepted ones.
func NewPage(document, original string, translations []Translation, status Status) Page {
	page := Page{Document: document, Original: original, Status: status, Version: VersionOf(original)}
	for _, t := range translations {
		verdict := Compare(original, t.Text)
		if verdict.Accepted {
			page.Offered = append(page.Offered, t)
			continue
		}
		page.Refused = append(page.Refused, Refusal{Tag: t.Tag, Reason: strings.Join(verdict.Reasons, "; ")})
	}
	return page
}

// ContentSecurityPolicy lets the page load nothing and run nothing; inline style is its own.
// ContentSecurityPolicy is the policy of every page: it loads nothing and runs nothing.
const ContentSecurityPolicy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

const pageStyle = "body{font-family:system-ui,sans-serif;margin:0 auto;max-width:48rem;padding:1rem;color:#1a1a1a;background:#fff;line-height:1.5}" +
	"nav ul{list-style:none;padding:0;display:flex;gap:.5rem;flex-wrap:wrap}" +
	"a:focus{outline:3px solid #1f5fbf;outline-offset:2px}" +
	".banner,.notice{border-left:4px solid #8a6d00;background:#fff8e0;padding:.5rem .75rem}" +
	".status{font-weight:600}" +
	"pre.raw-html{white-space:pre-wrap}"

// Render returns the HTML page that shows the original (selected "") or the offered
// translation with the tag selected. An unknown tag shows the original.
func (p Page) Render(selected string) string {
	var current *Translation
	for i := range p.Offered {
		if selected != "" && p.Offered[i].Tag == selected {
			current = &p.Offered[i]
		}
	}
	shown, lang := p.Original, "en"
	if current != nil {
		shown, lang = current.Text, current.Tag
	}
	body, hasHTML, err := markdown(shown)
	if err != nil {
		body = "<p>" + html.EscapeString(err.Error()) + "</p>"
	}

	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n")
	b.WriteString("<meta http-equiv=\"Content-Security-Policy\" content=\"" + ContentSecurityPolicy + "\">\n")
	b.WriteString("<title>" + html.EscapeString(p.Document) + " · gabo read</title>\n")
	b.WriteString("<style>" + pageStyle + "</style>\n</head>\n<body>\n")
	b.WriteString("<header><p>" + html.EscapeString(p.Document) + "</p><p class=\"status\">" + html.EscapeString(statusLabels[p.Status]) + "</p></header>\n")

	b.WriteString("<nav aria-label=\"Languages\"><ul>\n")
	writeLink(&b, "?", "English (original)", current == nil)
	for _, t := range p.Offered {
		writeLink(&b, "?lang="+url.QueryEscape(t.Tag), navName(t.Tag), current != nil && current.Tag == t.Tag)
	}
	b.WriteString("</ul></nav>\n")

	for _, r := range p.Refused {
		_, english := languageName(r.Tag)
		b.WriteString("<p class=\"notice\" role=\"status\">" + html.EscapeString(english+" is not offered for this document. Reason: "+r.Reason+".") + "</p>\n")
	}
	if hasHTML {
		b.WriteString("<p class=\"notice\" role=\"status\">This document contains HTML. It is shown as text.</p>\n")
	}
	if current != nil {
		_, english := languageName(current.Tag)
		b.WriteString("<p class=\"banner\">" + html.EscapeString("Translation into "+english+", made by gabo from the English original. The English original decides.") + "</p>\n")
	}

	b.WriteString("<main><article lang=\"" + html.EscapeString(lang) + "\">\n" + body + "</article></main>\n")
	if current != nil {
		b.WriteString("<footer><p>Temporary translation: deleted when this page closes.</p></footer>\n")
	}
	b.WriteString(p.approvalHTML())
	b.WriteString("</body>\n</html>\n")
	return b.String()
}

func writeLink(b *strings.Builder, href, label string, current bool) {
	aria := ""
	if current {
		aria = " aria-current=\"page\""
	}
	b.WriteString("<li><a href=\"" + html.EscapeString(href) + "\"" + aria + ">" + html.EscapeString(label) + "</a></li>\n")
}
