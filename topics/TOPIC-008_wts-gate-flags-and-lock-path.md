# TOPIC-008: WTS Gate Flags and Lock Path

| Metadata | Value |
| :--- | :--- |
| **Topic ID** | `TOPIC-008` |
| **Status** | `GRADUATED` |
| **Facilitator** | @samsassin |
| **Participants** | @samsassin |
| **Created Date** | 2026-12-03 |
| **Last Updated** | 2026-12-03 |
| **Target Build-Docs** | `build-docs/cli/README.md`, `build-docs/project-mgr/wts/README.md` |
| **Impacted Domains** | `CLI` \| `MCP` |

---

## 1. Problem Statement & Context

### 1.1 Problem Description
[`WORK-ITEM-003`](../backlog/WORK-ITEM-003_work-tracking-system-and-brevio-wts-commands.md) builds the `brevio wts` commands. The work item needs four items that the CLI and WTS specifications do not define:

1. A flag that approves a status jump that skips a state.
2. A flag that approves the `human-gate` invariants in the `DONE` gate.
3. The path and the behavior of the lock file that the writing `brevio wts` commands take.
4. The requirement for a POSIX `sh`, because the `DONE` gate runs the invariant and evidence commands.

### 1.2 Context & Trigger
The WTS specification says that a jump that skips a state "asks for confirmation". An MCP call or a CI job has no terminal, so a prompt cannot work there. The WTS specification also says that `DONE` needs every invariant to hold and every evidence requirement to pass. During the grooming of `WORK-ITEM-003`, the owner decided that WTS runs those commands with `sh -c`. CLI rule 5 says that no command lets an agent approve a `human-gate`, so the `human-gate` rows need a separate approval.

The CLI specification defines a lock only for the intent ledger (`.brevio/work_items/{id}/.ledger.lock`). WTS is the first command group that writes files, so it needs its own lock.

---

## 2. Goals & Non-Goals

### Goals
- [ ] Goal 1: Name the flag for a skipped state and define its behavior without a terminal.
- [ ] Goal 2: Name the flag for the `human-gate` approval and make sure that the MCP path cannot set it.
- [ ] Goal 3: Define the WTS lock path, how a command takes and releases the lock, and what happens to a stale lock.
- [ ] Goal 4: Record the `sh` requirement of the `DONE` gate and the error for a missing `sh`.

### Non-Goals
- The ledger lock and `ledgerVersion`. The CLI specification already defines them.
- Locks for the Project Manager, Wiki, or OpenAPI commands.
- A timeout for the gate commands.

---

## 3. Token Optimization & Performance Impact

- **Context Window & Token Economics**: No change. The flags and the lock add no output. A refused jump or a failed gate prints one JSON error object.
- **Speed & Latency**: The lock adds one file create and one file delete to each writing command. The `DONE` gate runs the invariant and evidence commands, so its time is the time of those commands.

---

## 4. Proposed Options & Trade-Off Analysis

### Item 1: Flag for a skipped state

#### Option 1A: `--confirm-skip`, refuse without it
- **Summary**: If a jump skips a state and the caller does not set `--confirm-skip`, `brevio wts edit` exits with code `4` and changes nothing. It never prompts.
- **Pros**:
  - The behavior is the same in a terminal, in CI, and through MCP.
  - The exit code matches CLI rule 4 for a failed gate.
- **Cons**:
  - A person in a terminal must run the command again with the flag.
- **Complexity**: Low.

#### Option 1B: Prompt in a terminal, flag elsewhere
- **Summary**: In a terminal, `edit` asks the user. Without a terminal, it needs `--confirm-skip`.
- **Pros**:
  - A person in a terminal does not need to run the command again.
- **Cons**:
  - Two code paths with different behavior. Tests need a fake terminal.
- **Complexity**: Medium.

### Item 2: Flag for the `human-gate` approval

#### Option 2A: `--human-approve` on `brevio wts edit`
- **Summary**: When the target status is `DONE` and the work item has `human-gate` invariants, `edit` needs `--human-approve`. Without it, `edit` exits with code `4` and names the `human-gate` rows. WTS still runs the commands of those rows. The MCP tool `brevio_wts_edit` has no parameter for the flag.
- **Pros**:
  - The approval and the command result both count. A person cannot approve a failing invariant.
  - The MCP path cannot approve, which satisfies CLI rule 5.
- **Cons**:
  - An agent that runs the CLI in a shell can still pass the flag. The flag records intent, but it does not prove that a person typed it.
- **Complexity**: Low.

#### Option 2B: `--human-approve` that skips the command
- **Summary**: The same flag, but WTS does not run the commands of `human-gate` rows. The approval replaces the result.
- **Pros**:
  - A `human-gate` invariant can describe a condition that has no command.
- **Cons**:
  - A failing `human-gate` command does not stop `DONE`.
- **Complexity**: Low.

### Item 3: Lock path and behavior

#### Option 3A: `.brevio/wts/.wts.lock`, exclusive create
- **Summary**: A writing command creates `.brevio/wts/.wts.lock` with an exclusive create before it reads the index. The file holds the process ID and the start time. At the end of the command, also after an error, the command deletes the file. If the file exists, the command retries with exponential backoff. After the last retry, it exits with code `6` and names the lock file. `brevio wts check` reports a lock file that is older than a fixed limit, but no command deletes it automatically.
- **Pros**:
  - The name follows the pattern of `.ledger.lock`.
  - The lock lives in the directory that it protects, so the `INV-004` scope of `WORK-ITEM-003` holds.
  - Exclusive create works the same on Windows, macOS, and Linux.
- **Cons**:
  - A crash leaves a stale lock. A person must delete it.
- **Complexity**: Low.

