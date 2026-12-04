package xhtml

import (
	"errors"
	"reflect"
	"testing"
)

func TestQuery(t *testing.T) {
	d := mustParse(t, validPage)
	tests := []struct {
		name string
		expr string
		want []string
	}{
		{"attribute", "/html/head/meta[@name='status']/@content", []string{"completed"}},
		{"unprefixed names match the namespace", "/html/head/title", []string{"<title>Doc &amp; Title</title>"}},
		{"text node", "/html/head/title/text()", []string{"Doc & Title"}},
		{"count", "count(//meta)", []string{"3"}},
		{"string function", "string(//title)", []string{"Doc & Title"}},
		{"boolean", "boolean(//main)", []string{"true"}},
		{"no match", "//nothing", nil},
		{"several nodes", "//meta/@name", []string{"doc-id", "status"}},
		{"element", "//br", []string{"<br />"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := d.Query(tc.expr)
			if err != nil {
				t.Fatalf("Query() error = %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Query(%q) = %q, want %q", tc.expr, got, tc.want)
			}
		})
	}
}

func TestQueryBadExpression(t *testing.T) {
	d := mustParse(t, validPage)
	if _, err := d.Query("//meta["); !errors.Is(err, ErrBadXPath) {
		t.Fatalf("error = %v, want ErrBadXPath", err)
	}
}
