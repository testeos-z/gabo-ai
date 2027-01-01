package read

import (
	"html"
	"path"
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

// RenderConfirm is the confirmation of an approval (intent 0049 S18). It names the approver, says what the
// approval writes, and offers Cancel, which goes back to the document and writes nothing. Cancel has the
// focus. The page runs no script: the confirmation is a page of its own, and a GET of it never approves.
func (p Page) RenderConfirm() string {
	name := ""
	if p.Approval != nil {
		name = p.Approval.Name
	}
	proof := ""
	if path.Base(p.Document) == "plan.md" {
		proof = "<p>The approval covers the plan and its proof document, and both must be opened first.</p>"
	}
	return shell(p.Document+" · approve", "<main><section class=\"approval\"><h1>Approve this document?</h1>"+
		"<p>You approve as "+html.EscapeString(name)+".</p>"+
		"<p>You approve the English original of "+html.EscapeString(p.Document)+" as it is now. Today's date and the channel <code>page</code> are written in its approval table: section 7 for a spec, the plan's own table for a plan. Nothing is committed, pushed or merged.</p>"+
		proof+
		"<div class=\"actions\">"+
		"<form method=\"get\" action=\"./\"><button type=\"submit\" autofocus>Cancel</button></form>"+
		"<form method=\"post\" action=\"approve\">"+
		"<input type=\"hidden\" name=\"version\" value=\""+html.EscapeString(string(p.Version))+"\">"+
		"<input type=\"hidden\" name=\"confirm\" value=\"yes\">"+
		"<button type=\"submit\">Approve</button></form>"+
		"</div></section></main>")
}

// RenderDone is the page after an approval: the acceptance line, and that the page has ended.
func (p Page) RenderDone(a Approved) string {
	return shell(p.Document+" · accepted", "<main><section class=\"approval\" role=\"status\"><h1>Accepted</h1>"+
		"<p>Accepted by "+html.EscapeString(a.Name)+" on "+html.EscapeString(a.Date)+" with "+html.EscapeString(string(a.Channel))+". This page has ended.</p>"+
		"<p>Nothing was committed, pushed or merged.</p></section></main>")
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
