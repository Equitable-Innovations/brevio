package wts

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

// The names of the gates. They appear in GateError and in the JSON error object.
const (
	GateTransition = "transition"
	GateReady      = "ready"
	GateDone       = "done"

	// commandPlaceholder is the text of a command cell that nobody has filled in.
	commandPlaceholder = "TBD"
	// enforcementHumanGate marks an invariant that needs a human approval before DONE.
	enforcementHumanGate = "human-gate"

	shellProgram = "sh"
)

// GateFailure is one reason that a gate failed. ID and Command are empty for a failure that
// belongs to no table row.
type GateFailure struct {
	ID       string `json:"id,omitempty"`
	Command  string `json:"command,omitempty"`
	ExitCode int    `json:"exitCode,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// GateError means that the transition rule, the READY gate, or the DONE gate failed. The CLI
// maps it to exit code 4.
type GateError struct {
	Gate     string        `json:"gate"`
	Failures []GateFailure `json:"failures"`
}

func (e *GateError) Error() string {
	parts := make([]string, len(e.Failures))
	for i, f := range e.Failures {
		parts[i] = f.String()
	}
	return fmt.Sprintf("%s gate failed: %s", e.Gate, strings.Join(parts, "; "))
}

func (f GateFailure) String() string {
	var b strings.Builder
	b.WriteString(f.ID)
	if f.Command != "" {
		fmt.Fprintf(&b, " (%s)", f.Command)
	}
	if f.Reason != "" {
		fmt.Fprintf(&b, " %s", f.Reason)
	} else {
		fmt.Fprintf(&b, " exit %d", f.ExitCode)
	}
	return strings.TrimSpace(b.String())
}

// Runner runs one gate command in a directory and returns its exit code. It returns an error
// only if it could not run the command at all.
type Runner interface {
	Run(dir, command string) (int, error)
}

// ShellRunner runs a command with `sh -c`. The output goes nowhere: the GateError names each
// failed command, so the person can run it again to read the output.
type ShellRunner struct{}

// Run starts the command in dir. A non-zero exit is a code, not an error.
func (ShellRunner) Run(dir, command string) (int, error) {
	path, err := exec.LookPath(shellProgram)
	if err != nil {
		return 0, fmt.Errorf("the program %q is not on the PATH; on Windows, install Git Bash", shellProgram)
	}
	cmd := exec.Command(path, "-c", command)
	cmd.Dir = dir
	err = cmd.Run()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exitErr):
		return exitErr.ExitCode(), nil
	}
	return 0, err
}

// hasCommand tells whether a command cell holds a real command.
func hasCommand(command string) bool {
	return command != "" && command != commandPlaceholder
}

// checkGate applies the gate of the target status to the text of the work item file. A target
// without a gate passes. It returns nil when the gate passes.
func checkGate(target Status, text, dir string, humanApprove bool, runner Runner) error {
	if target != StatusReady && target != StatusDone {
		return nil
	}
	invariants, evidence := parseInvariants(text), parseEvidence(text)
	if target == StatusReady {
		if failures := readyFailures(invariants, evidence); len(failures) > 0 {
			return &GateError{Gate: GateReady, Failures: failures}
		}
		return nil
	}
	return doneGate(invariants, evidence, dir, humanApprove, runner)
}

// readyFailures lists what the READY rule misses: it needs at least one invariant command and at
// least one evidence command.
func readyFailures(invariants []Invariant, evidence []Evidence) []GateFailure {
	var failures []GateFailure
	if !slices.ContainsFunc(invariants, func(i Invariant) bool { return hasCommand(i.Command) }) {
		failures = append(failures, GateFailure{Reason: "no invariant has a command"})
	}
	if !slices.ContainsFunc(evidence, func(e Evidence) bool { return hasCommand(e.Command) }) {
		failures = append(failures, GateFailure{Reason: "no evidence row has a command"})
	}
	return failures
}

// gateStep is one command of the DONE gate.
type gateStep struct{ id, command string }

// doneGate needs the READY rule, a command in every row, the approval for each human-gate
// invariant, and exit code 0 from every command. It runs a command only after all the checks
// that need no command have passed.
func doneGate(invariants []Invariant, evidence []Evidence, dir string, humanApprove bool, runner Runner) error {
	var failures []GateFailure
	var steps []gateStep
	for _, inv := range invariants {
		steps = append(steps, gateStep{inv.ID, inv.Command})
		if inv.Enforcement == enforcementHumanGate && !humanApprove {
			failures = append(failures, GateFailure{ID: inv.ID, Reason: "needs a human approval; use --human-approve"})
		}
	}
	for _, ev := range evidence {
		steps = append(steps, gateStep{ev.ID, ev.Command})
	}
	failures = append(failures, readyFailures(invariants, evidence)...)
	for _, step := range steps {
		if !hasCommand(step.command) {
			failures = append(failures, GateFailure{ID: step.id, Reason: "has no command"})
		}
	}
	if len(failures) > 0 {
		return &GateError{Gate: GateDone, Failures: failures}
	}
	for _, step := range steps {
		code, err := runner.Run(dir, step.command)
		if err != nil {
			// A runner error (such as a missing shell) hits every command, so stop at the first.
			failures = append(failures, GateFailure{ID: step.id, Command: step.command, Reason: err.Error()})
			break
		}
		if code != 0 {
			failures = append(failures, GateFailure{ID: step.id, Command: step.command, ExitCode: code})
		}
	}
	if len(failures) == 0 {
		return nil
	}
	return &GateError{Gate: GateDone, Failures: failures}
}
