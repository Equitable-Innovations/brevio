package wts

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const gateTable = "## 3. System Invariants\n\n" +
	"| ID | Class | Description | Command | Enforcement |\n| :--- | :--- | :--- | :--- | :--- |\n" +
	"| `INV-001` | `must-preserve` | d | `a \\| b` | `ci-gate` |\n" +
	"| `INV-002` | `do-not-touch` | d | `TBD` | `human-gate` |\n\n" +
	"## 4. Boundary\n\n| `INV-009` | x | y | `never` | `ci-gate` |\n\n" +
	"## 5. Evidence Requirements\n\n| ID | Outcome | Verification Command |\n| :--- | :--- | :--- |\n" +
	"| `EV-001` | o | `go test ./...` |\n"

func TestParseInvariantsAndEvidence(t *testing.T) {
	invs := parseInvariants(gateTable)
	if len(invs) != 2 || invs[0].ID != "INV-001" || invs[0].Command != "a | b" ||
		invs[0].Enforcement != "ci-gate" || invs[1].Command != "TBD" || invs[1].Enforcement != "human-gate" {
		t.Errorf("invariants = %+v", invs)
	}
	evs := parseEvidence(gateTable)
	if len(evs) != 1 || evs[0].ID != "EV-001" || evs[0].Command != "go test ./..." {
		t.Errorf("evidence = %+v", evs)
	}
}

// fakeRunner records the commands and returns the code that is set for each one.
type fakeRunner struct {
	codes map[string]int
	ran   []string
}

func (f *fakeRunner) Run(_, command string) (int, error) {
	f.ran = append(f.ran, command)
	return f.codes[command], nil
}

// gateService adds a work item and gives the service a runner. All commands are "TBD" at first.
func gateService(t *testing.T, runner Runner) (*Service, string) {
	t.Helper()
	s, dir := newService(t)
	s.opts.Runner = runner
	rec := mustAdd(t, s, "Gate")
	return s, filepath.Join(dir, rec.FileName())
}

func rewriteFile(t *testing.T, path, old, replacement string, n int) {
	t.Helper()
	text := strings.Replace(readFile(t, path), old, replacement, n)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fillCommands(t *testing.T, path, command string) {
	t.Helper()
	rewriteFile(t, path, "`TBD`", "`"+command+"`", -1)
}

func editStatus(s *Service, status string, mod func(*EditInput)) (EditResult, error) {
	in := EditInput{ID: "1", Status: &status, ConfirmSkip: true}
	if mod != nil {
		mod(&in)
	}
	return s.Edit(in)
}

func TestReadyGateRejectsTBD(t *testing.T) {
	s, path := gateService(t, &fakeRunner{})
	before := readFile(t, path)
	_, err := editStatus(s, "READY", nil)
	var gate *GateError
	if !errors.As(err, &gate) || gate.Gate != GateReady {
		t.Fatalf("err = %v", err)
	}
	if readFile(t, path) != before {
		t.Error("file changed")
	}
	recs, _ := s.List(Filter{})
	if recs[0].Status != StatusBacklog {
		t.Errorf("status = %s", recs[0].Status)
	}
}

func TestReadyGatePasses(t *testing.T) {
	s, path := gateService(t, &fakeRunner{})
	fillCommands(t, path, "true")
	res, err := editStatus(s, "READY", nil)
	if err != nil || res.Record.Status != StatusReady {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if !strings.Contains(readFile(t, path), "| **Status** | `READY` |") {
		t.Error("status row not updated")
	}
}

func TestEditStatusSetsActiveOnce(t *testing.T) {
	s, _ := gateService(t, &fakeRunner{})
	res, err := editStatus(s, "PLANNED", func(in *EditInput) { in.ConfirmSkip = false })
	if err != nil || res.Record.Active != "2026-12-03" || len(res.Changed) == 0 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestEditWithoutConfirmSkipFailsTransition(t *testing.T) {
	s, _ := gateService(t, &fakeRunner{})
	_, err := editStatus(s, "DONE", func(in *EditInput) { in.ConfirmSkip = false })
	var gate *GateError
	if !errors.As(err, &gate) || gate.Gate != GateTransition {
		t.Fatalf("err = %v", err)
	}
}

func TestEditUnknownStatusIsInvalid(t *testing.T) {
	s, _ := gateService(t, &fakeRunner{})
	_, err := editStatus(s, "NOPE", nil)
	var v *ValidationError
	if !errors.As(err, &v) {
		t.Fatalf("err = %v", err)
	}
}

func TestDoneGateRunsEveryCommand(t *testing.T) {
	runner := &fakeRunner{codes: map[string]int{"bad": 3}}
	s, path := gateService(t, runner)
	fillCommands(t, path, "ok")
	rewriteFile(t, path, "`ok` | `ci-gate`", "`bad` | `ci-gate`", 1)
	_, err := editStatus(s, "DONE", nil)
	var gate *GateError
	if !errors.As(err, &gate) || gate.Gate != GateDone {
		t.Fatalf("err = %v", err)
	}
	if len(gate.Failures) != 1 || gate.Failures[0].ID != "INV-001" || gate.Failures[0].ExitCode != 3 {
		t.Errorf("failures = %+v", gate.Failures)
	}
	if len(runner.ran) != 3 {
		t.Errorf("ran = %v", runner.ran)
	}
	rewriteFile(t, path, "`bad`", "`ok`", -1)
	res, err := editStatus(s, "DONE", nil)
	if err != nil || res.Record.Status != StatusDone || res.Record.Completed != "2026-12-03" {
		t.Fatalf("res = %+v, err = %v", res.Record, err)
	}
}

func TestDoneGateHumanGate(t *testing.T) {
	runner := &fakeRunner{}
	s, path := gateService(t, runner)
	fillCommands(t, path, "ok")
	rewriteFile(t, path, "`ci-gate`", "`human-gate`", 1)
	_, err := editStatus(s, "DONE", nil)
	var gate *GateError
	if !errors.As(err, &gate) || gate.Gate != GateDone || len(gate.Failures) != 1 || gate.Failures[0].ID != "INV-001" {
		t.Fatalf("err = %v", err)
	}
	if len(runner.ran) != 0 {
		t.Errorf("commands ran before approval: %v", runner.ran)
	}
	if _, err := editStatus(s, "DONE", func(in *EditInput) { in.HumanApprove = true }); err != nil {
		t.Fatal(err)
	}
}

func TestDoneGateRejectsMissingCommand(t *testing.T) {
	s, path := gateService(t, &fakeRunner{})
	fillCommands(t, path, "ok")
	rewriteFile(t, path, "`ok` | `ci-gate`", "`TBD` | `ci-gate`", 1)
	_, err := editStatus(s, "DONE", nil)
	var gate *GateError
	if !errors.As(err, &gate) || !strings.Contains(gate.Error(), "INV-001 has no command") {
		t.Fatalf("err = %v", err)
	}
}

func TestShellRunnerExitCodes(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not installed")
	}
	for _, want := range []int{0, 3} {
		code, err := ShellRunner{}.Run(t.TempDir(), "exit "+strconv.Itoa(want))
		if err != nil || code != want {
			t.Errorf("exit %d: code = %d, err = %v", want, code, err)
		}
	}
}

func TestShellRunnerMissingShellNamesProgram(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := ShellRunner{}.Run(t.TempDir(), "true")
	if err == nil || !strings.Contains(err.Error(), "sh") {
		t.Fatalf("err = %v", err)
	}
}
