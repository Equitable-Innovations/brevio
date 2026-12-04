package schema

import (
	"errors"
	"testing"
)

func TestTypesCount(t *testing.T) {
	if got := len(Types()); got != 46 {
		t.Fatalf("want 46 types, got %d", got)
	}
}

func TestTypesUniqueKeys(t *testing.T) {
	seen := map[string]bool{}
	for _, ty := range Types() {
		if ty.Key == "" || ty.Name == "" || ty.FileName == "" || ty.Specification == "" {
			t.Errorf("incomplete type: %+v", ty)
		}
		if seen[ty.Key] {
			t.Errorf("duplicate key %q", ty.Key)
		}
		seen[ty.Key] = true
	}
}

func TestTypesFormatCounts(t *testing.T) {
	counts := map[Format]int{}
	tagged := 0
	for _, ty := range Types() {
		counts[ty.Format]++
		if ty.Format == FormatXHTML && ty.HasDocType {
			tagged++
			if ty.Domain == "" {
				t.Errorf("xhtml type %q has no domain", ty.Key)
			}
		}
	}
	if tagged != 32 {
		t.Errorf("want 32 xhtml types with a doc-type and a domain, got %d", tagged)
	}
	if counts[FormatXHTML] != 33 {
		t.Errorf("want 33 xhtml types, got %d", counts[FormatXHTML])
	}
	want := map[Format]int{FormatJSON: 5, FormatJSONL: 3, FormatMarkdown: 4, FormatDiff: 1}
	for f, n := range want {
		if counts[f] != n {
			t.Errorf("format %s: want %d, got %d", f, n, counts[f])
		}
	}
}

func TestUntaggedTypes(t *testing.T) {
	n := 0
	for _, ty := range Types() {
		if !ty.HasDocType {
			n++
		}
	}
	if n != 14 {
		t.Errorf("want 14 types without a doc-type, got %d", n)
	}
}

func TestLookup(t *testing.T) {
	ty, err := Lookup("intent-spec")
	if err != nil {
		t.Fatal(err)
	}
	if ty.Domain != "work-items" || ty.Format != FormatXHTML || ty.FileName != "00_intent_spec.html" {
		t.Errorf("unexpected type: %+v", ty)
	}
	if _, err := Lookup("intent-ledger"); err != nil {
		t.Errorf("kebab key should resolve: %v", err)
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, err := Lookup("foo"); !errors.Is(err, ErrUnknownType) {
		t.Fatalf("want ErrUnknownType, got %v", err)
	}
}

func TestTypesReturnsCopy(t *testing.T) {
	a := Types()
	a[0].Key = "changed"
	if Types()[0].Key == "changed" {
		t.Fatal("Types must return a copy")
	}
}
