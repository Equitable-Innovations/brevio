package cli

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// runDoc runs the CLI with the doc fixtures as the working directory.
func runDoc(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	dir, err := filepath.Abs(filepath.Join("..", "doc", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	code = Run(Env{Stdout: out, Stderr: errOut, WorkDir: dir}, args)
	return code, out.String(), errOut.String()
}

func errorObject(t *testing.T, stderr string) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(stderr), &decoded); err != nil {
		t.Fatalf("stderr %q is not JSON: %v", stderr, err)
	}
	return decoded
}

func TestDocValidateValid(t *testing.T) {
	code, out, _ := runDoc(t, "doc", "validate", "--file", "valid.html", "--format", "text")
	if code != ExitOK || out != "Valid: valid.html\n" {
		t.Errorf("text: code = %d, out = %q", code, out)
	}
	code, out, _ = runDoc(t, "doc", "validate", "--file", "valid.html", "--format", "json")
	if code != ExitOK || out != `{"file":"valid.html","valid":true}`+"\n" {
		t.Errorf("json: code = %d, out = %q", code, out)
	}
}

func TestDocValidateInvalid(t *testing.T) {
	code, out, errOut := runDoc(t, "doc", "validate", "--file", "bad-status.html", "--format", "text")
	if code != ExitInvalidDocument || out != "" {
		t.Errorf("code = %d, out = %q", code, out)
	}
	if !strings.HasPrefix(errOut, "bad-status.html is not valid:\n") || !strings.Contains(errOut, "status \"done\"") {
		t.Errorf("stderr = %q", errOut)
	}
	code, _, errOut = runDoc(t, "doc", "validate", "--file", "bad-status.html", "--format", "json")
	obj := errorObject(t, errOut)
	problems, _ := obj["problems"].([]any)
	if code != ExitInvalidDocument || obj["error"] != "invalid_document" || len(problems) != 1 {
		t.Errorf("code = %d, object = %v", code, obj)
	}
}

func TestDocValidateMalformed(t *testing.T) {
	code, _, _ := runDoc(t, "doc", "validate", "--file", "malformed.html")
	if code != ExitInvalidDocument {
		t.Errorf("code = %d", code)
	}
}

func TestDocUsageErrors(t *testing.T) {
	tests := [][]string{
		{"doc", "validate"},
		{"doc", "validate", "--file", "nope.html"},
		{"doc", "validate", "--file", "valid.html", "extra"},
		{"doc", "query", "--xpath", "//title"},
		{"doc", "query", "--file", "valid.html"},
		{"doc", "query", "--file", "valid.html", "--xpath", "//title", "--jq", "."},
		{"doc", "query", "--file", "valid.html", "--xpath", "//["},
		{"doc", "query", "--file", "one.json", "--jq", ".["},
		{"doc", "query", "--file", "nope.json", "--jq", "."},
		{"doc", "schema"},
		{"doc", "schema", "--type", "no-such-type"},
	}
	for _, args := range tests {
		code, _, errOut := runDoc(t, append(args, "--format", "json")...)
		if code != ExitUsage {
			t.Errorf("%v: code = %d, stderr = %s", args, code, errOut)
		}
	}
	_, _, errOut := runDoc(t, "doc", "schema", "--type", "no-such-type", "--format", "json")
	if errorObject(t, errOut)["error"] != "unknown_doc_type" {
		t.Errorf("stderr = %s", errOut)
	}
}

func TestDocQueryXPath(t *testing.T) {
	_, out, _ := runDoc(t, "doc", "query", "--file", "valid.html", "--format", "text",
		"--xpath", "/html/head/meta[@name='status']/@content")
	if out != "completed\n" {
		t.Errorf("text out = %q", out)
	}
	_, out, _ = runDoc(t, "doc", "query", "--file", "valid.html", "--format", "json",
		"--xpath", "/html/head/meta[@name='status']/@content")
	if out != `{"match":"completed"}`+"\n" {
		t.Errorf("json out = %q", out)
	}
	code, out, _ := runDoc(t, "doc", "query", "--file", "valid.html", "--xpath", "//nothing")
	if code != ExitOK || out != "" {
		t.Errorf("no match: code = %d, out = %q", code, out)
	}
}

