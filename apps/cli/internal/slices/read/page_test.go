package read

import (
	"strings"
	"testing"
)

const original = "# Spec 0049\n\nSee S17.1 and \"quoted\" text.\n\n| id | requirement |\n|---|---|\n| S17.1 | the page |\n\n```text\nS17.1 code\n```\n"

const spanish = "# Especificación 0049\n\nVer S17.1 y \"quoted\" texto.\n\n| id | requirement |\n|---|---|\n| S17.1 | la página |\n\n```text\nS17.1 code\n```\n"

const frenchNoID = "# Spécification 0049\n\nVoir \"quoted\" texte.\n\n| id | requirement |\n|---|---|\n| S17.2 | la page |\n\n```text\nS17.1 code\n```\n"

func TestPageOpensEachDocument(t *testing.T) {
	for _, name := range []string{"intent.md", "spec.md", "plan.md", "proof.md"} {
		html := NewPage(name, original, nil, StatusReadOnly).Render("")
		if !strings.Contains(html, name) {
			t.Errorf("%s: the page does not name its document", name)
		}
		if !strings.Contains(html, "<h1>Spec 0049</h1>") {
			t.Errorf("%s: the page does not show the original heading as HTML", name)
		}
	}
}

func TestPageShowsOriginalAndAcceptedLanguages(t *testing.T) {
	page := NewPage("spec.md", original, []Translation{{Tag: "es", Text: spanish}}, StatusWaiting)
	if len(page.Offered) != 1 || len(page.Refused) != 0 {
		t.Fatalf("offered %d, refused %d; want 1 and 0", len(page.Offered), len(page.Refused))
	}
	es := page.Render("es")
	for _, want := range []string{
		"English (original)",
		"Español",
		"Translation into Spanish, made by gabo from the English original. The English original decides.",
		"Temporary translation: deleted when this page closes.",
		"<h1>Especificación 0049</h1>",
		"Waiting for approval",
		"href=\"?lang=es\"",
	} {
		if !strings.Contains(es, want) {
			t.Errorf("Spanish view lacks %q", want)
		}
	}
	en := page.Render("")
	if strings.Contains(en, "Translation into") {
		t.Errorf("the original carries the translation mark")
	}
	if !strings.Contains(en, "<h1>Spec 0049</h1>") {
		t.Errorf("the original view does not show the original text")
	}
}

func TestPageRefusesTranslationWithoutID(t *testing.T) {
	page := NewPage("plan.md", original, []Translation{{Tag: "fr", Text: frenchNoID}}, StatusReadOnly)
	if len(page.Offered) != 0 {
		t.Fatalf("offered %d translations; want 0", len(page.Offered))
	}
	if len(page.Refused) != 1 || page.Refused[0].Tag != "fr" {
		t.Fatalf("refused %+v; want one refusal for fr", page.Refused)
	}
	if !strings.Contains(page.Refused[0].Reason, "S17.1") {
		t.Errorf("the reason %q does not name the missing id", page.Refused[0].Reason)
	}
	html := page.Render("")
	if !strings.Contains(html, "French is not offered for this document.") {
		t.Errorf("the page does not say that French is not offered")
	}
	if !strings.Contains(html, "S17.1") {
		t.Errorf("the page does not give the reason")
	}
	if strings.Contains(html, "href=\"?lang=fr\"") {
		t.Errorf("the page links to the refused language")
	}
}

func TestPageShowsHTMLAsText(t *testing.T) {
	doc := "# Plan\n\n<script>alert(1)</script>\n\nText <img src=\"http://evil.example/x.png\"> and [link](javascript:alert(1)) and <b>bold</b>.\n\n<div onclick=\"x()\">raw</div>\n"
	html := NewPage("plan.md", doc, nil, StatusReadOnly).Render("")
	for _, bad := range []string{"<script", "<img", "<b>bold", "<div onclick", "href=\"javascript:", "src=\"http://evil"} {
		if strings.Contains(html, bad) {
			t.Errorf("the page contains %q from the document as markup", bad)
		}
	}
	for _, want := range []string{"&lt;script&gt;alert(1)&lt;/script&gt;", "This document contains HTML. It is shown as text."} {
		if !strings.Contains(html, want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}

func TestPageLoadsNothingFromOutside(t *testing.T) {
	html := NewPage("intent.md", "# Intent\n\nText without links.\n", []Translation{{Tag: "es", Text: "# Intención\n\nTexto sin enlaces.\n"}}, StatusReadOnly).Render("es")
	if !strings.Contains(html, "Content-Security-Policy") || !strings.Contains(html, "default-src 'none'") {
		t.Errorf("the page has no Content-Security-Policy that blocks every load")
	}
	for _, bad := range []string{"<script", "<link", "<img", "src=", "@import", "url(", "http://", "https://"} {
		if strings.Contains(html, bad) {
			t.Errorf("the page contains %q, which loads or runs something", bad)
		}
	}
}

func TestPageShowsStatusInWords(t *testing.T) {
	cases := map[Status]string{
		StatusReadOnly: "Read only",
		StatusWaiting:  "Waiting for approval",
		StatusAccepted: "Read only",
	}
	for status, want := range cases {
		if html := NewPage("spec.md", original, nil, status).Render(""); !strings.Contains(html, want) {
			t.Errorf("status %d: the page lacks %q", status, want)
		}
	}
}

func TestPageBCP47TagShowsLanguageName(t *testing.T) {
	page := NewPage("spec.md", original, []Translation{{Tag: "es-MX", Text: spanish}}, StatusReadOnly)
	if len(page.Offered) != 1 {
		t.Fatalf("offered %d translations; want 1", len(page.Offered))
	}
	html := page.Render("es-MX")
	for _, want := range []string{"Español", "Translation into Spanish, made by gabo", "href=\"?lang=es-MX\""} {
		if !strings.Contains(html, want) {
			t.Errorf("the es-MX view lacks %q", want)
		}
	}
}

func TestPageHTMLLangStaysEnglish(t *testing.T) {
	page := NewPage("spec.md", original, []Translation{{Tag: "es-MX", Text: spanish}}, StatusReadOnly)
	html := page.Render("es-MX")
	if !strings.Contains(html, "<html lang=\"en\">") {
		t.Errorf("the html element of a translation is not lang en")
	}
	if !strings.Contains(html, "<article lang=\"es-MX\">") {
		t.Errorf("the article of a translation lacks its own language")
	}
	orig := page.Render("")
	if !strings.Contains(orig, "<html lang=\"en\">") || !strings.Contains(orig, "<article lang=\"en\">") {
		t.Errorf("the original view is not lang en")
	}
}

// The reviewer of T15 asked that two variants of one language show distinct names in the list.
func TestPageVariantsOfOneLanguageHaveDistinctNames(t *testing.T) {
	t.Parallel()
	page := NewPage("spec.md", original, []Translation{
		{Tag: "es-MX", Text: spanish},
		{Tag: "es-ES", Text: spanish},
	}, StatusReadOnly)
	html := page.Render("")
	for _, want := range []string{">Español (es-MX)</a>", ">Español (es-ES)</a>"} {
		if !strings.Contains(html, want) {
			t.Fatalf("the language list lacks %q", want)
		}
	}
	if own, _ := languageName("es"); own != "Español" {
		t.Fatalf("es name = %q, want Español", own)
	}
}
