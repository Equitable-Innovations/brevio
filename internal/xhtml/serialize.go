package xhtml

import (
	"bufio"
	"io"
	"strings"

	"github.com/antchfx/xmlquery"
)

const doctype = "<!DOCTYPE html>\n"

// voidElements are the HTML elements that never have an end tag. Every other
// element gets one, even when it is empty, because an HTML parser reads
// <main/> as an open tag.
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true, "hr": true, "img": true,
	"input": true, "link": true, "meta": true, "source": true, "track": true, "wbr": true,
}

// The apostrophe is not escaped: the text of a <script> element is raw text in
// HTML, and an entity there would break the script.
var (
	textEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	attrEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;")
)

// escapeText escapes a text node. The shell template and the serializer share it.
func escapeText(s string) string { return textEscaper.Replace(s) }

// escapeAttr escapes an attribute value. The shell template and the serializer share it.
func escapeAttr(s string) string { return attrEscaper.Replace(s) }

// WriteTo writes the document as XHTML that a browser HTML parser also reads. It
// writes <!DOCTYPE html> and no XML declaration.
func (d *Document) WriteTo(w io.Writer) (int64, error) {
	cw := &countWriter{w: bufio.NewWriter(w)}
	cw.WriteString(doctype)
	writeChildren(cw, d.root)
	return cw.finish()
}

func writeChildren(w *countWriter, n *xmlquery.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		writeNode(w, c)
	}
}

func writeNode(w *countWriter, n *xmlquery.Node) {
	switch n.Type {
	case xmlquery.DocumentNode:
		writeChildren(w, n)
	case xmlquery.ElementNode:
		writeElement(w, n)
	case xmlquery.TextNode, xmlquery.CharDataNode:
		w.WriteString(escapeText(n.Data))
	case xmlquery.CommentNode:
		w.WriteString("<!--" + n.Data + "-->")
	}
}

func writeElement(w *countWriter, n *xmlquery.Node) {
	name := n.Data
	if n.Prefix != "" {
		name = n.Prefix + ":" + n.Data
	}
	w.WriteString("<" + name)
	for _, a := range n.Attr {
		attr := a.Name.Local
		if a.Name.Space != "" {
			attr = a.Name.Space + ":" + attr
		}
		w.WriteString(" " + attr + `="` + escapeAttr(a.Value) + `"`)
	}
	if n.FirstChild == nil && voidElements[n.Data] {
		w.WriteString(" />")
		return
	}
	w.WriteString(">")
	writeChildren(w, n)
	w.WriteString("</" + name + ">")
}

// serializeNode returns the XHTML of one node, without the DOCTYPE.
func serializeNode(n *xmlquery.Node) (string, error) {
	var sb strings.Builder
	cw := &countWriter{w: bufio.NewWriter(&sb)}
	writeNode(cw, n)
	if _, err := cw.finish(); err != nil {
		return "", err
	}
	return sb.String(), nil
}

// countWriter keeps the first write error and the byte count, so the write code
// does not check an error after each call.
type countWriter struct {
	w   *bufio.Writer
	n   int64
	err error
}

func (c *countWriter) WriteString(s string) {
	if c.err != nil {
		return
	}
	n, err := c.w.WriteString(s)
	c.n += int64(n)
	c.err = err
}

func (c *countWriter) finish() (int64, error) {
	if c.err == nil {
		c.err = c.w.Flush()
	}
	return c.n, c.err
}
