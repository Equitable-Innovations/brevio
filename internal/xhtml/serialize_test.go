package xhtml

import (
	"bytes"
	"strings"
	"testing"
)

func render(t *testing.T, d *Document) string {
	t.Helper()
	var buf bytes.Buffer
	if _, err := d.WriteTo(&buf); err != nil {
		t.Fatalf("WriteTo() error = %v", err)
	}
	return buf.String()
}

func mustParse(t *testing.T, s string) *Document {
	t.Helper()
	d, err := Parse([]byte(s))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return d
}

func TestWriteToShape(t *testing.T) {
	out := render(t, mustParse(t, validPage))
	if !strings.HasPrefix(out, "<!DOCTYPE html>") {
		t.Errorf("output does not start with the DOCTYPE: %q", out[:30])
	}
	if strings.Contains(out, "<?xml") {
		t.Error("output has an XML declaration")
	}
	wants := []string{
		`<meta charset="UTF-8" />`,
		`<br />`,
		`<main class="c"></main>`,
		`const s = 'it';`,
		`href="https://example.com/a?x=1&amp;y=2"`,
		`<title>Doc &amp; Title</title>`,
		`<!-- a comment -->`,
		`xmlns="http://www.w3.org/1999/xhtml"`,
	}
	for _, w := range wants {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q\n%s", w, out)
		}
	}
}

func TestWriteToRoundTrip(t *testing.T) {
	first := render(t, mustParse(t, validPage))
	second := render(t, mustParse(t, first))
	if first != second {
		t.Errorf("round trip changed the output\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	vals, err := mustParse(t, first).Query("/html/head/link/@href")
	if err != nil || len(vals) != 1 || vals[0] != "https://example.com/a?x=1&y=2" {
		t.Errorf("href after round trip = %v, %v", vals, err)
	}
}

func TestWriteToEscapes(t *testing.T) {
	d := mustParse(t, `<html xmlns="http://www.w3.org/1999/xhtml"><body><p title="a&quot;b&lt;c'">x &lt; y &gt; z &amp; w</p></body></html>`)
	out := render(t, d)
	for _, w := range []string{`title="a&quot;b&lt;c'"`, `x &lt; y &gt; z &amp; w`} {
		if !strings.Contains(out, w) {
			t.Errorf("output lacks %q\n%s", w, out)
		}
	}
}
