package wts

import (
	"strings"
	"testing"
)

func TestParseID(t *testing.T) {
	good := map[string]int{"1": 1, "001": 1, "WORK-ITEM-001": 1, "work-item-12": 12, "WORK-ITEM-1234": 1234, " 7 ": 7}
	for in, want := range good {
		got, err := ParseID(in)
		if err != nil || got != want {
			t.Errorf("ParseID(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "WORK-ITEM-", "WORK-ITEM-x", "-1", "1.5", "WORK-ITEM-001_slug", "99999999999999999999"} {
		if _, err := ParseID(in); err == nil {
			t.Errorf("ParseID(%q) should fail", in)
		}
	}
}

func TestFormatID(t *testing.T) {
	cases := map[int]string{1: "WORK-ITEM-001", 42: "WORK-ITEM-042", 999: "WORK-ITEM-999", 1000: "WORK-ITEM-1000"}
	for n, want := range cases {
		if got := FormatID(n); got != want {
			t.Errorf("FormatID(%d) = %q; want %q", n, got, want)
		}
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Demo Item":           "demo-item",
		"  Hello,   World!  ": "hello-world",
		"Work Tracking System and `brevio wts` Commands": "work-tracking-system-and-brevio-wts-commands",
		"a--b__c": "a-b-c",
		"Ünï 2":   "n-2",
		"---":     "",
		"":        "",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestParsePriority(t *testing.T) {
	good := map[string]Priority{"P1": PriorityP1, "p0": PriorityP0, "P1 - High": PriorityP1, "p3 - low": PriorityP3, "P2-Medium": PriorityP2, " P2 ": PriorityP2}
	for in, want := range good {
		got, err := ParsePriority(in)
		if err != nil || got != want {
			t.Errorf("ParsePriority(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "P4", "high", "P1x", "-"} {
		if _, err := ParsePriority(in); err == nil {
			t.Errorf("ParsePriority(%q) should fail", in)
		}
	}
	if got := PriorityP1.Label(); got != "P1 - High" {
		t.Errorf("Label = %q", got)
	}
	if got := PriorityP0.Label(); got != "P0 - Blocker" {
		t.Errorf("Label = %q", got)
	}
}

func TestEnumsRejectUnknown(t *testing.T) {
	for _, s := range []string{"BACKLOG", "PLANNED", "READY", "IN_PROGRESS", "IN_REVIEW", "DONE", "BLOCKED", "CANCELLED"} {
		if got, err := ParseStatus(s); err != nil || string(got) != s {
			t.Errorf("ParseStatus(%q) = %q, %v", s, got, err)
		}
	}
	if _, err := ParseStatus("done"); err == nil {
		t.Error("lowercase status must fail")
	}
	for _, d := range []string{"CLI", "MCP", "Static UI", "Work Items", "Wiki", "OpenAPI", "Core"} {
		if _, err := ParseDomain(d); err != nil {
			t.Errorf("ParseDomain(%q): %v", d, err)
		}
	}
	if _, err := ParseDomain("Other"); err == nil {
		t.Error("unknown domain must fail")
	}
	for _, tier := range []string{"observe", "propose", "change-with-review", "scoped-automation"} {
		if _, err := ParseTier(tier); err != nil {
			t.Errorf("ParseTier(%q): %v", tier, err)
		}
	}
	if _, err := ParseTier("auto"); err == nil {
		t.Error("unknown tier must fail")
	}
}

func TestStatusIsTerminal(t *testing.T) {
	for s, want := range map[Status]bool{StatusDone: true, StatusCancelled: true, StatusBacklog: false, StatusBlocked: false} {
		if s.IsTerminal() != want {
			t.Errorf("%s.IsTerminal() = %v", s, !want)
		}
	}
}

func validRecord() Record {
	return Record{
		ID: "WORK-ITEM-001", Title: "Demo", Slug: "demo", Status: StatusBacklog, Priority: PriorityP2,
		Domain: DomainCore, Tier: TierPropose, Assignee: "Unassigned", Milestone: Dash, Epic: Dash,
		Implements: []string{}, Created: "2026-12-03", Active: Dash, Updated: "2026-12-03", Completed: Dash,
	}
}

func TestRecordValidate(t *testing.T) {
	if err := validRecord().Validate(); err != nil {
		t.Fatalf("valid record: %v", err)
	}
	bad := map[string]func(*Record){
		"id":              func(r *Record) { r.ID = "WORK-ITEM-1" },
		"title empty":     func(r *Record) { r.Title = "  " },
		"title newline":   func(r *Record) { r.Title = "a\nb" },
		"slug upper":      func(r *Record) { r.Slug = "Demo" },
		"slug dash end":   func(r *Record) { r.Slug = "demo-" },
		"slug empty":      func(r *Record) { r.Slug = "" },
		"status":          func(r *Record) { r.Status = "NOPE" },
		"priority":        func(r *Record) { r.Priority = "P9" },
		"domain":          func(r *Record) { r.Domain = "X" },
		"tier":            func(r *Record) { r.Tier = "X" },
		"assignee pipe":   func(r *Record) { r.Assignee = "a|b" },
		"milestone empty": func(r *Record) { r.Milestone = "" },
		"epic newline":    func(r *Record) { r.Epic = "a\nb" },
		"implements pipe": func(r *Record) { r.Implements = []string{"a|b"} },
		"created format":  func(r *Record) { r.Created = "2026-1-3" },
		"updated value":   func(r *Record) { r.Updated = "2026-13-45" },
		"completed":       func(r *Record) { r.Completed = "soon" },
	}
	for name, mutate := range bad {
		r := validRecord()
		mutate(&r)
		err := r.Validate()
		if err == nil {
			t.Errorf("%s: want error", name)
			continue
		}
		if !strings.Contains(err.Error(), strings.Fields(name)[0]) {
			t.Errorf("%s: error %q does not name the field", name, err)
		}
	}
}
