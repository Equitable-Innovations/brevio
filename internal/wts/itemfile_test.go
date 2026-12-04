package wts

import (
	"errors"
	"strings"
	"testing"
)

func sampleRecord() Record {
	return Record{
		ID: "WORK-ITEM-001", Title: "Demo Item", Slug: "demo-item", Status: StatusBacklog,
		Priority: PriorityP1, Domain: DomainCLI, Tier: TierPropose, Assignee: "Sam",
		Milestone: "v0.1.0", Epic: "EPIC-004", Implements: []string{"EV-001", "EV-002"},
		Created: "2026-12-03", Active: Dash, Updated: "2026-12-03", Completed: Dash,
	}
}

func embeddedTemplate(t *testing.T) []byte {
	t.Helper()
	data, err := loadTemplate(t.TempDir(), templateName)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRenderItemSetsEveryRow(t *testing.T) {
	text, err := renderItem(embeddedTemplate(t), sampleRecord())
	if err != nil {
		t.Fatal(err)
	}
	wantLines := []string{
		"# WORK-ITEM-001: Demo Item",
		"| **Work Item ID** | `WORK-ITEM-001` |",
		"| **Status** | `BACKLOG` | <!-- Options:",
		"| **Priority** | `P1 - High` | <!-- Options:",
		"| **Domain / Component** | `CLI` | <!-- Options:",
		"| **Autonomy Tier** | `propose` | <!-- Options:",
		"| **Assignee** | Sam |",
		"| **Target Milestone** | `v0.1.0` |",
		"| **Epic** | `EPIC-004` |",
		"| **Implements** | `EV-001`, `EV-002` |",
		"| **Created Date** | 2026-12-03 |",
		"| **Active Date** | — | <!-- Set on first",
		"| **Last Updated** | 2026-12-03 |",
	}
	for _, want := range wantLines {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
}

func TestRenderItemDashValues(t *testing.T) {
	rec := sampleRecord()
	rec.Milestone, rec.Epic, rec.Implements = Dash, Dash, []string{}
	text, err := renderItem(embeddedTemplate(t), rec)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| **Target Milestone** | — |", "| **Epic** | — |", "| **Implements** | — |"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestReadRow(t *testing.T) {
	text, err := renderItem(embeddedTemplate(t), sampleRecord())
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := readRow(text, "Status"); !ok || got != "`BACKLOG`" {
		t.Errorf("Status = %q, %v", got, ok)
	}
	if got, ok := readRow(text, "Assignee"); !ok || got != "Sam" {
		t.Errorf("Assignee = %q, %v", got, ok)
	}
	if _, ok := readRow(text, "Nope"); ok {
		t.Error("unknown row must not be found")
	}
}

func TestSetRowsKeepsTrailingComment(t *testing.T) {
	text := "# T\n| **Status** | `A` | <!-- keep me -->\n"
	got, err := setRows(text, map[string]string{"Status": "`B`"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "# T\n| **Status** | `B` | <!-- keep me -->\n" {
		t.Errorf("got %q", got)
	}
}

func TestSetRowsMissingRowNamesIt(t *testing.T) {
	_, err := setRows("# T\n| **Status** | `A` |\n", map[string]string{"Epic": "x"})
	var missing *MissingRowError
	if !errors.As(err, &missing) || missing.Row != "Epic" || !strings.Contains(err.Error(), "Epic") {
		t.Fatalf("err = %v", err)
	}
}

func TestSetRowsOnlyFirstMatchingLine(t *testing.T) {
	text := "| **Status** | `A` |\n| **Status** | `A` |\n"
	got, _ := setRows(text, map[string]string{"Status": "`B`"})
	if got != "| **Status** | `B` |\n| **Status** | `A` |\n" {
		t.Errorf("got %q", got)
	}
}

func TestSetTitleLineMissing(t *testing.T) {
	if _, err := setTitle("no heading\n", sampleRecord()); err == nil {
		t.Fatal("missing title line must fail")
	}
}

func TestChangedRows(t *testing.T) {
	old := sampleRecord()
	next := old
	next.Priority = PriorityP0
	next.Implements = nil
	got := changedRows(old, next)
	if len(got) != 2 || got["Priority"] != "`P0 - Blocker`" || got["Implements"] != Dash {
		t.Errorf("got %v", got)
	}
}

func TestRecordFileName(t *testing.T) {
	if got := sampleRecord().FileName(); got != "WORK-ITEM-001_demo-item.md" {
		t.Errorf("got %q", got)
	}
}

func TestSetTitleKeepsCarriageReturn(t *testing.T) {
	got, err := setTitle("# WORK-ITEM-001: Old\r\nbody\r\n", Record{ID: "WORK-ITEM-001", Title: "New"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "# WORK-ITEM-001: New\r\nbody\r\n"; got != want {
		t.Fatalf("setTitle = %q, want %q", got, want)
	}
}
