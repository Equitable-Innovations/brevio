// Package wts is the Work Tracking System: the records of backlog.jsonl, the backlog.md view,
// the work item files, the lifecycle and the drift checks. It has no cobra dependency, so the
// CLI and the future MCP server can call the same code.
package wts

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Dash is the value of an empty optional field. The bootstrap backlog uses the same character.
const Dash = "—"

const (
	idPrefix     = "WORK-ITEM-"
	idMinDigits  = 3
	dateLayout   = "2006-01-02"
	priorityName = "priority"
)

// Status is one state of the work item lifecycle.
type Status string

// The eight lifecycle states.
const (
	StatusBacklog    Status = "BACKLOG"
	StatusPlanned    Status = "PLANNED"
	StatusReady      Status = "READY"
	StatusInProgress Status = "IN_PROGRESS"
	StatusInReview   Status = "IN_REVIEW"
	StatusDone       Status = "DONE"
	StatusBlocked    Status = "BLOCKED"
	StatusCancelled  Status = "CANCELLED"
)

// Priority is a priority code, P0 to P3.
type Priority string

// The four priority codes.
const (
	PriorityP0 Priority = "P0"
	PriorityP1 Priority = "P1"
	PriorityP2 Priority = "P2"
	PriorityP3 Priority = "P3"
)

// Domain is the component that a work item belongs to.
type Domain string

// The seven domains.
const (
	DomainCLI       Domain = "CLI"
	DomainMCP       Domain = "MCP"
	DomainStaticUI  Domain = "Static UI"
	DomainWorkItems Domain = "Work Items"
	DomainWiki      Domain = "Wiki"
	DomainOpenAPI   Domain = "OpenAPI"
	DomainCore      Domain = "Core"
)

// Tier is the autonomy tier of a work item.
type Tier string

// The four autonomy tiers.
const (
	TierObserve          Tier = "observe"
	TierPropose          Tier = "propose"
	TierChangeWithReview Tier = "change-with-review"
	TierScopedAutomation Tier = "scoped-automation"
)

var (
	statuses = []Status{StatusBacklog, StatusPlanned, StatusReady, StatusInProgress, StatusInReview,
		StatusDone, StatusBlocked, StatusCancelled}
	priorities = []Priority{PriorityP0, PriorityP1, PriorityP2, PriorityP3}
	domains    = []Domain{DomainCLI, DomainMCP, DomainStaticUI, DomainWorkItems, DomainWiki, DomainOpenAPI, DomainCore}
	tiers      = []Tier{TierObserve, TierPropose, TierChangeWithReview, TierScopedAutomation}

	// priorityLabels is the long form that a work item file shows in its Priority row.
	priorityLabels = map[Priority]string{
		PriorityP0: "P0 - Blocker", PriorityP1: "P1 - High", PriorityP2: "P2 - Medium", PriorityP3: "P3 - Low",
	}

	idPattern   = regexp.MustCompile(`^(?i:` + idPrefix + `)?(\d+)$`)
	recordID    = regexp.MustCompile(`^` + idPrefix + `\d{3,}$`)
	slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	nonSlug     = regexp.MustCompile(`[^a-z0-9]+`)
)

// Record is one line of backlog.jsonl. The field order is the key order of the JSON line.
type Record struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Slug       string   `json:"slug"`
	Status     Status   `json:"status"`
	Priority   Priority `json:"priority"`
	Domain     Domain   `json:"domain"`
	Tier       Tier     `json:"tier"`
	Assignee   string   `json:"assignee"`
	Milestone  string   `json:"milestone"`
	Epic       string   `json:"epic"`
	Implements []string `json:"implements"`
	Created    string   `json:"created"`
	Active     string   `json:"active"`
	Updated    string   `json:"updated"`
	Completed  string   `json:"completed"`
}

// IsTerminal reports whether the status ends the lifecycle.
func (s Status) IsTerminal() bool { return s == StatusDone || s == StatusCancelled }

// Label returns the long form of the priority, for example "P1 - High".
func (p Priority) Label() string { return priorityLabels[p] }

// ParseStatus accepts only the exact upper-case status names.
func ParseStatus(raw string) (Status, error) {
	return parseEnum("status", raw, statuses)
}

// ParseDomain accepts only the exact domain names.
func ParseDomain(raw string) (Domain, error) {
	return parseEnum("domain", raw, domains)
}

