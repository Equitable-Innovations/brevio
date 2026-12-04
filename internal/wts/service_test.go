package wts

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Equitable-Innovations/brevio/internal/storage"
)

var fixedNow = time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)

func newService(t *testing.T) (*Service, string) {
	t.Helper()
	root := t.TempDir()
	return New(root, Options{Now: func() time.Time { return fixedNow }}), filepath.Join(root, ".brevio", "wts")
}

func mustAdd(t *testing.T, s *Service, title string) Record {
	t.Helper()
	rec, err := s.Add(AddInput{Title: title})
	if err != nil {
		t.Fatal(err)
	}
	return rec
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func ptr[T any](v T) *T { return &v }

func TestNextIDFreshWorkspace(t *testing.T) {
	s, _ := newService(t)
	id, err := s.NextID()
	if err != nil || id != "WORK-ITEM-001" {
		t.Fatalf("NextID = %q, %v", id, err)
	}
}

func TestNextIDFileWithHigherIDWins(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "One")
	if err := os.WriteFile(filepath.Join(dir, "WORK-ITEM-007_old.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if id, _ := s.NextID(); id != "WORK-ITEM-008" {
		t.Fatalf("NextID = %q", id)
	}
}

func TestNextIDBadIndex(t *testing.T) {
	s, dir := newService(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, indexName), []byte("not json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var indexErr *IndexError
	if _, err := s.NextID(); !errors.As(err, &indexErr) {
		t.Fatalf("err = %v", err)
	}
}

func TestListFilters(t *testing.T) {
	s, _ := newService(t)
	mustAdd(t, s, "One")
	mustAdd(t, s, "Two")
	all, err := s.List(Filter{})
	if err != nil || len(all) != 2 || all[0].ID != "WORK-ITEM-001" {
		t.Fatalf("all = %v, %v", all, err)
	}
	byID, _ := s.List(Filter{ID: "2"})
	if len(byID) != 1 || byID[0].Title != "Two" {
		t.Errorf("byID = %v", byID)
	}
	byStatus, _ := s.List(Filter{Status: "DONE"})
	if len(byStatus) != 0 {
		t.Errorf("byStatus = %v", byStatus)
	}
	var invalid *ValidationError
	if _, err := s.List(Filter{Status: "nope"}); !errors.As(err, &invalid) {
		t.Errorf("bad status err = %v", err)
	}
	if _, err := s.List(Filter{ID: "x"}); !errors.As(err, &invalid) {
		t.Errorf("bad id err = %v", err)
	}
}

func TestGenerateWritesTemplatesAndView(t *testing.T) {
	s, dir := newService(t)
	if err := s.Generate(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{templateName, backlogTemplateName, viewName} {
		if !exists(filepath.Join(dir, name)) {
			t.Errorf("%s missing", name)
		}
	}
	if exists(filepath.Join(dir, lockName)) {
		t.Error("lock file must be released")
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, viewName)), "*None yet*") {
		t.Error("empty view expected")
	}
}

func TestAddWritesFourFiles(t *testing.T) {
	s, dir := newService(t)
	rec, err := s.Add(AddInput{Title: "Demo Item", Priority: "p1", Implements: []string{"EV-001"}})
	if err != nil {
		t.Fatal(err)
	}
	if rec.ID != "WORK-ITEM-001" || rec.Slug != "demo-item" || rec.Priority != PriorityP1 ||
		rec.Domain != DomainCore || rec.Tier != TierPropose || rec.Assignee != "Unassigned" ||
		rec.Milestone != Dash || rec.Epic != Dash || rec.Status != StatusBacklog ||
		rec.Created != "2026-12-03" || rec.Updated != "2026-12-03" || rec.Active != Dash {
		t.Errorf("record = %+v", rec)
	}
	for _, name := range []string{"WORK-ITEM-001_demo-item.md", indexName, viewName, templateName, backlogTemplateName} {
		if !exists(filepath.Join(dir, name)) {
			t.Errorf("%s missing", name)
		}
	}
	item := readFile(t, filepath.Join(dir, "WORK-ITEM-001_demo-item.md"))
	if !strings.Contains(item, "# WORK-ITEM-001: Demo Item") || !strings.Contains(item, "| **Priority** | `P1 - High` |") {
		t.Errorf("item file:\n%s", item)
	}
	if !strings.Contains(readFile(t, filepath.Join(dir, viewName)), "WORK-ITEM-001_demo-item.md") {
		t.Error("view must link the new item")
	}
	second := mustAdd(t, s, "Second")
	if second.ID != "WORK-ITEM-002" {
		t.Errorf("second ID = %q", second.ID)
	}
}

func TestAddValidation(t *testing.T) {
	s, dir := newService(t)
	cases := []AddInput{
		{Title: ""},
		{Title: "!!!"},
		{Title: "x", Priority: "P9"},
		{Title: "x", Domain: "Nope"},
		{Title: "x", Tier: "Nope"},
		{Title: "x", Assignee: "a|b"},
		{Title: "x", Slug: "Bad Slug"},
	}
	for _, in := range cases {
		var invalid *ValidationError
		if _, err := s.Add(in); !errors.As(err, &invalid) {
			t.Errorf("%+v: err = %v", in, err)
		}
	}
	if exists(filepath.Join(dir, indexName)) {
		t.Error("a failed add must write nothing")
	}
}

func TestEditChangesRecordAndRow(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	res, err := s.Edit(EditInput{ID: "1", Priority: ptr("P1"), Implements: ptr([]string{"EV-001", "EV-002"})})
	if err != nil {
		t.Fatal(err)
	}
	if res.Record.Priority != PriorityP1 || len(res.Changed) != 2 {
		t.Errorf("result = %+v", res)
	}
	item := readFile(t, filepath.Join(dir, "WORK-ITEM-001_demo.md"))
	if !strings.Contains(item, "| **Priority** | `P1 - High` |") || !strings.Contains(item, "`EV-001`, `EV-002`") {
		t.Errorf("item:\n%s", item)
	}
	recs, _ := s.List(Filter{})
	if recs[0].Priority != PriorityP1 {
		t.Errorf("index record = %+v", recs[0])
	}
}

func TestEditNoChangeWritesNothing(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	before := readFile(t, filepath.Join(dir, indexName))
	res, err := s.Edit(EditInput{ID: "WORK-ITEM-001", Title: ptr("Demo")})
	if err != nil || len(res.Changed) != 0 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if readFile(t, filepath.Join(dir, indexName)) != before {
		t.Error("index changed")
	}
}

func TestEditSetsUpdatedDate(t *testing.T) {
	root := t.TempDir()
	day1 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.Local)
	s := New(root, Options{Now: func() time.Time { return day1 }})
	mustAdd(t, s, "Demo")
	s = New(root, Options{Now: func() time.Time { return fixedNow }})
	res, err := s.Edit(EditInput{ID: "1", Assignee: ptr("Sam")})
	if err != nil || res.Record.Created != "2026-12-01" || res.Record.Updated != "2026-12-03" {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	item := readFile(t, filepath.Join(root, ".brevio", "wts", "WORK-ITEM-001_demo.md"))
	if !strings.Contains(item, "| **Last Updated** | 2026-12-03 |") {
		t.Errorf("item:\n%s", item)
	}
}

func TestEditEpicEmptyBecomesDash(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.Add(AddInput{Title: "Demo", Epic: "EPIC-004"}); err != nil {
		t.Fatal(err)
	}
	res, err := s.Edit(EditInput{ID: "1", Epic: ptr("")})
	if err != nil || res.Record.Epic != Dash {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestEditSlugRenamesFile(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	if _, err := s.Edit(EditInput{ID: "1", Slug: ptr("renamed")}); err != nil {
		t.Fatal(err)
	}
	if exists(filepath.Join(dir, "WORK-ITEM-001_demo.md")) || !exists(filepath.Join(dir, "WORK-ITEM-001_renamed.md")) {
		t.Error("file must move to the new name")
	}
	if exists(filepath.Join(dir, "WORK-ITEM-001_demo.md.bak")) {
		t.Error("no backup may stay")
	}
}

func TestEditErrors(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	if _, err := s.Edit(EditInput{ID: "9", Assignee: ptr("x")}); !errors.Is(err, ErrUnknownItem) {
		t.Errorf("unknown: %v", err)
	}
	var invalid *ValidationError
	if _, err := s.Edit(EditInput{ID: "bad"}); !errors.As(err, &invalid) {
		t.Errorf("bad id: %v", err)
	}
	if _, err := s.Edit(EditInput{ID: "1", Priority: ptr("P9")}); !errors.As(err, &invalid) {
		t.Errorf("bad priority: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "WORK-ITEM-001_demo.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Edit(EditInput{ID: "1", Assignee: ptr("x")}); !errors.Is(err, ErrItemFileMissing) {
		t.Errorf("missing file: %v", err)
	}
}

func TestEditMissingRowChangesNothing(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "Demo")
	path := filepath.Join(dir, "WORK-ITEM-001_demo.md")
	stripped := strings.ReplaceAll(readFile(t, path), "| **Epic** | — |\n", "")
	if err := os.WriteFile(path, []byte(stripped), 0o644); err != nil {
		t.Fatal(err)
	}
	indexBefore := readFile(t, filepath.Join(dir, indexName))
	var missing *MissingRowError
	if _, err := s.Edit(EditInput{ID: "1", Epic: ptr("EPIC-001")}); !errors.As(err, &missing) {
		t.Fatalf("err = %v", err)
	}
	if readFile(t, filepath.Join(dir, indexName)) != indexBefore {
		t.Error("index must not change")
	}
}

func TestRemoveDeletesFileUnlessKept(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "One")
	mustAdd(t, s, "Two")
	res, err := s.Remove("1", false)
	if err != nil || !res.FileDeleted || exists(filepath.Join(dir, "WORK-ITEM-001_one.md")) {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	res, err = s.Remove("WORK-ITEM-002", true)
	if err != nil || res.FileDeleted || !exists(filepath.Join(dir, "WORK-ITEM-002_two.md")) {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if recs, _ := s.List(Filter{}); len(recs) != 0 {
		t.Errorf("records = %v", recs)
	}
}

func TestRemoveMissingFileIsNotAnError(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "One")
	if err := os.Remove(filepath.Join(dir, "WORK-ITEM-001_one.md")); err != nil {
		t.Fatal(err)
	}
	res, err := s.Remove("1", false)
	if err != nil || res.FileDeleted {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestRemoveUnknown(t *testing.T) {
	s, _ := newService(t)
	if _, err := s.Remove("5", false); !errors.Is(err, ErrUnknownItem) {
		t.Errorf("err = %v", err)
	}
}

func TestHeldLockBlocksWritesAndChangesNothing(t *testing.T) {
	s, dir := newService(t)
	mustAdd(t, s, "One")
	before := readFile(t, filepath.Join(dir, indexName))
	if err := os.WriteFile(filepath.Join(dir, lockName), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	fast := New(s.root, Options{Now: s.opts.Now, Lock: lockPolicyFast()})
	if _, err := fast.Add(AddInput{Title: "Two"}); !errors.Is(err, ErrLocked) {
		t.Errorf("err = %v", err)
	}
	if readFile(t, filepath.Join(dir, indexName)) != before {
		t.Error("index changed")
	}
	if !exists(filepath.Join(dir, lockName)) {
		t.Error("another process's lock must stay")
	}
}

// lockPolicyFast waits one nanosecond, so a held lock fails at once.
func lockPolicyFast() storage.LockPolicy {
	return storage.LockPolicy{Retries: 1, FirstWait: time.Nanosecond}
}
