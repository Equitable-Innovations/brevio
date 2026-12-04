package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func assertExists(t *testing.T, path string, want bool) {
	t.Helper()
	_, err := os.Stat(path)
	if (err == nil) != want {
		t.Fatalf("exists(%s) = %v, want %v", path, err == nil, want)
	}
}

// assertOnly fails if the directory holds a file that is not in names.
func assertOnly(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	for _, e := range entries {
		if !want[e.Name()] {
			t.Errorf("unexpected file %s", e.Name())
		}
	}
	if len(entries) != len(names) {
		t.Errorf("got %d files, want %d", len(entries), len(names))
	}
}

func TestCommitSuccess(t *testing.T) {
	dir := t.TempDir()
	a, b, c, d := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c"), filepath.Join(dir, "d")
	writeFile(t, b, "old-b")
	writeFile(t, c, "old-c")

	err := Commit([]Op{
		{Path: a, Data: []byte("new-a")},
		{Path: b, Data: []byte("new-b")},
		{Path: c, Delete: true},
		{Path: d, Delete: true}, // deleting a missing file is not an error
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, a); got != "new-a" {
		t.Errorf("a = %q", got)
	}
	if got := readFile(t, b); got != "new-b" {
		t.Errorf("b = %q", got)
	}
	assertExists(t, c, false)
	assertOnly(t, dir, "a", "b")
}

func TestCommitEmpty(t *testing.T) {
	if err := Commit(nil); err != nil {
		t.Fatal(err)
	}
}

// failAt returns a fileSystem that fails the nth rename (1-based).
func failAt(n int, failRemove bool) fileSystem {
	calls := 0
	fs := osFileSystem
	fs.rename = func(o, p string) error {
		calls++
		if calls == n {
			return errors.New("rename failed")
		}
		return os.Rename(o, p)
	}
	if failRemove {
		fs.remove = func(string) error { return errors.New("remove failed") }
	}
	return fs
}

func TestCommitFailedRenameRollsBack(t *testing.T) {
	// Mix: replace b, create a, delete c. That is 2 back-up renames and
	// 2 place renames. Fail each in turn.
	for n := 1; n <= 4; n++ {
		dir := t.TempDir()
		a, b, c := filepath.Join(dir, "a"), filepath.Join(dir, "b"), filepath.Join(dir, "c")
		writeFile(t, b, "old-b")
		writeFile(t, c, "old-c")

		err := commit(failAt(n, false), []Op{
			{Path: a, Data: []byte("new-a")},
			{Path: b, Data: []byte("new-b")},
			{Path: c, Delete: true},
		})
		if err == nil {
			t.Fatalf("rename %d: want error", n)
		}
		assertExists(t, a, false)
		if got := readFile(t, b); got != "old-b" {
			t.Errorf("rename %d: b = %q", n, got)
		}
		if got := readFile(t, c); got != "old-c" {
			t.Errorf("rename %d: c = %q", n, got)
		}
		assertOnly(t, dir, "b", "c")
	}
}

func TestCommitStageFailureDeletesTemps(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a")
	writeFile(t, a, "old-a")
	missing := filepath.Join(dir, "no-such-dir", "x")

	err := Commit([]Op{
		{Path: a, Data: []byte("new-a")},
		{Path: missing, Data: []byte("x")},
	})
	if err == nil {
		t.Fatal("want error")
	}
	if got := readFile(t, a); got != "old-a" {
		t.Errorf("a = %q", got)
	}
	assertOnly(t, dir, "a")
}

func TestCommitUndoErrorIsJoined(t *testing.T) {
	dir := t.TempDir()
	b := filepath.Join(dir, "b")
	writeFile(t, b, "old-b")
	err := commit(failAt(2, true), []Op{{Path: b, Data: []byte("new-b")}})
	if err == nil {
		t.Fatal("want error")
	}
	if msg := err.Error(); !strings.Contains(msg, "rename failed") || !strings.Contains(msg, "remove failed") {
		t.Errorf("error %q lacks the first error or the undo error", msg)
	}
}

// On Windows a reader that holds a target open makes the back-up rename fail for a short time.
// Commit must wait and try again instead of failing a valid command.
func TestCommitRetriesBackUpOnSharingViolation(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "a.txt")
	writeFile(t, target, "old")
	failures := 2
	fs := osFileSystem
	fs.rename = func(oldPath, newPath string) error {
		if strings.HasSuffix(newPath, backupSuffix) && failures > 0 {
			failures--
			return &os.LinkError{Op: "rename", Old: oldPath, New: newPath, Err: os.ErrPermission}
		}
		return os.Rename(oldPath, newPath)
	}
	if err := commit(fs, []Op{{Path: target, Data: []byte("new")}}); err != nil {
		t.Fatalf("commit failed: %v", err)
	}
	if got := readFile(t, target); got != "new" {
		t.Fatalf("target = %q", got)
	}
}
