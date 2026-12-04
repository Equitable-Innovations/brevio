# WORK-ITEM-003: Work Tracking System and `brevio wts` Commands

| Metadata | Value |
| :--- | :--- |
| **Work Item ID** | `WORK-ITEM-003` |
| **Status** | `DONE` |
| **Priority** | `P1 - High` |
| **Domain / Component** | `CLI` |
| **Autonomy Tier** | `propose` |
| **Author** | @samsassin |
| **Assignee** | Unassigned |
| **Target Milestone** | `v0.1.0` |
| **Related Topic(s)** | [`TOPIC-008`](../topics/TOPIC-008_wts-gate-flags-and-lock-path.md) |
| **Target Build-Doc(s)** | [`build-docs/build-order.md`](../build-docs/build-order.md) (Phase 2), [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md), [`build-docs/cli/README.md`](../build-docs/cli/README.md) |
| **Runtime Directory** | — |
| **Created Date** | 2026-12-03 |
| **Active Date** | 2026-12-03 |
| **Last Updated** | 2026-12-04 |

> A work item is the parent of all intent-driven SDLC documents. This file holds the intent. The runtime intent
> package (`00_intent_spec.html` through `07_review_findings.html`, sub-intents, and intent units) gets its initial
> content from this file.

---

## 1. Declared Intent

- **Desired outcome**: `brevio` manages a backlog of work items in `.brevio/wts/`. The `brevio wts` commands are `next-id`, `add`, `edit`, `remove`, `generate`, `list`, and `check`. After every command, each work item file, its record in `backlog.jsonl`, and the generated `backlog.md` agree. A status change applies the lifecycle rules, the date stamps, and the gates. The `READY` gate needs invariant and evidence commands. The `DONE` gate runs those commands and needs all of them to pass. Every write is atomic and takes a lock, so that a failed or concurrent command leaves every file unchanged.
- **Affected users and systems**: Developers and LLM agents that plan and track work with `brevio`. The `create-work-item`, `update-work-item-status`, and `update-backlog` skills and the `backlog-manager` agent, which later call `brevio wts`. Phase 3 (`brevio wts start` and the ledger) and Phase 4 (the MCP WTS tools), which reuse the WTS service code and the storage primitives.
- **Motivation**: This is Phase 2 of the build order, the self-hosting milestone. `brevio` must track work with its own commands before it can run intent-driven workflows end to end. The WTS commands are also the first commands that write files, so the atomic write and lock primitives that `WORK-ITEM-002` deferred start here.

---

## 2. Context & Background

### 2.1 Problem Description
The binary has `brevio init` and the read-only `brevio doc` commands. No command writes a document. The backlog of this repository lives in `backlog/` and a Node.js script (`backlog/scripts/backlog.mjs`) maintains it. A consuming project has no way to track work with `brevio`. No shared helper writes several files atomically, and no lock stops two commands from changing the same files at the same time.

### 2.2 Background & Motivation
- [`build-docs/build-order.md`](../build-docs/build-order.md) Phase 2 lists the index store, the templates, and the `backlog.md` generator. It also lists the lifecycle rules, the date stamps, the gates, and the seven `brevio wts` commands. Phase 1 lists the atomic writes and the locks.
- [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md) defines the directory layout, the lifecycle, the gates, and the date stamps. It also defines the work item file, the record schema, the backlog view, the sorting rule, the commands, and the drift checks.
- [`build-docs/cli/README.md`](../build-docs/cli/README.md) defines the rules for atomic writes and the exit codes. A failed gate exits with `4`, drift with `5`, and a lock conflict with `6`.
- [`WORK-ITEM-002`](WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md) deferred the atomic writes, the locks, and exit code `6` to the first command that writes documents.
- [`backlog/scripts/backlog.mjs`](scripts/backlog.mjs) is the bootstrap implementation. Its behavior is the reference for the generator, the sorting rule, and the date stamps.

---

## 3. System Invariants

Conditions that must stay true before, during, and after convergence. If an invariant is true, its command exits with code `0`.

