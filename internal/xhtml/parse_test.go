package xhtml

import (
	"errors"
	"strings"
	"testing"
)

const validPage = `<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" lang="en">
<head>
    <meta charset="UTF-8"/>
    <title>Doc &amp; Title</title>
    <meta name="doc-id" content="DOC-1"/>
    <meta name="status" content="completed"/>
    <link href="https://example.com/a?x=1&amp;y=2" rel="stylesheet"/>
    <script type="module">
        const s = 'it';
    </script>
</head>
<body>
    <main class="c"></main>
    <br/>
    <!-- a comment -->
</body>
</html>
`

func TestParseAcceptsValidPage(t *testing.T) {
	doc, err := Parse([]byte(validPage))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if doc == nil {
		t.Fatal("Parse() returned a nil document")
	}
}

func TestParseRejects(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
		wantMsg string
	}{
		{"unclosed tag", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>x</body></html>`, ErrNotWellFormed, "line 1"},
		{"html entity", `<html xmlns="http://www.w3.org/1999/xhtml"><body>a&nbsp;b</body></html>`, ErrNotWellFormed, "nbsp"},
		{"two roots", `<html xmlns="http://www.w3.org/1999/xhtml"></html><html xmlns="http://www.w3.org/1999/xhtml"></html>`, ErrNotWellFormed, "second root"},
		{"text outside root", `hello <html xmlns="http://www.w3.org/1999/xhtml"></html>`, ErrNotWellFormed, "outside"},
		{"empty input", ``, ErrNotWellFormed, ""},
		{"no namespace", `<html><body/></html>`, ErrNotXHTML, ""},
		{"wrong namespace", `<html xmlns="http://example.com/other"></html>`, ErrNotXHTML, ""},
		{"wrong root name", `<page xmlns="http://www.w3.org/1999/xhtml"></page>`, ErrNotXHTML, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.input))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Parse() error = %v, want %v", err, tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantMsg) {
				t.Errorf("error %q does not contain %q", err, tc.wantMsg)
			}
		})
	}
}

func TestParseNamesTheLine(t *testing.T) {
	input := "<html xmlns=\"http://www.w3.org/1999/xhtml\">\n<body>\n<p>x</div>\n</body></html>"
	_, err := Parse([]byte(input))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("error = %v, want it to name line 3", err)
	}
}
