package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLockAndRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".wts.lock")
	rel, err := Lock(path, LockPolicy{})
	if err != nil {
		t.Fatal(err)
	}

	var info lockInfo
	if err := json.Unmarshal([]byte(readFile(t, path)), &info); err != nil {
		t.Fatal(err)
	}
	if info.PID != os.Getpid() {
		t.Errorf("pid = %d", info.PID)
	}
	if _, err := time.Parse(time.RFC3339, info.Started); err != nil {
		t.Errorf("started: %v", err)
	}

	if err := rel(); err != nil {
		t.Fatal(err)
	}
	assertExists(t, path, false)

	// The lock can be taken again after release.
	rel, err = Lock(path, LockPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	_ = rel()
}

func TestLockHeldGivesErrLockedAfterBackoff(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".wts.lock")
	writeFile(t, path, "held")

	var waits []time.Duration
	_, err := Lock(path, LockPolicy{sleep: func(d time.Duration) { waits = append(waits, d) }})
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("err = %v, want ErrLocked", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name the file", err)
	}
	want := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond, 400 * time.Millisecond}
	if len(waits) != len(want) {
		t.Fatalf("waits = %v", waits)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Errorf("wait %d = %v, want %v", i, waits[i], want[i])
		}
	}
	// The held lock is not touched.
	if got := readFile(t, path); got != "held" {
		t.Errorf("lock file = %q", got)
	}
}

func TestLockSucceedsWhenReleasedDuringWait(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".wts.lock")
	writeFile(t, path, "held")
	sleep := func(time.Duration) { _ = os.Remove(path) }
	rel, err := Lock(path, LockPolicy{sleep: sleep})
	if err != nil {
		t.Fatal(err)
	}
	_ = rel()
}

func TestLockMissingDirectoryIsNotErrLocked(t *testing.T) {
	_, err := Lock(filepath.Join(t.TempDir(), "no-dir", ".wts.lock"), LockPolicy{})
	if err == nil || errors.Is(err, ErrLocked) {
		t.Fatalf("err = %v", err)
	}
}

func TestLockAge(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".wts.lock")
	now := time.Now()
	if _, ok := LockAge(path, now); ok {
		t.Fatal("want no lock")
	}
	writeFile(t, path, "x")
	mod := now.Add(-15 * time.Minute)
	if err := os.Chtimes(path, mod, mod); err != nil {
		t.Fatal(err)
	}
	age, ok := LockAge(path, now)
	if !ok || age != 15*time.Minute {
		t.Errorf("age = %v, ok = %v", age, ok)
	}
	assertExists(t, path, true)
}

func TestIsLockBusy(t *testing.T) {
	if !isLockBusy(os.ErrExist) {
		t.Fatal("ErrExist means busy")
	}
	if isLockBusy(&os.PathError{Op: "open", Path: "x", Err: os.ErrPermission}) != (runtime.GOOS == "windows") {
		t.Fatal("ErrPermission means busy on Windows only")
	}
}
