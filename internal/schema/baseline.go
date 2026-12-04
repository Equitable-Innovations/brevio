package schema

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Problem is one broken baseline rule, written as a sentence for the reader.
type Problem string

const (
	tagDocID         = "doc-id"
	tagDocType       = "doc-type"
	tagSchemaVersion = "schema-version"
	tagDomain        = "domain"
	tagStatus        = "status"
	tagCreatedAt     = "created-at"
	tagUpdatedAt     = "updated-at"
)

// baselineTags lists the seven universal baseline tags in the order of docs/README.md.
var baselineTags = []string{
	tagDocID, tagDocType, tagSchemaVersion, tagDomain, tagStatus, tagCreatedAt, tagUpdatedAt,
}

var (
	domains  = []string{"work-items", "wiki", "open-api", "project-mgr"}
	statuses = []string{"pending", "in-progress", "completed", "failed", "blocked"}
)

// semverPattern is the official SemVer 2.0.0 regular expression.
var semverPattern = regexp.MustCompile(
	`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)` +
		`(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?` +
		`(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

// BaselineTags returns the seven baseline tag names.
func BaselineTags() []string {
	return append([]string(nil), baselineTags...)
}

// Domains returns the allowed values of the domain tag.
func Domains() []string {
	return append([]string(nil), domains...)
}

// Statuses returns the allowed values of the status tag.
func Statuses() []string {
	return append([]string(nil), statuses...)
}

// Rule describes the rule that CheckBaseline applies to one baseline tag.
type Rule struct {
	Name string
	// Kind is one of the rule kinds: non-empty, unregistered, semver, enum, iso-8601.
	Kind string
	// Values lists the allowed values of an enum rule.
	Values []string
}

// BaselineRules lists the rule of each baseline tag for an XHTML type, in the order of BaselineTags. It sits beside
// CheckBaseline so that the two change together.
func BaselineRules(t Type) []Rule {
	docType := Rule{Name: tagDocType, Kind: "unregistered"}
	if t.HasDocType {
		docType = Rule{Name: tagDocType, Kind: "enum", Values: []string{t.Key}}
	}
	return []Rule{
		{Name: tagDocID, Kind: "non-empty"},
		docType,
		{Name: tagSchemaVersion, Kind: "semver"},
		{Name: tagDomain, Kind: "enum", Values: []string{t.Domain}},
		{Name: tagStatus, Kind: "enum", Values: Statuses()},
		{Name: tagCreatedAt, Kind: "iso-8601"},
		{Name: tagUpdatedAt, Kind: "iso-8601"},
	}
}

// CheckBaseline applies the baseline rules and returns every broken rule. The values function returns the content of
// each meta tag with the given name. It is a function, so this package does not depend on a document parser.
func CheckBaseline(values func(name string) []string) []Problem {
	var problems []Problem
	present := map[string]string{}
	for _, name := range baselineTags {
		vals := values(name)
		switch {
		case len(vals) == 0:
			problems = append(problems, Problem(fmt.Sprintf(`missing <meta name="%s">`, name)))
		case len(vals) > 1:
			problems = append(problems, Problem(fmt.Sprintf(`duplicate <meta name="%s">`, name)))
		case strings.TrimSpace(vals[0]) == "":
			problems = append(problems, Problem(fmt.Sprintf(`empty <meta name="%s">`, name)))
		default:
			present[name] = strings.TrimSpace(vals[0])
		}
	}
	problems = append(problems, checkTypeAndDomain(present)...)
	if v, ok := present[tagStatus]; ok && !contains(statuses, v) {
		problems = append(problems, Problem(fmt.Sprintf(`status %q is not one of %s`, v, strings.Join(statuses, ", "))))
	}
	if v, ok := present[tagSchemaVersion]; ok && !semverPattern.MatchString(v) {
		problems = append(problems, Problem(fmt.Sprintf(`schema-version %q is not SemVer`, v)))
	}
	for _, name := range []string{tagCreatedAt, tagUpdatedAt} {
		v, ok := present[name]
		if !ok {
			continue
		}
		if _, err := time.Parse(time.RFC3339, v); err != nil {
			problems = append(problems, Problem(fmt.Sprintf(`%s %q is not an ISO-8601 timestamp`, name, v)))
		}
	}
	return problems
}

// checkTypeAndDomain checks doc-type against the registry and domain against the enum and the type.
func checkTypeAndDomain(present map[string]string) []Problem {
	var problems []Problem
	docType, hasType := present[tagDocType]
	domain, hasDomain := present[tagDomain]
	var registered Type
	typeOK := false
	if hasType {
		t, err := Lookup(docType)
		typeOK = err == nil && t.Format == FormatXHTML && t.HasDocType
		if typeOK {
			registered = t
		} else {
			problems = append(problems, Problem(fmt.Sprintf(`unknown doc-type %q`, docType)))
		}
	}
	if !hasDomain {
		return problems
	}
	if !contains(domains, domain) {
		return append(problems, Problem(fmt.Sprintf(`domain %q is not one of %s`, domain, strings.Join(domains, ", "))))
	}
	if typeOK && domain != registered.Domain {
		problems = append(problems, Problem(fmt.Sprintf(`domain %q does not match doc-type %q (%s)`, domain, docType, registered.Domain)))
	}
	return problems
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}