| ID | Class | Description | Command | Enforcement |
| :--- | :--- | :--- | :--- | :--- |
| `INV-001` | `must-preserve` | The Go code builds and passes `go vet`. | `go build ./... && go vet ./...` | `ci-gate` |
| `INV-002` | `security-boundary` | The CLI makes no network call. No Go file in the repository imports `net/http`, dials a socket, or calls `LoadURL`. | `! grep -r -e "net/http" -e "net\.Dial" -e "LoadURL" --include=*.go .` | `ci-gate` |
| `INV-003` | `must-preserve` | `brevio init` and the read-only `brevio doc` commands keep their behavior, and their tests pass. | `go test ./internal/initcmd/... ./internal/cli/... ./internal/doc/... ./internal/xhtml/... ./internal/schema/... ./internal/workspace/...` | `ci-gate` |
| `INV-004` | `security-boundary` | The `brevio wts` commands write only inside `.brevio/wts/`. All other files in the workspace keep their content. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && echo keep > keep.txt && h() { find . -type f -not -path './.brevio/wts/*' -exec sha256sum {} + \| sort; } && h > ../before.txt && "$B" wts add --title "Scope Probe" --domain CLI && "$B" wts edit --id 1 --priority P1 && "$B" wts generate && h \| diff - ../before.txt` | `ci-gate` |
| `INV-005` | `do-not-touch` | This work item changes no file in `topics/` other than `TOPIC-008` and its row in `topic-registry.md`. It does not change the bootstrap script `backlog/scripts/`. | `git diff --quiet main -- topics backlog/scripts ':(exclude)topics/TOPIC-008_wts-gate-flags-and-lock-path.md' ':(exclude)topics/topic-registry.md'` | `human-gate` |

<!-- Class: must-preserve | do-not-touch | performance-budget | security-boundary -->
<!-- Enforcement: advisory | build-gate | ci-gate | human-gate -->

---

## 4. Boundary Envelope

### In Scope
- [ ] A shared helper for atomic multi-file writes. It writes each file to a temporary name and renames all files at the end. If any step fails, every target file keeps its old content.
- [ ] A WTS lock. Before a writing `brevio wts` command reads the index, it creates `.brevio/wts/.wts.lock` with an exclusive create. At the end of the command, also after an error, the command deletes the file. A person deletes a stale lock. If the lock is held, the command retries three times with exponential backoff from a first wait of 100 ms. After the last retry, it exits with code `6`.
- [ ] The backlog index store `.brevio/wts/backlog.jsonl` with the full record schema of the WTS specification. The schema includes `epic` (default `—`) and `implements` (default `[]`).
- [ ] Default `template.md` and `backlog.template.md` embedded in the binary. The first WTS write creates `.brevio/wts/` and copies both templates there. Later commands read the copies, so a user can change them.
- [ ] A deterministic `backlog.md` generator with the `{{METRICS_ROW}}`, `{{ACTIVE_ROWS}}`, and `{{ARCHIVE_ROWS}}` markers and the sorting rule of the WTS specification. The same index always gives the same bytes.
- [ ] `brevio wts next-id`, `generate`, and `list` (with `--status` and `--id` filters).
- [ ] `brevio wts add`. It creates the work item file from the template and fills the metadata table from the flags. It appends the record and rebuilds `backlog.md`. All three files change in one atomic write.
- [ ] `brevio wts edit`. It changes record fields and the matching metadata rows of the work item file together.
- [ ] `brevio wts remove`. It deletes the record and the work item file. The flag `--keep-file` keeps the file.
- [ ] The lifecycle transition rules. If a jump skips a state and the caller does not set `--confirm-skip`, `edit` exits with code `4` and changes nothing.
- [ ] The date stamps. When the work item first leaves `BACKLOG`, WTS sets `active` once. On `DONE` or `CANCELLED`, WTS sets `completed`. On every change, WTS sets `updated`.
- [ ] The `READY` gate. The work item file has at least one invariant with a command and at least one evidence requirement with a command. A command of `TBD` does not count.
- [ ] The `DONE` gate. WTS runs each invariant and evidence command with `sh -c` from the workspace root. If any command exits with a code other than `0`, the transition fails with exit code `4`. A `human-gate` invariant also needs the `--human-approve` flag, and WTS still runs its command. The MCP path never sets that flag.
- [ ] `brevio wts check` with the four core drift checks. Drift exits with code `5`, and the command changes nothing. The checks find these conditions:
  - A record has no work item file.
  - A work item file has no record.
  - The status in a file differs from the status in its record.
  - `backlog.md` differs from a fresh build.
- [ ] A stale lock warning in `brevio wts check`. If `.brevio/wts/.wts.lock` is older than 10 minutes, `check` prints a warning. The warning does not change the exit code.
- [ ] A WTS service package that the CLI calls, so that the Phase 4 MCP server can call the same code.
- [ ] Go unit tests for each item, with fixtures under `testdata/`.

### Out of Scope
- `brevio wts start` and the seeding of the runtime intent package. Phase 3 adds them.
- The drift checks against `.brevio/project-mgr/edges.jsonl` and the epic existence check. Phase 5 adds them with the Project Manager.
- The migration of this repository from `backlog/` to `.brevio/wts/` and the retirement of `backlog/scripts/backlog.mjs`. A follow-up work item does this. The same work item changes the three skills and the `backlog-manager` agent to call `brevio wts`.
- The MCP WTS tools and the `brevio://wts/backlog` resource. Phase 4 adds them.
- `brevio assets install`. Phase 4 adds it.
- Ledger holds that set `BLOCKED`. Phase 5 connects them.
- A change to `brevio init`. It still creates only `.brevio/` and `.brevio/brevio.config.json`.

