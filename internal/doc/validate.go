// Package doc reads document files and checks or queries them. It only reads.
package doc

import (
	"errors"
	"os"

	"github.com/Equitable-Innovations/brevio/internal/schema"
	"github.com/Equitable-Innovations/brevio/internal/xhtml"
)

// ErrInvalidDocument means the file content is not a valid document of its format.
var ErrInvalidDocument = errors.New("invalid document")

// Report is the result of Validate: every broken rule, in order.
type Report struct {
	Problems []string
}

// Valid is true when no rule is broken.
func (r Report) Valid() bool { return len(r.Problems) == 0 }

// Validate reads an XHTML file and applies the baseline rules. A document that is
// not well-formed gives one problem. A read error is returned as an error.
func Validate(path string) (Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Report{}, err
	}
	d, err := xhtml.Parse(data)
	if err != nil {
		return Report{Problems: []string{err.Error()}}, nil
	}
	var report Report
	for _, p := range schema.CheckBaseline(d.MetaValues) {
		report.Problems = append(report.Problems, string(p))
	}
	return report, nil
}
