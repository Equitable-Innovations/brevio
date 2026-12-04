package wts

import (
	"errors"
	"testing"
)

func TestTransitionAllowedEdges(t *testing.T) {
	edges := map[Status][]Status{
		StatusBacklog:    {StatusPlanned, StatusCancelled},
		StatusPlanned:    {StatusReady, StatusCancelled},
		StatusReady:      {StatusInProgress, StatusBlocked, StatusCancelled},
		StatusInProgress: {StatusInReview, StatusBlocked},
		StatusInReview:   {StatusDone},
		StatusBlocked:    {StatusReady, StatusInProgress},
	}
	for from, targets := range edges {
		for _, to := range targets {
			if err := transition(from, to, false); err != nil {
				t.Errorf("%s -> %s: %v", from, to, err)
			}
		}
	}
}

func TestTransitionSkipNeedsConfirmation(t *testing.T) {
	cases := [][2]Status{
		{StatusBacklog, StatusReady}, {StatusInReview, StatusInProgress},
		{StatusDone, StatusBacklog}, {StatusCancelled, StatusPlanned},
	}
	for _, c := range cases {
		err := transition(c[0], c[1], false)
		var gate *GateError
		if !errors.As(err, &gate) || gate.Gate != GateTransition {
			t.Errorf("%s -> %s: err = %v", c[0], c[1], err)
		}
		if err := transition(c[0], c[1], true); err != nil {
			t.Errorf("%s -> %s with confirm: %v", c[0], c[1], err)
		}
	}
}

func TestTransitionSameStatusIsNoChange(t *testing.T) {
	if err := transition(StatusDone, StatusDone, false); err != nil {
		t.Fatal(err)
	}
}

func TestApplyStatusActiveIsSetOnce(t *testing.T) {
	r := Record{Status: StatusBacklog, Active: Dash, Completed: Dash}
	r = applyStatus(r, StatusPlanned, "2026-12-03")
	if r.Active != "2026-12-03" || r.Status != StatusPlanned {
		t.Fatalf("after PLANNED: %+v", r)
	}
	for _, to := range []Status{StatusReady, StatusBlocked, StatusReady} {
		r = applyStatus(r, to, "2027-01-01")
	}
	if r.Active != "2026-12-03" {
		t.Errorf("active changed to %s", r.Active)
	}
}

func TestApplyStatusActiveOnlyFromBacklog(t *testing.T) {
	// Only a move out of BACKLOG sets active. No other code writes it.
	r := Record{Status: StatusPlanned, Active: Dash, Completed: Dash}
	r = applyStatus(r, StatusReady, "2026-12-03")
	if r.Active != Dash {
		t.Errorf("active = %s, want dash", r.Active)
	}
}

func TestApplyStatusCompleted(t *testing.T) {
	r := Record{Status: StatusInReview, Active: "2026-12-01", Completed: Dash}
	r = applyStatus(r, StatusDone, "2026-12-03")
	if r.Completed != "2026-12-03" {
		t.Fatalf("done: %s", r.Completed)
	}
	r = applyStatus(r, StatusCancelled, "2026-12-09")
	if r.Completed != "2026-12-03" {
		t.Errorf("terminal to terminal changed completed: %s", r.Completed)
	}
	r = applyStatus(r, StatusPlanned, "2026-12-10")
	if r.Completed != Dash {
		t.Errorf("reopen: %s", r.Completed)
	}
}
