package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runWTS runs the CLI in the given workspace root and returns the exit code and both outputs.
func runWTS(t *testing.T, root string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code = Run(Env{Stdout: out, Stderr: errOut, WorkDir: root}, args)
	return code, out.String(), errOut.String()
}

func wtsDir(root string) string { return filepath.Join(root, ".brevio", "wts") }

func TestWTSWithoutWorkspace(t *testing.T) {
	for _, args := range [][]string{
		{"wts", "next-id"}, {"wts", "list"}, {"wts", "generate"},
		{"wts", "add", "--title", "x"}, {"wts", "edit", "--id", "1"}, {"wts", "remove", "--id", "1"},
	} {
		code, _, errOut := runWTS(t, t.TempDir(), append(args, "--format", "json")...)
		if code != ExitUsage || errorObject(t, errOut)["error"] != "not_initialized" {
			t.Errorf("%v: code = %d, stderr = %q", args, code, errOut)
		}
	}
}

func TestWTSNextID(t *testing.T) {
	root := workspaceDir(t, "{}")
	code, out, _ := runWTS(t, root, "wts", "next-id", "--format", "text")
	if code != ExitOK || out != "WORK-ITEM-001\n" {
		t.Errorf("text: code = %d, out = %q", code, out)
	}
	code, out, _ = runWTS(t, root, "wts", "next-id", "--format", "json", "--quiet")
	if code != ExitOK || out != `{"id":"WORK-ITEM-001"}`+"\n" {
		t.Errorf("json: code = %d, out = %q", code, out)
	}
	code, _, errOut := runWTS(t, root, "wts", "next-id", "extra", "--format", "json")
	if code != ExitUsage || errorObject(t, errOut)["error"] != "invalid_argument" {
		t.Errorf("extra arg: code = %d, stderr = %q", code, errOut)
	}
}

