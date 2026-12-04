// Package xhtml parses, queries, and writes the strict XHTML documents of brevio.
// It imports nothing from this repository, so any package can use it.
package xhtml

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/antchfx/xmlquery"
)

// Namespace is the XML namespace of every XHTML element.
const Namespace = "http://www.w3.org/1999/xhtml"

const rootName = "html"

var (
	// ErrNotWellFormed means the input is not well-formed XML.
	ErrNotWellFormed = errors.New("not well-formed XML")
	// ErrNotXHTML means the input is XML, but its root is not <html> in the XHTML namespace.
	ErrNotXHTML = errors.New("root element must be <html> in namespace " + Namespace)
)

// Document is a parsed XHTML document. It hides the types of the XML tree library.
type Document struct {
	root *xmlquery.Node
}

// Parse reads the whole input and returns a Document. It fails at the first
// well-formedness error and names the line of that error.
func Parse(data []byte) (*Document, error) {
	if err := checkStrict(data); err != nil {
		return nil, err
	}
	root, err := xmlquery.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNotWellFormed, err)
	}
	return &Document{root: root}, nil
}

// checkStrict is the strict token pass. It rejects what encoding/xml accepts only
// in a lenient mode, and checks the shape of the root.
func checkStrict(data []byte) error {
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	depth, roots := 0, 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return notWellFormed(dec, err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if roots > 1 {
					return notWellFormed(dec, errors.New("second root element"))
				}
				if t.Name.Local != rootName || t.Name.Space != Namespace {
					return ErrNotXHTML
				}
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(t)) > 0 {
				return notWellFormed(dec, errors.New("text outside the root element"))
			}
		}
	}
	if roots == 0 {
		return fmt.Errorf("%w: no root element", ErrNotWellFormed)
	}
	return nil
}

func notWellFormed(dec *xml.Decoder, err error) error {
	var syntax *xml.SyntaxError
	if errors.As(err, &syntax) {
		return fmt.Errorf("%w: line %d: %s", ErrNotWellFormed, syntax.Line, syntax.Msg)
	}
	line, _ := dec.InputPos()
	return fmt.Errorf("%w: line %d: %s", ErrNotWellFormed, line, strings.TrimPrefix(err.Error(), "XML syntax error: "))
}

// element returns the first element child of n with the given local name, or nil.
func element(n *xmlquery.Node, local string) *xmlquery.Node {
	if n == nil {
		return nil
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xmlquery.ElementNode && c.Data == local {
			return c
		}
	}
	return nil
}
