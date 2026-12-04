package cli

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestPrinterErrorJSONCarriesFields(t *testing.T) {
	p, _, errOut := newTestPrinter(FormatJSON, false)
	p.Error(&ExitError{
		Code:   ExitInvalidDocument,
		Name:   "invalid_document",
		Err:    errors.New("bad"),
		Fields: map[string]any{"problems": []string{"a", "b"}, "error": "ignored", "message": "ignored"},
	})
	var got map[string]any
	if err := json.Unmarshal(errOut.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	problems, ok := got["problems"].([]any)
	if !ok || len(problems) != 2 || problems[0] != "a" {
		t.Errorf("problems = %v", got["problems"])
	}
	if got["error"] != "invalid_document" || got["message"] != "bad" {
		t.Errorf("error and message must not be overridden: %v", got)
	}
}

func TestPrinterErrorTextIgnoresFields(t *testing.T) {
	p, _, errOut := newTestPrinter(FormatText, false)
	p.Error(&ExitError{Name: "x", Err: errors.New("bad"), Fields: map[string]any{"problems": 1}})
	if errOut.String() != "bad\n" {
		t.Errorf("got %q", errOut.String())
	}
}
