package read

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer"
	ghtml "github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

// rawHTMLPriority is below goldmark's HTML renderer (1000): goldmark registers the
// renderers from the highest priority value down, so the lowest value wins for a
// node kind. This renderer replaces the HTML renderer for raw HTML nodes only.
const rawHTMLPriority = 0

// markdown turns a Markdown document into HTML. Raw HTML of the document is
// written as escaped text, never as markup; the second result reports whether
// the document held any. Links with a dangerous URL are left without an href.
func markdown(src string) (string, bool, error) {
	var found bool
	md := goldmark.New(
		goldmark.WithExtensions(extension.Table),
		goldmark.WithRenderer(renderer.NewRenderer(renderer.WithNodeRenderers(
			util.Prioritized(ghtml.NewRenderer(), 1000),
			util.Prioritized(&rawHTMLRenderer{found: &found}, rawHTMLPriority),
			util.Prioritized(imageRenderer{}, rawHTMLPriority),
		))),
	)
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		return "", false, err
	}
	return buf.String(), found, nil
}

// rawHTMLRenderer writes the raw HTML nodes of a document as escaped text.
type rawHTMLRenderer struct {
	found *bool
}

// RegisterFuncs registers the renderers of the two raw HTML node kinds.
func (r *rawHTMLRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindHTMLBlock, r.renderHTMLBlock)
	reg.Register(ast.KindRawHTML, r.renderRawHTML)
}

func (r *rawHTMLRenderer) renderHTMLBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	*r.found = true
	block := n.(*ast.HTMLBlock)
	var text bytes.Buffer
	for i := 0; i < block.Lines().Len(); i++ {
		seg := block.Lines().At(i)
		text.Write(seg.Value(source))
	}
	if block.HasClosure() {
		text.Write(block.ClosureLine.Value(source))
	}
	return ast.WalkSkipChildren, writeEscaped(w, "<pre class=\"raw-html\">", bytes.TrimRight(text.Bytes(), "\n"), "</pre>\n")
}

func (r *rawHTMLRenderer) renderRawHTML(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	*r.found = true
	raw := n.(*ast.RawHTML)
	var text bytes.Buffer
	for i := 0; i < raw.Segments.Len(); i++ {
		seg := raw.Segments.At(i)
		text.Write(seg.Value(source))
	}
	return ast.WalkSkipChildren, writeEscaped(w, "<code>", text.Bytes(), "</code>")
}

// imageRenderer writes no image element: an image of a document is shown as its
// alt text, so no request leaves the page for an image source.
type imageRenderer struct{}

// RegisterFuncs registers the renderer of the image node kind.
func (imageRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindImage, renderImage)
}

func renderImage(_ util.BufWriter, _ []byte, _ ast.Node, _ bool) (ast.WalkStatus, error) {
	return ast.WalkContinue, nil
}

// writeEscaped writes before, the escaped text and after.
func writeEscaped(w util.BufWriter, before string, text []byte, after string) error {
	if _, err := w.WriteString(before); err != nil {
		return err
	}
	if _, err := w.Write(util.EscapeHTML(text)); err != nil {
		return err
	}
	_, err := w.WriteString(after)
	return err
}
