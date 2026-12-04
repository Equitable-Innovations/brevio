package wts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// IndexError reports a line of backlog.jsonl that cannot be used. The CLI maps it to the
// invalid_document error.
type IndexError struct {
	Line int
	Err  error
}

func (e *IndexError) Error() string {
	return fmt.Sprintf("backlog.jsonl line %d: %v", e.Line, e.Err)
}

func (e *IndexError) Unwrap() error { return e.Err }

// readIndex reads backlog.jsonl. A missing file is an empty index, because a fresh workspace has
// no file yet. Empty lines are skipped, and the line numbers count them.
func readIndex(path string) ([]Record, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records []Record
	for i, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rec, err := decodeLine(line)
		if err != nil {
			return nil, &IndexError{Line: i + 1, Err: err}
		}
		records = append(records, rec)
	}
	return records, nil
}

// decodeLine decodes and validates one line. It rejects unknown fields so that a typo in a key
// does not vanish, and it rejects anything after the object.
func decodeLine(line string) (Record, error) {
	dec := json.NewDecoder(strings.NewReader(line))
	dec.DisallowUnknownFields()
	var rec Record
	if err := dec.Decode(&rec); err != nil {
		return Record{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return Record{}, errors.New("unexpected data after the JSON object")
	}
	applyDefaults(&rec)
	return rec, rec.Validate()
}

// applyDefaults fills the two fields that older index files do not have, so the index of this
// repository loads without a change.
func applyDefaults(rec *Record) {
	if rec.Epic == "" {
		rec.Epic = Dash
	}
	if rec.Implements == nil {
		rec.Implements = []string{}
	}
}

// EncodeRecord returns the JSON line of one record, without the final newline. HTML escaping is
// off so that "&", "<" and ">" stay as typed, as in the bootstrap script. The index file and the
// output of `wts list` both use this one format.
func EncodeRecord(rec Record) (string, error) {
	if rec.Implements == nil {
		rec.Implements = []string{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rec); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// encodeIndex writes one JSON line per record, sorted by ID number. It does not change the
// caller's slice.
func encodeIndex(records []Record) ([]byte, error) {
	sorted := slices.Clone(records)
	slices.SortStableFunc(sorted, func(a, b Record) int { return idNumber(a.ID) - idNumber(b.ID) })
	var buf bytes.Buffer
	for _, rec := range sorted {
		line, err := EncodeRecord(rec)
		if err != nil {
			return nil, err
		}
		buf.WriteString(line + "\n")
	}
	return buf.Bytes(), nil
}
