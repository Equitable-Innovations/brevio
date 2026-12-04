package wts

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeIndexKeyOrderAndSort(t *testing.T) {
	a, b := validRecord(), validRecord()
	a.ID, b.ID = "WORK-ITEM-010", "WORK-ITEM-002"
	out, err := encodeIndex([]Record{a, b})
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"WORK-ITEM-002"`) {
		t.Fatalf("sort by ID number failed:\n%s", out)
	}
	wantStart := `{"id":"WORK-ITEM-002","title":"Demo","slug":"demo","status":"BACKLOG","priority":"P2","domain":"Core","tier":"propose","assignee":"Unassigned","milestone":"—","epic":"—","implements":[],"created":"2026-12-03","active":"—","updated":"2026-12-03","completed":"—"}`
	if lines[0] != wantStart {
		t.Fatalf("line = %s\nwant   %s", lines[0], wantStart)
	}
	if !strings.HasSuffix(string(out), "}\n") {
		t.Fatal("each line must end with a newline")
	}
}

func TestEncodeIndexDoesNotEscapeHTML(t *testing.T) {
	r := validRecord()
	r.Title = "A & B <c>"
	out, err := encodeIndex([]Record{r})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"A & B <c>"`) {
		t.Fatalf("html characters were escaped: %s", out)
	}
}

func TestEncodeIndexEmptyAndNilImplements(t *testing.T) {
	out, err := encodeIndex(nil)
	if err != nil || len(out) != 0 {
		t.Fatalf("empty index = %q, %v", out, err)
	}
	r := validRecord()
	r.Implements = nil
	out, _ = encodeIndex([]Record{r})
	if !strings.Contains(string(out), `"implements":[]`) {
		t.Fatalf("nil implements must encode as []: %s", out)
	}
}

func TestEncodeIndexKeepsInputOrder(t *testing.T) {
	a, b := validRecord(), validRecord()
	a.ID, b.ID = "WORK-ITEM-010", "WORK-ITEM-002"
	in := []Record{a, b}
	if _, err := encodeIndex(in); err != nil {
		t.Fatal(err)
	}
	if in[0].ID != "WORK-ITEM-010" {
		t.Fatal("encodeIndex must not reorder the caller's slice")
	}
}

func writeIndexFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "backlog.jsonl")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadIndexRoundTrip(t *testing.T) {
	r := validRecord()
	r.Implements = []string{"REQ-1", "REQ-2"}
	r.Epic = "EPIC-004"
	data, err := encodeIndex([]Record{r})
	if err != nil {
		t.Fatal(err)
	}
	got, err := readIndex(writeIndexFile(t, string(data)))
	if err != nil || len(got) != 1 {
		t.Fatalf("readIndex = %v, %v", got, err)
	}
	again, _ := encodeIndex(got)
	if !bytes.Equal(again, data) {
		t.Fatalf("round trip changed bytes:\n%s\n%s", data, again)
	}
}

func TestReadIndexDefaults(t *testing.T) {
	line := `{"id":"WORK-ITEM-001","title":"T","slug":"t","status":"DONE","priority":"P1","domain":"CLI","tier":"propose","assignee":"A","milestone":"v0.1.0","created":"2026-11-04","active":"2026-11-04","updated":"2026-11-04","completed":"2026-11-04"}` + "\r\n\r\n"
	got, err := readIndex(writeIndexFile(t, line))
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Epic != Dash || got[0].Implements == nil || len(got[0].Implements) != 0 {
		t.Fatalf("defaults not applied: %+v", got[0])
	}
}

func TestReadIndexMissingFileIsEmpty(t *testing.T) {
	got, err := readIndex(filepath.Join(t.TempDir(), "none.jsonl"))
	if err != nil || len(got) != 0 {
		t.Fatalf("missing file = %v, %v", got, err)
	}
}

func TestReadIndexErrorsNameTheLine(t *testing.T) {
	good := `{"id":"WORK-ITEM-001","title":"T","slug":"t","status":"DONE","priority":"P1","domain":"CLI","tier":"propose","assignee":"A","milestone":"m","created":"2026-11-04","active":"—","updated":"2026-11-04","completed":"—"}`
	cases := map[string]string{
		"not json":      good + "\n\nnot json\n",
		"unknown field": good + "\n" + strings.Replace(good, `"id"`, `"extra":1,"id"`, 1) + "\n",
		"rule broken":   good + "\n" + good + "\n" + strings.Replace(good, `"P1"`, `"P9"`, 1) + "\n",
		"trailing data": good + " {}\n",
	}
	wantLine := map[string]int{"not json": 3, "unknown field": 2, "rule broken": 3, "trailing data": 1}
	for name, content := range cases {
		_, err := readIndex(writeIndexFile(t, content))
		var ie *IndexError
		if !errors.As(err, &ie) {
			t.Errorf("%s: want IndexError, got %v", name, err)
			continue
		}
		if ie.Line != wantLine[name] || !strings.Contains(err.Error(), "line") {
			t.Errorf("%s: line = %d, err = %v", name, ie.Line, err)
		}
	}
}

func TestEncodeRecordKeepsHTMLCharacters(t *testing.T) {
	line, err := EncodeRecord(Record{ID: "WORK-ITEM-001", Title: "A & B <x>"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(line, "A & B <x>") || strings.HasSuffix(line, "\n") {
		t.Fatalf("EncodeRecord = %q", line)
	}
}
