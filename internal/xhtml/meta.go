package xhtml

import (
	"errors"

	"github.com/antchfx/xmlquery"
)

const (
	headName      = "head"
	metaName      = "meta"
	nameAttr      = "name"
	contentAttr   = "content"
	errNoHeadText = "document has no <head> element"
)

var errNoHead = errors.New(errNoHeadText)

// head returns the <head> element, or nil.
func (d *Document) head() *xmlquery.Node {
	return element(element(d.root, rootName), headName)
}

// metaTags returns every <meta name="name"> child of <head>, in document order.
func (d *Document) metaTags(name string) []*xmlquery.Node {
	head := d.head()
	if head == nil {
		return nil
	}
	var tags []*xmlquery.Node
	for c := head.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xmlquery.ElementNode && c.Data == metaName && c.SelectAttr(nameAttr) == name {
			tags = append(tags, c)
		}
	}
	return tags
}

// MetaValues returns the content of every <meta name="name"> tag in <head>. It
// returns a list so that a validator can report a duplicate tag.
func (d *Document) MetaValues(name string) []string {
	var values []string
	for _, tag := range d.metaTags(name) {
		values = append(values, tag.SelectAttr(contentAttr))
	}
	return values
}

// SetMeta sets the content of the first <meta name="name"> tag. If no such tag
// exists, it appends one to <head>. It fails if the document has no <head>.
func (d *Document) SetMeta(name, value string) error {
	head := d.head()
	if head == nil {
		return errNoHead
	}
	if tags := d.metaTags(name); len(tags) > 0 {
		tags[0].SetAttr(contentAttr, value)
		return nil
	}
	tag := &xmlquery.Node{Type: xmlquery.ElementNode, Data: metaName, NamespaceURI: Namespace}
	xmlquery.AddAttr(tag, nameAttr, name)
	xmlquery.AddAttr(tag, contentAttr, value)
	xmlquery.AddChild(head, tag)
	return nil
}
