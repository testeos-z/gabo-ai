package read

import (
	"html"
	"strings"
)

// approvalHTML is the approval part of the page: the button of a document that waits, or the reason it has none.
func (p Page) approvalHTML() string {
	var b strings.Builder
	if p.Approval != nil {
		b.WriteString("<section class=\"approval\" aria-labelledby=\"approval-title\"><h2 id=\"approval-title\">Approval</h2>")
		if note := p.Approval.Ready(); note != "" {
			b.WriteString("<p class=\"notice\" role=\"status\">" + html.EscapeString(note) + "</p>")
			b.WriteString("<p><button type=\"button\" disabled>Approve</button></p></section>\n")
		} else {
			b.WriteString("<p><a class=\"button\" href=\"approve\">Approve</a></p></section>\n")
		}
	} else if p.ApprovalNote != "" {
		b.WriteString("<p class=\"notice\" role=\"status\">" + html.EscapeString(p.ApprovalNote) + "</p>\n")
	}
	// The close button ends this page, as the close address does (intent 0049 T18, the component table).
	b.WriteString("<form method=\"post\" action=\"close\" class=\"close\"><button type=\"submit\">Close page</button></form>\n")
	return b.String()
}

// RenderConfirm is the confirmation of an approval. It names the approver and posts the version that
// was shown; a GET of the page never approves, and the page runs no script.
func (p Page) RenderConfirm() string {
	name := ""
	if p.Approval != nil {
		name = p.Approval.Name
	}
	return shell(p.Document+" · approve", "<main><section class=\"approval\"><h1>Approve this text</h1>"+
		"<p>You approve as "+html.EscapeString(name)+". The approval belongs to the text shown on the page; if the file changes, it is refused.</p>"+
		"<form method=\"post\" action=\"approve\">"+
		"<input type=\"hidden\" name=\"version\" value=\""+html.EscapeString(string(p.Version))+"\">"+
		"<input type=\"hidden\" name=\"confirm\" value=\"yes\">"+
		"<button type=\"submit\">Confirm approval</button></form>"+
		"<p><a href=\"./\">Back to the document</a></p></section></main>")
}

// RenderDone is the page after an approval: what was written, and that nothing was committed.
func (p Page) RenderDone(a Approved) string {
	return shell(p.Document+" · approved", "<main><section class=\"approval\" role=\"status\"><h1>Approved</h1>"+
		"<p>Approved as "+html.EscapeString(a.Name)+" on "+html.EscapeString(a.Date)+", channel "+html.EscapeString(string(a.Channel))+".</p>"+
		"<p>Nothing was committed, pushed or merged. This page is closed.</p></section></main>")
}

// RenderNotice is a refusal of the page, with the reason for the person.
func RenderNotice(title, message string) string {
	return shell(title, "<main><section class=\"notice\" role=\"alert\"><h1>"+html.EscapeString(title)+"</h1>"+
		"<p>"+html.EscapeString(message)+"</p></section></main>")
}

func shell(title, body string) string {
	return "<!DOCTYPE html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n" +
		"<meta http-equiv=\"Content-Security-Policy\" content=\"" + ContentSecurityPolicy + "\">\n" +
		"<title>" + html.EscapeString(title) + "</title>\n<style>" + pageStyle + "</style>\n</head>\n<body>\n" +
		body + "\n</body>\n</html>\n"
}
