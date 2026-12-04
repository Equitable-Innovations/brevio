package xhtml

import (
	"reflect"
	"strings"
	"testing"
)

func TestMetaValues(t *testing.T) {
	d := mustParse(t, validPage)
	if got := d.MetaValues("doc-id"); !reflect.DeepEqual(got, []string{"DOC-1"}) {
		t.Errorf("MetaValues(doc-id) = %v", got)
	}
	if got := d.MetaValues("absent"); len(got) != 0 {
		t.Errorf("MetaValues(absent) = %v, want none", got)
	}
}

func TestMetaValuesReportsDuplicates(t *testing.T) {
	d := mustParse(t, `<html xmlns="http://www.w3.org/1999/xhtml"><head><meta name="status" content="a"/><meta name="status" content="b"/></head></html>`)
	if got := d.MetaValues("status"); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("MetaValues(status) = %v", got)
	}
}

func TestSetMetaUpdatesFirstMatch(t *testing.T) {
	d := mustParse(t, validPage)
	if err := d.SetMeta("status", "failed"); err != nil {
		t.Fatalf("SetMeta() error = %v", err)
	}
	if got := d.MetaValues("status"); !reflect.DeepEqual(got, []string{"failed"}) {
		t.Errorf("status = %v", got)
	}
}

func TestSetMetaInsertsMissingTag(t *testing.T) {
	d := mustParse(t, validPage)
	if err := d.SetMeta("domain", "wiki"); err != nil {
		t.Fatalf("SetMeta() error = %v", err)
	}
	if got := d.MetaValues("domain"); !reflect.DeepEqual(got, []string{"wiki"}) {
		t.Errorf("domain = %v", got)
	}
}

func TestSetMetaWithoutHead(t *testing.T) {
	d := mustParse(t, `<html xmlns="http://www.w3.org/1999/xhtml"><body/></html>`)
	if err := d.SetMeta("status", "x"); err == nil {
		t.Fatal("SetMeta() without <head> returned no error")
	}
}

func TestMetaRoundTrip(t *testing.T) {
	d := mustParse(t, validPage)
	if err := d.SetMeta("status", "blocked"); err != nil {
		t.Fatal(err)
	}
	if err := d.SetMeta("updated-at", "2026-12-03T10:00:00Z"); err != nil {
		t.Fatal(err)
	}
	out := render(t, d)
	if !strings.Contains(out, `content="blocked"`) {
		t.Fatalf("output lacks the new status\n%s", out)
	}
	again := mustParse(t, out)
	if got := again.MetaValues("status"); !reflect.DeepEqual(got, []string{"blocked"}) {
		t.Errorf("status = %v", got)
	}
	if got := again.MetaValues("updated-at"); !reflect.DeepEqual(got, []string{"2026-12-03T10:00:00Z"}) {
		t.Errorf("updated-at = %v", got)
	}
}
