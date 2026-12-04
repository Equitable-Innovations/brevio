package xhtml

import (
	"bytes"
	_ "embed"
	"fmt"
	"text/template"
)

//go:embed shell.html.tmpl
var shellSource string

// Meta is one <meta name content> tag.
type Meta struct {
	Name    string
	Content string
}

// ShellData is the input of the Universal Base Shell.
type ShellData struct {
	Title string
	Meta  []Meta
}

// The shell uses text/template and the serializer's escape function. html/template
// treats the content attribute of <meta> as an unsafe context and removes comments.
var shellTemplate = template.Must(
	template.New("shell").Funcs(template.FuncMap{"esc": escapeAttr}).Parse(shellSource),
)

// RenderShell renders the Universal Base Shell with the title and meta tags in the
// order given. Every value is escaped.
func RenderShell(data ShellData) ([]byte, error) {
	var buf bytes.Buffer
	if err := shellTemplate.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("render shell: %w", err)
	}
	return buf.Bytes(), nil
}
