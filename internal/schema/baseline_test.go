package schema

import (
	"strings"
	"testing"
)

func validValues() map[string][]string {
	return map[string][]string{
		"doc-id":         {"WI-1:00:SPEC"},
		"doc-type":       {"intent-spec"},
		"schema-version": {"1.0.0"},
		"domain":         {"work-items"},
		"status":         {"completed"},
		"created-at":     {"2026-09-05T18:00:00Z"},
		"updated-at":     {"2026-09-05T18:30:00Z"},
	}
}

func check(m map[string][]string) []Problem {
	return CheckBaseline(func(name string) []string { return m[name] })
}

func wantProblem(t *testing.T, m map[string][]string, sub string) {
	t.Helper()
	for _, p := range check(m) {
		if strings.Contains(string(p), sub) {
			return
		}
	}
	t.Errorf("want a problem containing %q, got %v", sub, check(m))
}

func TestBaselineTagsOrder(t *testing.T) {
	want := []string{"doc-id", "doc-type", "schema-version", "domain", "status", "created-at", "updated-at"}
	got := BaselineTags()
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("tag %d: want %s, got %s", i, want[i], got[i])
		}
	}
}

func TestCheckBaselineValid(t *testing.T) {
	if p := check(validValues()); len(p) != 0 {
		t.Fatalf("want no problems, got %v", p)
	}
}

func TestCheckBaselineMissing(t *testing.T) {
	m := validValues()
	delete(m, "doc-id")
	wantProblem(t, m, `missing <meta name="doc-id">`)
}

func TestCheckBaselineEmpty(t *testing.T) {
	m := validValues()
	m["doc-id"] = []string{"  "}
	wantProblem(t, m, `empty <meta name="doc-id">`)
}

func TestCheckBaselineDuplicate(t *testing.T) {
	m := validValues()
	m["status"] = []string{"pending", "completed"}
	wantProblem(t, m, `duplicate <meta name="status">`)
}

func TestCheckBaselineUnknownDocType(t *testing.T) {
	m := validValues()
	m["doc-type"] = []string{"foo"}
	wantProblem(t, m, `unknown doc-type "foo"`)
}

func TestCheckBaselineNonXHTMLDocType(t *testing.T) {
	m := validValues()
	m["doc-type"] = []string{"intent-ledger"}
	wantProblem(t, m, `unknown doc-type "intent-ledger"`)
}

func TestCheckBaselineTraceabilityNotRegistered(t *testing.T) {
	m := validValues()
	m["doc-type"] = []string{"traceability-matrix"}
	wantProblem(t, m, `unknown doc-type "traceability-matrix"`)
}

func TestCheckBaselineBadDomain(t *testing.T) {
	m := validValues()
	m["domain"] = []string{"nowhere"}
	wantProblem(t, m, `domain "nowhere" is not one of`)
}

func TestCheckBaselineDomainMismatch(t *testing.T) {
	m := validValues()
	m["domain"] = []string{"wiki"}
	wantProblem(t, m, `domain "wiki" does not match doc-type "intent-spec" (work-items)`)
}

func TestCheckBaselineBadStatus(t *testing.T) {
	m := validValues()
	m["status"] = []string{"done"}
	wantProblem(t, m, `status "done" is not one of pending, in-progress, completed, failed, blocked`)
}

func TestCheckBaselineBadSemver(t *testing.T) {
	for _, v := range []string{"1.0", "01.0.0", "v1.0.0"} {
		m := validValues()
		m["schema-version"] = []string{v}
		wantProblem(t, m, `schema-version "`+v+`" is not SemVer`)
	}
	m := validValues()
	m["schema-version"] = []string{"1.2.3-rc.1+build.5"}
	if p := check(m); len(p) != 0 {
		t.Errorf("prerelease semver should pass: %v", p)
	}
}

func TestCheckBaselineBadTimestamps(t *testing.T) {
	m := validValues()
	m["created-at"] = []string{"2026-09-05"}
	m["updated-at"] = []string{"yesterday"}
	wantProblem(t, m, `created-at "2026-09-05" is not an ISO-8601 timestamp`)
	wantProblem(t, m, `updated-at "yesterday" is not an ISO-8601 timestamp`)
}

func TestCheckBaselineReportsAll(t *testing.T) {
	m := validValues()
	m["status"] = []string{"done"}
	m["schema-version"] = []string{"1.0"}
	if n := len(check(m)); n != 2 {
		t.Errorf("want 2 problems, got %d", n)
	}
}

func TestBaselineRules(t *testing.T) {
	typed, err := Lookup("intent-spec")
	if err != nil {
		t.Fatal(err)
	}
	rules := BaselineRules(typed)
	if len(rules) != len(BaselineTags()) {
		t.Fatalf("got %d rules", len(rules))
	}
	for i, name := range BaselineTags() {
		if rules[i].Name != name {
			t.Errorf("rule %d = %q, want %q", i, rules[i].Name, name)
		}
	}
	byName := map[string]Rule{}
	for _, r := range rules {
		byName[r.Name] = r
	}
	if r := byName["doc-type"]; r.Kind != "enum" || len(r.Values) != 1 || r.Values[0] != "intent-spec" {
		t.Errorf("doc-type = %+v", r)
	}
	if r := byName["domain"]; r.Kind != "enum" || len(r.Values) != 1 || r.Values[0] != "work-items" {
		t.Errorf("domain = %+v", r)
	}
	if r := byName["schema-version"]; r.Kind != "semver" {
		t.Errorf("schema-version = %+v", r)
	}
}

func TestBaselineRulesWithoutDocType(t *testing.T) {
	var untyped Type
	for _, ty := range Types() {
		if ty.Format == FormatXHTML && !ty.HasDocType {
			untyped = ty
		}
	}
	if untyped.Key == "" {
		t.Skip("no XHTML type without doc-type")
	}
	for _, r := range BaselineRules(untyped) {
		if r.Name == "doc-type" && r.Kind != "unregistered" {
			t.Errorf("doc-type = %+v", r)
		}
	}
}
