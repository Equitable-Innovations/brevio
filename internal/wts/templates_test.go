package wts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadTemplateWorkspaceCopyWins(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, templateName), []byte("custom"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := loadTemplate(dir, templateName)
	if err != nil || string(got) != "custom" {
		t.Fatalf("loadTemplate = %q, %v", got, err)
	}
}

func TestLoadTemplateEmbeddedDefault(t *testing.T) {
	got, err := loadTemplate(filepath.Join(t.TempDir(), "missing-dir"), backlogTemplateName)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "{{METRICS_ROW}}") || !strings.Contains(string(got), "brevio wts generate") {
		t.Fatalf("unexpected default:\n%s", got)
	}
}

func TestLoadTemplateUnknownName(t *testing.T) {
	if _, err := loadTemplate(t.TempDir(), "other.md"); err == nil {
		t.Fatal("unknown template name must fail")
	}
}

func TestTemplateOpsOnlyForMissingTemplates(t *testing.T) {
	dir := t.TempDir()
	ops, err := templateOps(dir)
	if err != nil || len(ops) != 2 {
		t.Fatalf("fresh dir: %d ops, %v", len(ops), err)
	}
	for _, op := range ops {
		if op.Delete || len(op.Data) == 0 || filepath.Dir(op.Path) != dir {
			t.Errorf("bad op %+v", op)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, templateName), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	ops, err = templateOps(dir)
	if err != nil || len(ops) != 1 || filepath.Base(ops[0].Path) != backlogTemplateName {
		t.Fatalf("one copy present: %+v, %v", ops, err)
	}
	if err := os.WriteFile(filepath.Join(dir, backlogTemplateName), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	if ops, _ = templateOps(dir); len(ops) != 0 {
		t.Fatalf("both present: %+v", ops)
	}
}

func TestEmbeddedItemTemplate(t *testing.T) {
	data, err := loadTemplate(t.TempDir(), templateName)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	wants := []string{
		"| **Epic** | — |",
		"| **Implements** | — |",
		"| `INV-001` | `must-preserve` | [What must stay true.] | `TBD` | `ci-gate` |",
		"| `EV-001` | [What a reviewer can observe.] | `TBD` |",
	}
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("template.md lacks %q", want)
		}
	}
	for _, banned := range []string{"[shell command]", "../topics/", "../build-docs/"} {
		if strings.Contains(text, banned) {
			t.Errorf("template.md still has %q", banned)
		}
	}
	if strings.Contains(text, "\r") {
		t.Error("template.md must use LF line endings")
	}
}

// The embedded backlog template may differ from the bootstrap template only on the lines that
// name a command. This catches text that is lost by accident when the commands are renamed.
func TestEmbeddedBacklogTemplateDiffersOnlyOnCommandLines(t *testing.T) {
	bootstrap, err := os.ReadFile(filepath.Join("..", "..", "backlog", backlogTemplateName))
	if err != nil {
		t.Skipf("bootstrap template not available: %v", err)
	}
	embedded, err := loadTemplate(filepath.Join(t.TempDir(), "missing-dir"), backlogTemplateName)
	if err != nil {
		t.Fatal(err)
	}
	norm := func(b []byte) []string { return strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") }
	want, got := norm(bootstrap), norm(embedded)
	if len(want) != len(got) {
		t.Fatalf("line count %d, want %d", len(got), len(want))
	}
	for i := range want {
		if want[i] != got[i] && !strings.Contains(got[i], "brevio wts") {
			t.Errorf("line %d changed without a command name:\n got: %s\nwant: %s", i+1, got[i], want[i])
		}
	}
}