#### Option 3B: Operating system file lock (`flock` or `LockFileEx`)
- **Summary**: A writing command holds an operating system lock on `.brevio/wts/.wts.lock`. At the end of the process, the operating system releases the lock.
- **Pros**:
  - No stale lock after a crash.
- **Cons**:
  - Two code paths, one for Windows and one for other systems.
  - The behavior on network file systems differs.
- **Complexity**: Medium.

#### Option 3C: One workspace lock `.brevio/.lock`
- **Summary**: All writing commands in all domains share one lock file.
- **Pros**:
  - One rule for all domains.
- **Cons**:
  - A WTS write blocks a ledger write that does not touch the same files.
  - The file is outside `.brevio/wts/`, so it breaks the write scope of `WORK-ITEM-003`.
- **Complexity**: Low.

### Item 4: The `sh` requirement

#### Option 4A: Require `sh` on the `PATH`
- **Summary**: The `DONE` gate runs each command with `sh -c` from the workspace root. On Windows, Git Bash gives `sh`. If `sh` is missing, the gate exits with code `4` and names the missing program. Other commands do not need `sh`.
- **Pros**:
  - The invariant and evidence commands use POSIX shell syntax today, so they run without change.
- **Cons**:
  - A Windows user without Git Bash cannot move a work item to `DONE`.
- **Complexity**: Low.

---

## 5. Open Questions & Spikes

- [x] **Q1**: Does `edit` prompt in a terminal, or does it always refuse without the flag? *(Owner: @samsassin)* Always refuse. See Option 1A.
- [x] **Q2**: If the caller sets `--human-approve`, does WTS still run the commands of `human-gate` rows (Option 2A)? Or does the approval replace them (Option 2B)? *(Owner: @samsassin)* Option 2A. WTS runs the commands, and the approval and the result both count.
- [x] **Q3**: Exclusive create with manual cleanup (Option 3A), or an operating system lock (Option 3B)? *(Owner: @samsassin)* Option 3A.
- [x] **Q4**: How many retries and which backoff does the lock use? What age makes `check` report a stale lock? *(Owner: @samsassin)* Three retries with exponential backoff. A lock file older than 10 minutes is stale.
- [x] **Q5**: Does `check` report a stale lock as drift with exit code `5`, or only as a warning? *(Owner: @samsassin)* Only as a warning. A stale lock does not change the exit code of `check`.

---

## 6. Discussion Log & Meeting Notes

- **2026-12-03** (@samsassin): Topic created during the grooming of `WORK-ITEM-003`.
- **2026-12-03** (@samsassin): Decided Item 1. `brevio wts edit` refuses a skipped state with exit code `4` unless the caller sets `--confirm-skip`. Decided that the `DONE` gate runs the invariant and evidence commands with `sh -c`. Decided that `human-gate` rows need a human approval flag that the MCP path never sets.
- **2026-12-03** (@samsassin): Decided Item 2 (Option 2A) and Item 3 (Option 3A). With `--human-approve`, WTS still runs the commands of `human-gate` rows. The lock is `.brevio/wts/.wts.lock` with an exclusive create, and a person deletes a stale lock. Item 4 (Option 4A) follows from the earlier `sh -c` decision. Q4 and Q5 stay open.
- **2026-12-03** (@samsassin): Decided Q4 and Q5. The lock retries three times with exponential backoff. A lock file older than 10 minutes is stale, and `check` reports it only as a warning. Status set to `DECIDED`.
- **2026-12-03** (@samsassin): Set the first backoff wait to 100 ms, doubled after each retry. Graduated into [`build-docs/cli/README.md`](../build-docs/cli/README.md) (0.5.0) and [`build-docs/project-mgr/wts/README.md`](../build-docs/project-mgr/wts/README.md) (0.4.0). Status set to `GRADUATED`.

---

## 7. Decision & Rationale
*(When you change the status to `DECIDED`, complete this section.)*

- **Decision**: Item 1 is Option 1A. Item 2 is Option 2A. Item 3 is Option 3A, with three retries, exponential backoff from a first wait of 100 ms, and a stale age of 10 minutes. `check` reports a stale lock only as a warning. Item 4 is Option 4A.
- **Core Rationale**: Each choice gives one behavior in a terminal, in CI, and through MCP. A refused jump and a failed gate use exit code `4`, as CLI rule 4 requires. The `human-gate` approval adds to the command result and does not replace it, so a failing invariant always stops `DONE`. An exclusive create works the same on all operating systems and keeps the lock inside `.brevio/wts/`.
- **Accepted Trade-offs**: A person in a terminal runs a skipped jump again with `--confirm-skip`. An agent that runs the CLI in a shell can pass `--human-approve`. A crash leaves a stale lock that a person deletes. A Windows user needs Git Bash to move a work item to `DONE`.
- **Decision Date**: 2026-12-03
- **Sign-off**: @samsassin

---

## 8. Build-Docs Conversion Plan
*(Complete this section during the transition from `DECIDED` to `GRADUATED`.)*

### 8.1 Target Build-Docs Destinations
- [x] Destination: `build-docs/cli/README.md` (WTS commands, Concurrency and Atomic Writes)
- [x] Destination: `build-docs/project-mgr/wts/README.md` (Gates, Drift Checks, Lock)

### 8.2 Specification Authoring Checklist
- [x] Drafted normative, prescriptive technical specifications.
- [x] Made sure that the content follows the rules in [`build-docs/README.md`](../build-docs/README.md):
  - [x] Content shows the current state of the design.
  - [x] Content contains no references to past decisions, debate, or rejected alternatives (those stay here in this topic).
- [x] Added an entry to the `## Revisions` table in the target build-doc. The entry references this `TOPIC-###`.
- [x] Updated status in this topic to `GRADUATED`.
- [x] Updated Topic Registry table in [`topic-registry.md`](topic-registry.md).
