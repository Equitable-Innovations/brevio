package doc

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Equitable-Innovations/brevio/internal/xhtml"
)

func TestQueryXPath(t *testing.T) {
	got, err := QueryXPath(fixture("valid.html"), "/html/head/meta[@name='status']/@content")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"completed"}) {
		t.Errorf("got %v", got)
	}
	count, err := QueryXPath(fixture("valid.html"), "count(//meta)")
	if err != nil || len(count) != 1 || count[0] != "8" {
		t.Errorf("count = %v, %v", count, err)
	}
}

func TestQueryXPathErrors(t *testing.T) {
	if _, err := QueryXPath(fixture("valid.html"), "//["); !errors.Is(err, xhtml.ErrBadXPath) {
		t.Errorf("bad xpath error = %v", err)
	}
	if _, err := QueryXPath(fixture("malformed.html"), "//title"); !errors.Is(err, ErrInvalidDocument) {
		t.Errorf("malformed error = %v", err)
	}
	if _, err := QueryXPath(fixture("nope.html"), "//title"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing file error = %v", err)
	}
}

func TestQueryJQJSONL(t *testing.T) {
	got, err := QueryJQ(fixture("lines.jsonl"), ".id")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []any{"A", "B"}) {
		t.Errorf("got %v", got)
	}
}

func TestQueryJQJSON(t *testing.T) {
	got, err := QueryJQ(fixture("one.json"), ".list[]")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []any{1, 2}) {
		t.Errorf("got %#v", got)
	}
}

func TestQueryJQErrors(t *testing.T) {
	if _, err := QueryJQ(fixture("one.json"), ".["); !errors.Is(err, ErrBadJQ) {
		t.Errorf("bad jq error = %v", err)
	}
	if _, err := QueryJQ(fixture("bad.json"), "."); !errors.Is(err, ErrInvalidDocument) {
		t.Errorf("bad json error = %v", err)
	}
	_, err := QueryJQ(fixture("one.json"), `.id | error("boom")`)
	if !errors.Is(err, ErrJQRuntime) {
		t.Errorf("runtime error = %v", err)
	}
}

func TestQueryJQGivesNoOutsideData(t *testing.T) {
	t.Setenv("BREVIO_TEST_SECRET", "leak")
	got, err := QueryJQ(fixture("one.json"), "env.BREVIO_TEST_SECRET")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []any{nil}) {
		t.Errorf("env leaked: %v", got)
	}
	if _, err := QueryJQ(fixture("one.json"), "input"); err == nil {
		t.Error("input gave data")
	}
}

func writeJSON(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "in.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestQueryJQKeepsLargeIntegers(t *testing.T) {
	path := writeJSON(t, `{"a":12345678901234567890,"b":9007199254740993,"c":1.5}`)
	for expr, want := range map[string]string{".a": "12345678901234567890", ".b": "9007199254740993", ".c": "1.5"} {
		got, err := QueryJQ(path, expr)
		if err != nil || len(got) != 1 {
			t.Fatalf("%s: %v, %v", expr, got, err)
		}
		data, err := json.Marshal(got[0])
		if err != nil || string(data) != want {
			t.Errorf("%s = %s, want %s (%v)", expr, data, want, err)
		}
	}
}

func TestQueryJQNonFiniteNumbers(t *testing.T) {
	got, err := QueryJQ(fixture("one.json"), "nan")
	if err != nil || !reflect.DeepEqual(got, []any{nil}) {
		t.Errorf("nan = %v, %v", got, err)
	}
	got, err = QueryJQ(fixture("one.json"), "[nan, infinite]")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := json.Marshal(got[0]); err != nil {
		t.Errorf("result does not marshal: %v", err)
	}
}

func TestQueryJQRuntimeError(t *testing.T) {
	path := writeJSON(t, `{"id":1}`)
	_, err := QueryJQ(path, ".id.x")
	if !errors.Is(err, ErrJQRuntime) {
		t.Errorf("runtime error = %v", err)
	}
}