func TestDocQueryXPathMalformed(t *testing.T) {
	code, _, _ := runDoc(t, "doc", "query", "--file", "malformed.html", "--xpath", "//title")
	if code != ExitInvalidDocument {
		t.Errorf("code = %d", code)
	}
}

func TestDocQueryJQ(t *testing.T) {
	_, out, _ := runDoc(t, "doc", "query", "--file", "lines.jsonl", "--jq", ".id", "--format", "text")
	if out != "A\nB\n" {
		t.Errorf("text out = %q", out)
	}
	_, out, _ = runDoc(t, "doc", "query", "--file", "one.json", "--jq", ".list", "--format", "text")
	if out != "[1,2]\n" {
		t.Errorf("compact out = %q", out)
	}
	_, out, _ = runDoc(t, "doc", "query", "--file", "lines.jsonl", "--jq", ".n", "--format", "json")
	if out != `{"match":1}`+"\n"+`{"match":2}`+"\n" {
		t.Errorf("json out = %q", out)
	}
}

func TestDocQueryJQErrors(t *testing.T) {
	code, _, _ := runDoc(t, "doc", "query", "--file", "bad.json", "--jq", ".")
	if code != ExitInvalidDocument {
		t.Errorf("bad json code = %d", code)
	}
	code, _, _ = runDoc(t, "doc", "query", "--file", "one.json", "--jq", `error("boom")`)
	if code != ExitUsage {
		t.Errorf("runtime error code = %d", code)
	}
}

func TestDocSchemaJSON(t *testing.T) {
	code, out, _ := runDoc(t, "doc", "schema", "--type", "intent-spec", "--format", "json")
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	var got struct {
		Type         string `json:"type"`
		Format       string `json:"format"`
		Domain       string `json:"domain"`
		RequiredMeta []struct {
			Name   string   `json:"name"`
			Rule   string   `json:"rule"`
			Values []string `json:"values"`
		} `json:"requiredMeta"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	if got.Type != "intent-spec" || got.Format != "xhtml" || got.Domain != "work-items" || len(got.RequiredMeta) != 7 {
		t.Errorf("got %+v", got)
	}
	if got.RequiredMeta[0].Name != "doc-id" || !strings.Contains(out, `"doc-id"`) {
		t.Errorf("first tag = %+v", got.RequiredMeta[0])
	}
}

func TestDocSchemaNonXHTMLHasNoRequiredMeta(t *testing.T) {
	_, out, _ := runDoc(t, "doc", "schema", "--type", "intent-ledger", "--format", "json")
	if strings.Contains(out, "requiredMeta") {
		t.Errorf("out = %s", out)
	}
}

func TestDocSchemaText(t *testing.T) {
	_, out, _ := runDoc(t, "doc", "schema", "--type", "intent-spec", "--format", "text")
	for _, want := range []string{"type: intent-spec\n", "format: xhtml\n", "meta doc-id:", "meta updated-at:"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
}

func TestDocQueryQuietStillPrintsMatches(t *testing.T) {
	code, out, _ := runDoc(t, "doc", "query", "--quiet", "--file", "lines.jsonl", "--jq", ".id", "--format", "text")
	if code != 0 || out != "A\nB\n" {
		t.Errorf("quiet jq: code %d, out %q", code, out)
	}
	code, out, _ = runDoc(t, "doc", "query", "--quiet", "--file", "valid.html", "--xpath", "//title", "--format", "text")
	if code != 0 || out == "" {
		t.Errorf("quiet xpath: code %d, out %q", code, out)
	}
	_, out, _ = runDoc(t, "doc", "validate", "--quiet", "--file", "valid.html")
	if out != "" {
		t.Errorf("quiet validate printed %q", out)
	}
}

func TestDocQueryJQRuntimeErrorIsUsage(t *testing.T) {
	code, _, stderr := runDoc(t, "doc", "query", "--file", "lines.jsonl", "--jq", ".id.x")
	if code != ExitUsage {
		t.Errorf("code = %d", code)
	}
	if obj := errorObject(t, stderr); obj["error"] == unexpectedErrorName {
		t.Errorf("error = %v", obj["error"])
	}
}

func TestDocQueryJQNaNPrintsNull(t *testing.T) {
	code, out, _ := runDoc(t, "doc", "query", "--file", "one.json", "--jq", "nan", "--format", "text")
	if code != 0 || out != "null\n" {
		t.Errorf("code %d, out %q", code, out)
	}
}
