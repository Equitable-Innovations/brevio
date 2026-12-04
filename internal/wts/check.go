package wts

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/Equitable-Innovations/brevio/internal/storage"
)

// staleLockAge is the age after which a lock file gets a warning.
const staleLockAge = 10 * time.Minute

// Report is the result of Check. Both lists are sorted. Problems are drift; Warnings are not.
type Report struct {
	Problems []string
	Warnings []string
}

// Check compares the index, the work item files and backlog.md. It only reads. If .brevio/wts/
// does not exist, the report is empty.
func (s *Service) Check() (Report, error) {
	report := Report{Problems: []string{}, Warnings: []string{}}
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return report, nil
	}
	if err != nil {
		return report, err
	}
	records, err := readIndex(s.indexPath())
	if err != nil {
		return report, err
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	for _, r := range records {
		problem, err := s.checkRecordFile(r, names)
		if err != nil {
			return report, err
		}
		if problem != "" {
			report.Problems = append(report.Problems, problem)
		}
	}
	report.Problems = append(report.Problems, orphanFiles(records, names)...)
	problem, err := s.checkView(records)
	if err != nil {
		return report, err
	}
	if problem != "" {
		report.Problems = append(report.Problems, problem)
	}
	if age, found := storage.LockAge(filepath.Join(s.dir, lockName), s.opts.Now()); found && age > staleLockAge {
		report.Warnings = append(report.Warnings,
			fmt.Sprintf("%s/%s is older than %.0f minutes. If no brevio command is running, delete it.", RelDir, lockName, staleLockAge.Minutes()))
	}
	slices.Sort(report.Problems)
	slices.Sort(report.Warnings)
	return report, nil
}

// checkRecordFile returns the problem of one record: a missing file, or a status that differs
// from the record. It returns "" if the record and its file agree.
func (s *Service) checkRecordFile(r Record, names map[string]bool) (string, error) {
	file := r.FileName()
	if !names[file] {
		return r.ID + ": no work item file " + file, nil
	}
	text, err := readItemFile(filepath.Join(s.dir, file))
	if err != nil {
		return "", err
	}
	row, found := readRow(text, rowStatus)
	if !found {
		return r.ID + ": file has no " + rowStatus + " row", nil
	}
	if status := unquote(row); status != string(r.Status) {
		return r.ID + ": file status " + status + " differs from record status " + string(r.Status), nil
	}
	return "", nil
}

// orphanFiles lists the work item files that no record names.
func orphanFiles(records []Record, names map[string]bool) []string {
	known := map[string]bool{}
	for _, r := range records {
		known[r.FileName()] = true
	}
	var problems []string
	for name := range names {
		if itemFilePattern.MatchString(name) && !known[name] {
			problems = append(problems, name+": no record in backlog.jsonl")
		}
	}
	return problems
}

// checkView compares backlog.md with a fresh build from the index and the template. It uses
// the same RenderView as generate, so the two always agree.
func (s *Service) checkView(records []Record) (string, error) {
	template, err := loadTemplate(s.dir, backlogTemplateName)
	if err != nil {
		return "", err
	}
	current, err := os.ReadFile(filepath.Join(s.dir, viewName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err == nil && bytes.Equal(current, RenderView(template, records)) {
		return "", nil
	}
	return viewName + " differs from a fresh build. Run brevio wts generate.", nil
}
