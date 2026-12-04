package wts

import (
	"errors"

	"github.com/Equitable-Innovations/brevio/internal/storage"
)

// The typed errors that the CLI and the future MCP server map to exit codes.
var (
	// ErrUnknownItem means that the ID is not in backlog.jsonl.
	ErrUnknownItem = errors.New("no such work item")

	// ErrItemFileMissing means that the record exists but its work item file does not.
	ErrItemFileMissing = errors.New("work item file is missing")

	// ErrLocked means that another process holds .brevio/wts/.wts.lock.
	ErrLocked = storage.ErrLocked
)

// ValidationError means that an input value breaks a rule. The CLI maps it to the
// invalid_argument error.
type ValidationError struct {
	Err error
}

func (e *ValidationError) Error() string { return e.Err.Error() }

func (e *ValidationError) Unwrap() error { return e.Err }

func invalid(err error) error { return &ValidationError{Err: err} }
