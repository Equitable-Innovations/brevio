package wts

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const (
	markerMetrics = "{{METRICS_ROW}}"
	markerActive  = "{{ACTIVE_ROWS}}"
	markerArchive = "{{ARCHIVE_ROWS}}"

	// The empty-table rows keep the column count of their tables, so the Markdown stays valid.
	activeColumns  = 8
	archiveColumns = 5
)

// RenderView builds backlog.md from the template and the records. It replaces the three markers
// and keeps every other byte. It is a pure function, so generate, the writers and the drift
// check all give the same bytes.
func RenderView(template []byte, records []Record) []byte {
	// One replacer pass keeps a marker-like text in a title from being replaced a second time.
	replacer := strings.NewReplacer(
		markerMetrics, metricsRow(records),
		markerActive, activeRows(records),
		markerArchive, archiveRows(records),
	)
	return []byte(replacer.Replace(string(template)))
}

// metricsRow counts each status that the template has a column for. CANCELLED has no column,
// so it counts only in the total.
func metricsRow(records []Record) string {
	count := func(s Status) int {
		return len(selectRecords(records, func(r Record) bool { return r.Status == s }))
	}
	return fmt.Sprintf("| %d | %d | %d | %d | %d | %d | %d | %d |", len(records),
		count(StatusBacklog), count(StatusPlanned), count(StatusReady), count(StatusInProgress),
		count(StatusInReview), count(StatusDone), count(StatusBlocked))
}

// activeRows lists records that are not finished. Dated rows come first, by active date. Rows
// without an active date follow, by created date. The ID number breaks every tie.
func activeRows(records []Record) string {
	rows := selectRecords(records, func(r Record) bool { return !r.Status.IsTerminal() })
	slices.SortFunc(rows, func(a, b Record) int {
		aDated, bDated := a.Active != Dash, b.Active != Dash
		switch {
		case aDated && !bDated:
			return -1
		case !aDated && bDated:
			return 1
		case aDated:
			return cmp.Or(cmp.Compare(a.Active, b.Active), byID(a, b))
		default:
			return cmp.Or(cmp.Compare(a.Created, b.Created), byID(a, b))
		}
	})
	if len(rows) == 0 {
		return emptyRow("No active work items registered", activeColumns)
	}
	return joinRows(rows, func(r Record) string {
		return fmt.Sprintf("| %s | %s | `%s` | `%s` | `%s` | `%s` | %s | `%s` | %s | %s |", idLink(r),
			cell(r.Title), r.Status, r.Priority, r.Domain, r.Tier, cell(r.Assignee), r.Milestone, r.Active, r.Updated)
	})
}

// archiveRows lists finished records by completed date, then ID number.
func archiveRows(records []Record) string {
	rows := selectRecords(records, func(r Record) bool { return r.Status.IsTerminal() })
	slices.SortFunc(rows, func(a, b Record) int {
		return cmp.Or(cmp.Compare(a.Completed, b.Completed), byID(a, b))
	})
	if len(rows) == 0 {
		return emptyRow("No completed work items registered", archiveColumns)
	}
	return joinRows(rows, func(r Record) string {
		return fmt.Sprintf("| %s | %s | `%s` | `%s` | `%s` | %s | `%s` |", idLink(r),
			cell(r.Title), r.Domain, r.Tier, r.Status, r.Completed, r.Milestone)
	})
}

// selectRecords returns a new slice, so sorting never changes the caller's records.
func selectRecords(records []Record, keep func(Record) bool) []Record {
	var out []Record
	for _, r := range records {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out
}

func joinRows(rows []Record, format func(Record) string) string {
	lines := make([]string, len(rows))
	for i, r := range rows {
		lines[i] = format(r)
	}
	return strings.Join(lines, "\n")
}

func emptyRow(message string, dashes int) string {
	cells := make([]string, dashes)
	for i := range cells {
		cells[i] = Dash
	}
	return fmt.Sprintf("| *None yet* | *%s* | %s |", message, strings.Join(cells, " | "))
}

func byID(a, b Record) int { return idNumber(a.ID) - idNumber(b.ID) }

func idLink(r Record) string { return fmt.Sprintf("[`%s`](%s_%s.md)", r.ID, r.ID, r.Slug) }

// cell escapes "|" so that a title or an assignee cannot break the table.
func cell(text string) string { return strings.ReplaceAll(text, "|", `\|`) }