func TestWTSGenerate(t *testing.T) {
	root := workspaceDir(t, "{}")
	code, out, _ := runWTS(t, root, "wts", "generate", "--format", "text")
	if code != ExitOK || out != "Generated .brevio/wts/backlog.md\n" {
		t.Errorf("text: code = %d, out = %q", code, out)
	}
	code, out, _ = runWTS(t, root, "wts", "generate", "--format", "json")
	if code != ExitOK || out != `{"file":".brevio/wts/backlog.md"}`+"\n" {
		t.Errorf("json: code = %d, out = %q", code, out)
	}
	for _, name := range []string{"backlog.md", "template.md", "backlog.template.md"} {
		if _, err := os.Stat(filepath.Join(wtsDir(root), name)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWTSAddAndList(t *testing.T) {
	root := workspaceDir(t, "{}")
	code, out, _ := runWTS(t, root, "wts", "add", "--title", "Demo Item", "--priority", "P1", "--format", "text")
	if code != ExitOK || out != "Added WORK-ITEM-001: .brevio/wts/WORK-ITEM-001_demo-item.md\n" {
		t.Fatalf("add text: code = %d, out = %q", code, out)
	}
	code, out, _ = runWTS(t, root, "wts", "add", "--title", "Second", "--implements", "EV-001, EV-002", "--format", "json")
	var rec map[string]any
	if err := json.Unmarshal([]byte(out), &rec); err != nil || code != ExitOK || rec["id"] != "WORK-ITEM-002" {
		t.Fatalf("add json: code = %d, out = %q", code, out)
	}
	if impl, _ := rec["implements"].([]any); len(impl) != 2 {
		t.Errorf("implements = %v", rec["implements"])
	}

	for _, format := range []string{"text", "json"} {
		code, out, _ = runWTS(t, root, "wts", "list", "--format", format)
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if code != ExitOK || len(lines) != 2 || !strings.HasPrefix(lines[0], `{"id":"WORK-ITEM-001"`) {
			t.Errorf("list %s: code = %d, out = %q", format, code, out)
		}
	}
	_, out, _ = runWTS(t, root, "wts", "list", "--id", "2", "--format", "json", "--quiet")
	if strings.Count(out, "\n") != 1 || !strings.Contains(out, "WORK-ITEM-002") {
		t.Errorf("list --id: %q", out)
	}
	_, out, _ = runWTS(t, root, "wts", "list", "--status", "DONE", "--format", "json")
	if out != "" {
		t.Errorf("list --status DONE: %q", out)
	}
	code, _, errOut := runWTS(t, root, "wts", "list", "--status", "nope", "--format", "json")
	if code != ExitUsage || errorObject(t, errOut)["error"] != "invalid_argument" {
		t.Errorf("bad status: code = %d, stderr = %q", code, errOut)
	}
}

func TestWTSAddErrors(t *testing.T) {
	root := workspaceDir(t, "{}")
	for _, args := range [][]string{
		{"wts", "add"},
		{"wts", "add", "--title", "x", "--priority", "P9"},
		{"wts", "add", "--title", "x", "--domain", "Nope"},
		{"wts", "add", "stray", "--title", "x"},
	} {
		code, _, errOut := runWTS(t, root, append(args, "--format", "json")...)
		if code != ExitUsage || errorObject(t, errOut)["error"] != "invalid_argument" {
			t.Errorf("%v: code = %d, stderr = %q", args, code, errOut)
		}
	}
}

func TestWTSEdit(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "Demo")
	code, out, _ := runWTS(t, root, "wts", "edit", "--id", "1", "--priority", "P1", "--format", "text")
	if code != ExitOK || out != "Edited WORK-ITEM-001: priority\n" {
		t.Fatalf("edit: code = %d, out = %q", code, out)
	}
	item, err := os.ReadFile(filepath.Join(wtsDir(root), "WORK-ITEM-001_demo.md"))
	if err != nil || !strings.Contains(string(item), "| **Priority** | `P1 - High` |") {
		t.Errorf("item = %q, %v", item, err)
	}
	code, out, _ = runWTS(t, root, "wts", "edit", "--id", "1", "--priority", "P1", "--format", "text")
	if code != ExitOK || out != "No change for WORK-ITEM-001\n" {
		t.Errorf("no change: code = %d, out = %q", code, out)
	}
	code, _, _ = runWTS(t, root, "wts", "edit", "--id", "1", "--slug", "renamed")
	if _, err := os.Stat(filepath.Join(wtsDir(root), "WORK-ITEM-001_renamed.md")); code != ExitOK || err != nil {
		t.Errorf("slug: code = %d, err = %v", code, err)
	}
	code, out, _ = runWTS(t, root, "wts", "edit", "--id", "1", "--epic", "EPIC-001", "--format", "json")
	var rec map[string]any
	if err := json.Unmarshal([]byte(out), &rec); err != nil || code != ExitOK || rec["epic"] != "EPIC-001" {
		t.Errorf("epic: code = %d, out = %q", code, out)
	}
}

func TestWTSEditErrors(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "Demo")
	cases := []struct {
		args []string
		code int
		name string
	}{
		{[]string{"wts", "edit"}, ExitUsage, "invalid_argument"},
		{[]string{"wts", "edit", "--id", "bad"}, ExitUsage, "invalid_argument"},
		{[]string{"wts", "edit", "--id", "1", "--priority", "P9"}, ExitUsage, "invalid_argument"},
		{[]string{"wts", "edit", "--id", "9", "--priority", "P1"}, ExitUsage, "unknown_work_item"},
	}
	for _, c := range cases {
		code, _, errOut := runWTS(t, root, append(c.args, "--format", "json")...)
		if code != c.code || errorObject(t, errOut)["error"] != c.name {
			t.Errorf("%v: code = %d, stderr = %q", c.args, code, errOut)
		}
	}
	if err := os.Remove(filepath.Join(wtsDir(root), "WORK-ITEM-001_demo.md")); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runWTS(t, root, "wts", "edit", "--id", "1", "--priority", "P1", "--format", "json")
	if code != ExitDrift || errorObject(t, errOut)["error"] != "drift" {
		t.Errorf("missing file: code = %d, stderr = %q", code, errOut)
	}
}

func TestWTSEditMissingRowExitsInvalidDocument(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "Demo")
	path := filepath.Join(wtsDir(root), "WORK-ITEM-001_demo.md")
	data, _ := os.ReadFile(path)
	stripped := strings.ReplaceAll(string(data), "| **Epic** | — |\n", "")
	if err := os.WriteFile(path, []byte(stripped), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runWTS(t, root, "wts", "edit", "--id", "1", "--epic", "EPIC-001", "--format", "json")
	if code != ExitInvalidDocument || errorObject(t, errOut)["error"] != "invalid_document" {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestWTSBadIndexExitsInvalidDocument(t *testing.T) {
	root := workspaceDir(t, "{}")
	if err := os.MkdirAll(wtsDir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtsDir(root), "backlog.jsonl"), []byte("oops\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runWTS(t, root, "wts", "list", "--format", "json")
	if code != ExitInvalidDocument || errorObject(t, errOut)["error"] != "invalid_document" {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
}

func TestWTSRemove(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "One")
	runWTS(t, root, "wts", "add", "--title", "Two")
	code, out, _ := runWTS(t, root, "wts", "remove", "--id", "1", "--format", "text")
	if code != ExitOK || out != "Removed WORK-ITEM-001 and deleted .brevio/wts/WORK-ITEM-001_one.md\n" {
		t.Errorf("remove: code = %d, out = %q", code, out)
	}
	code, out, _ = runWTS(t, root, "wts", "remove", "--id", "2", "--keep-file", "--format", "text")
	if code != ExitOK || out != "Removed WORK-ITEM-002 (file kept)\n" {
		t.Errorf("keep: code = %d, out = %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(wtsDir(root), "WORK-ITEM-002_two.md")); err != nil {
		t.Errorf("kept file: %v", err)
	}
	code, _, errOut := runWTS(t, root, "wts", "remove", "--id", "2", "--format", "json")
	if code != ExitUsage || errorObject(t, errOut)["error"] != "unknown_work_item" {
		t.Errorf("unknown: code = %d, stderr = %q", code, errOut)
	}
	code, _, _ = runWTS(t, root, "wts", "remove", "--format", "json")
	if code != ExitUsage {
		t.Errorf("missing --id: code = %d", code)
	}
}

func TestWTSRemoveJSON(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "One")
	code, out, _ := runWTS(t, root, "wts", "remove", "--id", "1", "--format", "json")
	if code != ExitOK || out != `{"fileDeleted":true,"id":"WORK-ITEM-001"}`+"\n" {
		t.Errorf("code = %d, out = %q", code, out)
	}
}

func TestWTSHeldLockExitsConflict(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "One")
	lock := filepath.Join(wtsDir(root), ".wts.lock")
	if err := os.WriteFile(lock, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(wtsDir(root), "backlog.jsonl"))
	code, _, errOut := runWTS(t, root, "wts", "add", "--title", "Two", "--format", "json")
	if code != ExitConflict || errorObject(t, errOut)["error"] != "lock_conflict" {
		t.Errorf("code = %d, stderr = %q", code, errOut)
	}
	after, _ := os.ReadFile(filepath.Join(wtsDir(root), "backlog.jsonl"))
	if !bytes.Equal(before, after) {
		t.Error("index changed under a held lock")
	}
}

func TestWTSEditStatusGates(t *testing.T) {
	root := workspaceDir(t, "{}")
	runWTS(t, root, "wts", "add", "--title", "Demo")
	code, out, _ := runWTS(t, root, "wts", "edit", "--id", "1", "--status", "PLANNED", "--format", "text")
	if code != ExitOK || out != "Edited WORK-ITEM-001: status BACKLOG -> PLANNED\n" {
		t.Fatalf("planned: code = %d, out = %q", code, out)
	}
	code, _, errOut := runWTS(t, root, "wts", "edit", "--id", "1", "--status", "READY", "--format", "json")
	obj := errorObject(t, errOut)
	if code != ExitGateFailed || obj["error"] != "gate_failed" || obj["gate"] != "ready" || obj["failures"] == nil {
		t.Errorf("ready: code = %d, stderr = %q", code, errOut)
	}
	code, _, errOut = runWTS(t, root, "wts", "edit", "--id", "1", "--status", "DONE", "--format", "json")
	if code != ExitGateFailed || errorObject(t, errOut)["gate"] != "transition" {
		t.Errorf("skip: code = %d, stderr = %q", code, errOut)
	}
	code, _, errOut = runWTS(t, root, "wts", "edit", "--id", "1", "--status", "NOPE", "--format", "json")
	if code != ExitUsage || errorObject(t, errOut)["error"] != "invalid_argument" {
		t.Errorf("unknown: code = %d, stderr = %q", code, errOut)
	}
	code, _, _ = runWTS(t, root, "wts", "edit", "--id", "1", "--status", "DONE", "--confirm-skip", "--human-approve")
	if code != ExitGateFailed {
		t.Errorf("confirm flags: code = %d", code)
	}
}

func TestWTSCheck(t *testing.T) {
	root := workspaceDir(t, "{}")
	code, out, _ := runWTS(t, root, "wts", "check", "--format", "text")
	if code != ExitOK || out != "No drift.\n" {
		t.Fatalf("fresh: code = %d, out = %q", code, out)
	}
	runWTS(t, root, "wts", "add", "--title", "Demo")
	code, out, _ = runWTS(t, root, "wts", "check", "--format", "json")
	if code != ExitOK || out != "{\"problems\":[],\"warnings\":[]}\n" {
		t.Fatalf("clean: code = %d, out = %q", code, out)
	}
	if err := os.Remove(filepath.Join(wtsDir(root), "WORK-ITEM-001_demo.md")); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runWTS(t, root, "wts", "check", "--format", "json")
	obj := errorObject(t, errOut)
	problems, _ := obj["problems"].([]any)
	if code != ExitDrift || obj["error"] != "drift" || len(problems) != 1 || obj["warnings"] == nil {
		t.Errorf("drift: code = %d, stderr = %q", code, errOut)
	}
	code, _, errOut = runWTS(t, root, "wts", "check", "--format", "text")
	if code != ExitDrift || !strings.Contains(errOut, "WORK-ITEM-001: no work item file") {
		t.Errorf("text: code = %d, stderr = %q", code, errOut)
	}
}
