package wts

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const viewTemplate = "M:{{METRICS_ROW}}\nA:\n{{ACTIVE_ROWS}}\nZ:\n{{ARCHIVE_ROWS}}\nend\n"

// rec builds a valid record whose slug and title end with the last three digits of the ID.
func rec(id string, mutate func(*Record)) Record {
	r := validRecord()
	r.ID = id
	r.Slug = "s" + id[len(id)-3:]
	r.Title = "Title " + id[len(id)-3:]
	if mutate != nil {
		mutate(&r)
	}
	return r
}

func TestRenderViewEmpty(t *testing.T) {
	got := string(RenderView([]byte(viewTemplate), nil))
	want := "M:| 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |\n" +
		"A:\n| *None yet* | *No active work items registered* | — | — | — | — | — | — | — | — |\n" +
		"Z:\n| *None yet* | *No completed work items registered* | — | — | — | — | — |\nend\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderViewRowOrder(t *testing.T) {
	records := []Record{
		rec("WORK-ITEM-005", nil), // undated, created later
		rec("WORK-ITEM-004", func(r *Record) { r.Created = "2026-01-01" }),
		rec("WORK-ITEM-003", func(r *Record) { r.Status = StatusReady; r.Active = "2026-03-01" }),
		rec("WORK-ITEM-002", func(r *Record) { r.Status = StatusBlocked; r.Active = "2026-02-01" }),
		rec("WORK-ITEM-001", func(r *Record) { r.Status = StatusInProgress; r.Active = "2026-03-01" }),
		rec("WORK-ITEM-006", func(r *Record) { r.Status = StatusDone; r.Completed = "2026-04-01" }),
	}
	out := string(RenderView([]byte(viewTemplate), records))
	var got []string
	for _, m := range regexp.MustCompile("(?m)^\\| \\[`WORK-ITEM-(\\d+)`\\]").FindAllStringSubmatch(out, -1) {
		got = append(got, m[1])
	}
	// Dated rows by active date (002, then 001 and 003 tied by ID), undated rows by created date
	// (004, then 005), then the archive.
	if want := "002 001 003 004 005 006"; strings.Join(got, " ") != want {
		t.Fatalf("order = %v, want %s", got, want)
	}
}

func TestRenderViewMetricsAndRows(t *testing.T) {
	records := []Record{
		rec("WORK-ITEM-001", func(r *Record) { r.Status = StatusDone; r.Completed = "2026-05-02" }),
		rec("WORK-ITEM-002", func(r *Record) { r.Status = StatusCancelled; r.Completed = "2026-05-01" }),
		rec("WORK-ITEM-003", func(r *Record) { r.Title = "A | B"; r.Assignee = "x|y"; r.Milestone = "v1" }),
	}
	out := string(RenderView([]byte(viewTemplate), records))
	if !strings.Contains(out, "M:| 3 | 1 | 0 | 0 | 0 | 0 | 1 | 0 |\n") {
		t.Errorf("metrics wrong:\n%s", out)
	}
	wantActive := "| [`WORK-ITEM-003`](WORK-ITEM-003_s003.md) | A \\| B | `BACKLOG` | `P2` | `Core` | `propose` | x\\|y | `v1` | — | 2026-12-03 |"
	if !strings.Contains(out, wantActive) {
		t.Errorf("active row wrong:\n%s", out)
	}
	if i2, i1 := strings.Index(out, "WORK-ITEM-002`"), strings.Index(out, "WORK-ITEM-001`"); i2 < 0 || i1 < i2 {
		t.Errorf("archive must sort by completed date:\n%s", out)
	}
	wantArchive := "| [`WORK-ITEM-002`](WORK-ITEM-002_s002.md) | Title 002 | `Core` | `propose` | `CANCELLED` | 2026-05-01 | `—` |"
	if !strings.Contains(out, wantArchive) {
		t.Errorf("archive row wrong:\n%s", out)
	}
}

func TestRenderViewIsPureAndDoesNotMutate(t *testing.T) {
	records := []Record{rec("WORK-ITEM-002", nil), rec("WORK-ITEM-001", nil)}
	a := RenderView([]byte(viewTemplate), records)
	b := RenderView([]byte(viewTemplate), records)
	if !bytes.Equal(a, b) {
		t.Fatal("two calls differ")
	}
	if records[0].ID != "WORK-ITEM-002" {
		t.Fatal("RenderView reordered the input")
	}
}

func TestRenderViewKeepsMarkerLikeTitles(t *testing.T) {
	r := rec("WORK-ITEM-001", func(r *Record) { r.Title = "{{ARCHIVE_ROWS}}" })
	out := string(RenderView([]byte(viewTemplate), []Record{r}))
	if !strings.Contains(out, "| {{ARCHIVE_ROWS}} |") {
		t.Fatalf("a marker in a title must stay literal:\n%s", out)
	}
}

// The bootstrap script and RenderView must give the same bytes. This makes the follow-up
// migration safe.
func TestRenderViewMatchesBootstrapGolden(t *testing.T) {
	dir := filepath.Join("testdata", "bootstrap")
	records, err := readIndex(filepath.Join(dir, "backlog.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	template, err := os.ReadFile(filepath.Join(dir, "backlog.template.md"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(dir, "backlog.md"))
	if err != nil {
		t.Fatal(err)
	}
	if got := RenderView(template, records); !bytes.Equal(got, want) {
		t.Fatalf("view differs from the bootstrap output\ngot:\n%s\nwant:\n%s", got, want)
	}
}
