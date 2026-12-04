# WORK-ITEM-003 Implementation Plan: Work Tracking System and `brevio wts` Commands

| Metadata | Value |
| :--- | :--- |
| Work item | [`WORK-ITEM-003`](../backlog/WORK-ITEM-003_work-tracking-system-and-brevio-wts-commands.md) |
| Status | `accepted` |
| Target frameworks | `go 1.26`, `cobra`, standard library only (`os`, `os/exec`, `embed`, `encoding/json`) |
| Implements | `EV-001`, `EV-002`, `EV-003`, `EV-004` |
| Open concerns | 0 (see [section 7](#7-flagged-concerns)) |
| Created | 2026-12-03 |

---

## 1. Solution Summary

The plan adds two internal packages and one command group. `internal/storage` holds the two primitives that every
later writer reuses: the atomic multi-file write and the file lock. `internal/wts` holds the whole Work Tracking System
as a service with no `cobra` dependency, so the Phase 4 MCP server can call the same code. `internal/cli/wts.go` only
parses flags, maps errors to exit codes, and prints.

```text
cmd/brevio/main.go
   v
internal/cli          wts group: next-id, add, edit, remove, generate, list, check.
   |                  loadWorkspace (existing). Error-to-exit-code mapping.
   v
internal/wts          Service: record, index, templates, view, item file,
   |                  lifecycle, gates, drift checks.
   |         \
   v          v
internal/storage     os/exec ("sh -c", only in the DONE gate runner)
(Commit, Lock)
```

The dependency direction is one way. `storage` imports nothing from this repository. `wts` imports only `storage`.
`cli` imports `wts` and `workspace`. No new third-party module is added.

Every writing command follows one sequence:

1. If `.brevio/wts/` is missing, create it. The lock file needs the directory.
2. Take the lock `.brevio/wts/.wts.lock`.
3. Read `backlog.jsonl`. If the operation needs the work item file, read it too.
4. Compute the new content of every file in memory. Apply the rules and the gates. If a rule or a gate fails, stop.
5. Write all changed files in one `storage.Commit`. A missing `template.md` or `backlog.template.md` is part of the
   same commit.
6. Release the lock. This also happens after an error.

---

## 2. Packages and Files

| Path | Responsibility | Main symbols |
| :--- | :--- | :--- |
| `internal/storage/commit.go` | Write and delete several files so that either all changes apply or none apply. | `Op`, `Commit`, `fileSystem` |
| `internal/storage/lock.go` | Take and release an exclusive lock file with retries. Report the age of a lock. | `Lock`, `LockPolicy`, `Release`, `ErrLocked`, `LockAge` |
| `internal/wts/record.go` | The record, the enums, the ID format, the priority labels, and the slug rule. | `Record`, `Status`, `ParseID`, `FormatID`, `Slugify`, `ParsePriority` |
| `internal/wts/index.go` | Read and encode `backlog.jsonl`. Apply the field defaults. Reject a bad line. | `readIndex`, `encodeIndex`, `IndexError` |
| `internal/wts/templates.go`, `templates/template.md`, `templates/backlog.template.md` | Embed the two default templates. If a workspace copy exists, load it. Add the copy ops to a commit. | `loadTemplate`, `templateOps` |
| `internal/wts/view.go` | Build `backlog.md` from the records and the template. | `RenderView` |
| `internal/wts/itemfile.go` | Render a new work item file. Read and set metadata rows and the title line. Parse the invariant and evidence tables. | `renderItem`, `setRows`, `readRow`, `parseInvariants`, `parseEvidence` |
| `internal/wts/lifecycle.go` | The allowed transitions, the skip rule, and the date stamps. | `transition`, `applyStatus` |
| `internal/wts/gate.go` | The `READY` and `DONE` gates and the `sh -c` runner. | `GateError`, `Runner`, `ShellRunner` |
| `internal/wts/check.go` | The four core drift checks and the stale lock warning. | `Report`, `(*Service).Check` |
| `internal/wts/service.go` | The public operations. Each writing operation runs the sequence of section 1. | `Service`, `Options`, `New`, `NextID`, `List`, `Generate`, `Add`, `Edit`, `Remove` |
| `internal/wts/errors.go` | Typed errors that the CLI and the MCP server map to exit codes. | `ErrUnknownItem`, `ErrItemFileMissing`, `ValidationError`, `ErrLocked` |
| `internal/wts/testdata/` | Fixtures for the tests. | Work item files with and without commands, a copy of the bootstrap backlog files |
| `internal/cli/wts.go` | The `wts` command group, its seven subcommands, and the error mapping. | `newWTSCommand`, `wtsError` |
| `internal/cli/root.go` | Add `newWTSCommand(env)` to the command tree. | None |
| `.github/workflows/ci.yml` | Add one step that runs the `INV-004` command. | None |
| `.gitattributes` | Keep `LF` line endings for the embedded templates and the `wts` fixtures. | None |
| `CLAUDE.md` | List the new packages and commands. | None |

---

## 3. Design Details

### 3.1 Atomic multi-file write (SI-1)

`Commit(ops []Op) error` takes a list of operations. `Op` has `Path`, `Data []byte`, and `Delete bool`. All paths
are absolute.

1. Stage. For each write, create a temporary file in the directory of the target with `os.CreateTemp` (pattern
   `.<base>.tmp-*`). Write the data, call `Sync`, and close the file. If a step fails, delete every temporary file and
   return the error. No target changed.
2. Back up. For each target that exists, rename it to `<path>.bak`.
3. Place. Rename each temporary file to its target.
4. If step 2 or step 3 fails, undo in reverse order. Delete each target that step 3 placed, and rename each backup to
   its target. Return the first error, joined with any undo error (`errors.Join`).
5. On success, delete the backups. A delete error here does not fail the commit, because the new state is complete. A
   comment in the code gives this reason (guideline 26).

The temporary file is in the same directory as the target, so each rename stays on one file system. On Windows,
`os.Rename` replaces an existing file, so the same code works on both platforms. A `fileSystem` struct holds the
`rename` and `remove` functions. The tests replace them to fail at a chosen call.

A process crash between step 2 and step 5 can leave `.bak` files. No command reads them, and the drift checks ignore
them, because a work item file name ends in `.md`.

### 3.2 Lock (SI-1)

`Lock(path string, policy LockPolicy) (Release, error)`:

- The lock opens the file with `os.O_CREATE|os.O_EXCL|os.O_WRONLY`. It writes one JSON line with `pid` and `started`
  (RFC 3339).
- If the file exists, the lock waits and tries again. `LockPolicy` holds `Retries` (3), `FirstWait` (100 ms), and a
  `sleep` function. Each wait is twice the previous wait, so the waits are 100 ms, 200 ms, and 400 ms. The CLI uses the
  defaults. The unit tests replace `sleep` and record the waits.
- After the last retry, the lock returns an error that wraps `ErrLocked` and names the file.
- `Release` deletes the file. The service calls it in a `defer` and joins a release error with the command error.
- `LockAge(path, now)` returns the age from the modification time of the file. If no file exists, it returns `false`.
  `check` uses it for the stale lock warning. It never deletes the file.

### 3.3 Record, index, and validation (SI-2)

`Record` has the fields of the WTS specification, with `json` tags. The field order of the struct gives the key order
of each JSON line. The order is `id`, `title`, `slug`, `status`, `priority`, `domain`, `tier`, `assignee`, and
`milestone`. Then come `epic`, `implements`, `created`, `active`, `updated`, and `completed`.

| Field | Rule at the boundary |
| :--- | :--- |
| `id` | `WORK-ITEM-` and three or more digits. A flag accepts `1`, `001`, or `WORK-ITEM-001`. |
| `status` | One of the eight statuses. |
| `priority` | `P0` to `P3`. A flag accepts `P1` or `P1 - High`, in any case. |
| `domain` | `CLI`, `MCP`, `Static UI`, `Work Items`, `Wiki`, `OpenAPI`, or `Core`. |
| `tier` | `observe`, `propose`, `change-with-review`, or `scoped-automation`. |
| `title` | Not empty. No line break. |
| `slug` | Lowercase. Each run of characters other than `a-z` and `0-9` becomes one `-`. No `-` at either end. Not empty. |
| `assignee`, `milestone`, `epic`, each item of `implements` | Not empty. No line break and no `\|`, because the value goes into a table cell. |
| Dates | `YYYY-MM-DD` or `—`. |

`readIndex` reads the file line by line and skips empty lines. It decodes each line with `DisallowUnknownFields`.
A missing `epic` becomes `—`, and a missing `implements` becomes `[]`. These defaults let the index of this repository
load without change. A line that does not decode or that breaks a rule gives an `IndexError` with the line number. A
missing file is an empty index.

`encodeIndex` sorts the records by ID number. It writes one line per record with `SetEscapeHTML(false)`, so `&`, `<`,
and `>` stay as they are, as in the bootstrap script. Each line ends with `\n`. An empty index gives an empty file.

Defaults for `add`: priority `P2`, domain `Core`, tier `propose`, assignee `Unassigned`, milestone `—`, epic `—`,
implements `[]`, status `BACKLOG`. The bootstrap script uses the milestone `v0.1.0`. That value belongs to this
repository, so the consuming project gets `—`.

### 3.4 Templates (SI-2)

`templates/template.md` and `templates/backlog.template.md` are embedded with `//go:embed`. They start from the bootstrap
files in `backlog/`, with four changes:

- The metadata table of `template.md` gets the rows `Epic` and `Implements`, both `—`, after `Target Milestone`. The WTS
  specification lists them.
- Every command cell of `template.md` holds `TBD`, so a new work item fails the `READY` gate (`EV-002`, `CONCERN-001`).
- The links to `../topics/` and `../build-docs/` become plain placeholders, because the file lives in `.brevio/wts/`.
- `backlog.template.md` names `brevio wts generate` and the `brevio wts` commands instead of `backlog/scripts/backlog.mjs`.

If `.brevio/wts/<name>` exists, `loadTemplate(dir, name)` reads it. Otherwise it reads the embedded default. A read
command therefore works before the first write. `templateOps(dir)` returns one write op for each template that is
missing. Each writing operation adds these ops to its commit. The copies therefore appear on the first write. If a
person deletes a copy, the next write puts it back.

### 3.5 Backlog view (SI-3)

`RenderView(template []byte, records []Record) []byte` is a pure function. It replaces the three markers and keeps
every other byte of the template. The rules copy the bootstrap script:

| Marker | Content |
| :--- | :--- |
| `{{METRICS_ROW}}` | `\| total \| BACKLOG \| PLANNED \| READY \| IN_PROGRESS \| IN_REVIEW \| DONE \| BLOCKED \|` counts. See `CONCERN-004`. |
| `{{ACTIVE_ROWS}}` | Records that are not `DONE` or `CANCELLED`. Dated rows first, by `active`, oldest first. Then rows with `active` `—`, by `created`, oldest first. Ties by ID number. |
| `{{ARCHIVE_ROWS}}` | Records that are `DONE` or `CANCELLED`, by `completed`, then by ID number. |

An empty table gets the `*None yet*` row of the bootstrap script. A `|` in a title or an assignee becomes `\|`. The rows
are joined with `\n`. The ID cell links to `WORK-ITEM-###_<slug>.md`.

A golden test copies `backlog/backlog.jsonl`, `backlog/backlog.template.md`, and `backlog/backlog.md` into
`internal/wts/testdata/bootstrap/`. `RenderView` on the first two must give the bytes of the third. This test makes sure
that the follow-up migration gives the same view as the bootstrap script.

### 3.6 Work item file (SI-4)

The service changes a work item file only through its metadata rows and its title line. It never rewrites a section.

| Record field | File location | Format in the file |
| :--- | :--- | :--- |
| `id` | `**Work Item ID**` row and the title line | `WORK-ITEM-001` in backticks |
| `title` | Title line | `# WORK-ITEM-001: Demo Item` |
| `status` | `**Status**` row | `BACKLOG` in backticks |
| `priority` | `**Priority**` row | `P1 - High` in backticks |
| `domain` | `**Domain / Component**` row | `CLI` in backticks |
| `tier` | `**Autonomy Tier**` row | `propose` in backticks |
| `assignee` | `**Assignee**` row | Plain text |
| `milestone` | `**Target Milestone**` row | `v0.1.0` in backticks, or a plain dash |
| `epic` | `**Epic**` row | `EPIC-004` in backticks, or a plain dash |
| `implements` | `**Implements**` row | Each ID in backticks, comma-separated, or a plain dash |
| `created`, `active`, `updated` | `**Created Date**`, `**Active Date**`, `**Last Updated**` rows | `2026-12-03`, or a plain dash |

`setRows(text, values)` finds the first line that starts with `| **<label>** |` and replaces the value cell up to the
next ` |`. Any text after that cell, such as the `<!-- Options -->` comment of the template, stays. If a row that must
change is missing, `setRows` returns an error that names the row. The CLI maps it to exit code `3` (`CONCERN-006`).

`renderItem` builds a new file from the template with the same `setRows` call for every row, plus the title line. One
function therefore serves `add` and `edit` (guideline 5).

`parseInvariants` and `parseEvidence` read the section that starts at `## 3.` or `## 5.` and ends at the next `## `
heading. They read each table row whose first cell starts with a backtick and `INV-` or `EV-`. The cells split on
each `|` that does not follow a `\`. Then `\|` becomes `|`, and the backticks around a command go away. An invariant row gives the
ID, the command (column 4), and the enforcement (column 5). An evidence row gives the ID and the command (column 3).

### 3.7 Lifecycle and date stamps (SI-5)

The allowed transitions are the edges of the lifecycle diagram:

| From | To |
| :--- | :--- |
| `BACKLOG` | `PLANNED`, `CANCELLED` |
| `PLANNED` | `READY`, `CANCELLED` |
| `READY` | `IN_PROGRESS`, `BLOCKED`, `CANCELLED` |
| `IN_PROGRESS` | `IN_REVIEW`, `BLOCKED` |
| `IN_REVIEW` | `DONE` |
| `BLOCKED` | `READY`, `IN_PROGRESS` |

Every other change of status, including a move backward and a move out of `DONE` or `CANCELLED`, needs
`--confirm-skip` (`CONCERN-002`). Without the flag, `edit` returns a `GateError` with gate `transition`. The same status
again is no change.

`applyStatus(record, to, today)` sets the date stamps after the gates pass:

- If `active` is `—` and the old status is `BACKLOG`, `active` becomes today. No other code writes `active`.
- If the new status is `DONE` or `CANCELLED`, `completed` becomes today. If both the old and the new status are
  terminal, `completed` keeps its value. If the new status is not terminal, `completed` becomes `—`. This copies the
  bootstrap script.
- Every edit that changes a field sets `updated` to today.

`today` comes from `Options.Now`, formatted as `YYYY-MM-DD` in local time. The tests give a fixed clock.

### 3.8 Gates (SI-5)

The gates run in `Edit` after the transition rule and before any write.

| Target | Gate |
| :--- | :--- |
| `READY` | At least one invariant and at least one evidence row has a command. An empty command or `TBD` does not count. |
| `DONE` | The `READY` rule. Every invariant and evidence row has a command. If an invariant has the enforcement `human-gate` and `HumanApprove` is false, the gate fails before it runs a command. Then the runner runs every command, in table order, and every exit code must be `0`. |

`Runner` is an interface with one method, `Run(dir, command string) (int, error)`. `ShellRunner` calls
`exec.LookPath("sh")` once. If `sh` is missing, the gate fails. The error text names `sh` and tells a Windows user to
install Git Bash. Otherwise it runs `sh -c <command>` with the workspace root as its directory and returns
the exit code. The output of the command goes nowhere. The `GateError` lists each failed ID, its command, and its exit
code, so the user can run the command again to read the output.

The DONE gate runs while the service holds the lock (`CONCERN-005`). The `human-gate` approval is a boolean field of
`EditInput`. Only the CLI flag `--human-approve` sets it.

`GateError` has `Gate` (`transition`, `ready`, or `done`) and `Failures []GateFailure`. The CLI maps it to exit code `4`
with the name `gate_failed`. The JSON error object has the fields `gate` and `failures`, as in the CLI specification.

### 3.9 Service operations (SI-3, SI-4, SI-5)

`New(root string, opts Options) *Service`. `Options` holds `Now func() time.Time`, `Runner Runner`, and
`Lock storage.LockPolicy`. A zero field gets the default.

| Operation | Lock | Behavior |
| :--- | :--- | :--- |
| `NextID()` | No | The highest ID number in the index and in the file names of `.brevio/wts/`, plus one. A fresh workspace gives `WORK-ITEM-001`. |
| `List(filter)` | No | The records in ID order. `Filter` holds an optional status and an optional ID. |
| `Generate()` | Yes | Commit `backlog.md` and the missing templates. |
| `Add(input)` | Yes | Compute the ID like `NextID`. Make the record with the defaults and today as `created` and `updated`. Render the file. Commit the file, `backlog.jsonl`, `backlog.md`, and the missing templates. If the target file name exists, fail. |
| `Edit(input)` | Yes | Find the record. If the file is missing, fail with `ErrItemFileMissing`. Apply the field changes, the transition rule, the gates, and the date stamps. If nothing changed, write nothing. Otherwise commit the file, the index, and the view. A slug change deletes the old file and writes the new file in the same commit. |
| `Remove(id, keepFile)` | Yes | Delete the record. Delete the file unless `keepFile` is true. A missing file is not an error. The result tells whether a file was deleted. |
| `Check()` | No | See section 3.10. |

`EditInput` uses a pointer for each optional field, so `nil` means "no change".

### 3.10 Drift checks (SI-6)

`Check()` reads only. It returns a `Report` with `Problems` and `Warnings`, both sorted.

| Check | Problem text (example) |
| :--- | :--- |
| A record has no file named `<id>_<slug>.md`. | `WORK-ITEM-004: no work item file WORK-ITEM-004_demo.md` |
| A file that matches `^WORK-ITEM-\d{3,}_.+\.md$` has no record. | `WORK-ITEM-009_old.md: no record in backlog.jsonl` |
| The `**Status**` row of a file differs from the record. | `WORK-ITEM-002: file status READY differs from record status IN_PROGRESS` |
| `backlog.md` differs from `RenderView` of the current index and template. | `backlog.md differs from a fresh build. Run brevio wts generate.` |

If `.brevio/wts/` does not exist, the report is empty. If the directory exists and `backlog.md` is missing, the fourth
check reports it. If `LockAge` is over 10 minutes, the report gets the warning
`.brevio/wts/.wts.lock is older than 10 minutes. If no brevio command is running, delete it.`

### 3.11 Command surface

All seven commands call `loadWorkspace`. Without a workspace they exit with code `2` and the name `not_initialized`
(existing behavior). Paths in the output are relative to the workspace root and use `/`.

| Command | Flags | `text` output | `json` output |
| :--- | :--- | :--- | :--- |
| `next-id` | None | `WORK-ITEM-001` | `{"id":"WORK-ITEM-001"}` |
| `add` | `--title` (required), `--slug`, `--priority`, `--domain`, `--tier`, `--assignee`, `--milestone`, `--epic`, `--implements` | `Added WORK-ITEM-001: .brevio/wts/WORK-ITEM-001_demo-item.md` | The record |
| `edit` | `--id` (required), the `add` flags, `--status`, `--confirm-skip`, `--human-approve` | `Edited WORK-ITEM-001: status BACKLOG -> PLANNED` or `No change for WORK-ITEM-001` | The record |
| `remove` | `--id` (required), `--keep-file` | `Removed WORK-ITEM-001 and deleted <file>` or `Removed WORK-ITEM-001 (file kept)` | `{"id":"...","fileDeleted":true}` |
| `generate` | None | `Generated .brevio/wts/backlog.md` | `{"file":".brevio/wts/backlog.md"}` |
| `list` | `--status`, `--id` | One JSON line per record | One JSON line per record |
| `check` | None | `No drift.` and one `warning: ...` line per warning | `{"problems":[],"warnings":[...]}` |

`list` prints JSON lines in both formats, because the WTS specification defines its output as JSON lines. `list` and
`next-id` use `Printer.Data`, so `--quiet` does not hide the data. In `edit`, `--epic ""` sets `—`, and
`--implements` takes a comma-separated list.

| Error | Exit | Error name |
| :--- | :--- | :--- |
| A required flag is missing, a value breaks a rule of table 3.3, or an extra argument is given | `2` | `invalid_argument` |
| The ID is not in the index | `2` | `unknown_work_item` |
| A line of `backlog.jsonl` is not valid, or a metadata row is missing | `3` | `invalid_document` |
| The transition, `READY`, or `DONE` gate fails | `4` | `gate_failed` |
| `check` finds drift, or `edit` finds no work item file | `5` | `drift` |
| The lock is held after the last retry | `6` | `lock_conflict` |
| Any other error | `1` | `unexpected_error` |

The `drift` error of `check` carries `problems` and `warnings` in `ExitError.Fields`. In text format, `check` prints
each problem on its own line on standard error, like `doc validate`.

---

## 4. Implementation Order

Each unit starts with a failing test (guideline 44). Each unit ends with `go build ./... && go vet ./... && go test
./...` exiting with code `0`.

| Unit | Sub-intent | Work | Tests first |
| :--- | :--- | :--- | :--- |
| `U-01` | SI-1 | `storage.Commit` | New file, replaced file, deleted file, and a mix in one commit. A failed rename at each step leaves every target with its old bytes and no temporary or backup file. A failed stage deletes the temporary files. |
| `U-02` | SI-1 | `storage.Lock`, `LockAge` | Lock and release. A held lock gives `ErrLocked` after the waits 100, 200, and 400 ms (fake sleep). The lock file holds `pid` and `started`. `LockAge` with and without a file. |
| `U-03` | SI-2 | `wts/record.go` | `ParseID` forms and errors. `Slugify` cases, also an empty result. `ParsePriority` forms. Each enum rejects an unknown value. |
| `U-04` | SI-2 | `wts/index.go` | Round trip. Key order. Sort by ID. `epic` and `implements` defaults. Unknown field and bad line give the line number. `&` stays raw. Empty index gives an empty file. Missing file is an empty index. |
| `U-05` | SI-2 | Embedded templates, `loadTemplate`, `templateOps`. `.gitattributes`. | Workspace copy wins. Embedded default without a copy. Ops only for missing templates. The embedded `template.md` has `Epic`, `Implements`, and `TBD` commands. |
| `U-06` | SI-3 | `RenderView` | Sorting rule with dated, undated, and tied rows. Metrics. Archive order. `*None yet*` rows. `\|` escape. Two calls give the same bytes. The golden test against `testdata/bootstrap/`. |
| `U-07` | SI-3 | `Service.NextID`, `List`, `Generate`. `cli/wts.go` with `next-id`, `list`, `generate`, and the error mapping. | Fresh workspace gives `WORK-ITEM-001`. A file with a higher ID than the index wins. Filters. `generate` writes the templates and the view. Exit `2` without a workspace. Output in both formats. |
| `U-08` | SI-4 | `wts/itemfile.go`: `renderItem`, `setRows`, `readRow` | Every row of table 3.6. The comment after a row stays. A missing row gives an error that names it. Title line. |
| `U-09` | SI-4 | `Service.Add`, `Edit` (fields other than status), `Remove`. CLI `add`, `edit`, `remove`. | `add` writes four files in one commit. `edit --priority P1` changes the record and the row. `--slug` renames the file. `remove` with and without `--keep-file`. Unknown ID gives exit `2`. Missing file on `edit` gives exit `5`. A held lock gives exit `6` and no change. |
| `U-10` | SI-5 | `wts/lifecycle.go` | Each edge of table 3.7 passes. A skip fails without `--confirm-skip` and passes with it. `active` is set once and never changes, also after `BLOCKED` and a return. `completed` rules. |
| `U-11` | SI-5 | `parseInvariants`, `parseEvidence`, the gates, `ShellRunner`. Wire them into `Edit`. CLI flags `--status`, `--confirm-skip`, `--human-approve`. | `\|` in a command. `TBD` does not count. `READY` fails with exit `4` and no file change. `DONE` with a passing and a failing command (fake runner). `human-gate` without and with the flag. `ShellRunner` with `exit 0` and `exit 3`. If `sh` is missing, this test is skipped. Missing `sh` names the program. |
| `U-12` | SI-6 | `Service.Check`, CLI `check` | Each of the four drift checks. No drift in a fresh workspace. Stale lock warning at 11 minutes, none at 9 minutes, exit code unchanged. `check` changes no file. |
| `U-13` | Close-out | `CLAUDE.md`. The `INV-004` step in `ci.yml`. Run every `INV` and `EV` command in Git Bash. Commit the fixtures. | Not applicable |

`U-01` and `U-02` have no dependency on each other. `U-03` to `U-06` need no storage code and can come before `U-01`.
`U-07` needs `U-01` to `U-06`. `U-08` and `U-10` are pure and need only `U-03`. `U-09` needs `U-07` and `U-08`. `U-11`
needs `U-09` and `U-10`. `U-12` needs `U-07` and `U-08`.

---

## 5. Invariant Preservation

| Invariant | How the plan keeps it |
| :--- | :--- |
| `INV-001` | Every unit ends with `go build` and `go vet`. CI runs them on every push. |
| `INV-002` | The plan adds no network code. The only new outside call is `os/exec` for `sh`. No Go file contains the three banned strings. |
| `INV-003` | The plan does not change `internal/initcmd`, `internal/doc`, `internal/xhtml`, `internal/schema`, or `internal/workspace`. In `internal/cli`, it adds `wts.go` and one `AddCommand` argument in `root.go`. The existing tests stay unchanged. |
| `INV-004` | Every path in a commit and the lock path are built from `<root>/.brevio/wts/`. The temporary and backup files are in the same directory. A new CI step runs the invariant command. |
| `INV-005` | The plan changes no file in `topics/` and no file in `backlog/scripts/`. The golden test copies the bootstrap files into `testdata/` and does not change them. |

---

## 6. Evidence Traceability

| Evidence | Units | Fixtures |
| :--- | :--- | :--- |
| `EV-001` | `U-04`, `U-05`, `U-06`, `U-07`, `U-09`, `U-12` | None (fresh workspace) |
| `EV-002` | `U-05`, `U-10`, `U-11` | The embedded `template.md` with `TBD` commands |
| `EV-003` | `U-07`, `U-12` | None (fresh workspace) |
| `EV-004` | All units | `testdata/bootstrap/`, work item files with commands, without commands, with a `human-gate` row, and with `\|` in a command |

---

## 7. Flagged Concerns

On 2026-12-03, @samsassin accepted all six resolutions. The work item records them in its open questions.

| ID | Description | Resolution (`resolved`) |
| :--- | :--- | :--- |
| `CONCERN-001` | The bootstrap `template.md` has the placeholder `[shell command]` in every command cell. The `READY` gate rejects only `TBD`. A new work item from that template therefore passes `READY`, and `EV-002` fails. | The embedded `template.md` writes `TBD` in every command cell. The gate rejects an empty cell and `TBD`, as the specification says. |
| `CONCERN-002` | The specification names only "a jump that skips a state". It does not say how to treat a move backward (`IN_REVIEW` to `IN_PROGRESS`) or a move out of `DONE` or `CANCELLED`. | Every transition that is not an edge of the lifecycle diagram needs `--confirm-skip`. Capture a topic after the merge, because `INV-005` blocks changes to `topics/`. |
| `CONCERN-003` | Rule 4 says that IDs are never reused. `next-id` uses the highest ID in the index and the file names. If a person removes the highest work item and its file, `next-id` gives that ID again. The bootstrap script has the same gap. | Accept the gap for this work item. `--keep-file` keeps the ID reserved. Capture a topic for a stored high-water mark after the merge. |
| `CONCERN-004` | The specification says that the metrics row counts "each status", but the template has no `CANCELLED` column. | Keep the columns of the bootstrap template, so the golden test passes and the migration gives the same view. Capture a topic after the merge. |
| `CONCERN-005` | The `DONE` gate runs its commands while the service holds the lock. A long command, such as `go test ./...`, makes other writing commands exit with code `6` after about 0.7 s. A gate command that calls `brevio wts` in the same workspace also exits with code `6`. | Accept. The lock rule says that the lock comes before the read of the index, and the gate needs the index. If a real case needs an early release, change the order then. |
| `CONCERN-006` | The work item files of this repository have no `Epic` and `Implements` rows. An `edit` of those fields on such a file fails with exit code `3`. | Accept. Files that `brevio wts add` creates have all rows. The follow-up migration work item adds the rows to the files of this repository. |

---

## 8. Technical Decisions

- ADR-001, backup renames for rollback. A rename is atomic for one file. Each old target first moves to a backup name.
  If a later rename fails, the commit moves every backup back. The plan does not keep old bytes in memory, because a rollback
  that writes them can fail in the same way as the commit.
- ADR-002, one service with no `cobra` dependency. The Phase 4 MCP server calls `wts.Service` and maps the same typed
  errors.
- ADR-003, row-level edits of the work item file. The service changes only metadata rows and the title line. The
  sections stay as the author wrote them, and the risk of damage to free text is low.
- ADR-004, a pure view function. `RenderView` takes bytes and records and returns bytes. `generate`, the other writers,
  and the fourth drift check call the same function, so the view and the check always agree.
- ADR-005, an injected runner and clock. The `Runner` interface and `Options.Now` keep the gate and date tests fast and
  independent of the host.
- ADR-006, no timeout for gate commands. The specification sets none. Add one only after a real hang.

---

## 9. Guideline Check

Guidelines that shaped this plan:

- 1, 2, 4, 42: Two packages. No third-party module. No `--author`, `--id`, or `--status` flag on `add`. No timeout and
  no output capture in the runner.
- 5: One `setRows` function for `add` and `edit`. One `RenderView` for `generate`, the writers, and `check`. One
  lifecycle table.
- 6, 7, 9: `storage` holds file safety, `wts` holds the rules, and `cli` holds flags, error mapping, and output.
- 8, 14, 15: `wts` depends on the small `Runner` interface and on `storage`. `storage` imports nothing from the
  repository.
- 21: The retry count, the first wait, the stale lock age, the field defaults, and the enums are named constants.
- 24, 25, 26: At the boundary, the service makes sure that flags and index lines are valid. A missing row fails at once. Each error maps to one
  exit code. The one ignored error (backup delete after a commit) has a comment.
- 27: `Status`, `Priority`, and the other enums are named types with a parse function.
- 29: The clock, the runner, and the lock policy are passed in through `Options`.
- 31: `RenderView`, `transition`, `applyStatus`, `setRows`, and the table parsers are pure.
- 32, 33, 34, 44: Each unit starts with a failing test. Tests use `t.TempDir()`, a fake clock, a fake runner, and a fake
  sleep.
- 38: A CI step runs `INV-004`.
- 39: The `human-gate` approval comes only from a CLI flag. Every write stays in `.brevio/wts/`. The gate runs only
  commands from the work item file in the workspace.
- 41: A human resolved the six concerns in section 7 before the build started.
- 43: The existing packages, `build-docs/`, `topics/`, and `backlog/scripts/` stay unchanged.

Guidelines that the plan breaks:

- 30 (command-query separation): `Add` and `Edit` change state and also return the new record. The CLI prints the record
  in JSON format, and a second read under no lock can return a newer record.
- 12 (open/closed): `U-07` changes the working `root.go` to add the `wts` group. No other path adds a command group.

---

## Revisions

| Date | Version | Description | Source |
| :--- | :--- | :--- | :--- |
| 2026-12-03 | 0.1.0 | Initial implementation plan for WORK-ITEM-003. | WORK-ITEM-003 |
| 2026-12-03 | 0.1.1 | Resolved the six flagged concerns. | WORK-ITEM-003 |
