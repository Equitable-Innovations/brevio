package wts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func hasProblem(r Report, part string) bool {
	for _, p := range r.Problems {
		if strings.Contains(p, part) {
			return true
		}
	}
	return false
}

func TestCheckFreshWorkspaceHasNoDrift(t *testing.T) {
	s, _ := newService(t)
	r, err := s.Check()
	if err != nil || len(r.Problems) != 0 || len(r.Warnings) != 0 {
		t.Fatalf("report = %+v, err = %v", r, err)
	}
}

func TestCheckAfterAddHasNoDrift(t *testing.T) {
	s, _ := newService(t)
	mustAdd(t, s, "Demo")
	r, err := s.Check()
	if err != nil || len(r.Problems) != 0 {
		t.Fatalf("report = %+v, err = %v", r, err)
	}
}

func TestCheckMissingFile(t *testing.T) {
	s, dir := newService(t)
	rec := mustAdd(t, s, "Demo")
	_ = os.Remove(filepath.Join(dir, rec.FileName()))
	r, _ := s.Check()
	if !hasProblem(r, "WORK-ITEM-001: no work item file WORK-ITEM-001_demo.md") {
		t.Errorf("problems = %v", r.Problems)
	}
}

func TestCheckFileWithoutRecord(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	_ = os.WriteFile(filepath.Join(dir, "WORK-ITEM-009_old.md"), []byte("x"), 0o644)
	r, _ := s.Check()
	if !hasProblem(r, "WORK-ITEM-009_old.md: no record in backlog.jsonl") {
		t.Errorf("problems = %v", r.Problems)
	}
}

func TestCheckStatusMismatch(t *testing.T) {
	s, dir := newService(t)
	rec := mustAdd(t, s, "Demo")
	rewriteFile(t, filepath.Join(dir, rec.FileName()), "| **Status** | `BACKLOG` |", "| **Status** | `READY` |", 1)
	r, _ := s.Check()
	if !hasProblem(r, "WORK-ITEM-001: file status READY differs from record status BACKLOG") {
		t.Errorf("problems = %v", r.Problems)
	}
}

func TestCheckViewDrift(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	view := filepath.Join(dir, "backlog.md")
	f, _ := os.OpenFile(view, os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString("x\n")
	_ = f.Close()
	r, _ := s.Check()
	if !hasProblem(r, "backlog.md differs from a fresh build. Run brevio wts generate.") {
		t.Fatalf("problems = %v", r.Problems)
	}
	if err := s.Generate(); err != nil {
		t.Fatal(err)
	}
	if r, _ = s.Check(); len(r.Problems) != 0 {
		t.Errorf("after generate: %v", r.Problems)
	}
	_ = os.Remove(view)
	if r, _ = s.Check(); !hasProblem(r, "backlog.md") {
		t.Errorf("missing view: %v", r.Problems)
	}
}

func TestCheckStaleLockWarning(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	lock := filepath.Join(dir, ".wts.lock")
	_ = os.WriteFile(lock, []byte("{}"), 0o644)
	modified := time.Now()
	_ = os.Chtimes(lock, modified, modified)
	for minutes, want := range map[int]bool{9: false, 11: true} {
		s.opts.Now = func() time.Time { return modified.Add(time.Duration(minutes) * time.Minute) }
		r, _ := s.Check()
		if got := len(r.Warnings) == 1 && strings.Contains(r.Warnings[0], "older than 10 minutes"); got != want {
			t.Errorf("%d minutes: warnings = %v", minutes, r.Warnings)
		}
		if len(r.Problems) != 0 {
			t.Errorf("problems = %v", r.Problems)
		}
	}
	if !exists(lock) {
		t.Error("check deleted the lock")
	}
}
