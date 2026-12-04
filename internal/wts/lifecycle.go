package wts

import (
	"fmt"
	"slices"
)

// allowedTransitions lists the edges of the lifecycle diagram. Every other change of status
// needs the confirm-skip flag.
var allowedTransitions = map[Status][]Status{
	StatusBacklog:    {StatusPlanned, StatusCancelled},
	StatusPlanned:    {StatusReady, StatusCancelled},
	StatusReady:      {StatusInProgress, StatusBlocked, StatusCancelled},
	StatusInProgress: {StatusInReview, StatusBlocked},
	StatusInReview:   {StatusDone},
	StatusBlocked:    {StatusReady, StatusInProgress},
}

// transition checks the move from one status to another. A move that is not an edge of the
// diagram (a skip, a move backward, or a move out of a terminal status) fails with a GateError
// unless confirmSkip is true. The same status again is no change.
func transition(from, to Status, confirmSkip bool) error {
	if from == to || confirmSkip || slices.Contains(allowedTransitions[from], to) {
		return nil
	}
	return &GateError{Gate: GateTransition, Failures: []GateFailure{{
		Reason: fmt.Sprintf("%s -> %s is not a step of the lifecycle; use --confirm-skip", from, to),
	}}}
}

// applyStatus returns a copy of r with the new status and its date stamps. It runs after the
// gates pass. The caller sets `updated`.
func applyStatus(r Record, to Status, today string) Record {
	// Only a move out of BACKLOG sets active, so the date marks when work started and never moves.
	if r.Active == Dash && r.Status == StatusBacklog {
		r.Active = today
	}
	switch {
	case to.IsTerminal() && !r.Status.IsTerminal():
		r.Completed = today
	case !to.IsTerminal():
		r.Completed = Dash
	}
	r.Status = to
	return r
}
