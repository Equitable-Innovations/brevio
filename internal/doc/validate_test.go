package doc

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Equitable-Innovations/brevio/internal/schema"
	"github.com/Equitable-Innovations/brevio/internal/xhtml"
)

func fixture(name string) string { return filepath.Join("testdata", name) }

func TestValidateValidFixture(t *testing.T) {
	report, err := Validate(fixture("valid.html"))
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if !report.Valid() {
		t.Errorf("valid.html has problems: %v", report.Problems)
	}
}

func TestValidateProblems(t *testing.T) {
	tests := []struct {
		file string
		want string
	}{
		{"missing-doc-id.html", `missing <meta name="doc-id">`},
		{"malformed.html", "not well-formed XML"},
		{"bad-status.html", `status "done" is not one of`},
		{"bad-semver.html", `schema-version "1.0" is not SemVer`},
		{"bad-date.html", `created-at "2026-09-05" is not an ISO-8601 timestamp`},
		{"wrong-domain.html", `domain "wiki" does not match doc-type "intent-spec" (work-items)`},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			report, err := Validate(fixture(tt.file))
			if err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if len(report.Problems) != 1 || !strings.Contains(report.Problems[0], tt.want) {
				t.Errorf("problems = %v, want one containing %q", report.Problems, tt.want)
			}
		})
	}
}

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValidateReportsEveryProblemOfAWellFormedDocument(t *testing.T) {
	path := writeTemp(t, "many.html",
		`<!DOCTYPE html><html xmlns="http://www.w3.org/1999/xhtml"><head><title>x</title></head><body/></html>`)
	report, err := Validate(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Problems) != len(schema.BaselineTags()) {
		t.Errorf("problems = %v, want one per baseline tag", report.Problems)
	}
}

func TestValidateWrongRoot(t *testing.T) {
	report, err := Validate(writeTemp(t, "root.html", `<html><head/></html>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Problems) != 1 || !strings.Contains(report.Problems[0], "root element must be <html>") {
		t.Errorf("problems = %v", report.Problems)
	}
}

func TestValidateMissingFile(t *testing.T) {
	_, err := Validate(fixture("no-such-file.html"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("error = %v, want ErrNotExist", err)
	}
}

func TestRenderedShellValidates(t *testing.T) {
	values := map[string]string{
		"doc-id": "DOC-1", "doc-type": "intent-spec", "schema-version": "1.0.0", "domain": "work-items",
		"status": "pending", "created-at": "2026-09-05T18:00:00Z", "updated-at": "2026-09-05T18:00:00Z",
	}
	var meta []xhtml.Meta
	for _, name := range schema.BaselineTags() {
		meta = append(meta, xhtml.Meta{Name: name, Content: values[name]})
	}
	out, err := xhtml.RenderShell(xhtml.ShellData{Title: "Shell", Meta: meta})
	if err != nil {
		t.Fatal(err)
	}
	report, err := Validate(writeTemp(t, "shell.html", string(out)))
	if err != nil {
		t.Fatal(err)
	}
	if !report.Valid() {
		t.Errorf("rendered shell has problems: %v", report.Problems)
	}
}
