package schema

import (
	"errors"
	"fmt"
)

// Format is the file format of a document type.
type Format string

const (
	FormatXHTML    Format = "xhtml"
	FormatJSON     Format = "json"
	FormatJSONL    Format = "jsonl"
	FormatMarkdown Format = "markdown"
	FormatDiff     Format = "diff"
)

// ErrUnknownType means that no registered document type has the given key.
var ErrUnknownType = errors.New("unknown document type")

// Type describes one document type of the catalog in build-docs/document-types.md.
type Type struct {
	// Key is the doc-type value. A type with no doc-type uses the kebab-case form of its name.
	Key  string
	Name string
	// Format is the file format of the type.
	Format Format
	// Domain is the value of the domain tag. It is empty for the Work Tracking System types.
	Domain   string
	FileName string
	// Specification is the path of the specification, relative to build-docs/.
	Specification string
	// HasDocType is true when documents of this type carry a doc-type tag with Key as the value.
	// The Traceability Matrix is XHTML but has no doc-type yet, so a document cannot name it.
	HasDocType bool
}

// types lists the catalog in the order of document-types.md.
var types = []Type{
	{Key: "intent-spec", Name: "Intent Specification", Format: FormatXHTML, Domain: "work-items", FileName: "00_intent_spec.html", Specification: "docs/work-items/intent-specification.md", HasDocType: true},
	{Key: "solution-strategy", Name: "Solution Strategy", Format: FormatXHTML, Domain: "work-items", FileName: "01_solution_strategy.html", Specification: "docs/work-items/solution-strategy.md", HasDocType: true},
	{Key: "intent-decomposition", Name: "Intent Decomposition", Format: FormatXHTML, Domain: "work-items", FileName: "02_intent_decomposition.html", Specification: "docs/work-items/intent-decomposition.md", HasDocType: true},
	{Key: "intent-ledger", Name: "Intent Ledger", Format: FormatJSON, Domain: "work-items", FileName: "03_intent_ledger.json", Specification: "docs/work-items/intent-ledger.md", HasDocType: false},
	{Key: "intent-verification", Name: "Intent Verification", Format: FormatXHTML, Domain: "work-items", FileName: "03_intent_verification.html", Specification: "docs/work-items/intent-verification.md", HasDocType: true},
	{Key: "intent-summary", Name: "Intent Summary", Format: FormatXHTML, Domain: "work-items", FileName: "04_intent_summary.html", Specification: "docs/work-items/intent-summary.md", HasDocType: true},
	{Key: "intent-conversation-summary", Name: "Intent Conversation Summary", Format: FormatXHTML, Domain: "work-items", FileName: "05_intent_conversation_summary.html", Specification: "docs/work-items/intent-conversation-summary.md", HasDocType: true},
	{Key: "intent-conversation-metrics", Name: "Intent Conversation Metrics", Format: FormatJSON, Domain: "work-items", FileName: "06_intent_conversation_metrics.json", Specification: "docs/work-items/intent-conversation-metrics.md", HasDocType: false},
	{Key: "review-findings", Name: "Review Findings", Format: FormatXHTML, Domain: "work-items", FileName: "07_review_findings.html", Specification: "docs/work-items/review-findings.md", HasDocType: true},
	{Key: "sub-intent-spec", Name: "Sub-Intent Specification", Format: FormatXHTML, Domain: "work-items", FileName: "sub_intent_spec.html", Specification: "docs/work-items/sub-intent-specification.md", HasDocType: true},
	{Key: "sub-intent-verification", Name: "Sub-Intent Verification", Format: FormatXHTML, Domain: "work-items", FileName: "sub_intent_verification.html", Specification: "docs/work-items/sub-intent-verification.md", HasDocType: true},
	{Key: "sub-intent-summary", Name: "Sub-Intent Summary", Format: FormatXHTML, Domain: "work-items", FileName: "sub_intent_summary.html", Specification: "docs/work-items/sub-intent-summary.md", HasDocType: true},
	{Key: "intent-unit-spec", Name: "Intent Unit Specification", Format: FormatXHTML, Domain: "work-items", FileName: "intent_unit_spec.html", Specification: "docs/work-items/intent-unit-specification.md", HasDocType: true},
	{Key: "unit-verification", Name: "Unit Verification", Format: FormatXHTML, Domain: "work-items", FileName: "verification.html", Specification: "docs/work-items/unit-verification.md", HasDocType: true},
	{Key: "intent-diff", Name: "Intent Diff", Format: FormatDiff, Domain: "work-items", FileName: "intent.diff", Specification: "docs/work-items/intent-diff.md", HasDocType: false},
	{Key: "unit-summary", Name: "Unit Summary", Format: FormatXHTML, Domain: "work-items", FileName: "summary.html", Specification: "docs/work-items/unit-summary.md", HasDocType: true},
	{Key: "unit-conversation", Name: "Unit Conversation", Format: FormatJSONL, Domain: "work-items", FileName: "conversation.jsonl", Specification: "docs/work-items/unit-conversation.md", HasDocType: false},
	{Key: "unit-conversation-metrics", Name: "Unit Conversation Metrics", Format: FormatJSON, Domain: "work-items", FileName: "metrics.json", Specification: "docs/work-items/unit-conversation-metrics.md", HasDocType: false},
	{Key: "review-policy", Name: "Review Policy", Format: FormatXHTML, Domain: "work-items", FileName: "review_policy.html", Specification: "docs/work-items/review-policy.md", HasDocType: true},
	{Key: "lessons-log", Name: "Lessons Log", Format: FormatXHTML, Domain: "work-items", FileName: "lessons.html", Specification: "docs/work-items/lessons-log.md", HasDocType: true},
	{Key: "wiki-index", Name: "Wiki Index", Format: FormatJSON, Domain: "wiki", FileName: "index.json", Specification: "docs/wiki/README.md", HasDocType: false},
	{Key: "wiki-home", Name: "Wiki Home", Format: FormatXHTML, Domain: "wiki", FileName: "index.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-overview", Name: "Project Overview", Format: FormatXHTML, Domain: "wiki", FileName: "overview.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-architecture", Name: "Architecture", Format: FormatXHTML, Domain: "wiki", FileName: "architecture.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-setup-guide", Name: "Setup Guide", Format: FormatXHTML, Domain: "wiki", FileName: "setup-guide.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-coding-standards", Name: "Coding Standards", Format: FormatXHTML, Domain: "wiki", FileName: "coding-standards.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-risk-register", Name: "Risk Register", Format: FormatXHTML, Domain: "wiki", FileName: "risk-register.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-adr", Name: "Architecture Decision Record (ADR)", Format: FormatXHTML, Domain: "wiki", FileName: "decisions/ADR-{NNN}_{slug}.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "wiki-page", Name: "Wiki Page", Format: FormatXHTML, Domain: "wiki", FileName: "pages/{dir}/{slug}.html", Specification: "docs/wiki/README.md", HasDocType: true},
	{Key: "api-catalog", Name: "API Catalog", Format: FormatJSON, Domain: "open-api", FileName: "catalog.json", Specification: "docs/open-api/README.md", HasDocType: false},
	{Key: "openapi-catalog", Name: "API Catalog View", Format: FormatXHTML, Domain: "open-api", FileName: "catalog.html", Specification: "docs/open-api/README.md", HasDocType: true},
	{Key: "openapi-overview", Name: "API Overview", Format: FormatXHTML, Domain: "open-api", FileName: "{role}/{api-id}/v{major}/index.html", Specification: "docs/open-api/README.md", HasDocType: true},
	{Key: "openapi-operation", Name: "Operation Document", Format: FormatXHTML, Domain: "open-api", FileName: "{role}/{api-id}/v{major}/operations/{operation-slug}.html", Specification: "docs/open-api/README.md", HasDocType: true},
	{Key: "openapi-schema", Name: "Schema Document", Format: FormatXHTML, Domain: "open-api", FileName: "{role}/{api-id}/v{major}/schemas/{schema-name}.html", Specification: "docs/open-api/README.md", HasDocType: true},
	{Key: "prd", Name: "Product Requirements Document (PRD)", Format: FormatXHTML, Domain: "project-mgr", FileName: "prd.html", Specification: "project-mgr/README.md", HasDocType: true},
	{Key: "fsd", Name: "Functional Specification Document (FSD)", Format: FormatXHTML, Domain: "project-mgr", FileName: "fsd.html", Specification: "project-mgr/README.md", HasDocType: true},
	{Key: "initiative", Name: "Initiative", Format: FormatXHTML, Domain: "project-mgr", FileName: "initiatives/INIT-###_{slug}.html", Specification: "project-mgr/README.md", HasDocType: true},
	{Key: "epic", Name: "Epic", Format: FormatXHTML, Domain: "project-mgr", FileName: "epics/EPIC-###_{slug}.html", Specification: "project-mgr/README.md", HasDocType: true},
	{Key: "milestone", Name: "Milestone", Format: FormatXHTML, Domain: "project-mgr", FileName: "milestones/{version}.html", Specification: "project-mgr/README.md", HasDocType: true},
	{Key: "traceability-matrix", Name: "Traceability Matrix", Format: FormatXHTML, Domain: "project-mgr", FileName: "traceability.html", Specification: "project-mgr/README.md", HasDocType: false},
	{Key: "dependency-edges", Name: "Dependency Edges", Format: FormatJSONL, Domain: "project-mgr", FileName: "edges.jsonl", Specification: "project-mgr/README.md", HasDocType: false},
	{Key: "wts-work-item", Name: "Work Item File", Format: FormatMarkdown, Domain: "", FileName: "WORK-ITEM-###_{slug}.md", Specification: "project-mgr/wts/README.md", HasDocType: false},
	{Key: "wts-backlog-index", Name: "Backlog Index", Format: FormatJSONL, Domain: "", FileName: "backlog.jsonl", Specification: "project-mgr/wts/README.md", HasDocType: false},
	{Key: "wts-backlog-view", Name: "Backlog View", Format: FormatMarkdown, Domain: "", FileName: "backlog.md", Specification: "project-mgr/wts/README.md", HasDocType: false},
	{Key: "wts-backlog-template", Name: "Backlog Template", Format: FormatMarkdown, Domain: "", FileName: "backlog.template.md", Specification: "project-mgr/wts/README.md", HasDocType: false},
	{Key: "wts-work-item-template", Name: "Work Item Template", Format: FormatMarkdown, Domain: "", FileName: "template.md", Specification: "project-mgr/wts/README.md", HasDocType: false},
}

// Types returns a copy of the catalog, so a caller cannot change the registry.
func Types() []Type {
	return append([]Type(nil), types...)
}

// Lookup returns the type with the given key. It wraps ErrUnknownType when the key is not registered.
func Lookup(key string) (Type, error) {
	for _, t := range types {
		if t.Key == key {
			return t, nil
		}
	}
	return Type{}, fmt.Errorf("%w: %q", ErrUnknownType, key)
}
