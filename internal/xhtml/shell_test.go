package xhtml

import (
	"strings"
	"testing"
)

var baselineMeta = []Meta{
	{Name: "doc-id", Content: "DOC-1"},
	{Name: "doc-type", Content: "intent-spec"},
	{Name: "schema-version", Content: "1.0.0"},
	{Name: "domain", Content: "work-items"},
	{Name: "status", Content: "completed"},
	{Name: "created-at", Content: "2026-09-05T18:00:00Z"},
	{Name: "updated-at", Content: "2026-09-05T18:30:00Z"},
}

func TestRenderShellStartsWithDoctype(t *testing.T) {
	out, err := RenderShell(ShellData{Title: "T", Meta: baselineMeta})
	if err != nil {
		t.Fatalf("RenderShell() error = %v", err)
	}
	if !strings.HasPrefix(string(out), "<!DOCTYPE html>") {
		t.Errorf("output does not start with the DOCTYPE: %q", out[:30])
	}
	if strings.Contains(string(out), "<?xml") {
		t.Error("output has an XML declaration")
	}
}

func TestRenderShellParsesAndKeepsMetaOrder(t *testing.T) {
	out, err := RenderShell(ShellData{Title: "T", Meta: baselineMeta})
	if err != nil {
		t.Fatal(err)
	}
	d, err := Parse(out)
	if err != nil {
		t.Fatalf("rendered shell does not parse: %v\n%s", err, out)
	}
	names, err := d.Query("/html/head/meta[@content and @name]/@name")
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != len(baselineMeta)+1 || names[1] != "doc-id" || names[7] != "updated-at" {
		t.Errorf("meta names = %v", names)
	}
	for _, want := range []string{
		"https://fonts.googleapis.com/css2?family=Roboto:wght@400;500;700&amp;display=swap",
		"https://esm.run/@material/web/",
		"@material/web/all.js",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("shell lacks %q", want)
		}
	}
}

func TestRenderShellEscapesValues(t *testing.T) {
	out, err := RenderShell(ShellData{
		Title: `a < b & "c"`,
		Meta:  []Meta{{Name: "doc-id", Content: `x"<&y`}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d, err := Parse(out)
	if err != nil {
		t.Fatalf("output does not parse: %v\n%s", err, out)
	}
	if got, _ := d.Query("string(/html/head/title)"); len(got) != 1 || got[0] != `a < b & "c"` {
		t.Errorf("title = %q", got)
	}
	if got := d.MetaValues("doc-id"); len(got) != 1 || got[0] != `x"<&y` {
		t.Errorf("doc-id = %q", got)
	}
}
