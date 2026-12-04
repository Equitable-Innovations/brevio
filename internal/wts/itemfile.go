package wts

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The labels of the metadata rows that the service writes. They match the template.
const (
	rowID         = "Work Item ID"
	rowStatus     = "Status"
	rowPriority   = "Priority"
	rowDomain     = "Domain / Component"
	rowTier       = "Autonomy Tier"
	rowAssignee   = "Assignee"
	rowMilestone  = "Target Milestone"
	rowEpic       = "Epic"
	rowImplements = "Implements"
	rowCreated    = "Created Date"
	rowActive     = "Active Date"
	rowUpdated    = "Last Updated"

	titlePrefix  = "# "
	titleMissing = "title line"
	cellEnd      = " |"
)

// MissingRowError means that a work item file has no metadata row (or no title line) that the
// service must change. The CLI maps it to the invalid_document error.
type MissingRowError struct {
	Row string
}

func (e *MissingRowError) Error() string {
	return fmt.Sprintf("work item file has no %q row", e.Row)
}

// FileName is the name of the work item file of the record, for example WORK-ITEM-001_demo.md.
func (r Record) FileName() string { return r.ID + "_" + r.Slug + ".md" }

// renderItem builds a new work item file from the template. It uses the same setRows call as
// edit, so add and edit cannot disagree about the row formats (guideline 5).
func renderItem(template []byte, r Record) (string, error) {
	text, err := setTitle(string(template), r)
	if err != nil {
		return "", err
	}
	return setRows(text, rowValues(r))
}

// rowValues gives the text of every metadata row that a record controls.
func rowValues(r Record) map[string]string {
	return map[string]string{
		rowID:         code(r.ID),
		rowStatus:     code(string(r.Status)),
		rowPriority:   code(r.Priority.Label()),
		rowDomain:     code(string(r.Domain)),
		rowTier:       code(string(r.Tier)),
		rowAssignee:   r.Assignee,
		rowMilestone:  codeOrDash(r.Milestone),
		rowEpic:       codeOrDash(r.Epic),
		rowImplements: implementsCell(r.Implements),
		rowCreated:    r.Created,
		rowActive:     r.Active,
		rowUpdated:    r.Updated,
	}
}

// changedRows returns only the rows whose text differs between two records. Edit uses it so
// that a row that does not change may be missing from an old file.
func changedRows(old, next Record) map[string]string {
	before := rowValues(old)
	changed := map[string]string{}
	for label, value := range rowValues(next) {
		if before[label] != value {
			changed[label] = value
		}
	}
	return changed
}

func code(value string) string { return "`" + value + "`" }

func codeOrDash(value string) string {
	if value == Dash {
		return Dash
	}
	return code(value)
}

func implementsCell(items []string) string {
	if len(items) == 0 {
		return Dash
	}
	coded := make([]string, len(items))
	for i, item := range items {
		coded[i] = code(item)
	}
	return strings.Join(coded, ", ")
}

// setTitle replaces the first line that starts with "# " by "# <ID>: <title>".
func setTitle(text string, r Record) (string, error) {
	lines := strings.Split(text, "\n")
	i := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, titlePrefix) })
	if i < 0 {
		return "", &MissingRowError{Row: titleMissing}
	}
	// Keep the carriage return of a CRLF file so that the line endings stay the same.
	cr := ""
	if strings.HasSuffix(lines[i], "\r") {
		cr = "\r"
	}
	lines[i] = titlePrefix + r.ID + ": " + r.Title + cr
	return strings.Join(lines, "\n"), nil
}

// rowPrefix is the start of a metadata row line.
func rowPrefix(label string) string { return "| **" + label + "** | " }

// splitRow splits a row line into its value cell and the text after the cell.
func splitRow(line, label string) (value, rest string, ok bool) {
	if !strings.HasPrefix(line, rowPrefix(label)) {
		return "", "", false
	}
	body := strings.TrimPrefix(line, rowPrefix(label))
	end := strings.Index(body, cellEnd)
	if end < 0 {
		return "", "", false
	}
	return body[:end], body[end:], true
}

// setRows replaces the value cell of each named row. Text after the cell, such as the options
// comment of the template, stays. The labels run in sorted order, so the error for several
// missing rows is stable.
func setRows(text string, values map[string]string) (string, error) {
	lines := strings.Split(text, "\n")
	for _, label := range slices.Sorted(maps.Keys(values)) {
		done := false
		for i, line := range lines {
			if _, rest, ok := splitRow(line, label); ok {
				lines[i] = rowPrefix(label) + values[label] + rest
				done = true
				break
			}
		}
		if !done {
			return "", &MissingRowError{Row: label}
		}
	}
	return strings.Join(lines, "\n"), nil
}

// readRow returns the value cell of a metadata row, as written in the file.
func readRow(text, label string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		if value, _, ok := splitRow(line, label); ok {
			return value, true
		}
	}
	return "", false
}

// The sections and ID prefixes that the gates read.
const (
	invariantSection = "## 3."
	evidenceSection  = "## 5."
	sectionHeading   = "## "
	invariantPrefix  = "INV-"
	evidencePrefix   = "EV-"

	// Column positions of the command cells in the two tables.
	invariantCommandCol     = 3
	invariantEnforcementCol = 4
	evidenceCommandCol      = 2

	backslash = '\\'
)

// Invariant is one row of the System Invariants table.
type Invariant struct {
	ID, Command, Enforcement string
}

// Evidence is one row of the Evidence Requirements table.
type Evidence struct {
	ID, Command string
}

// parseInvariants reads the rows of the System Invariants table.
func parseInvariants(text string) []Invariant {
	var rows []Invariant
	for _, cells := range tableRows(text, invariantSection, invariantPrefix) {
		if len(cells) > invariantEnforcementCol {
			rows = append(rows, Invariant{
				ID: unquote(cells[0]), Command: unquote(cells[invariantCommandCol]),
				Enforcement: unquote(cells[invariantEnforcementCol]),
			})
		}
	}
	return rows
}

// parseEvidence reads the rows of the Evidence Requirements table.
func parseEvidence(text string) []Evidence {
	var rows []Evidence
	for _, cells := range tableRows(text, evidenceSection, evidencePrefix) {
		if len(cells) > evidenceCommandCol {
			rows = append(rows, Evidence{ID: unquote(cells[0]), Command: unquote(cells[evidenceCommandCol])})
		}
	}
	return rows
}

// tableRows returns the cells of each table row in the section whose first cell is an ID with
// the given prefix in backticks. The section ends at the next "## " heading.
func tableRows(text, section, idPrefix string) [][]string {
	var rows [][]string
	inSection := false
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, section):
			inSection = true
		case strings.HasPrefix(line, sectionHeading):
			inSection = false
		case inSection && strings.HasPrefix(line, "| `"+idPrefix):
			rows = append(rows, splitCells(line))
		}
	}
	return rows
}

// splitCells splits a table row on each "|" that does not follow a backslash. A "\|" becomes
// "|" in the cell, because that is how a command with a pipe is written in a table.
func splitCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimSuffix(strings.TrimPrefix(line, "|"), "|")
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == backslash && i+1 < len(line) && line[i+1] == '|':
			cell.WriteByte('|')
			i++
		case line[i] == '|':
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
		default:
			cell.WriteByte(line[i])
		}
	}
	return append(cells, strings.TrimSpace(cell.String()))
}

// unquote removes the backticks around a cell value.
func unquote(cell string) string {
	if len(cell) >= 2 && strings.HasPrefix(cell, "`") && strings.HasSuffix(cell, "`") {
		return cell[1 : len(cell)-1]
	}
	return cell
}
