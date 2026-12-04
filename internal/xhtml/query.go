package xhtml

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/antchfx/xmlquery"
	"github.com/antchfx/xpath"
)

// ErrBadXPath means the XPath expression does not compile.
var ErrBadXPath = errors.New("invalid XPath expression")

// Query runs an XPath 1.0 expression and returns each result as a string. An
// attribute gives its value, a text node its text, and an element its XHTML. A
// number, string, or boolean result gives one string. An unprefixed name matches
// the local name in any namespace.
func (d *Document) Query(expr string) ([]string, error) {
	compiled, err := xpath.Compile(expr)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadXPath, err)
	}
	switch result := compiled.Evaluate(xmlquery.CreateXPathNavigator(d.root)).(type) {
	case *xpath.NodeIterator:
		return collectNodes(result)
	case string:
		return []string{result}, nil
	case float64:
		return []string{strconv.FormatFloat(result, 'f', -1, 64)}, nil
	case bool:
		return []string{strconv.FormatBool(result)}, nil
	default:
		return nil, fmt.Errorf("%w: unsupported result type %T", ErrBadXPath, result)
	}
}

func collectNodes(it *xpath.NodeIterator) ([]string, error) {
	var out []string
	for it.MoveNext() {
		nav := it.Current()
		switch nav.NodeType() {
		case xpath.ElementNode, xpath.RootNode:
			node := nav.(*xmlquery.NodeNavigator).Current()
			text, err := serializeNode(node)
			if err != nil {
				return nil, err
			}
			out = append(out, text)
		default:
			out = append(out, nav.Value())
		}
	}
	return out, nil
}