### Constraints
- Follow the [programming guidelines](../build-docs/guidelines/README.md).
- Follow the [CLI specification](../build-docs/cli/README.md) for names, flags, output formats, and exit codes. A command that fails leaves every file unchanged. A gate failure exits with code `4` and changes no state.
- Follow the [WTS specification](../build-docs/project-mgr/wts/README.md) for the layout, the record schema, the view, the sorting rule, and the rules and constraints.
- A WTS command needs a workspace. If no parent directory holds `.brevio/`, the command exits with code `2` and tells the user to run `brevio init`.
- Use the workspace discovery and the configuration loader from `internal/workspace/`.
- The `DONE` gate needs a POSIX `sh` on the `PATH`. On Windows, Git Bash gives it. If `sh` is missing, the gate fails and names the missing program.
- No command lets an agent approve a `human-gate`.
- The CLI makes no network call.

---

## 5. Evidence Requirements

> [!NOTE]
> Each requirement is an observable outcome with a command that returns pass or fail. If every requirement passes, the intent settles. Otherwise, it does not settle.

| ID | Observable Outcome | Verification Command |
| :--- | :--- | :--- |
| `EV-001` | In a fresh workspace, `next-id` prints `WORK-ITEM-001`. `add` creates the work item file, the record, both templates, and `backlog.md`. `list` prints the record as a JSON line. `check` then finds no drift. Two runs of `generate` give the same bytes. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts next-id --format text \| grep -qx WORK-ITEM-001 && "$B" wts add --title "Demo Item" --domain CLI && test -f .brevio/wts/WORK-ITEM-001_demo-item.md && test -f .brevio/wts/template.md && test -f .brevio/wts/backlog.template.md && "$B" wts list --id 1 \| grep -q '"status":"BACKLOG"' && "$B" wts check && cp .brevio/wts/backlog.md first.md && "$B" wts generate && cmp first.md .brevio/wts/backlog.md` |
| `EV-002` | A status change applies the gates and the date stamps. `BACKLOG` to `PLANNED` sets `active`. `PLANNED` to `READY` on a file with no invariant commands exits with code `4` and changes nothing. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts add --title "Gate Probe" --domain CLI && "$B" wts edit --id 1 --status PLANNED && "$B" wts list --id 1 \| grep -qv '"active":"—"' && sha256sum .brevio/wts/* > ../before.txt && { "$B" wts edit --id 1 --status READY; test $? -eq 4; } && sha256sum -c --quiet ../before.txt` |
| `EV-003` | If a person edits `backlog.md` by hand, `check` exits with code `5`. `generate` repairs that drift. If a work item file is missing, `check` exits with code `5`. | `B=$PWD/bin/brevio && go build -o bin/brevio ./cmd/brevio && T=$(mktemp -d) && cd "$T" && "$B" init && "$B" wts add --title "Drift Probe" --domain CLI && echo x >> .brevio/wts/backlog.md && { "$B" wts check; test $? -eq 5; } && "$B" wts generate && "$B" wts check && rm .brevio/wts/WORK-ITEM-001_drift-probe.md && { "$B" wts check; test $? -eq 5; }` |
| `EV-004` | All Go tests pass. The tests cover the atomic write rollback and the lock conflict with exit code `6`. They cover the `DONE` gate with a passing and a failing command, and the `human-gate` approval flag. They also cover a skipped state with and without `--confirm-skip`, the `active` date that never changes, and the sorting rule. | `go test ./...` |