// ParseTier accepts only the exact tier names.
func ParseTier(raw string) (Tier, error) {
	return parseEnum("tier", raw, tiers)
}

// ParsePriority accepts "P1" or "P1 - High" in any case. Only the leading code counts, as in the
// bootstrap script.
func ParsePriority(raw string) (Priority, error) {
	head := strings.FieldsFunc(raw, func(r rune) bool { return r == ' ' || r == '\t' || r == '-' })
	if len(head) == 0 {
		return "", enumError(priorityName, raw, priorities)
	}
	return parseEnum(priorityName, strings.ToUpper(head[0]), priorities)
}

// parseEnum is the one lookup that all enum parsers share.
func parseEnum[T ~string](name, raw string, allowed []T) (T, error) {
	for _, a := range allowed {
		if string(a) == raw {
			return a, nil
		}
	}
	return "", enumError(name, raw, allowed)
}

func enumError[T ~string](name, raw string, allowed []T) error {
	names := make([]string, len(allowed))
	for i, a := range allowed {
		names[i] = string(a)
	}
	return fmt.Errorf("%s %q must be one of: %s", name, raw, strings.Join(names, ", "))
}

// ParseID accepts "1", "001" or "WORK-ITEM-001" and returns the number.
func ParseID(raw string) (int, error) {
	m := idPattern.FindStringSubmatch(strings.TrimSpace(raw))
	if m == nil {
		return 0, fmt.Errorf("invalid id %q (use WORK-ITEM-### or a number)", raw)
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, fmt.Errorf("invalid id %q: number is too large", raw)
	}
	return n, nil
}

// FormatID builds the canonical ID, padded to three digits.
func FormatID(n int) string {
	return fmt.Sprintf("%s%0*d", idPrefix, idMinDigits, n)
}

// idNumber returns the number of a record ID that already passed validation. It is used for
// sorting, so an ID that cannot parse sorts first.
func idNumber(id string) int {
	n, err := ParseID(id)
	if err != nil {
		return 0
	}
	return n
}

// Slugify lower-cases the text and turns each run of other characters into one dash. The result
// can be empty. The caller decides whether that is an error.
func Slugify(text string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(text), "-"), "-")
}

// Validate checks every field against the rules of the WTS specification. It names the field in
// the error, so a person can fix the value.
func (r Record) Validate() error {
	checks := []func() error{
		func() error {
			if !recordID.MatchString(r.ID) {
				return fmt.Errorf("id %q must be %s and three or more digits", r.ID, idPrefix)
			}
			return nil
		},
		func() error { return checkLine("title", r.Title) },
		func() error {
			if !slugPattern.MatchString(r.Slug) {
				return fmt.Errorf("slug %q must use only a-z, 0-9 and single dashes", r.Slug)
			}
			return nil
		},
		func() error { _, err := parseEnum("status", string(r.Status), statuses); return err },
		func() error { _, err := parseEnum(priorityName, string(r.Priority), priorities); return err },
		func() error { _, err := parseEnum("domain", string(r.Domain), domains); return err },
		func() error { _, err := parseEnum("tier", string(r.Tier), tiers); return err },
		func() error { return checkCell("assignee", r.Assignee) },
		func() error { return checkCell("milestone", r.Milestone) },
		func() error { return checkCell("epic", r.Epic) },
		r.checkImplements,
		func() error { return checkDate("created", r.Created) },
		func() error { return checkDate("active", r.Active) },
		func() error { return checkDate("updated", r.Updated) },
		func() error { return checkDate("completed", r.Completed) },
	}
	for _, check := range checks {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func (r Record) checkImplements() error {
	for _, item := range r.Implements {
		if err := checkCell("implements", item); err != nil {
			return err
		}
	}
	return nil
}

// checkLine rejects an empty value and a line break.
func checkLine(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	if strings.ContainsAny(value, "\r\n") {
		return fmt.Errorf("%s must not contain a line break", name)
	}
	return nil
}

// checkCell also rejects "|", because the value goes into a Markdown table cell.
func checkCell(name, value string) error {
	if err := checkLine(name, value); err != nil {
		return err
	}
	if strings.Contains(value, "|") {
		return fmt.Errorf("%s must not contain \"|\"", name)
	}
	return nil
}

func checkDate(name, value string) error {
	if value == Dash {
		return nil
	}
	if _, err := time.Parse(dateLayout, value); err != nil {
		return fmt.Errorf("%s %q must be YYYY-MM-DD or %s", name, value, Dash)
	}
	return nil
}