---

## 6. Technical Approach & Design References

### 6.1 Architecture & References
- **Specifications**:
  - [`project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md): layout, lifecycle, gates, date stamps, record schema, view, sorting rule, commands, and drift checks.
  - [`cli/README.md`](../build-docs/cli/README.md): WTS commands, exit codes, and the rules for atomic writes.
  - [`build-order.md`](../build-docs/build-order.md): Phase 1 storage primitives and Phase 2 scope.
  - [`backlog/README.md`](README.md) and [`backlog/scripts/backlog.mjs`](scripts/backlog.mjs): the bootstrap behavior to match.
- **Affected Packages / Files**:
  - A new storage package under `internal/` for the atomic multi-file write and the lock.
  - A new WTS service package under `internal/` for the index, the templates, the generator, the lifecycle, the gates, and the drift checks, with `testdata/`.
  - `internal/cli/`: the `wts` command group.
  - `internal/schema/`: if the record schema needs a change, the existing `wts-*` type entries.
- **Data Models / Schemas**: The `backlog.jsonl` record with the fields of the WTS specification. The work item metadata table. The three template markers. The `brevio wts` command output in text and JSON.

### 6.2 Token Optimization & Performance
An agent reads the backlog with `brevio wts list` and its filters, one JSON line per record, and not the full `backlog.md`. The record holds only index fields, so the intent details stay in the work item file until an agent asks for a section. `brevio wts check` prints only the drift items.

---

## 7. Candidate Sub-Intents

Verifiable milestones that give the initial content of `02_intent_decomposition.html`. List the dependencies between them.

- [ ] **SI-1**: Atomic multi-file write helper and the WTS lock with exit code `6`
  - Depends on: none
- [ ] **SI-2**: Backlog index store, record schema, and embedded templates written on demand
  - Depends on: SI-1
- [ ] **SI-3**: Deterministic `backlog.md` generator with the sorting rule, and `next-id`, `generate`, and `list`
  - Depends on: SI-2
- [ ] **SI-4**: `add`, `edit`, and `remove`, with the file, the record, and the view kept in agreement
  - Depends on: SI-2, SI-3
- [ ] **SI-5**: Lifecycle rules, date stamps, the `READY` gate, and the `DONE` gate with the `sh -c` runner and the `human-gate` flag
  - Depends on: SI-4
- [ ] **SI-6**: `check` with the core drift checks
  - Depends on: SI-3

---

## 8. Definition of Done (DoD)

- [x] Every invariant holds (`INV-001` to `INV-005`).
- [x] Every evidence requirement passes (`EV-001` to `EV-004`).
- [x] Documentation is updated for the changes (`CLAUDE.md` lists the new packages and commands).
- [x] Pull request is reviewed, approved, and merged.
- [x] Status in this file is `DONE` and reflected in [`backlog.md`](backlog.md).

---

## 9. Dependencies & Blockers

- **Prerequisites**: [`WORK-ITEM-001`](WORK-ITEM-001_go-project-skeleton-and-brevio-init-command.md) (`DONE`), [`WORK-ITEM-002`](WORK-ITEM-002_core-document-engine-and-brevio-doc-commands.md).
- **Enables**: The follow-up work item that migrates this repository to `brevio wts`. Phase 3 (`brevio wts start` and the ledger, which reuse the atomic write and lock primitives). Phase 4 (the MCP WTS tools and `brevio assets install`).
- **External Dependencies**: The `cobra` library. A POSIX `sh` on the `PATH` for the `DONE` gate.

---

## 10. Open Questions

| Question | Status | Owner | Resolution |
| :--- | :--- | :--- | :--- |
| Do the atomic writes, the locks, and exit code `6` belong in this work item? | `resolved` | @samsassin | Yes. The WTS commands are the first writers. |
| How does the `DONE` gate apply "every invariant holds and every evidence requirement passes"? | `resolved` | @samsassin | WTS runs each command with `sh -c` from the workspace root. A `human-gate` invariant also needs an explicit human approval flag that the MCP path never sets. |
| Does this work item migrate `backlog/` into `.brevio/wts/`? | `resolved` | @samsassin | No. A follow-up work item does the migration and changes the skills. |
| Where do `template.md` and `backlog.template.md` come from in a fresh workspace? | `resolved` | @samsassin | The binary embeds them and copies them into `.brevio/wts/` on the first WTS write. |
| Do the `epic` and `implements` fields and the Project Manager drift checks belong here? | `resolved` | @samsassin | The fields do, with defaults `—` and `[]`. The checks wait for Phase 5. |
| Four items are not in the CLI and WTS specifications: the human approval flag, the flag for a skipped state, the lock file path, and the `sh` requirement. Which topic records them in `build-docs/`? | `resolved` | @samsassin | [`TOPIC-008`](../topics/TOPIC-008_wts-gate-flags-and-lock-path.md) graduated into `build-docs/cli/README.md` and `build-docs/project-mgr/wts/README.md`. |
| A skipped state needs the approval of the user, but an MCP call or a CI job has no terminal. Does `edit` refuse a skipped state with exit code `4` unless an approval flag is set? | `resolved` | @samsassin | Yes. `edit` refuses a skipped state with exit code `4` and changes nothing, unless the caller sets `--confirm-skip`. |
| The bootstrap template has `[shell command]` in every command cell, so a new work item passes the `READY` gate. What does the embedded template write? | `resolved` | @samsassin | The embedded `template.md` writes `TBD` in every command cell. The gate rejects an empty cell and `TBD`. |
| Does a move backward, or a move out of `DONE` or `CANCELLED`, need `--confirm-skip`? | `resolved` | @samsassin | Yes. Every transition that is not an edge of the lifecycle diagram needs `--confirm-skip`. A topic follows after the merge. |
| `next-id` can give an ID again after the removal of the highest work item and its file. Does this work item close that gap? | `resolved` | @samsassin | No. `--keep-file` keeps the ID reserved. A topic for a stored high-water mark follows after the merge. |
| The metrics row has no `CANCELLED` column. Does the view add one? | `resolved` | @samsassin | No. The view keeps the columns of the bootstrap template. A topic follows after the merge. |
| The `DONE` gate runs its commands while it holds the lock. Is that acceptable? | `resolved` | @samsassin | Yes. Other writing commands exit with code `6` during a long gate. |
| The work item files of this repository have no `Epic` and `Implements` rows. Does `edit` add a missing row? | `resolved` | @samsassin | No. A missing row fails with exit code `3`. The migration work item adds the rows. |

---

## 11. Activity Log & Notes

- **2026-12-03** (@samsassin): Work item created and placed into `PLANNED`.
- **2026-12-03** (@samsassin): Scope set: Phase 2 plus the deferred Phase 1 atomic writes and locks. The `DONE` gate runs the commands with `sh -c` and needs a human flag for `human-gate` rows. Embedded templates are written on demand. The migration of this repository and the Project Manager drift checks are out of scope.
- **2026-12-03** (@samsassin): Resolved the open question on skipped states. `edit` refuses a skipped state with exit code `4` unless the caller sets `--confirm-skip`.
- **2026-12-03** (@samsassin): Created `TOPIC-008`. Decided `--human-approve` (WTS still runs the `human-gate` commands) and the lock `.brevio/wts/.wts.lock` with an exclusive create. Narrowed `INV-005` to allow `TOPIC-008` and its registry row.
- **2026-12-03** (@samsassin): `TOPIC-008` is `DECIDED`. The lock retries three times with exponential backoff. A lock older than 10 minutes is stale, and `check` reports it only as a warning.
- **2026-12-03** (@samsassin): The first backoff wait is 100 ms. `TOPIC-008` graduated into the CLI and WTS specifications. All open questions are resolved.
- **2026-12-03** (@samsassin): PLANNED -> READY. All five invariants and all four evidence requirements have commands. All open questions are resolved.
- **2026-12-03** (@samsassin): READY -> IN_PROGRESS. The runtime intent package is not seeded yet, because `brevio wts start` comes in Phase 3.
- **2026-12-03** (@samsassin): Accepted the [implementation plan](../build-work/WORK-ITEM-003_implementation-plan.md) and resolved its six flagged concerns.
- **2026-12-04** (@samsassin): IN_PROGRESS -> DONE — Override confirmed: skipped standard progression (IN_REVIEW). The user confirmed that every invariant holds, every evidence requirement passes, and every Definition of Done item is met.
